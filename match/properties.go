package match

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/moose/team"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
	"go.uber.org/atomic"
)

var (
	current *Properties
	once    sync.Once
)

func Current() *Properties {
	once.Do(func() {
		current = &Properties{
			playersAlive: atomic.NewInt32(0),
			teamsAlive:   atomic.NewInt32(0),

			shearsRate: atomic.NewFloat64(2.0),
			appleRate:  atomic.NewFloat64(2.0),

			firelessBeforePvP:   atomic.NewBool(false),
			safeLootAtThreshold: atomic.NewBool(false),
			dndAtThreshold:      atomic.NewBool(false),
			announced:           atomic.NewBool(false),

			scattering: atomic.NewBool(false),
			pvp:        atomic.NewBool(false),
			healed:     atomic.NewBool(false),

			prac:        newPractice(),
			tz:          atomic.NewUint32(uint32(team.SizeFFA)),
			initialFood: atomic.NewUint32(32),

			b: newBorder(),
		}
	})

	return current
}

// A bit of explication about how the teams will work if the players hasn't been assigned to a team yet:
// - The participant can create their own team, which will be assigned to them.
// - The participant can join an existing team, which will be assigned to them.
// - When the match state change to 'started', all players without a team will be assigned to a team automatically.
// - before the match starts, I will to ensure about the access to participant access because their cannot be accessed without a team.
// ush but I need access to some properties of the participant, like their no-clean countdown, kills and deaths during the arena-ffa
// maybe this can be fixed creating a "tracker" for the participant, which will be used to track their kills and deaths during the arena-ffa
// and a countdown package with the countdown's available at the match.

var ErrAlreadyAnnounced = errors.New("match/properties: match already announced")

