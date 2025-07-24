package participant

import (
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/session"
	"go.uber.org/atomic"
	"sync"
)

type Tracker struct {
	xuid string
	name string

	sess *session.Session // The gophertunnel connection session of the participant, if it exists. It helps to manage packet sending and receiving.

	// If the participant is currently offline, this will be true.
	offline *atomic.Bool
	// If the participant is playing in practice mode, this will be true.
	practice *atomic.Bool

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

	t.offline.Store(!t.offline.Load())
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

	t.practice.Store(!t.practice.Load())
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

func ByXUID(xuid string) *Tracker {
	valuesMu.RLock()
	defer valuesMu.RUnlock()

	if values == nil {
		panic("participant/tracker: ByXUID() called before initialization")
	}

	return values[xuid]
}

func Store(p *player.Player, s *session.Session) *Tracker {
	valuesMu.Lock()
	defer valuesMu.Unlock()

	if values == nil {
		panic("participant/tracker: Store() called before initialization")
	}

	t := &Tracker{
		xuid: p.XUID(),
		name: p.Name(),
		sess: s,
		
		offline:  atomic.NewBool(false),
		practice: atomic.NewBool(false),

		ffaKills:  atomic.NewInt64(0),
		ffaDeaths: atomic.NewInt64(0),

		cleanProtTrackable: &CleanProtectionTrackable{},
		dndTrackable:       &DoNotDisturbTrackable{},
	}

	values[p.XUID()] = t

	return t
}
