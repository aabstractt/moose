package match

import (
	"errors"
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/moose/team"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"go.uber.org/atomic"
	"log/slog"
	"strconv"
	"sync"
	"time"
)

// A bit of explication about how the teams will work if the players hasn't been assigned to a team yet:
// - The participant can create their own team, which will be assigned to them.
// - The participant can join an existing team, which will be assigned to them.
// - When the match state change to 'started', all players without a team will be assigned to a team automatically.
// - before the match starts, I will to ensure about the access to participant access because their cannot be accessed without a team.
// ush but I need access to some properties of the participant, like their no-clean countdown, kills and deaths during the arena-ffa
// maybe this can be fixed creating a "tracker" for the participant, which will be used to track their kills and deaths during the arena-ffa
// and a countdown package with the countdown's available at the match.

type Properties struct {
	playersAlive *atomic.Int32 // The number of players alive in the match, using atomic for thread-safe access
	teamsAlive   *atomic.Int32

	scatteringAt time.Time    // The time when the match scattering will occur, used to determine when players are scattered in the match area
	scattering   *atomic.Bool // Whether the match scattering is in progress, used to determine if players are being scattered

	pvpAt  time.Duration // The time when PvP will be enabled in the match, used to determine when players can inject attacking each other
	pvp    *atomic.Bool  // Whether PvP is enabled in the match, used to determine if players can attack each other
	healAt time.Duration // The time when players will be healed in the match, used to determine when players will be healed
	healed *atomic.Bool  // Whether players have been healed in the match, used to determine if players have been healed

	prac *Practice      // Practice properties for the match, used in practice mode
	b    *Border        // Border properties for the match, used to define the match area
	tz   *atomic.Uint32 // Team size for the pre-setup phase, using atomic for thread-safe access

	startedAt time.Time // The time when the match started, used to determine the match duration and other time-related properties
	duration  time.Duration
}

func (prop *Properties) PlayersAlive() int32 {
	if prop.playersAlive == nil {
		panic("match/properties: PlayersAlive called on a Properties without 'playersAlive' initialized")
	}

	return prop.playersAlive.Load()
}

func (prop *Properties) SetPlayersAlive(count int32) {
	if prop.playersAlive == nil {
		panic("match/properties: SetPlayersAlive called on a Properties without 'playersAlive' initialized")
	}

	if count < 0 {
		panic("match/properties: SetPlayersAlive called with negative count: " + strconv.Itoa(int(count)))
	}

	prop.playersAlive.Store(count)
}

// ScatteringAt returns the time when the match scattering will occur.
func (prop *Properties) ScatteringAt() time.Time {
	return prop.scatteringAt
}

// SetScatteringAt sets the time when the match scattering will occur.
func (prop *Properties) SetScatteringAt(t time.Time) {
	if t.IsZero() {
		panic("match/properties: SetScatteringAt called with zero time")
	}

	prop.scatteringAt = t
}

// Scattering returns whether the match scattering is in progress.
func (prop *Properties) Scattering() bool {
	if prop.scattering == nil {
		panic("match/properties: Scattering called on a Properties without 'scattering' initialized")
	}

	return prop.scattering.Load()
}

func (prop *Properties) Scatter() error {
	if prop.scatteringAt.IsZero() {
		return errors.New("method 'ApplyMatchAttributes' called before 'SetScatteringAt' was called")
	} else if prop.scattering == nil {
		return errors.New("method 'ApplyMatchAttributes' called before 'scattering' was initialized")
	} else if prop.scattering.Load() {
		return errors.New("method 'ApplyMatchAttributes' called when scattering is already in progress")
	} else if prop.playersAlive == nil {
		return errors.New("method 'ApplyMatchAttributes' called without 'playersAlive' initialized")
	} else if prop.playersAlive.Load() <= 0 {
		return errors.New("method 'ApplyMatchAttributes' called with no players alive")
	} else if prop.tz == nil {
		return errors.New("method 'ApplyMatchAttributes' called without 'tz' initialized")
	} else if w, err := moose.LoadWorld("match1"); err != nil {
		return errors.New("method 'ApplyMatchAttributes' failed to load match world: " + err.Error())
	} else {
		prop.scattering.Store(true) // Set scattering to true, indicating scattering has started
		moose.MatchWorld = w

		t := time.NewTicker(time.Millisecond * 750) // Ticker to search a participant to scatter every 750 milliseconds (0.75 seconds)
		go func() {
			defer t.Stop()
			for range t.C {
				if moose.Srv == nil {
					slog.Error("server is nil, exiting scatter ticker")
					return
				}

				found := false
				for part := range participant.All() {
					if part.Offline() || part.Playing() || part.Died() {
						continue
					}

					moose.MatchWorld.Exec(func(tx *world.Tx) {
						if err := part.ApplyMatchAttributes(tx, RandomSpawn(tx, prop.b.InitialSize())); err != nil {
							panic("match/properties: ApplyMatchAttributes failed: " + err.Error())
						}
					})

					found = true

					break
				}

				if found {
					continue
				}

				if _, err := prop.inject(); err != nil {
					panic(err)
				}

				t.Stop()
			}
		}()
	}

	if _, err := chat.Global.WriteString(lang.MatchScatteringBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: ApplyMatchAttributes broadcast failed: " + err.Error())
	}

	return nil
}

