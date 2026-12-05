package commons

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/diabolusgx/guess-the-number/internal/bot/utils"
	"github.com/diabolusgx/guess-the-number/internal/types"
	"github.com/diabolusgx/guess-the-number/pkg/errors"
	"github.com/disgoorg/disgo/discord"
)

const (
	// LeaderboardCustomID is the prefix of every leaderboard button custom ID
	LeaderboardCustomID = "leaderboard"
	LeaderboardPageSize = 10
)

type LeaderboardAction string

const (
	LeaderboardActionFirst LeaderboardAction = "first"
	LeaderboardActionPrev  LeaderboardAction = "prev"
	LeaderboardActionMe    LeaderboardAction = "me"
	LeaderboardActionNext  LeaderboardAction = "next"
	LeaderboardActionLast  LeaderboardAction = "last"
)

// LeaderboardButtonState is everything needed to re-render a leaderboard page, encoded in the button custom ID
// as leaderboard:<action>:<sort>:<page>:<ownerID> so pagination stays stateless (and survives restarts).
type LeaderboardButtonState struct {
	Action  LeaderboardAction
	SortBy  types.LeaderboardSort
	Page    int
	OwnerID string
}

func (s LeaderboardButtonState) CustomID() string {
	return strings.Join([]string{LeaderboardCustomID, string(s.Action), s.SortBy.String(), strconv.Itoa(s.Page), s.OwnerID}, ":")
}

// TargetPage returns the page the button points to; out of range values are clamped by the stats service
func (s LeaderboardButtonState) TargetPage() int {
	switch s.Action {
	case LeaderboardActionFirst:
		return 0
	case LeaderboardActionPrev:
		return s.Page - 1
	case LeaderboardActionNext:
		return s.Page + 1
	case LeaderboardActionLast:
		return math.MaxInt32
	default:
		return s.Page
	}
}

func ParseLeaderboardCustomID(customID string) (*LeaderboardButtonState, error) {
	parts := strings.Split(customID, ":")
	if len(parts) != 5 || parts[0] != LeaderboardCustomID {
		return nil, errors.New(errors.ErrCodeValidation, "invalid leaderboard button")
	}

	page, err := strconv.Atoi(parts[3])
	if err != nil {
		return nil, errors.New(errors.ErrCodeValidation, "invalid leaderboard page")
	}

	sortBy := types.LeaderboardSort(parts[2])
	if sortBy != types.LeaderboardSortPoints && sortBy != types.LeaderboardSortWins {
		return nil, errors.New(errors.ErrCodeValidation, "invalid leaderboard sort")
	}

	return &LeaderboardButtonState{
		Action:  LeaderboardAction(parts[1]),
		SortBy:  sortBy,
		Page:    page,
		OwnerID: parts[4],
	}, nil
}

// LeaderboardView holds the inputs for rendering a leaderboard page
type LeaderboardView struct {
	GuildName    string
	GuildIconURL string
	SortBy       types.LeaderboardSort
	OwnerID      string
	Data         *types.GetLeaderboardResponse
}

