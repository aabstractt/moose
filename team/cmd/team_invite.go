package cmd

import (
	"github.com/aabstractt/moose/team"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

type TeamInvite struct {
	Targets []cmd.Target `cmd:"participant"`
}

func (c TeamInvite) Run(src cmd.Source, o *cmd.Output, tx *world.Tx) {
	if len(c.Targets) == 0 {
		o.Error("You must specify a participant to invite to your team.")
	} else if trg, ok := c.Targets[0].(*player.Player); !ok || trg == nil {
		o.Error("You must specify a participant to invite to your team.")
	} else if s, ok := src.(*player.Player); !ok || s == nil {
		o.Error("You must be a participant to invite someone to your team.")
	} else if trg.XUID() == s.XUID() {
		o.Error("You cannot invite yourself to a team.")
	} else if team.ByMemberXUID(trg.XUID()) != nil {
		o.Errorf("%s is already in a team.", trg.Name())
	} else if t := team.ByMemberXUID(s.XUID()); t == nil {
		o.Error("You are not in a team. Create one first using /team create <name>.")
	} else if m := t.MemberByXUID(s.XUID()); m == nil {
		o.Error("Unexpected error: you are not a member of your own team.")
	} else if !m.Ownership() {
		o.Error("You must be the owner of the team to invite players.")
	} else {
		// TODO: Invite the participant to the team and notify them.
		// 	also notify to our team members about the new invitation sent
		// 	also register the team invite at the registry for team invites.
	}
}

func Inject() {
	cmd.Register(cmd.New(
		"team",
		"Manage teams.",
		[]string{},
		TeamInvite{},
	))
}
