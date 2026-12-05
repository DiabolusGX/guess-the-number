package commands

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	disgoEvents "github.com/disgoorg/disgo/events"
	disgoHandler "github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/snowflake/v2"

	"github.com/diabolusgx/guess-the-number/internal/bot/events"
	"github.com/diabolusgx/guess-the-number/internal/bot/utils"
	"github.com/diabolusgx/guess-the-number/internal/config"
	"github.com/diabolusgx/guess-the-number/internal/lib"
	"github.com/diabolusgx/guess-the-number/internal/service"
	ierr "github.com/diabolusgx/guess-the-number/pkg/errors"
	"github.com/diabolusgx/guess-the-number/pkg/logger"
	"github.com/diabolusgx/guess-the-number/pkg/metrics"
)

type ApplicationCommandHandler struct {
	Config  *config.Configuration
	Client  *bot.Client
	Logger  *logger.Logger
	Metrics *metrics.Metrics

	GameService            service.GameService
	GuildManagementService service.GuildManagementService

	Commands map[string]Command
}

func NewApplicationCommandHandler(params events.EventListenerParams) *ApplicationCommandHandler {
	return &ApplicationCommandHandler{
		Config:  params.Config,
		Client:  params.Client,
		Logger:  params.Logger,
		Metrics: params.Metrics,

		GameService:            params.GameService,
		GuildManagementService: params.GuildManagementService,

		Commands: make(map[string]Command),
	}
}

func (h *ApplicationCommandHandler) EventName() events.EventListenerName {
	return events.ApplicationCommandInteraction
}

func (h *ApplicationCommandHandler) Aliases() []events.EventListenerName {
	return []events.EventListenerName{}
}

func (h *ApplicationCommandHandler) OnEvent(ctx context.Context, e bot.Event) error {
	event, ok := e.(*disgoEvents.ApplicationCommandInteractionCreate)
	if !ok {
		return nil
	}

	// commands only work inside a guild; GuildID is nil when invoked from a DM
	if event.GuildID() == nil {
		_ = event.CreateMessage(discord.MessageCreate{
			Content: utils.GuildOnlyMessage,
			Flags:   discord.MessageFlagEphemeral,
		})
		return nil
	}

	// acknowledge the discord interaction
	// NOTE: need to decide if we want to keep defer ephemeral or not
	err := event.DeferCreateMessage(false)
	if err != nil {
		utils.LogError(ctx, "error acknowledging discord interaction", err)
	}

	ctx = context.WithValue(ctx, lib.CtxShardID, event.ShardID())
	ctx = context.WithValue(ctx, lib.CtxChannelID, event.Channel().ID().String())
	ctx = context.WithValue(ctx, lib.CtxGuildID, event.GuildID().String())
	ctx = context.WithValue(ctx, lib.CtxUserID, event.User().ID.String())

	commandName := event.Data.CommandName()
	var commandSuccess = "true"

	err = h.handleCommand(ctx, event)
	if err != nil {
		utils.LogError(ctx, "error handling command", err, "command", commandName)
		commandSuccess = "false"
	}

	h.Metrics.Operations.WithLabelValues("command", commandName, commandSuccess).Inc()
	return nil
}

func (h *ApplicationCommandHandler) AddCommand(command Command) {
	h.Commands[command.Name()] = command
}

func (h *ApplicationCommandHandler) handleCommand(ctx context.Context, event *disgoEvents.ApplicationCommandInteractionCreate) error {
	commandName := event.Data.CommandName()

	appPermissions := event.AppPermissions()
	res := utils.CheckBotPermissions(appPermissions, discord.PermissionViewChannel, discord.PermissionSendMessages, discord.PermissionEmbedLinks)
	if !res.HasAllPermissions {
		h.Logger.FromContext(ctx).Infow("bot is missing permissions", "missing_permissions", strings.Join(res.MissingPermissions, ", "))
		return nil
	}

	guildConfig, err := h.GuildManagementService.GetGuildConfig(ctx, event.GuildID().String())
	if err != nil {
		utils.HandleError(ctx, event, err)
		return err
	}

	// Check permissions for mod commands
	if isModCommand(commandName) {
		if !utils.CheckUserModPermissions(event, guildConfig.BotManager) {
			content := "❌ **Access Denied**\nYou need to be an Administrator or have the Bot Manager role to use this command."
			_, _ = event.Client().Rest.UpdateInteractionResponse(event.ApplicationID(), event.Token(), discord.MessageUpdate{
				Content: &content,
			})
			h.Logger.FromContext(ctx).Infow("user is missing permissions for mod command", "command", commandName, "user_id", event.User().ID.String())
			return nil
		}
	}

	commonData := &Data{
		GuildConfig: guildConfig,
	}

	command, ok := h.Commands[commandName]
	if !ok {
		return ierr.New(ierr.ErrCodeNotFound, "command not found")
	}

	if err := command.Handler(ctx, event, commonData); err != nil {
		utils.HandleError(ctx, event, err)
		return err
	}

	return nil
}

