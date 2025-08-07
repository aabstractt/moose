package participant

import (
	"time"

	"github.com/aabstractt/moose/lang"
	"github.com/df-mc/dragonfly/server/player"
)

type DoNotDisturbTrackable struct {
	targetXUID string    // targetXUID is the XUID of the player who is linked to the do-not-disturb state.
	expiresAt  time.Time // expiresAt is the time when the do-not-disturb effect expires.
}

func (dnd *DoNotDisturbTrackable) TargetXUID() string {
	return dnd.targetXUID // Returns the XUID of the player who is currently under do-not-disturb effect.
}

func (dnd *DoNotDisturbTrackable) Running() bool {
	return !dnd.expiresAt.IsZero() && time.Now().Before(dnd.expiresAt)
}

func (dnd *DoNotDisturbTrackable) Start(targetXUID string) {
	if targetXUID == "" {
		panic("participant/do_not_disturb_trackable: Start called with empty targetXUID")
	}

	dnd.expiresAt = time.Now().Add(30 * time.Second) // Set a default duration for do-not-disturb effect.
	dnd.targetXUID = targetXUID
}

func (dnd *DoNotDisturbTrackable) Stop() {
	dnd.expiresAt = time.Time{} // Reset the expiresAt to zero time when do-not-disturb is stopped.
	dnd.targetXUID = ""         // Clear the targetXUID when do-not-disturb is stopped.
}

func (dnd *DoNotDisturbTrackable) Expire(p *player.Player, force bool) {
	if dnd.expiresAt.IsZero() || dnd.targetXUID == "" {
		return
	}

	if dnd.expiresAt.After(time.Now()) && !force {
		return
	}

	target := ByXUID(dnd.targetXUID)
	if target == nil {
		return
	}

	p.Message(lang.ScenarioDoNotDisturbExpired.Build(target.name))
	dnd.Stop()
}

func (dnd *DoNotDisturbTrackable) Remaining() time.Duration {
	if dnd.expiresAt.IsZero() {
		return 0 // If the effect is not running, return zero duration.
	}

	return dnd.expiresAt.Sub(time.Now()) // Returns the remaining time for the do-not-disturb effect.
}
