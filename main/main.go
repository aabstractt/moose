package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"time"

	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/match/board"
	mcmd "github.com/aabstractt/moose/match/cmd"
	whandler "github.com/aabstractt/moose/match/handler"
	"github.com/aabstractt/moose/match/scenario"
	"github.com/aabstractt/moose/participant"
	phandler "github.com/aabstractt/moose/participant/handler"
	tcmd "github.com/aabstractt/moose/team/cmd"
	peexWorld "github.com/aabstractt/peex/world"
	"github.com/bedrock-gophers/intercept/intercept"
	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/pelletier/go-toml"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelInfo)
	chat.Global.Subscribe(chat.StdoutSubscriber{})
	conf, err := readConfig(slog.Default())
	if err != nil {
		panic(err)
	}

	conf.Listeners = intercept.WrapListeners(conf.Listeners)

	moose.Srv = conf.New()
	moose.Srv.CloseOnProgramEnd()
	intercept.Start(moose.Srv)

	moose.Srv.Listen()

	moose.SpawnWorld = moose.Srv.World()

	m := match.Current()
	if w, err := moose.LoadWorld("practice"); err != nil {
		panic("world: " + err.Error())
	} else {
		slog.Info("Building bedrock border for practice world")

		m.BuildBedrock(w, 100, int(m.Practice().WorldSize()))

		moose.PracticeWorld = w
	}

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

			if err := tickStarting(m); err != nil {
				panic("match tick scattering: " + err.Error())
			}

			if !m.Started() {
				continue
			}

			dur := m.CalculateDuration()
			moose.MatchWorld.Exec(func(tx *world.Tx) {
				if err := tickPvP(m, dur); err != nil {
					panic("match tick PvP: " + err.Error())
				} else if err := tickHeal(m, tx, dur); err != nil {
					panic("match tick heal: " + err.Error())
				}
			})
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
	whandler.Inject()
}

func tickStarting(prop *match.Properties) error {
	if prop.Scattering() {
		return nil // Scattering has already started, no need to tick
	} else if scatterAt := prop.ScatteringAt(); scatterAt.IsZero() {
		return nil
	} else if now := time.Now(); now.After(scatterAt) {
		return startScatter(prop)
	} else if sec := lang.DurationToSeconds(scatterAt.Sub(now)); sec < 0 {
		return errors.New("tickStarting: negative time until scattering")
	} else if index := slices.Index(moose.SecondsNeededToBroadcast, sec); index == -1 {
		return nil // No broadcast needed, not in the predefined countdowns
	} else if index == moose.LastScatterBroadcasted {
		return nil // Already broadcasted this countdown, no need to repeat
	} else if _, err := chat.Global.WriteString(lang.MatchScatteringBroadcastCountdown.Build(lang.SecondsToRoundedTime(sec))); err != nil {
		return fmt.Errorf("broadcast scattering countdown: %v", err)
	} else {
		moose.LastScatterBroadcasted = index // Update the last broadcasted index
	}

	return nil
}

