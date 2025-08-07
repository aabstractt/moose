package participant

import (
	"errors"
	"iter"
	"maps"
	"sync"

	"github.com/aabstractt/moose"
	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
	"go.uber.org/atomic"
)

type Tracker struct {
	xuid string
	name string

	sess *session.Session    // The gophertunnel connection session of the participant, if it exists. It helps to manage packet sending and receiving.
	h    *world.EntityHandle // The handle of the participant in the world. It is used to track the participant's entity in the world.

	// If the participant is a staff member, this will be true. It is used to track whether the participant has staff privileges.
	staff *atomic.Bool
	// If the participant has died in the match, this will be true. It is used to track whether the participant is still active in the match.
	died *atomic.Bool
	// If the participant is already scattered, this will be true.
	// It is used to track whether the participant has been scattered in the match.
	playing *atomic.Bool
	// If the participant is currently offline, this will be true.
	offline *atomic.Bool
	// If the participant is playing in practice mode, this will be true.
	practice *atomic.Bool

	deathInventory *DeathInventory

	ffaKills  *atomic.Int64
	ffaDeaths *atomic.Int64

	cleanProtTrackable *CleanProtectionTrackable
	dndTrackable       *DoNotDisturbTrackable
}

// XUID returns the XUID of the participant.
func (t *Tracker) XUID() string {
	return t.xuid
}

// Name returns the name of the participant.
func (t *Tracker) Name() string {
	return t.name
}

// Session returns the gophertunnel connection session of the participant, if it exists.
func (t *Tracker) Session() *session.Session {
	if t.sess == nil {
		panic("participant/tracker: Session called on a tracker without 'sess' initialized")
	}

	return t.sess
}

// EntityHandle returns the handle of the participant in the world, if it exists.
func (t *Tracker) EntityHandle() *world.EntityHandle {
	if t.h == nil {
		panic("participant/tracker: EntityHandle called on a tracker without 'h' initialized")
	}

	return t.h
}

func (t *Tracker) ApplyMatchAttributes(pos mgl64.Vec3, foodAmount int, newTx *world.Tx) error {
	if t.practice == nil {
		return errors.New("tracker: trying to scatter a player without 'practice' initialized")
	} else if t.h == nil {
		return errors.New("tracker: trying to scatter a player without 'h' initialized")
	}

	t.practice.Store(false) // When scattering, also toggle practice mode off.

	t.h.ExecWorld(func(oldTxt *world.Tx, e world.Entity) {
		p, ok := e.(*player.Player)
		if !ok || p == nil {
			panic("participant/tracker: ApplyMatchAttributes called on a oldTx that does not contain a player.Player")
		}

		for _, eff := range p.Effects() {
			p.RemoveEffect(eff.Type())
		}

		p.Heal(p.MaxHealth(), nil)
		p.SetGameMode(world.GameModeSurvival)
		p.SetExperienceProgress(0)
		p.SetExperienceLevel(0)
		p.SetAbsorption(0)
		p.SetOnFire(0)
		p.SetFood(20)
		p.Inventory().Clear()
		p.Armour().Clear()

		if _, err := p.Inventory().AddItem(item.NewStack(item.Beef{Cooked: true}, foodAmount)); err != nil {
			panic("participant/tracker: ApplyMatchAttributes failed to add food to inventory: " + err.Error())
		}

		oldTxt.RemoveEntity(p) // Remove the player from his old world

		if p, ok := newTx.AddEntity(t.h).(*player.Player); !ok {
			panic("participant/tracker: ApplyMatchAttributes called on a newTx that does not contain a player.Player")
		} else {
			t.SetPlaying(true) // Set the player as playing in the match
			p.Teleport(pos)
		}

		moose.ScatteredSize.Inc()
	})

	return nil
}

// Staff returns whether the participant is a staff member.
func (t *Tracker) Staff() bool {
	if t.staff == nil {
		panic("participant/tracker: Staff called on a tracker without 'staff' initialized")
	}

	return t.staff.Load()
}

// Died returns whether the participant has died in the match.
func (t *Tracker) Died() bool {
	if t.died == nil {
		panic("participant/tracker: Died called on a tracker without 'died' initialized")
	}

	return t.died.Load()
}

func (t *Tracker) Playing() bool {
	if t.playing == nil {
		panic("participant/tracker: Playing called on a tracker without 'playing' initialized")
	}

	return t.playing.Load()
}

// SetPlaying sets the playing state of the participant.
func (t *Tracker) SetPlaying(playing bool) {
	if t.playing == nil {
		panic("participant/tracker: SetPlaying called on a tracker without 'playing' initialized")
	}

	t.playing.Store(playing)
}

// Offline returns whether the participant is currently offline.
func (t *Tracker) Offline() bool {
	if t.offline == nil {
		panic("participant/tracker: Offline called on a tracker without 'offline' initialized")
	}

	return t.offline.Load()
}

func (t *Tracker) ToggleOffline() {
	if t.offline == nil {
		panic("participant/tracker: ToggleOffline called on a tracker without 'offline' initialized")
	}

	if t.practice == nil {
		panic("participant/tracker: ToggleOffline called on a tracker without 'practice' initialized")
	}

	t.offline.Store(!t.offline.Load())
	t.practice.Store(false) // When toggling offline, also toggle practice mode off.
}

func (t *Tracker) Spectating() bool {
	return (t.Died() || !t.Playing()) && !t.Practice()
}

