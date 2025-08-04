package board

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
)

type ScatteringLayout struct {
	// Lines to be displayed on the scattering board, used for displaying messages during scattering
	lines []string
}

// NewScatteringLayout creates a new ScatteringLayout with the given lines.
func NewScatteringLayout(lines []string) ScatteringLayout {
	return ScatteringLayout{lines: lines}
}

func (l ScatteringLayout) LinesFor(_ *participant.Tracker, prop *match.Properties, _ *session.Session) []string {
	var lines []string
	for indx, id := range l.lines {
		if id == "scattered-players" {
			lines = append(lines, lang.BoardScatteredPlayers.Build(moose.ScatteredSize.Load(), prop.PlayersAlive(), moose.Srv.PlayerCount()))
		} else if id == "" {
			lines = append(lines, lang.EmptyBoardLine(indx)) // If the line is empty, just append an empty string
		} else {
			lines = append(lines, lang.Colour(id)) // Default case, just append the line identifier
		}
	}

	return lines
}
