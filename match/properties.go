package match

import (
	"github.com/aabstractt/moose/team"
	"go.uber.org/atomic"
	"strconv"
	"sync"
)

// A bit of explication about how the teams will work if the players hasn't been assigned to a team yet:
// - The participant can create their own team, which will be assigned to them.
// - The participant can join an existing team, which will be assigned to them.
// - When the match state change to 'started', all players without a team will be assigned to a team automatically.
// - before the match starts, I will to ensure about the access to participant access because their cannot be accessed without a team.
// ush but I need access to some properties of the participant, like their no-clean countdown, kills and deaths during the arena-ffa
// maybe this can be fixed creating a "tracker" for the participant, which will be used to track their kills and deaths during the arena-ffa
// and a countdown package with the countdown's available at the match.

type Properties struct {
	prac *Practice      // Practice properties for the match, used in practice mode
	tz   *atomic.Uint32 // Team size for the pre-setup phase, using atomic for thread-safe access
}

// Practice returns the practice properties for the match.
func (prop *Properties) Practice() *Practice {
	if prop.prac == nil {
		panic("match/properties: Practice called on a Properties without 'prac' initialized")
	}

	return prop.prac
}

// TeamSize returns the team size for the pre-setup.
// It is used to determine the number of players per team in a match.
// It is set during the pre-setup phase of a match.
func (prop *Properties) TeamSize() team.Size {
	if prop.tz == nil {
		panic("match/properties: TeamSize() called before initialization")
	}

	v := prop.tz.Load()
	// Just make sure the team size is set into the range of defined constants.
	tz := team.Size(v)
	// Validate the team size against the defined constants
	// and ensure it is within the allowed range.
	if team.SizeFFA > tz {
		panic("match/properties: TeamSize() called with invalid team size: " + strconv.Itoa(int(tz)))
	}

	// Ensure the team size does not exceed the maximum defined size.
	if tz > team.Size5v5 {
		panic("match/properties: TeamSize() called with team size greater than maximum defined size: " + strconv.Itoa(int(tz)))
	}

	return tz
}

// SetTeamSize sets the team size for the pre-setup.
// It is used to determine the number of players per team in a match.
// It is set during the pre-setup phase of a match.
func (prop *Properties) SetTeamSize(tz team.Size) {
	prop.tz.Store(uint32(tz))
}

var (
	current *Properties
	once    sync.Once
)

func Current() *Properties {
	once.Do(func() {
		current = &Properties{
			prac: nil,
			tz:   atomic.NewUint32(uint32(team.SizeFFA)),
		}
	})

	return current
}
