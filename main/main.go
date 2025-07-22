package main

import (
	"github.com/aabstractt/moose"
	mcmd "github.com/aabstractt/moose/match/cmd"
	phandler "github.com/aabstractt/moose/participant/handler"
	tcmd "github.com/aabstractt/moose/team/cmd"
	"github.com/df-mc/dragonfly/server"
)

func main() {
	var srv *server.Server

	moose.PracticeWorld = moose.InitWorld("practice")
	moose.SpawnWorld = srv.World()

	// Inject the handlers for player
	phandler.Inject(srv)
	// Inject the match commands into the command system.
	mcmd.Inject()
	// Inject the team commands into the command system.
	tcmd.Inject()
}
