package cmd

import (
	"time"

	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
)

type MatchHeal struct {
	CMD       cmd.SubCommand `cmd:"heal"`
	Countdown int            `cmd:"countdown"`
}

func (cmd MatchHeal) Run(_ cmd.Source, output *cmd.Output, _ *world.Tx) {
	if m := match.Current(); m == nil {
		output.Error("Unable to set the match timer, there is no match currently running.")
	} else if m.Started() {
		output.Error("The match has already started, you cannot change the timer.")
	} else if cmd.Countdown < 1 {
		output.Error("The Countdown must be at least 1 second.")
	} else if _, err := chat.Global.WriteString(lang.MatchHealSetBroadcast.Build(lang.SecondsToRoundedTime(cmd.Countdown))); err != nil {
		output.Error("Failed to broadcast the match heal: " + err.Error())
	} else {
		output.Print(lang.MatchHealSet.Build(lang.SecondsToRoundedTime(cmd.Countdown)))
		m.SetHealAt(time.Second * time.Duration(cmd.Countdown))
	}
}
