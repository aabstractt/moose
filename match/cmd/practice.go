package cmd

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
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
	} else if prac := match.Current().Practice(); prac == nil {
		output.Error(lang.Prefix.Build() + "The practice mode is not available in this match.")
	} else if !prac.Enabled() {
		output.Error(lang.Prefix.Build() + "The practice mode is currently disabled.")
	} else {
		prac.Submit(p, tx)
	}
}

func Inject() {
	cmd.Register(cmd.New("practice", "Join or leave from the practice world.", []string{}, Practice{}))
}