// Practice returns whether the participant is currently playing in practice mode.
func (t *Tracker) Practice() bool {
	if t.practice == nil {
		panic("participant/tracker: Practice called on a tracker without 'practice' initialized")
	}

	return t.practice.Load()
}

// TogglePractice toggles the practice mode state of the participant.
func (t *Tracker) TogglePractice() {
	if t.practice == nil {
		panic("participant/tracker: TogglePractice called on a tracker without 'practice' initialized")
	}

	if t.cleanProtTrackable == nil {
		panic("participant/tracker: TogglePractice called on a tracker without 'cleanProtTrackable' initialized")
	}

	if t.dndTrackable == nil {
		panic("participant/tracker: TogglePractice called on a tracker without 'dndTrackable' initialized")
	}

	t.practice.Store(!t.practice.Load())

	t.cleanProtTrackable.Stop()
	t.dndTrackable.Stop()
}

func (t *Tracker) DeathInventory() *DeathInventory {
	return t.deathInventory
}

func (t *Tracker) KDR() float64 {
	if t.ffaDeaths == nil {
		panic("participant/tracker: KDR called on a tracker without 'ffaDeaths' initialized")
	}

	if t.ffaKills == nil {
		panic("participant/tracker: KDR called on a tracker without 'ffaKills' initialized")
	}

	deaths := t.ffaDeaths.Load()
	if deaths == 0 {
		return float64(t.ffaKills.Load()) // If no deaths, return kills as KDR.
	}

	return float64(t.ffaKills.Load()) / float64(deaths) // Calculate KDR as kills divided by deaths.
}

// FFAKills returns the number of kills in FFA mode.
func (t *Tracker) FFAKills() int64 {
	if t.ffaKills == nil {
		panic("participant/tracker: FFAKills called on a tracker without 'ffaKills' initialized")
	}

	return t.ffaKills.Load()
}

// IncrementFFAKills increments the number of kills in FFA mode by 1.
func (t *Tracker) IncrementFFAKills() {
	if t.ffaKills == nil {
		panic("participant/tracker: IncrementFFAKills called on a tracker without 'ffaKills' initialized")
	}

	t.ffaKills.Add(1)
}

// FFADeaths returns the number of deaths in FFA mode.
func (t *Tracker) FFADeaths() int64 {
	if t.ffaDeaths == nil {
		panic("participant/tracker: FFADeaths called on a tracker without 'ffaDeaths' initialized")
	}

	return t.ffaDeaths.Load()
}

// IncrementFFADeaths increments the number of deaths in FFA mode by 1.
func (t *Tracker) IncrementFFADeaths() {
	if t.ffaDeaths == nil {
		panic("participant/tracker: IncrementFFADeaths called on a tracker without 'ffaDeaths' initialized")
	}

	t.ffaDeaths.Add(1)
}

// CleanProtectionTrackable returns the CleanProtectionTrackable for the participant, if it exists.
func (t *Tracker) CleanProtectionTrackable() *CleanProtectionTrackable {
	if t.cleanProtTrackable == nil {
		panic("participant/tracker: CleanProtectionTrackable called on a tracker without 'cleanProtTrackable' initialized")
	}

	return t.cleanProtTrackable
}

func (t *Tracker) DoNotDisturbTrackable() *DoNotDisturbTrackable {
	if t.dndTrackable == nil {
		panic("participant/tracker: DoNotDisturbTrackable called on a tracker without 'dndTrackable' initialized")
	}

	return t.dndTrackable
}

var (
	valuesMu sync.RWMutex                // Mutex to protect access to the values map
	values   = make(map[string]*Tracker) // Map to store trackers by XUID
)

func All() iter.Seq[*Tracker] {
	valuesMu.RLock()
	defer valuesMu.RUnlock()

	if values == nil {
		panic("participant/tracker: All() called before initialization")
	}

	return maps.Values(values)
}

func AtPracticeSize() int {
	valuesMu.RLock()
	defer valuesMu.RUnlock()

	if values == nil {
		panic("participant/tracker: AtPracticeSize() called before initialization")
	}

	count := 0
	for _, t := range values {
		if t.Practice() {
			count++
		}
	}

	return count
}

func Join(p *player.Player, sess *session.Session) *Tracker {
	t := ByXUID(p.XUID())
	if t == nil {
		return store(p, sess)
	}

	t.ToggleOffline()

	t.sess = sess // Update the session of the participant tracker
	t.h = p.H()   // Update the handle of the participant tracker

	return t
}

func ByXUID(xuid string) *Tracker {
	valuesMu.RLock()
	defer valuesMu.RUnlock()

	if values == nil {
		panic("participant/tracker: ByXUID() called before initialization")
	}

	return values[xuid]
}

func store(p *player.Player, s *session.Session) *Tracker {
	valuesMu.Lock()
	defer valuesMu.Unlock()

	if values == nil {
		panic("participant/tracker: Store() called before initialization")
	}

	t := &Tracker{
		xuid: p.XUID(),
		name: p.Name(),

		sess: s,
		h:    p.H(),

		staff:    atomic.NewBool(false),
		died:     atomic.NewBool(false),
		playing:  atomic.NewBool(false),
		offline:  atomic.NewBool(false),
		practice: atomic.NewBool(false),

		ffaKills:  atomic.NewInt64(0),
		ffaDeaths: atomic.NewInt64(0),

		deathInventory: &DeathInventory{},

		cleanProtTrackable: &CleanProtectionTrackable{},
		dndTrackable:       &DoNotDisturbTrackable{},
	}

	values[p.XUID()] = t

	return t
}
