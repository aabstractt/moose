package scenario

import (
	"github.com/aabstractt/peex"
	"go.uber.org/atomic"
)

type State struct {
	val      *atomic.Bool
	priority peex.Priority
}

func newState(priority peex.Priority) *State {
	return &State{atomic.NewBool(false), priority}
}

// Priority returns the priority of the scenario state.
func (s *State) Priority() peex.Priority {
	return s.priority
}

// Enabled returns whether the scenario is enabled or not.
func (s *State) Enabled() bool {
	if s.val == nil {
		panic("match/scenario/val: Enabled called on a State without 'val' initialized")
	}

	return s.val.Load()
}

// Toggle toggles the state of the scenario.
func (s *State) Toggle() {
	if s.val == nil {
		panic("match/scenario/val: Toggle called on a State without 'val' initialized")
	}

	s.val.Store(!s.val.Load())
}
