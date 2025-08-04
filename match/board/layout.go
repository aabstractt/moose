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

func cleanProtectionLines(index int, str string, now time.Time, track *participant.Tracker, prop *match.Properties) []string {
	var lines []string

	dndRemaining := track.DoNotDisturbTrackable().Remaining()
	scatteringRemaining := prop.ScatteringAt().Sub(now)

	if scatteringRemaining >= 100*time.Millisecond && str == "scattering-in" {
		lines = append(lines, lang.BoardScatteringCountdown.Build(lang.FormatCountdown(scatteringRemaining)))
	} else if dndRemaining >= 100*time.Millisecond && str == "do-not-disturb" {
		lines = append(lines, lang.BoardDoNotDisturb.Build(lang.FormatCountdown(dndRemaining)))
	} else if dndRemaining >= 100*time.Millisecond && scatteringRemaining >= 100*time.Millisecond && str == "empty-protection" {
		lines = append(lines, lang.EmptyBoardLine(index))
	}

	return lines
}
