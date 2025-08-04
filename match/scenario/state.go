package scenario

import "go.uber.org/atomic"

type State struct {
	val *atomic.Bool
}

func newState() *State {
	return &State{atomic.NewBool(false)}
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
