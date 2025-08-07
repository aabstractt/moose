package cmd

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

type Practice struct{}

func (Practice) Run(src cmd.Source, output *cmd.Output, tx *world.Tx) {
	if p, ok := src.(*player.Player); !ok {
		output.Error("This command can only be run by a player.")
	} else if moose.PracticeWorld == nil {
		output.Error("Unable to join the practice world, it is not initialized.")
	} else if m := match.Current(); m == nil {
		output.Error(lang.Prefix.Build() + "There is no match currently running.")
	} else if m.Started() || m.Scattering() {
		output.Error("You cannot join the practice world while the match is in progress.")
	} else if prac := m.Practice(); prac == nil {
		output.Error(lang.Prefix.Build() + "The practice mode is not available in this match.")
	} else if !prac.Enabled() {
		output.Error(lang.Prefix.Build() + "The practice mode is currently disabled.")
	} else if track := participant.ByXUID(p.XUID()); track == nil {
		output.Error(lang.Prefix.Build() + "You are not registered as a participant in this match.")
	} else if track.CleanProtectionTrackable().Running() {
		output.Error(lang.Prefix.Build() + "You cannot do this while clean protection is active.")
	} else {
		track.TogglePractice()
		prac.Submit(p, track, tx)
	}
}

func Inject() {
	cmd.Register(cmd.New("practice", "Join or leave from the practice world.", []string{}, Practice{}))
	cmd.Register(cmd.New(
		"match",
		"Manage match settings.",
		[]string{},
		MatchTimer{},
		MatchHeal{},
		MatchPvP{},
		MatchSetup{},
	))
}
