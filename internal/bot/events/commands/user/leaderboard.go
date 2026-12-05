package user

import (
	"context"

	"github.com/diabolusgx/guess-the-number/internal/bot/events/commands"
	"github.com/diabolusgx/guess-the-number/internal/bot/events/commons"
	"github.com/diabolusgx/guess-the-number/internal/service"
	"github.com/diabolusgx/guess-the-number/internal/types"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/omit"
)

type LeaderboardCommand struct {
	name         string
	statsService service.StatsService
}

func NewLeaderboardCommand(params commands.CommandParams) *LeaderboardCommand {
	return &LeaderboardCommand{
		name:         "leaderboard",
		statsService: params.StatsService,
	}
}

func (c *LeaderboardCommand) Name() string {
	return c.name
}

func (c *LeaderboardCommand) Definition() discord.ApplicationCommandCreate {
	return discord.SlashCommandCreate{
		Name:        c.name,
		Description: "Shows the server leaderboard",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionString{
				Name:        "sort-by",
				Description: "Rank players by points or wins (default: points)",
				Required:    false,
				Choices: []discord.ApplicationCommandOptionChoiceString{
					{Name: "Points", Value: types.LeaderboardSortPoints.String()},
					{Name: "Wins", Value: types.LeaderboardSortWins.String()},
				},
			},
			discord.ApplicationCommandOptionInt{
				Name:        "page",
				Description: "Page to open (default: 1)",
				Required:    false,
				MinValue:    omit.Ptr(1),
			},
		},
	}
}

func (c *LeaderboardCommand) Handler(ctx context.Context, event *events.ApplicationCommandInteractionCreate, data *commands.Data) error {
	sortBy := types.LeaderboardSortPoints
	if value, ok := event.SlashCommandInteractionData().OptString("sort-by"); ok {
		sortBy = types.LeaderboardSort(value)
	}

	page := 0
	if value, ok := event.SlashCommandInteractionData().OptInt("page"); ok {
		page = value - 1
	}

	userID := event.User().ID.String()
	result, err := c.statsService.GetLeaderboard(ctx, &types.GetLeaderboardRequest{
		GuildID:      event.GuildID().String(),
		ViewerUserID: userID,
		SortBy:       sortBy,
		Page:         page,
		PageSize:     commons.LeaderboardPageSize,
	})
	if err != nil {
		return err
	}

	view := commons.LeaderboardView{
		SortBy:  sortBy,
		OwnerID: userID,
		Data:    result,
	}
	if guild, ok := event.Guild(); ok {
		view.GuildName = guild.Name
		if iconURL := guild.IconURL(); iconURL != nil {
			view.GuildIconURL = *iconURL
		}
	}

	_, err = event.Client().Rest.UpdateInteractionResponse(event.ApplicationID(), event.Token(), commons.BuildLeaderboardMessage(view))
	return err
}
