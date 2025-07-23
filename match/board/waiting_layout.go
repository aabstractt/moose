package board

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/scenario"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
	"strings"
	"time"
)

type WaitingLayout struct {
	// Lines to be displayed on the spawn board, used for displaying messages in the spawn world
	// The keys are the line identifiers, and the values are the content of the lines.
	lines []string
}

// NewWaitingLayout creates a new WaitingLayout with the given lines.
func NewWaitingLayout(lines []string) WaitingLayout {
	return WaitingLayout{lines: lines}
}

func (l WaitingLayout) LinesFor(track *participant.Tracker, prop *match.Properties, s *session.Session) []string {
	var lines []string
	for _, id := range l.lines {
		if strings.HasPrefix(id, "empty-") {
			lines = append(lines, id)
		} else if id == "scenarios" {
			lines = append(lines, lang.BoardScenarios.BuildMany(l.applyScenarios())...)
		} else if id == "online-counter" {
			lines = append(lines, lang.BoardOnlineCounter.Build(moose.Srv.PlayerCount(), moose.Srv.MaxPlayerCount()))
		} else if id == "game-type" {
			lines = append(lines, lang.BoardGameType.Build(prop.TeamSize().DisplayName()))
		} else if id == "scattering-countdown" {
			remaining := prop.ScatteringAt().Sub(time.Now())
			if remaining > 100*time.Millisecond { // 0.1 seconds
				lines = append(lines, lang.BoardScatteringCountdown.Build(lang.FormatCountdown(remaining)))
			}
		}
	}

	return lines
}

func (l WaitingLayout) applyScenarios() []string {
	replacements := make([]string, 0, 3)
	for set := range scenario.Values() {
		if !set.Enabled() {
			continue
		}

		replacements = append(replacements, set.Name())
		if len(replacements) == 3 {
			break
		}
	}

	return replacements
}
