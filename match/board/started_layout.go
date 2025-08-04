package board

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
)

type StartedLayout struct {
	lines []string
}

// NewStartedLayout creates a new StartedLayout with the given lines.
func NewStartedLayout(lines []string) StartedLayout {
	return StartedLayout{lines}
}

func (l StartedLayout) LinesFor(track *participant.Tracker, prop *match.Properties, sess *session.Session) []string {
	var lines []string
	for index, id := range l.lines {
		if id == "game-time" {
			lines = append(lines, lang.BoardGameTime.Build(lang.NiceGameTime(prop.Duration())))
		} else if id == "remaining" {
			lines = append(lines, lang.BoardRemainingCounter.Build(prop.PlayersAlive(), moose.ScatteredSize.Load()))
		} else if id == "border" {
			lines = append(lines, prop.Border().Board())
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
