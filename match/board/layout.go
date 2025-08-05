package board

import (
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
	"time"
)

type Layout interface {
	// LinesFor returns the lines to be displayed on the board for a given participant and session.
	LinesFor(track *participant.Tracker, prop *match.Properties, s *session.Session) []string
}

func cleanProtectionLines(index int, str string, track *participant.Tracker) []string {
	var lines []string

	cleanRemaining := track.CleanProtectionTrackable().Remaining()
	dndRemaining := track.DoNotDisturbTrackable().Remaining()

	if cleanRemaining >= 100*time.Millisecond && str == "clean-protection" {
		lines = append(lines, lang.BoardCleanProtection.Build(lang.FormatCountdown(cleanRemaining)))
	} else if dndRemaining >= 100*time.Millisecond && str == "do-not-disturb" {
		lines = append(lines, lang.BoardDoNotDisturb.Build(lang.FormatCountdown(dndRemaining)))
	} else if str == "empty-protection" && (dndRemaining >= 100*time.Millisecond || cleanRemaining >= 100*time.Millisecond) {
		lines = append(lines, lang.EmptyBoardLine(index)) // If both protections are active, just return the empty protection line
	}

	return lines
}