func (prop *Properties) inject() (int, error) {
	if !prop.startedAt.IsZero() {
		return 0, errors.New("match/properties: inject called on a Properties that has already started")
	}

	if prop.pvpAt <= time.Second {
		return 0, errors.New("match/properties: inject called without 'pvpAt' initialized")
	}

	if prop.pvp == nil {
		return 0, errors.New("match/properties: inject called without 'pvp' initialized")
	}

	if prop.healAt <= time.Second {
		return 0, errors.New("match/properties: inject called without 'healAt' initialized")
	}

	if prop.healed == nil {
		return 0, errors.New("match/properties: inject called without 'healed' initialized")
	}

	if prop.tz == nil {
		return 0, errors.New("match/properties: inject called without 'tz' initialized")
	}

	prop.duration = 0 // Reset duration to zero when the match starts

	time.AfterFunc(time.Second*10, func() {
		prop.startedAt = time.Now()

		moose.MatchWorld.Exec(func(tx *world.Tx) {
			prop.b.Inject(tx)

			for ent := range tx.Players() {
				p, ok := ent.(*player.Player)
				if !ok {
					panic("match/properties: inject called on an Entity that is not a player.Player")
				}

				if p == nil {
					panic("match/properties: inject called on a nil player.Player")
				}

				p.SetMobile()
				p.Message(lang.MatchSuccessfullyStarted.Build(
					lang.DurationToRoundedTime(prop.pvpAt),
					lang.DurationToRoundedTime(prop.healAt),
					lang.DurationToRoundedTime(prop.b.firstShrinkAt),
				))
			}
		})
	})

	return chat.Global.WriteString(lang.MatchSuccessfullyScattered.Build(moose.ScatteredSize.Load()))
}

// PvPAt returns the time when PvP will be enabled in the match.
func (prop *Properties) PvPAt() time.Duration {
	if prop.pvpAt <= time.Second {
		panic("match/properties: PvPAt called on a Properties without 'pvpAt' initialized")
	}

	return prop.pvpAt
}

// SetPvpAt sets the time when PvP will be enabled in the match.
func (prop *Properties) SetPvpAt(t time.Duration) {
	if t <= time.Second {
		panic("match/properties: SetPvpAt called with zero time")
	}

	prop.pvpAt = t
}

// PvP returns whether PvP is enabled in the match.
func (prop *Properties) PvP() bool {
	if prop.pvp == nil {
		panic("match/properties: PvP called on a Properties without 'pvp' initialized")
	}

	return prop.pvp.Load()
}

func (prop *Properties) EnablePvP() error {
	if prop.pvp == nil {
		return errors.New("match/properties: EnablePvP called on a Properties without 'pvp' initialized")
	}

	if prop.pvp.Load() {
		return errors.New("match/properties: EnablePvP called when PvP is already enabled")
	}

	prop.pvp.Store(true) // Set PvP to true, indicating PvP is enabled

	if _, err := chat.Global.WriteString(lang.MatchPvPBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: EnablePvP broadcast failed: " + err.Error())
	}

	return nil
}

// HealAt returns the time when players will be healed in the match.
func (prop *Properties) HealAt() time.Duration {
	if prop.healAt <= time.Second {
		panic("match/properties: HealAt called on a Properties without 'healAt' initialized")
	}

	return prop.healAt
}

