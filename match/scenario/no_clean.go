package scenario

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
	"go.uber.org/atomic"
)

type NoClean struct {
	set *Setting
}

func (nc *NoClean) Setting() *Setting {
	if nc.set == nil {
		panic("scenario/no_clean: Setting called on NoClean with nil set")
	}

	return nc.set
}

func (nc *NoClean) HandleHurt(victim *player.Player, ctx *context.HurtContext) {
	if ctx.Cancelled() || victim.Tx().World() == moose.SpawnWorld {
		return // If the player is in the spawn world, do not apply no-clean protection.
	}

	prac := match.Current().Practice()
	if prac == nil {
		panic("scenario/no_clean: HandleHurt called with nil practice in HurtContext")
	}

	// Check if the no-clean setting is enabled in the practice mode.
	var enabled bool
	if victim.Tx().World() == moose.PracticeWorld {
		enabled = prac.NoCleanEnabled()
	} else {
		enabled = nc.set.Enabled()
	}

	if !enabled {
		return // If no-clean is not enabled, do nothing.
	}

	src := ctx.Source()
	if src == nil {
		panic("scenario/no_clean: HandleHurt called with nil source in HurtContext")
	}

	victimParticipant := participant.ByXUID(victim.XUID())
	if victimParticipant == nil {
		panic("scenario/no_clean: HandleHurt called with nil participant for victim in HurtContext")
	}

	attacker := context.AttackerFromSource(src)
	if victimParticipant.CleanProtectionTrackable().HandleHurtAsVictim(victim, attacker, src.Fire()) {
		ctx.Cancel()
		return
	}

	if attacker == nil {
		return
	}

	attackerParticipant := participant.ByXUID(attacker.XUID())
	if attackerParticipant == nil {
		panic("scenario/no_clean: HandleHurt called with nil participant for attacker in HurtContext")
	}

	attackerParticipant.CleanProtectionTrackable().HandleHurtAsAttacker(attacker)
}

func (nc *NoClean) HandleDeath(vic *player.Player, ctx *context.DeathContext) {
	if vic.Tx().World() == moose.SpawnWorld {
		return
	}

	prac := match.Current().Practice()
	if prac == nil {
		panic("scenario/no_clean: HandleRespawn called with nil practice in DeathContext")
	}

	// Check if the no-clean setting is enabled in the practice mode.
	var enabled bool
	if vic.Tx().World() == moose.PracticeWorld {
		enabled = prac.NoCleanEnabled()
	} else {
		enabled = nc.set.Enabled()
	}

	if !enabled {
		return // If no-clean is not enabled, do nothing.
	}

	killer := ctx.Killer()
	if killer == nil || killer.XUID() == vic.XUID() {
		return // If the killer is nil or the killer is the player themselves, do nothing.
	}

	part := participant.ByXUID(killer.XUID())
	if part == nil {
		panic("scenario/no_clean: HandleRespawn called with nil participant for killer in DeathContext")
	}

	killer.Message(lang.ScenarioNoCleanGivenProtection.Build())
	part.CleanProtectionTrackable().Start()
}

func Inject() {
	register(&NoClean{&Setting{
		name:        "NoClean",
		displayName: lang.ScenarioNoCleanDisplayName.Build(),
		description: lang.ScenarioNoCleanDescription.BuildMany(),
		enabled:     &atomic.Bool{},
	}})

	register(&DoNotDisturb{&Setting{
		name:        "DoNotDisturb",
		displayName: lang.ScenarioDoNotDisturbDisplayName.Build(),
		description: lang.ScenarioDoNotDisturbDescription.BuildMany(),
		enabled:     &atomic.Bool{},
	}})

	register(&FireLess{set: &Setting{
		name:        "FireLess",
		displayName: lang.ScenarioFireLessDisplayName.Build(),
		description: lang.ScenarioFireLessDescription.BuildMany(),
		enabled:     &atomic.Bool{},
	}})
}
