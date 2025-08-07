package cmd

import (
	"time"

	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
)

type MatchPvP struct {
	CMD       cmd.SubCommand `cmd:"pvp"`
	Countdown int            `cmd:"countdown"`
}

func (cmd MatchPvP) Run(_ cmd.Source, output *cmd.Output, _ *world.Tx) {
	if m := match.Current(); m == nil {
		output.Error("Unable to set the match timer, there is no match currently running.")
	} else if m.Started() {
		output.Error("The match has already started, you cannot change the timer.")
	} else if cmd.Countdown < 1 {
		output.Error("The Countdown must be at least 1 second.")
	} else if _, err := chat.Global.WriteString(lang.MatchPvPSetBroadcast.Build(lang.SecondsToRoundedTime(cmd.Countdown))); err != nil {
		output.Error("Failed to broadcast the match pvp: " + err.Error())
	} else {
		output.Print(lang.MatchPvPSet.Build(lang.SecondsToRoundedTime(cmd.Countdown)))
		m.SetPvpAt(time.Second * time.Duration(cmd.Countdown))
	}
}