// SetHealAt sets the time when players will be healed in the match.
func (prop *Properties) SetHealAt(t time.Duration) {
	if t <= time.Second {
		panic("match/properties: SetHealAt called with zero time")
	}

	prop.healAt = t
}

// Healed returns whether players have been healed in the match.
func (prop *Properties) Healed() bool {
	if prop.healed == nil {
		panic("match/properties: Healed called on a Properties without 'healed' initialized")
	}

	return prop.healed.Load()
}

func (prop *Properties) Heal(tx *world.Tx) error {
	if prop.healed == nil {
		return errors.New("match/properties: Heal called on a Properties without 'healed' initialized")
	}

	if prop.healed.Load() {
		return errors.New("match/properties: Heal called when players have already been healed")
	}

	prop.healed.Store(true) // Set healed to true, indicating players have been healed

	for ent := range tx.Players() {
		if p, ok := ent.(*player.Player); !ok {
			return errors.New("match/properties: Heal called on an Entity that is not a player.Player")
		} else if p == nil {
			return errors.New("match/properties: Heal called on a nil player.Player")
		} else if prop := participant.ByXUID(p.XUID()); prop == nil {
			return errors.New("match/properties: Heal called on a player that is not a participant")
		} else {
			p.Heal(p.MaxHealth(), nil) // Heal the player to their maximum health
		}
	}

	if _, err := chat.Global.WriteString(lang.MatchHealBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: Heal broadcast failed: " + err.Error())
	}

	return nil
}

// Practice returns the practice properties for the match.
func (prop *Properties) Practice() *Practice {
	if prop.prac == nil {
		panic("match/properties: Practice called on a Properties without 'prac' initialized")
	}

	return prop.prac
}

// Border returns the border properties for the match.
func (prop *Properties) Border() *Border {
	if prop.b == nil {
		panic("match/properties: Border called on a Properties without 'b' initialized")
	}

	return prop.b
}

// TeamSize returns the team size for the pre-setup.
// It is used to determine the number of players per team in a match.
// It is set during the pre-setup phase of a match.
func (prop *Properties) TeamSize() team.Size {
	if prop.tz == nil {
		panic("match/properties: TeamSize() called before initialization")
	}

	v := prop.tz.Load()
	// Just make sure the team size is set into the range of defined constants.
	tz := team.Size(v)
	// Validate the team size against the defined constants
	// and ensure it is within the allowed range.
	if team.SizeFFA > tz {
		panic("match/properties: TeamSize() called with invalid team size: " + strconv.Itoa(int(tz)))
	}

	// Ensure the team size does not exceed the maximum defined size.
	if tz > team.Size5v5 {
		panic("match/properties: TeamSize() called with team size greater than maximum defined size: " + strconv.Itoa(int(tz)))
	}

	return tz
}

// SetTeamSize sets the team size for the pre-setup.
// It is used to determine the number of players per team in a match.
// It is set during the pre-setup phase of a match.
func (prop *Properties) SetTeamSize(tz team.Size) {
	prop.tz.Store(uint32(tz))
}

// Started returns true if the match has started.
func (prop *Properties) Started() bool {
	return !prop.startedAt.IsZero()
}

// Duration returns the duration of the match.
func (prop *Properties) Duration() time.Duration {
	if prop.duration == 0 {
		panic("match/properties: Duration called on a Properties without 'duration' initialized")
	}

	return prop.duration
}

// CalculateDuration calculates and returns the duration of the match since it started.
// It updates the duration field with the current time minus the startedAt time.
func (prop *Properties) CalculateDuration() time.Duration {
	if prop.startedAt.IsZero() {
		panic("match/properties: CalculateDuration called on a Properties without 'startedAt' initialized")
	}

	prop.duration = time.Now().Sub(prop.startedAt)

	return prop.duration
}

var (
	current *Properties
	once    sync.Once
)

func Current() *Properties {
	once.Do(func() {
		current = &Properties{
			playersAlive: atomic.NewInt32(0),
			teamsAlive:   atomic.NewInt32(0),

			scattering: atomic.NewBool(false),
			pvp:        atomic.NewBool(false),
			healed:     atomic.NewBool(false),

			prac: newPractice(),
			tz:   atomic.NewUint32(uint32(team.SizeFFA)),

			b: newBorder(),
		}
	})

	return current
}
