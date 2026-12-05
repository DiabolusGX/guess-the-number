package component

import (
	"context"
	"fmt"

	"github.com/diabolusgx/guess-the-number/internal/bot/events/commons"
	"github.com/diabolusgx/guess-the-number/internal/bot/events/interactions"
	"github.com/diabolusgx/guess-the-number/internal/service"
	"github.com/diabolusgx/guess-the-number/internal/types"
	"github.com/diabolusgx/guess-the-number/pkg/errors"
	"github.com/diabolusgx/guess-the-number/pkg/logger"
	"github.com/disgoorg/disgo/discord"
	disgoEvents "github.com/disgoorg/disgo/events"
)

type LeaderboardPageInteraction struct {
	Logger       *logger.Logger
	StatsService service.StatsService
}

func NewLeaderboardPageInteraction(params interactions.InteractionHandlerParams) *LeaderboardPageInteraction {
	return &LeaderboardPageInteraction{
		Logger:       params.Logger,
		StatsService: params.StatsService,
	}
}

func (i *LeaderboardPageInteraction) CustomID() string {
	return commons.LeaderboardCustomID
}

func (i *LeaderboardPageInteraction) Handler(ctx context.Context, event *disgoEvents.ComponentInteractionCreate, data *interactions.Data) error {
	state, err := commons.ParseLeaderboardCustomID(event.Data.CustomID())
	if err != nil {
		return err
	}

	// only the user who ran the command can flip pages, everyone else gets a private hint
	if event.User().ID.String() != state.OwnerID {
		return event.CreateMessage(discord.MessageCreate{
			Content:         fmt.Sprintf("Only <@%s> can flip these pages. Run `/leaderboard` to get your own!", state.OwnerID),
			Flags:           discord.MessageFlagEphemeral,
			AllowedMentions: &discord.AllowedMentions{},
		})
	}

	if err := event.DeferUpdateMessage(); err != nil {
		return errors.WithError(err).Mark(errors.ErrCodeInternalError)
	}

	result, err := i.StatsService.GetLeaderboard(ctx, &types.GetLeaderboardRequest{
		GuildID:      event.GuildID().String(),
		ViewerUserID: state.OwnerID,
		SortBy:       state.SortBy,
		Page:         state.TargetPage(),
		PageSize:     commons.LeaderboardPageSize,
		JumpToViewer: state.Action == commons.LeaderboardActionMe,
	})
	if err != nil {
		// keep the current page intact and report the failure privately
		i.Logger.FromContext(ctx).Errorw("failed to get leaderboard page", "err", err)
		_, _ = event.Client().Rest.CreateFollowupMessage(event.ApplicationID(), event.Token(), discord.MessageCreate{
			Content: "Failed to load the leaderboard. Please try again later.",
			Flags:   discord.MessageFlagEphemeral,
		})
		return nil
	}

	view := commons.LeaderboardView{
		SortBy:  state.SortBy,
		OwnerID: state.OwnerID,
		Data:    result,
	}
	if guild, ok := event.Guild(); ok {
		view.GuildName = guild.Name
		if iconURL := guild.IconURL(); iconURL != nil {
			view.GuildIconURL = *iconURL
		}
	}

	_, err = event.Client().Rest.UpdateInteractionResponse(event.ApplicationID(), event.Token(), commons.BuildLeaderboardMessage(view))
	if err != nil {
		return errors.WithError(err).Mark(errors.ErrCodeInternalError)
	}

	return nil
}
