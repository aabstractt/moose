package scenario

import (
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player"
	"iter"
	"maps"
	"strings"
)

var values = make(map[string]Setting) // A map of scenario settings, where the key is the scenario name and the value is the Setting instance

func Values() iter.Seq[Setting] {
	if values == nil {
		panic("match/scenario: Values called before scenario settings are initialized")
	}

	return maps.Values(values)
}

func MenuDescription() string {
	if values == nil {
		panic("match/scenario: MenuDescription called before scenario settings are initialized")
	}

	var desc []string
	for set := range Values() {
		if !set.h.Enabled() {
			continue
		}

		desc = append(desc, "&r&7- &f" + set.name)
	}

	if len(desc) == 0 {
		desc = append(desc, "&r&7- &fNo scenarios enabled")
	}

	return lang.Colour(strings.Join(desc, "\n"))
}

func register(set Setting) {
	if h, ok := set.h.(player.AttackEntityHandler); ok {
		player.AttackEntityRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.HurtHandler); ok {
		player.HurtRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.DeathHandler); ok {
		player.DeathRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.BlockBreakHandler); ok {
		player.BlockBreakRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.BlockPlaceHandler); ok {
		player.BlockPlaceRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.ChatHandler); ok {
		player.ChatRegistry().Store(h, peex.NormalPriority)
	}
	if h, ok := set.h.(player.RespawnHandler); ok {
		player.RespawnRegistry().Store(h, peex.NormalPriority)
	}

	values[set.name] = set // Store the setting in the values map
}

type Setting struct {
	name string // The name of the scenario, this is used to identify the scenario in the match settings

	displayName string   // The display name of the scenario, this is used for user interfaces and messages
	description []string // A list of strings that describe the scenario, used for documentation or help messages

	h Handler // The Handler that implements the scenario logic. This is the interface that the scenario must implement to be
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

func (set *Setting) Handler() Handler {
	if set.h == nil {
		panic("match/scenario: Handler called on a Setting without 'h' initialized")
	}

	return set.h
}
