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

	var members []*Member
	for _, p := range prop.members {
		members = append(members, p)
	}

	prop.membersMu.Unlock()

	return members
}

// MemberByXUID searches for a member by their XUID.
func (prop *Properties) MemberByXUID(xuid string) *Member {
	prop.membersMu.Lock()
	p := prop.members[xuid]
	prop.membersMu.Unlock()

	return p
}