// BuildLeaderboardMessage renders the leaderboard embed along with its pagination buttons
func BuildLeaderboardMessage(view LeaderboardView) discord.MessageUpdate {
	data := view.Data

	title := "🏆 Leaderboard"
	if view.GuildName != "" {
		title = fmt.Sprintf("🏆 %s Leaderboard", view.GuildName)
	}

	var description strings.Builder
	fmt.Fprintf(&description, "Ranked by **%s** · %s · %s\n\n",
		view.SortBy,
		pluralize(int64(data.TotalPlayers), "player", "players"),
		pluralize(data.TotalGames, "game played", "games played"),
	)

	if len(data.Entries) == 0 {
		description.WriteString("Nobody is on the board yet. Win a game to claim the 🥇!")
	}

	// pad ranks so the column lines up within a page (e.g. `#9 ` and `#10`)
	rankWidth := 0
	for _, entry := range data.Entries {
		rankWidth = max(rankWidth, len(strconv.Itoa(entry.Rank)))
	}

	for _, entry := range data.Entries {
		primary := fmt.Sprintf("**%s** pts · %s", formatNumber(entry.Points), pluralize(entry.Wins, "win", "wins"))
		if view.SortBy == types.LeaderboardSortWins {
			primary = fmt.Sprintf("**%s** · %s pts", pluralize(entry.Wins, "win", "wins"), formatNumber(entry.Points))
		}

		fmt.Fprintf(&description, "%s <@%s> — %s", rankBadge(entry.Rank, rankWidth), entry.UserID, primary)
		if entry.UserID == view.OwnerID {
			description.WriteString(" ⬅️ **you**")
		}
		description.WriteString("\n")
	}

	footer := fmt.Sprintf("Page %d of %d", data.Page+1, data.TotalPages)
	if data.Viewer != nil {
		footer += fmt.Sprintf(" · Your rank: #%d of %d", data.Viewer.Rank, data.TotalPlayers)
	} else {
		footer += " · Win a game to get ranked!"
	}

	embed := discord.NewEmbed().
		WithTitle(title).
		WithDescription(description.String()).
		WithColor(utils.InfoEmbedColor).
		WithFooterText(footer).
		WithTimestamp(time.Now())
	if view.GuildIconURL != "" {
		embed = embed.WithThumbnail(view.GuildIconURL)
	}

	return discord.NewMessageUpdate().
		WithEmbeds(embed).
		WithComponents(buildLeaderboardButtons(view)...).
		// rows contain mentions; render names without pinging anyone
		WithAllowedMentions(&discord.AllowedMentions{})
}

func buildLeaderboardButtons(view LeaderboardView) []discord.LayoutComponent {
	data := view.Data
	if data.TotalPages <= 1 {
		return []discord.LayoutComponent{}
	}

	state := func(action LeaderboardAction) string {
		return LeaderboardButtonState{Action: action, SortBy: view.SortBy, Page: data.Page, OwnerID: view.OwnerID}.CustomID()
	}

	isFirst := data.Page == 0
	isLast := data.Page >= data.TotalPages-1
	viewerOnPage := data.Viewer == nil || containsUser(data, data.Viewer.UserID)

	return []discord.LayoutComponent{
		discord.NewActionRow(
			discord.NewSecondaryButton("", state(LeaderboardActionFirst)).WithEmoji(discord.ComponentEmoji{Name: "⏮️"}).WithDisabled(isFirst),
			discord.NewPrimaryButton("", state(LeaderboardActionPrev)).WithEmoji(discord.ComponentEmoji{Name: "◀️"}).WithDisabled(isFirst),
			discord.NewSecondaryButton("Me", state(LeaderboardActionMe)).WithEmoji(discord.ComponentEmoji{Name: "📍"}).WithDisabled(viewerOnPage),
			discord.NewPrimaryButton("", state(LeaderboardActionNext)).WithEmoji(discord.ComponentEmoji{Name: "▶️"}).WithDisabled(isLast),
			discord.NewSecondaryButton("", state(LeaderboardActionLast)).WithEmoji(discord.ComponentEmoji{Name: "⏭️"}).WithDisabled(isLast),
		),
	}
}

func containsUser(data *types.GetLeaderboardResponse, userID string) bool {
	for _, entry := range data.Entries {
		if entry.UserID == userID {
			return true
		}
	}
	return false
}

func rankBadge(rank, width int) string {
	switch rank {
	case 1:
		return "🥇"
	case 2:
		return "🥈"
	case 3:
		return "🥉"
	default:
		return fmt.Sprintf("`#%-*d`", width, rank)
	}
}

func pluralize(n int64, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%s %s", formatNumber(n), singular)
	}
	return fmt.Sprintf("%s %s", formatNumber(n), plural)
}

// formatNumber adds thousands separators (e.g. 12345 -> 12,345)
func formatNumber(n int64) string {
	s := strconv.FormatInt(n, 10)
	sign := ""
	if n < 0 {
		sign, s = "-", s[1:]
	}
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return sign + s
}
