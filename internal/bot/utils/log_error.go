package utils

import (
	"context"
	"errors"

	"github.com/disgoorg/disgo/rest"

	ierr "github.com/diabolusgx/guess-the-number/pkg/errors"
	"github.com/diabolusgx/guess-the-number/pkg/logger"
)

// IsExpectedDiscordError reports whether err is a Discord API error caused by how a
// guild or user is set up (missing permissions, deleted message/role/channel, closed DMs)
// rather than by a bug in the bot. These are routine for a public bot and are not actionable.
func IsExpectedDiscordError(err error) bool {
	var restErr *rest.Error
	if !errors.As(err, &restErr) {
		return false
	}

	switch restErr.Code {
	case rest.JSONErrorCodeLackPermissionsToPerformAction, // 50013
		rest.JSONErrorCodeMissingAccess,                                         // 50001
		rest.JSONErrorCodeUnknownMessage,                                        // 10008
		rest.JSONErrorCodeUnknownRole,                                           // 10011
		rest.JSONErrorCodeUnknownChannel,                                        // 10003
		rest.JSONErrorCodeCannotSendMessagesToThisUser,                          // 50007
		rest.JSONErrorCodeCannotSendMessagesToThisUserDueToHavingNoMutualGuilds: // 50278
		return true
	}
	return false
}

// IsDiscordPermissionError reports whether err is a Discord "Missing Permissions" or
// "Missing Access" error. Retrying the same action in the same channel will fail again.
func IsDiscordPermissionError(err error) bool {
	var restErr *rest.Error
	if !errors.As(err, &restErr) {
		return false
	}
	return restErr.Code == rest.JSONErrorCodeLackPermissionsToPerformAction ||
		restErr.Code == rest.JSONErrorCodeMissingAccess
}

// isUserFacingAppError reports whether err is an application error that was caused by the
// user's input or the guild's setup and has already been reported back to the user.
func isUserFacingAppError(err error) bool {
	var appErr *ierr.AppError
	if !errors.As(err, &appErr) {
		return false
	}

	switch appErr.Code {
	case ierr.ErrCodeValidation,
		ierr.ErrCodeNotFound,
		ierr.ErrCodeAlreadyExists,
		ierr.ErrCodePermissionDenied,
		ierr.ErrCodeMissingPermissions:
		return true
	}
	return false
}

// LogError logs err at warn level when it is an expected Discord error or a user-facing
// application error, and at error level otherwise. Only error level is sent to Sentry, so
// this keeps routine guild misconfiguration and bad user input out of Sentry.
func LogError(ctx context.Context, msg string, err error, keysAndValues ...any) {
	if err == nil {
		return
	}

	keysAndValues = append(keysAndValues, "error", err)
	log := logger.GetLoggerFromContext(ctx)
	if IsExpectedDiscordError(err) || isUserFacingAppError(err) {
		log.Warnw(msg, keysAndValues...)
		return
	}
	log.Errorw(msg, keysAndValues...)
}
