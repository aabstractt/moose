package team

import "sync"

type Properties struct {
	id uint16 // Unique identifier for the team, it just can be positive

	membersMu sync.RWMutex
	members   map[string]*Member // Map of members indexed by their XUID
}

func (prop *Properties) ID() uint16 {
	return prop.id
}

// Members returns a slice of all members in the team.
func (prop *Properties) Members() []*Member {
	prop.membersMu.Lock()
	defer prop.membersMu.Unlock()

	if prop.members == nil {
		panic("team/properties: Members() called before 'members' initialization")
	}

	members := make([]*Member, 0, len(prop.members))
	for _, p := range prop.members {
		members = append(members, p)
	}

	if len(members) != len(prop.members) {
		panic("team/properties: len(members) != len(prop.members)")
	}

	return members
}

// MemberByXUID searches for a member by their XUID.
func (prop *Properties) MemberByXUID(xuid string) *Member {
	prop.membersMu.Lock()
	defer prop.membersMu.Unlock()

	if prop.members == nil {
		panic("team/properties: Members() called before 'members' initialization")
	}

	return prop.members[xuid]
}

var (
	teamsMu sync.RWMutex           // Mutex to protect access to the teams map
	teams   map[uint16]*Properties // Map of teams indexed by their ID

	memberXUIDToTeamIDMu sync.RWMutex              // Mutex to protect access to the member XUID to team ID map
	memberXUIDToTeamID   = make(map[string]uint16) // Map of participant XUID to team ID
)

func SearchByID(id uint16) *Properties {
	teamsMu.RLock()
	defer teamsMu.RUnlock()

	if teams == nil {
		panic("team/properties: ByID() called before 'teams' initialization")
	}

	return teams[id]
}

func ByMemberXUID(xuid string) *Properties {
	memberXUIDToTeamIDMu.RLock()
	defer memberXUIDToTeamIDMu.RUnlock()

	if memberXUIDToTeamID == nil {
		panic("team/properties: ByMemberXUID() called before 'memberXUIDToTeamID' initialization")
	}

	if teamId, ok := memberXUIDToTeamID[xuid]; ok {
		return SearchByID(teamId)
	}

	return nil
}
