package main

import (
	phandler "github.com/aabstractt/moose/participant/handler"
	tcmd "github.com/aabstractt/moose/team/cmd"
)

func main() {
	// Inject the team commands into the command system.
	tcmd.Inject()
	// Inject the handlers for player
	phandler.Inject()
}