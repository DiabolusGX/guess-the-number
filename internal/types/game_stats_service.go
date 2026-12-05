package types

import "github.com/diabolusgx/guess-the-number/internal/domain"

type GetClosestGuessesRequest struct {
	RequesterUserID string `json:"requester_user_id" validate:"required"`
	GuildID         string `json:"guild_id" validate:"required"`
	GameID          string `json:"game_id" validate:"required"`
	IsUserMod       bool   `json:"is_user_mod"`
}

type GetClosestGuessesResponse struct {
	Game    *domain.Game           `json:"game"`
	Guesses []*domain.GuessAttempt `json:"guesses"`
}

type GetTopGuessedNumbersRequest struct {
	RequesterUserID string           `json:"requester_user_id"`
	GameID          string           `json:"game_id"`
	GuildID         string           `json:"guild_id"`
	TimeRange       domain.TimeRange `json:"time_range"`
}

type GetTopGuessedNumbersResponse struct {
	Game    *domain.Game                   `json:"game"`
	Numbers []*domain.NumberFrequencyStats `json:"numbers"`
}

type GetTopGuessersRequest struct {
	RequesterUserID string           `json:"requester_user_id"`
	GuildID         string           `json:"guild_id"`
	GameID          string           `json:"game_id"`
	TimeRange       domain.TimeRange `json:"time_range"`
}

type GetTopGuessersResponse struct {
	Game        *domain.Game             `json:"game"`
	TopGuessers []*domain.UserGuessStats `json:"top_guessers"`
}

type GetTopWinnersRequest struct {
	RequesterUserID string `json:"requester_user_id"`
	GuildID         string `json:"guild_id"`
	ByGame          bool   `json:"by_game"`
	ByPoints        bool   `json:"by_points"`
}

type GetTopWinnersResponse struct {
	Winners []*domain.WinnerStats `json:"winners"`
}

type LeaderboardSort string

func (s LeaderboardSort) String() string {
	return string(s)
}

const (
	LeaderboardSortPoints LeaderboardSort = "points"
	LeaderboardSortWins   LeaderboardSort = "wins"
)

type GetLeaderboardRequest struct {
	GuildID      string          `json:"guild_id" validate:"required"`
	ViewerUserID string          `json:"viewer_user_id"`
	SortBy       LeaderboardSort `json:"sort_by" validate:"required,oneof=points wins"`
	// Page is 0-indexed and gets clamped to the available range
	Page     int `json:"page"`
	PageSize int `json:"page_size" validate:"required,min=1,max=25"`
	// JumpToViewer overrides Page with the page containing the viewer (if ranked)
	JumpToViewer bool `json:"jump_to_viewer"`
}

type GetLeaderboardResponse struct {
	Entries      []*domain.LeaderboardEntry `json:"entries"`
	Page         int                        `json:"page"`
	TotalPages   int                        `json:"total_pages"`
	TotalPlayers int                        `json:"total_players"`
	TotalGames   int64                      `json:"total_games"`
	// Viewer is nil when the viewer has not won a game yet
	Viewer *domain.LeaderboardEntry `json:"viewer"`
}
