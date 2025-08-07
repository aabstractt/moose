package board

import (
	"time"

	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
)

type PracticeLayout struct {
	lines []string
}

// NewPracticeLayout creates a new PracticeLayout with the given lines.
func NewPracticeLayout(lines []string) PracticeLayout {
	return PracticeLayout{lines}
}

func (l PracticeLayout) LinesFor(track *participant.Tracker, prop *match.Properties, sess *session.Session) []string {
	now := time.Now()
	var lines []string
	for index, id := range l.lines {
		if id == "online-counter" {
			lines = append(lines, lang.BoardPracticeOnlineCounter.Build(moose.Srv.PlayerCount(), participant.AtPracticeSize()))
		} else if id == "kills" {
			lines = append(lines, lang.BoardPracticeKills.Build(track.FFAKills(), track.KDR()))
		} else if id == "scattering-in" {
			if remaining := prop.ScatteringAt().Sub(now); remaining >= 100*time.Millisecond {
				lines = append(lines, lang.BoardScatteringCountdown.Build(lang.FormatCountdown(remaining)))
			}
		} else if id == "do-not-disturb" || id == "empty-protection" || id == "clean-protection" {
			lines = append(lines, cleanProtectionLines(index, id, track)...)
		} else if id == "" {
			lines = append(lines, lang.Colour(lang.EmptyBoardLine(index))) // If the line is empty, just append an empty string
		} else {
			lines = append(lines, lang.Colour(id)) // Default case, just append the line identifier
		}
	}

	return lines
}
