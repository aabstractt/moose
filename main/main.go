package main

import (
	"fmt"
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	mcmd "github.com/aabstractt/moose/match/cmd"
	"github.com/aabstractt/moose/match/scenario"
	phandler "github.com/aabstractt/moose/participant/handler"
	tcmd "github.com/aabstractt/moose/team/cmd"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/pelletier/go-toml"
	"log/slog"
	"os"
)

func main() {
	lang.AdjustInternal()

	slog.SetLogLoggerLevel(slog.LevelDebug)
	chat.Global.Subscribe(chat.StdoutSubscriber{})
	conf, err := readConfig(slog.Default())
	if err != nil {
		panic(err)
	}

	srv := conf.New()
	srv.CloseOnProgramEnd()

	srv.Listen()

	moose.SpawnWorld = srv.World()

	if w, err := moose.LoadWorld("practice"); err != nil {
		panic("world: " + err.Error())
	} else {
		moose.PracticeWorld = w
	}

	// Inject the match commands into the command system.
	mcmd.Inject()
	// Inject the team commands into the command system.
	tcmd.Inject()
	// Inject the scenario handlers into the peex registries
	scenario.Inject()
	// Inject the handlers for player
	phandler.Inject(srv)
}

// readConfig reads the configuration from the config.toml file, or creates the
// file if it does not yet exist.
func readConfig(log *slog.Logger) (server.Config, error) {
	c := server.DefaultConfig()
	var zero server.Config
	if _, err := os.Stat("config.toml"); os.IsNotExist(err) {
		payload, err := toml.Marshal(c)
		if err != nil {
			return zero, fmt.Errorf("encode default config: %v", err)
		}
		if err := os.WriteFile("config.toml", payload, 0644); err != nil {
			return zero, fmt.Errorf("create default config: %v", err)
		}
		return c.Config(log)
	}
	data, err := os.ReadFile("config.toml")
	if err != nil {
		return zero, fmt.Errorf("read config: %v", err)
	}
	if err := toml.Unmarshal(data, &c); err != nil {
		return zero, fmt.Errorf("decode config: %v", err)
	}
	return c.Config(log)
}
