package match

import (
	"github.com/aabstractt/moose/team"
	"go.uber.org/atomic"
	"sync"
)

type Properties struct {
	teamsMu sync.RWMutex
	teams   map[uint16]*team.Properties // Map of teams indexed by their ID

	playerTeamMu sync.RWMutex
	playerTeam   map[string]uint16 // Map of teams indexed by player XUID and their team ID

	tz *atomic.Uint32 // Team size for the pre-setup phase, using atomic for thread-safe access
}

// Teams returns a slice of all teams in the match.
func (prop *Properties) Teams() []*team.Properties {
	prop.teamsMu.RLock()
	defer prop.teamsMu.RUnlock()

	if prop.teams == nil {
		panic("field 'teams' isn't initialized")
	}

	var teams []*team.Properties
	for _, t := range prop.teams {
		teams = append(teams, t)
	}

	return teams
}

// TeamByMemberXUID returns the team properties for a given player XUID.
func (prop *Properties) TeamByMemberXUID(xuid string) *team.Properties {
	prop.playerTeamMu.RLock()
	defer prop.playerTeamMu.RUnlock()

	if prop.playerTeam == nil {
		panic("field 'playerTeam' isn't initialized")
	}

	tid, ok := prop.playerTeam[xuid]
	if !ok {
		return nil
	}

	prop.teamsMu.RLock()
	defer prop.teamsMu.RUnlock()

	if prop.teams == nil {
		panic("field 'teams' isn't initialized")
	}

	if t, ok := prop.teams[tid]; !ok {
		return nil
	} else {
		return t
	}
}

// TeamSize returns the team size for the pre-setup.
// It is used to determine the number of players per team in a match.
// It is set during the pre-setup phase of a match.
func (prop *Properties) TeamSize() team.Size {
	if prop.tz == nil {
		panic("field 'tz' isn't initialized")
	}

	// Just make sure the team size is set into the range of defined constants.
	tz := team.Size(prop.tz.Load())
	// Validate the team size against the defined constants
	// and ensure it is within the allowed range.
	if team.SizeFFA > tz {
		panic("team size is too small")
	}

	// Ensure the team size does not exceed the maximum defined size.
	if tz > team.Size5v5 {
		panic("team size is too large")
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
			teams:      make(map[uint16]*team.Properties),
			playerTeam: make(map[string]uint16),
			tz:         atomic.NewUint32(uint32(team.SizeFFA)),
		}
	})

	return current
}
