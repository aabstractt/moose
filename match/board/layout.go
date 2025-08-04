package board

import (
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/sandertv/gophertunnel/minecraft/text"
	"log/slog"
	"time"
)

type Layout interface {
	// LinesFor returns the lines to be displayed on the board for a given participant and session.
	LinesFor(track *participant.Tracker, prop *match.Properties, s *session.Session) []string
}

func cleanProtectionLines(id int, track *participant.Tracker) []string {
	var lines []string
	if remaining := track.CleanProtectionTrackable().Remaining(); remaining > 100*time.Millisecond {
		lines = append(lines, lang.BoardCleanProtection.BuildMany(lang.FormatCountdown(remaining))...)
	}

	if remaining := track.DoNotDisturbTrackable().Remaining(); remaining > 100*time.Millisecond {
		lines = append(lines, lang.BoardDoNotDisturb.BuildMany(lang.FormatCountdown(remaining))...)
	}

	if len(lines) > 0 {
		lines = append(lines, text.Amethyst)

		slog.Info("Board: Clean Protection and Do Not Disturb lines", "size", len(lines), "id", id)
	}

	return lines
}
