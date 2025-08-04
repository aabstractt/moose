package scenario

import (
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player"
	"go.uber.org/atomic"
	"iter"
	"maps"
)

var (
	values = make(map[string]*Setting) // A map of scenario settings, where the key is the scenario name and the value is the Setting instance
)

func register(sce Scenario) {
	if h, ok := sce.(player.AttackEntityHandler); ok {
		player.AttackEntityRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := sce.(player.HurtHandler); ok {
		player.HurtRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := sce.(player.DeathHandler); ok {
		player.DeathRegistry().Store(h, peex.NormalPriority)
	}
}

func Values() iter.Seq[*Setting] {
	if values == nil {
		panic("match/scenario: Values called before scenario settings are initialized")
	}

	return maps.Values(values)
}

type Setting struct {
	name string // The name of the scenario, this is used to identify the scenario in the match settings

	displayName string   // The display name of the scenario, this is used for user interfaces and messages
	description []string // A list of strings that describe the scenario, used for documentation or help messages

	enabled *atomic.Bool // Indicates whether the scenario is enabled or not
}

// Name returns the name of the scenario setting.
// The name is used to identify the scenario in the match settings.
func (set *Setting) Name() string {
	if set.name == "" {
		panic("match/scenario: Name called on a Setting without 'name' initialized")
	}

	return set.name
}

// DisplayName returns the display name of the scenario setting.
func (set *Setting) DisplayName() string {
	if set.displayName == "" {
		panic("match/scenario: DisplayName called on a Setting without 'displayName' initialized")
	}

	return set.displayName
}

// Description returns the description of the scenario setting.
func (set *Setting) Description() []string {
	if set.description == nil {
		panic("match/scenario: Description called on a Setting without 'description' initialized")
	}

	return set.description
}

// Enabled returns whether the scenario setting is enabled.
func (set *Setting) Enabled() bool {
	if set.enabled == nil {
		panic("match/scenario: Enabled called on a Setting without 'enabled' initialized")
	}

	return set.enabled.Load()
}

// Toggle toggles the enabled state of the scenario setting.
func (set *Setting) Toggle() {
	if set.enabled == nil {
		panic("match/scenario: Toggle called on a Setting without 'enabled' initialized")
	}

	set.enabled.Store(!set.enabled.Load())
}
