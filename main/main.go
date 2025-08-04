package main

import (
	"fmt"
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/board"
	mcmd "github.com/aabstractt/moose/match/cmd"
	"github.com/aabstractt/moose/match/scenario"
	"github.com/aabstractt/moose/participant"
	phandler "github.com/aabstractt/moose/participant/handler"
	tcmd "github.com/aabstractt/moose/team/cmd"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/pelletier/go-toml"
	"log/slog"
	"os"
	"time"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelInfo)
	chat.Global.Subscribe(chat.StdoutSubscriber{})
	conf, err := readConfig(slog.Default())
	if err != nil {
		panic(err)
	}

	moose.Srv = conf.New()
	moose.Srv.CloseOnProgramEnd()

	moose.Srv.Listen()

	moose.SpawnWorld = moose.Srv.World()

	if w, err := moose.LoadWorld("practice"); err != nil {
		panic("world: " + err.Error())
	} else {
		moose.PracticeWorld = w
	}

	m := match.Current()

	t := time.NewTicker(50 * time.Millisecond)
	go func() {
		defer t.Stop()
		for range t.C {
			if moose.Srv == nil {
				slog.Error("server is nil, exiting ticker")
				return
			}

			aliveSize := 0
			for part := range participant.All() {
				if part.Died() {
					continue
				}

				aliveSize++
			}

			m.SetPlayersAlive(int32(aliveSize))

			if _, err := m.TickScattering(); err != nil {
				panic("match tick scattering: " + err.Error())
			}

			if !m.Started() {
				continue
			}

			dur := m.TickDuration()
			if _, err := m.TickPvP(dur); err != nil {
				panic("match tick PvP: " + err.Error())
			} else if _, err := m.TickHeal(dur); err != nil {
				panic("match tick heal: " + err.Error())
			}
		}
	}()

	// Inject the match commands into the command system.
	mcmd.Inject()
	// Inject the team commands into the command system.
	tcmd.Inject()
	// Inject the scenario handlers into the peex registries
	scenario.Inject()
	// Inject the handlers for player
	phandler.Inject(board.Read())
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
