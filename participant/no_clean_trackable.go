package participant

import (
	"github.com/aabstractt/moose/lang"
	"github.com/df-mc/dragonfly/server/player"
	"time"
)

type NoCleanTrackable struct {
	expiresAt time.Time // expiresAt is the time when the no-clean effect expires.
}

func (nct *NoCleanTrackable) Running() bool {
	return !nct.expiresAt.IsZero() && time.Now().Before(nct.expiresAt)
}

func (nct *NoCleanTrackable) Start() {
	nct.expiresAt = time.Now().Add(30 * time.Second) // Set a default duration for no-clean effect.
}

func (nct *NoCleanTrackable) Stop() {
	nct.expiresAt = time.Time{} // Reset the expiresAt to zero time when no-clean is stopped.
}

func (nct *NoCleanTrackable) Remaining() time.Duration {
	return nct.expiresAt.Sub(time.Now()) // Returns the remaining time for the no-clean effect.
}

func (nct *NoCleanTrackable) HandleHurtAsVictim(victim, attacker *player.Player, fire bool) bool {
	if !nct.Running() {
		return false // If no-clean is not active, do nothing.
	}

	if attacker == nil || attacker.XUID() == victim.XUID() {
		return fire
	}

	attacker.Message(lang.ScenarioNoCleanVictimUnderProtection.Build(victim.Name()))

	return true
}

func (nct *NoCleanTrackable) HandleHurtAsAttacker(attacker *player.Player) {
	if !nct.Running() {
		return // If no-clean is not active, do nothing.
	}

	if attacker == nil {
		panic("participant/no_clean_trackable: HandleHurtAsAttacker called with nil attacker")
	}

	attacker.Message(lang.ScenarioNoCleanPlayerLossProtection.Build())
	nct.Stop()
}
