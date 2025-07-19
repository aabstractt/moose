package team

import "go.uber.org/atomic"

type Member struct {
	xuid string
	name string

	ownership *atomic.Bool
}

// XUID returns the XUID of the member.
func (m *Member) XUID() string {
	return m.xuid
}

// Name returns the name of the member.
func (m *Member) Name() string {
	return m.name
}

// Ownership returns whether the member is the owner of the team.
func (m *Member) Ownership() bool {
	if m.ownership == nil {
		panic("team/member: Ownership called on a member without 'ownership' initialized")
	}

	return m.ownership.Load()
}

// ToggleOwnership toggles the ownership status of the member.
// It panics if the ownership field is not initialized.
// This is used to switch the ownership between members, typically when a new owner is assigned.
// It is expected that the ownership field is initialized before calling this method.
func (m *Member) ToggleOwnership() {
	if m.ownership == nil {
		panic("team/member: ToggleOwnership called on a member without 'ownership' initialized")
	}

	m.ownership.Store(!m.ownership.Load())
}

func NewMember(xuid, name string) *Member {
	return &Member{
		xuid: xuid,
		name: name,
		ownership: atomic.NewBool(false), // Default ownership is false
	}
}
