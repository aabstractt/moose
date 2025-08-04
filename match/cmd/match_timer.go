package cmd

import (
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"time"
)

type MatchTimer struct {
	CMD       cmd.SubCommand `cmd:"timer"`
	Countdown int            `cmd:"Countdown"`
}

func (cmd MatchTimer) Run(_ cmd.Source, output *cmd.Output, _ *world.Tx) {
	if m := match.Current(); m == nil {
		output.Error("Unable to set the match timer, there is no match currently running.")
	} else if m.Started() {
		output.Error("The match has already started, you cannot change the timer.")
	} else if cmd.Countdown < 1 {
		output.Error("The Countdown must be at least 1 second.")
	} else if _, err := chat.Global.WriteString(lang.MatchTimerSetBroadcast.Build(lang.SecondsToRoundedTime(cmd.Countdown))); err != nil {
		output.Error("Failed to broadcast the match timer: " + err.Error())
	} else {
		output.Print(lang.MatchTimerSet.Build(lang.SecondsToRoundedTime(cmd.Countdown)))
		m.SetScatteringAt(time.Now().Add(time.Second * (time.Duration(cmd.Countdown))))
	}
}
