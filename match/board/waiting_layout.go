package board

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/scenario"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/session"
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

func (l WaitingLayout) LinesFor(track *participant.Tracker, prop *match.Properties, sess *session.Session) []string {
	now := time.Now()
	var lines []string
	for index, id := range l.lines {
		if id == "scenarios" {
			lines = append(lines, l.applyScenarios()...)
		} else if id == "online-counter" {
			lines = append(lines, lang.BoardOnlineCounter.Build(moose.Srv.PlayerCount(), moose.Srv.MaxPlayerCount()))
		} else if id == "game-type" {
			lines = append(lines, lang.BoardGameType.Build(prop.TeamSize().DisplayName()))
		} else if id == "match-host" {
			lines = append(lines, lang.BoardMatchHost.BuildMany("None")...)
		} else if id == "scattering-in" {
			if remaining := prop.ScatteringAt().Sub(now); remaining >= 100*time.Millisecond {
				lines = append(lines, lang.BoardScatteringCountdown.Build(lang.FormatCountdown(remaining)))
			}
		} else if id == "do-not-disturb" || id == "empty-protection" || id == "clean-protection" {
			lines = append(lines, cleanProtectionLines(index, id, now, track, prop)...)
		} else if id == "ping" {
			lines = append(lines, lang.BoardPlayerPing.BuildMany(sess.Latency().Milliseconds())...)
		} else if id == "" {
			lines = append(lines, lang.Colour(lang.EmptyBoardLine(index))) // If the line is empty, just append an empty string
		} else {
			lines = append(lines, lang.Colour(id)) // Default case, just append the line identifier
		}
	}

	return lines
}

func (l WaitingLayout) applyScenarios() []string {
	var (
		replacements []any
		counter      = 0
	)
	for set := range scenario.Values() {
		if !set.Enabled() {
			continue
		}

		counter++

		if counter > 3 {
			continue
		}

		replacements = append(replacements, set.Name())
	}

	if counter == 0 {
		return []string{}
	}

	for len(replacements) < 4 {
		replacements = append(replacements, "") // Fill with empty strings if less than 3 scenarios
	}

	if len(replacements) < 4 {
		panic("match/board: applyScenarios called with less than 4 scenarios, this should not happen")
	}

	msg := lang.BoardScenarios.BuildMany(replacements...)
	if counter > 3 {
		msg = append(msg, lang.BoardScenariosMoreThanExpected.Build(counter-3))
	}

	return msg
}
