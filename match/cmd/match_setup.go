package cmd

import (
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/menu"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/world"
)

type MatchSetup struct {
	ARG cmd.SubCommand `cmd:"setup"`
}

func (cmd MatchSetup) Run(src cmd.Source, output *cmd.Output, _ *world.Tx) {
	if m := match.Current(); m == nil {
		output.Error("Unable to set the match timer, there is no match currently running.")
	} else if p, ok := src.(*player.Player); !ok {
		output.Error("This command can only be run by a player.")
	} else {
		menu.ShowMainMenu(p)
	}
}
