package board

import (
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
)

type Layout interface {
	// LinesFor returns the lines to be displayed on the board for a given participant and session.
	LinesFor(track *participant.Tracker, prop *match.Properties, s *session.Session) []string
}