func startScatter(prop *match.Properties) error {
	if prop.ScatteringAt().IsZero() {
		return errors.New("trying to start scattering without 'scatteringAt' initialized")
	} else if prop.Scattering() {
		return errors.New("trying to start scattering when scattering has already started")
	} else if prop.PlayersAlive() <= 0 {
		return errors.New("trying to start scattering with no players alive")
	} else if w, err := moose.LoadWorld("match1"); err != nil {
		return errors.New("method 'ApplyMatchAttributes' failed to load match world: " + err.Error())
	} else if _, err := chat.Global.WriteString(lang.MatchScatteringBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: ApplyMatchAttributes broadcast failed: " + err.Error())
	} else {
		prop.MarkScattering()
		moose.MatchWorld = w
		peexWorld.Apply(w)

		moose.PracticeWorld.Exec(func(tx *world.Tx) {
			prac := prop.Practice()
			if prac == nil {
				panic("match/properties: practice is nil, cannot toggle practice mode")
			}

			// Disable practice mode if it is enabled, so we can scatter players.
			// This is to prevent players re-joining the practice world
			if prac.Enabled() {
				prac.ToggleEnabled()
			}

			for ent := range tx.Players() {
				if p, ok := ent.(*player.Player); !ok {
					panic("match/properties: trying to scatter a non-player entity")
				} else if p == nil {
					panic("match/properties: trying to scatter a player without participant initialized")
				} else if track := participant.ByXUID(p.XUID()); track == nil {
					panic("match/properties: trying to scatter a player that is not a participant")
				} else if track.Offline() {
					panic("match/properties: trying to scatter a player that is offline")
				} else if track.Playing() || track.Died() {
					panic("match/properties: trying to scatter a player that is already playing")
				} else {
					track.TogglePractice()

					prac.Submit(p, track, tx)
				}
			}
		})

		t := time.NewTicker(time.Millisecond * 750) // Ticker to search a participant to scatter every 750 milliseconds (0.75 seconds)
		go func() {
			defer t.Stop()
			for range t.C {
				if moose.Srv == nil {
					panic("match/properties: moose.Srv is nil")
					return
				}

				found := false
				for part := range participant.All() {
					if part.Offline() || part.Playing() || part.Died() {
						continue
					}

					moose.MatchWorld.Exec(func(tx *world.Tx) {
						if err := part.ApplyMatchAttributes(match.RandomSpawn(tx, prop.Border().InitialSize()), prop.InitialFood(), tx); err != nil {
							panic("match/properties: ApplyMatchAttributes failed: " + err.Error())
						}
					})

					found = true

					break
				}

				if found {
					continue
				}

				t.Stop()

				if err := prop.Start(); err != nil {
					panic(err)
				}
			}
		}()
	}

	return nil
}

func tickPvP(prop *match.Properties, dur time.Duration) error {
	if prop.PvP() {
		return nil
	} else if pvpAt := prop.PvPAt(); pvpAt <= time.Second {
		return errors.New("tickPvP: not enough time to tick")
	} else if dur > pvpAt {
		return prop.EnablePvP()
	} else if sec := lang.DurationToSeconds(pvpAt - dur); sec < 0 {
		return errors.New("tickPvP: not enough time to tick")
	} else if index := slices.Index(moose.SecondsNeededToBroadcast, sec); index == -1 {
		return nil // No broadcast needed, not in the predefined countdowns
	} else if index == moose.LastPvPBroadcasted {
		return nil // Already broadcasted this countdown, no need to repeat
	} else if _, err := chat.Global.WriteString(lang.MatchPvPBroadcastCountdown.Build(lang.SecondsToRoundedTime(sec))); err != nil {
		return fmt.Errorf("broadcast PvP countdown: %v", err)
	} else {
		moose.LastPvPBroadcasted = index // Update the last broadcasted index
	}

	return nil
}

func tickHeal(prop *match.Properties, tx *world.Tx, dur time.Duration) error {
	if prop.Healed() {
		return nil // Players have already been healed, no need to heal again
	} else if healAt := prop.HealAt(); healAt <= time.Second {
		panic("match/properties: TickHeal called on a Properties without 'healAt' initialized")
	} else if dur > healAt {
		return prop.Heal(tx)
	} else if sec := lang.DurationToSeconds(healAt - dur); sec < 0 {
		panic("match/properties: TickHeal called with negative time until heal")
	} else if index := slices.Index(moose.SecondsNeededToBroadcast, sec); index == -1 {
		return nil // No broadcast needed, not in the predefined countdowns
	} else if index == moose.LastFinalHealBroadcasted {
		return nil // Already broadcasted this countdown, no need to repeat
	} else if _, err := chat.Global.WriteString(lang.MatchHealBroadcastCountdown.Build(lang.SecondsToRoundedTime(sec))); err != nil {
		return fmt.Errorf("broadcast heal countdown: %v", err)
	} else {
		moose.LastFinalHealBroadcasted = index // Update the last broadcasted index
	}

	return nil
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