func (h *ApplicationCommandHandler) SyncCommands() error {
	if !h.Config.Bot.SyncCommands {
		return nil
	}

	devGuildIDs, err := parseGuildIDs(h.Config.Bot.DevGuilds)
	if err != nil {
		return fmt.Errorf("invalid dev_guilds: %w", err)
	}

	// local development: register everything in the dev guilds, global commands are left untouched
	if len(devGuildIDs) > 0 {
		if err := disgoHandler.SyncCommands(h.Client, h.commandDefinitions(nil), devGuildIDs); err != nil {
			return fmt.Errorf("failed to sync commands: %w", err)
		}
		return nil
	}

	previewGuildIDs, err := parseGuildIDs(h.Config.Bot.PreviewGuilds)
	if err != nil {
		return fmt.Errorf("invalid preview_guilds: %w", err)
	}

	previewNames := h.Config.Bot.PreviewCommands
	for _, name := range previewNames {
		if _, ok := h.Commands[name]; !ok {
			h.Logger.Warnw("unknown preview command, ignoring", "command", name)
		}
	}
	if len(previewNames) > 0 && len(previewGuildIDs) == 0 {
		h.Logger.Warnw("preview commands are set but no preview guilds, they won't be registered anywhere", "commands", previewNames)
	}

	isPreview := func(name string) bool { return slices.Contains(previewNames, name) }

	// global commands exclude the preview ones
	globalCommands := h.commandDefinitions(func(name string) bool { return !isPreview(name) })
	if err := disgoHandler.SyncCommands(h.Client, globalCommands, nil); err != nil {
		return fmt.Errorf("failed to sync global commands: %w", err)
	}

	// preview guilds get only the preview commands on top of the global ones; syncing an empty
	// list removes guild copies left over after a command is promoted to global
	if len(previewGuildIDs) > 0 {
		previewCommands := h.commandDefinitions(isPreview)
		if err := disgoHandler.SyncCommands(h.Client, previewCommands, previewGuildIDs); err != nil {
			return fmt.Errorf("failed to sync preview commands: %w", err)
		}
		h.Logger.Infow("synced preview commands", "commands", previewNames, "guilds", h.Config.Bot.PreviewGuilds)
	}

	return nil
}

// commandDefinitions returns the definitions of the registered commands accepted by include (all when nil)
func (h *ApplicationCommandHandler) commandDefinitions(include func(name string) bool) []discord.ApplicationCommandCreate {
	commands := make([]discord.ApplicationCommandCreate, 0, len(h.Commands))
	for name, command := range h.Commands {
		if include != nil && !include(name) {
			continue
		}
		definition := command.Definition()
		// every command depends on guild config, so hide them from DMs
		if slash, ok := definition.(discord.SlashCommandCreate); ok && len(slash.Contexts) == 0 {
			slash.Contexts = []discord.InteractionContextType{discord.InteractionContextTypeGuild}
			definition = slash
		}
		commands = append(commands, definition)
	}
	return commands
}

func parseGuildIDs(raw []string) ([]snowflake.ID, error) {
	guildIDs := make([]snowflake.ID, 0, len(raw))
	for _, value := range raw {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		guildID, err := snowflake.Parse(value)
		if err != nil {
			return nil, fmt.Errorf("%q is not a valid guild ID: %w", value, err)
		}
		guildIDs = append(guildIDs, guildID)
	}
	return guildIDs, nil
}

// isModCommand checks if a command name is a mod command
func isModCommand(commandName string) bool {
	modCommands := []string{"start", "setup", "finish-game", "end"}
	return slices.Contains(modCommands, commandName)
}