type Properties struct {
	playersAlive *atomic.Int32 // The number of players alive in the match, using atomic for thread-safe access
	teamsAlive   *atomic.Int32

	appleRate  *atomic.Float64 // The apple rate for the match, using atomic for thread-safe access
	shearsRate *atomic.Float64 // The shears rate for the match, using atomic for thread-safe access

	// This is used to know if the fireless is enabled just before the PvP is enabled.
	firelessBeforePvP *atomic.Bool
	// This is used to know if the safe loot mode is enabled after
	// the 100x100 border shrinks, used to prevent players from losing their items
	safeLootAtThreshold *atomic.Bool
	// This is used to know if the 'Do Not Disturb' mode needs to be enabled after
	// the 100x100 border shrinks
	dndAtThreshold *atomic.Bool

	announced *atomic.Bool // Whether the match has been announces on discord, used to prevent multiple announcements

	openingAt    time.Time
	scatteringAt time.Time    // The time when the match scattering will occur, used to determine when players are scattered in the match area
	scattering   *atomic.Bool // Whether the match scattering is in progress, used to determine if players are being scattered

	pvpAt  time.Duration // The time when PvP will be enabled in the match, used to determine when players can inject attacking each other
	pvp    *atomic.Bool  // Whether PvP is enabled in the match, used to determine if players can attack each other
	healAt time.Duration // The time when players will be healed in the match, used to determine when players will be healed
	healed *atomic.Bool  // Whether players have been healed in the match, used to determine if players have been healed

	prac        *Practice      // Practice properties for the match, used in practice mode
	b           *Border        // Border properties for the match, used to define the match area
	tz          *atomic.Uint32 // Team size for the pre-setup phase, using atomic for thread-safe access
	initialFood *atomic.Uint32 // Initial food for the match, using atomic for thread-safe access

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

func (prop *Properties) TeamsAlive() int32 {
	if prop.teamsAlive == nil {
		panic("match/properties: TeamsAlive called on a Properties without 'teamsAlive' initialized")
	}

	return prop.teamsAlive.Load()
}

func (prop *Properties) SetTeamsAlive(count int32) {
	if prop.teamsAlive == nil {
		panic("match/properties: SetTeamsAlive called on a Properties without 'teamsAlive' initialized")
	}

	if count < 0 {
		panic("match/properties: SetTeamsAlive called with negative count: " + strconv.Itoa(int(count)))
	}

	prop.teamsAlive.Store(count)
}

// AppleRate returns the apple rate for the match.
func (prop *Properties) AppleRate() float64 {
	if prop.appleRate == nil {
		panic("match/properties: AppleRate called on a Properties without 'appleRate' initialized")
	}

	return prop.appleRate.Load()
}

// SetAppleRate sets the apple rate for the match.
// this rate is used to determine the chance of an apple dropping from leaves.
// The rate must be between 0.0 and 100.0, representing a percentage
// (e.g., 50.0 means a 50% chance of an apple dropping).
// If the rate is outside this range, it will panic.
func (prop *Properties) SetAppleRate(rate float64) {
	if prop.appleRate == nil {
		panic("match/properties: SetAppleRate called on a Properties without 'appleRate' initialized")
	}

	if rate < 0.0 || rate > 100.0 {
		panic("match/properties: SetAppleRate called with invalid rate: " + strconv.FormatFloat(rate, 'f', -1, 64))
	}

	prop.appleRate.Store(rate)
}

// ShearsRate returns the shears rate for the match.
func (prop *Properties) ShearsRate() float64 {
	if prop.shearsRate == nil {
		panic("match/properties: ShearsRate called on a Properties without 'shearsRate' initialized")
	}

	return prop.shearsRate.Load()
}

// SetShearsRate sets the shears rate for the match.
// this rate is used to determine the chance of an apple dropping when using shears on leaves.
// The rate must be between 0.0 and 100.0, representing a percentage
// (e.g., 50.0 means a 50% chance of an apple dropping
// when using shears).
func (prop *Properties) SetShearsRate(rate float64) {
	if prop.shearsRate == nil {
		panic("match/properties: SetShearsRate called on a Properties without 'shearsRate' initialized")
	}

	if rate < 0.0 || rate > 100.0 {
		panic("match/properties: SetShearsRate called with invalid rate: " + strconv.FormatFloat(rate, 'f', -1, 64))
	}

	prop.shearsRate.Store(rate)
}

// FirelessBeforePvP returns whether the fireless is enabled until PvP is disabled.
func (prop *Properties) FirelessBeforePvP() bool {
	if prop.firelessBeforePvP == nil {
		panic("match/properties: FirelessBeforePvP called on a Properties without 'firelessBeforePvP' initialized")
	}

	return prop.firelessBeforePvP.Load()
}

func (prop *Properties) ToggleFirelessBeforePvP() bool {
	if prop.firelessBeforePvP == nil {
		panic("match/properties: ToggleFirelessBeforePvP called on a Properties without 'firelessBeforePvP' initialized")
	}

	newState := !prop.firelessBeforePvP.Load()
	prop.firelessBeforePvP.Store(newState)

	return newState
}

// SafeLootAtThreshold returns whether the safe loot mode is enabled at the threshold.
func (prop *Properties) SafeLootAtThreshold() bool {
	if prop.safeLootAtThreshold == nil {
		panic("match/properties: SafeLootAtThreshold called on a Properties without 'safeLootAtThreshold' initialized")
	}

	return prop.safeLootAtThreshold.Load()
}

func (prop *Properties) ToggleSafeLootAtThreshold() bool {
	if prop.safeLootAtThreshold == nil {
		panic("match/properties: ToggleSafeLootAtThreshold called on a Properties without 'safeLootAtThreshold' initialized")
	}

	newState := !prop.safeLootAtThreshold.Load()
	prop.safeLootAtThreshold.Store(newState)

	return newState
}

// DNDAtThreshold returns whether the 'Do Not Disturb' mode is enabled at the threshold.
func (prop *Properties) DNDAtThreshold() bool {
	if prop.dndAtThreshold == nil {
		panic("match/properties: DNDAtThreshold called on a Properties without 'dndAtThreshold' initialized")
	}

	return prop.dndAtThreshold.Load()
}

func (prop *Properties) SetDNDAtThreshold(enabled bool) {
	if prop.dndAtThreshold == nil {
		panic("match/properties: SetDNDAtThreshold called on a Properties without 'dndAtThreshold' initialized")
	}

	prop.dndAtThreshold.Store(enabled)
}

func (prop *Properties) Announced() bool {
	if prop.announced == nil {
		panic("match/properties: Announced called on a Properties without 'announced' initialized")
	}

	return prop.announced.Load()
}

func (prop *Properties) Announce(name string) error {
	if prop.announced == nil {
		return errors.New("match/properties: Announce called on a Properties without 'announced' initialized")
	} else if prop.announced.Load() {
		return ErrAlreadyAnnounced
	} else if _, err := chat.Global.WriteString(lang.SetupAdditionalOptionMatchPostBroadcastToggle.Build(name, lang.NiceState(true))); err != nil {
		return errors.New("match/properties: Announce broadcast failed: " + err.Error())
	} else {
		prop.announced.Store(true) // Set announced to true, indicating the match has been announced
	}

	return nil
}

// OpeningAt returns the time when the match will open.
func (prop *Properties) OpeningAt() time.Time {
	return prop.openingAt
}

// SetOpeningAt sets the time when the match will open.
func (prop *Properties) SetOpeningAt(t time.Time) {
	if t.IsZero() {
		panic("match/properties: SetOpeningAt called with zero time")
	}

	prop.openingAt = t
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

func (prop *Properties) MarkScattering() {
	if prop.scattering == nil {
		panic("match/properties: MarkScattering called on a Properties without 'scattering' initialized")
	}

	prop.scattering.Store(true) // Set scattering to true, indicating scattering is in progress
}

// PvPAt returns the time when PvP will be enabled in the match.
func (prop *Properties) PvPAt() time.Duration {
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

// HealAt returns the time when players will be healed in the match.
func (prop *Properties) HealAt() time.Duration {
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

// InitialFood returns the initial food for the match.
func (prop *Properties) InitialFood() int {
	if prop.initialFood == nil {
		panic("match/properties: InitialFood() called before initialization")
	}

	return int(prop.initialFood.Load())
}

// SetInitialFood sets the initial food for the match.
func (prop *Properties) SetInitialFood(food int) {
	if prop.initialFood == nil {
		panic("match/properties: SetInitialFood called on a Properties without 'initialFood' initialized")
	}

	prop.initialFood.Store(uint32(food))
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

func (prop *Properties) Start() error {
	if !prop.startedAt.IsZero() {
		return errors.New("match/properties: trying to start a match that has already started")
	} else if prop.pvpAt <= time.Second {
		return errors.New("match/properties: trying to start a match without 'pvpAt' initialized")
	} else if prop.pvp == nil {
		return errors.New("match/properties: trying to start a match without 'pvp' initialized")
	} else if prop.healAt <= time.Second {
		return errors.New("match/properties: trying to start a match without 'healAt' initialized")
	} else if prop.healed == nil {
		return errors.New("match/properties: trying to start a match without 'healed' initialized")
	} else if prop.tz == nil {
		return errors.New("match/properties: trying to start a match without 'tz' initialized")
	} else if _, err := chat.Global.WriteString(lang.MatchSuccessfullyScattered.Build(moose.ScatteredSize.Load())); err != nil {
		return errors.New("match/properties: trying to broadcast match start failed: " + err.Error())
	}

	time.AfterFunc(time.Second*10, func() {
		prop.startedAt = time.Now()

		moose.MatchWorld.Exec(func(tx *world.Tx) {
			prop.b.Inject(tx)

			for ent := range tx.Players() {
				if p, ok := ent.(*player.Player); !ok {
					panic("match/properties: trying to start a match with an Entity that is not a player.Player")
				} else if p == nil {
					panic("match/properties: trying to start a match with a nil player.Player")
				} else {
					p.SetMobile()
					p.Message(lang.MatchSuccessfullyStarted.Build(
						lang.DurationToRoundedTime(prop.pvpAt),
						lang.DurationToRoundedTime(prop.healAt),
						lang.DurationToRoundedTime(prop.b.firstShrinkAt),
					))
				}
			}
		})
	})

	prop.duration = 0 // Reset duration to zero when the match starts

	return nil
}

// EnablePvP enables PvP in the match.
// It broadcasts a message to all players and sets the PvP state to true.
func (prop *Properties) EnablePvP() error {
	if prop.pvp == nil {
		return errors.New("match/properties: EnablePvP called on a Properties without 'pvp' initialized")
	} else if prop.pvp.Load() {
		return errors.New("match/properties: EnablePvP called when PvP is already enabled")
	} else if _, err := chat.Global.WriteString(lang.MatchPvPBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: EnablePvP broadcast failed: " + err.Error())
	}

	prop.pvp.Store(true) // Set PvP to true, indicating PvP is enabled

	return nil
}

func (prop *Properties) Heal(tx *world.Tx) error {
	if prop.healed == nil {
		return errors.New("match/properties: Heal called on a Properties without 'healed' initialized")
	} else if prop.healed.Load() {
		return errors.New("match/properties: Heal called when players have already been healed")
	} else if _, err := chat.Global.WriteString(lang.MatchHealBroadcastCountdownEnd.Build()); err != nil {
		return errors.New("match/properties: Heal broadcast failed: " + err.Error())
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

	return nil
}
