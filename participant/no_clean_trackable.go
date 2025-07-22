package participant

import (
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
	"time"
)

type NoCleanTrackable struct {
	expiresAt time.Time // expiresAt is the time when the no-clean effect expires.
}

func (nct *NoCleanTrackable) Running() bool {
	return !nct.expiresAt.IsZero() && time.Now().Before(nct.expiresAt)
}

func (nct *NoCleanTrackable) ToggleNoClean() {
	if nct.Running() {
		nct.expiresAt = time.Now()
	} else {
		nct.expiresAt = time.Now().Add(30 * time.Second) // Set a default duration for no-clean effect.
	}
}

func (nct *NoCleanTrackable) Remaining() time.Duration {
	return nct.expiresAt.Sub(time.Now()) // Returns the remaining time for the no-clean effect.
}

func (nct *NoCleanTrackable) HandleHurt(p *player.Player, ctx *context.HurtContext) bool {
	if !nct.Running() {
		return false // If no-clean is not active, do nothing.
	}

	src := ctx.Source()
	if src == nil {
		panic("participant/no_clean_trackable: nil source in HurtContext")
	}

	attacker := context.AttackerFromSource(src)
	if attacker == nil || attacker.XUID() == p.XUID() {
		return src.Fire() // If the attacker is nil or the attacker is the player themselves, we return true if the source is fire because fire damage must be cancelled if the player has no-clean protection.
	}

	attacker.Messagef("<dark_red>%s</dark_red> is under no-clean protection! You cannot hurt them.", p.Name())

	return true
}
