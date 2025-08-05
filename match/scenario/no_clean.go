package scenario

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type NoClean struct {
	*State
}

func (nc *NoClean) HandleHurt(victim *player.Player, ctx *context.HurtContext) {
	if ctx.Cancelled() || victim.Tx().World() == moose.SpawnWorld {
		return // If the player is in the spawn world, do not apply no-clean protection.
	}

	prac := match.Current().Practice()
	if prac == nil {
		panic("scenario/no_clean: HandleHurt called with nil practice in HurtContext")
	}

	// Check if the no-clean setting is val in the practice mode.
	var enabled bool
	if victim.Tx().World() == moose.PracticeWorld {
		enabled = prac.NoCleanEnabled()
	} else {
		enabled = nc.val.Load()
	}

	if !enabled {
		return // If no-clean is not val, do nothing.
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

	victimParticipant := participant.ByXUID(vic.XUID())
	if victimParticipant == nil {
		panic("scenario/no_clean: HandleRespawn called with nil participant for victim in DeathContext")
	}

	victimParticipant.DoNotDisturbTrackable().Expire(vic, true)

	killer := ctx.Killer()
	if killer == nil || killer.XUID() == vic.XUID() {
		return // If the killer is nil or the killer is the player themselves, do nothing.
	}

	killerParticipant := participant.ByXUID(killer.XUID())
	if killerParticipant == nil {
		panic("scenario/no_clean: HandleRespawn called with nil participant for killer in DeathContext")
	}

	killerParticipant.DoNotDisturbTrackable().Expire(killer, true)

	// Check if the no-clean setting is val in the practice mode.
	var enabled bool
	if vic.Tx().World() == moose.PracticeWorld {
		enabled = prac.NoCleanEnabled()
	} else {
		enabled = nc.Enabled()
	}

	if !enabled {
		return // If no-clean is not val, do nothing.
	}

	killer.Message(lang.ScenarioNoCleanGivenProtection.Build())
	killerParticipant.CleanProtectionTrackable().Start()
}

func Inject() {
	register(Setting{
		name:        "NoClean",
		displayName: lang.ScenarioNoCleanDisplayName.Build(),
		description: lang.ScenarioNoCleanDescription.BuildMany(),

		h: &NoClean{newState(peex.LowestPriority)},
	})

	register(Setting{
		name:        "DoNotDisturb",
		displayName: lang.ScenarioDoNotDisturbDisplayName.Build(),
		description: lang.ScenarioDoNotDisturbDescription.BuildMany(),

		h: &DoNotDisturb{newState(peex.LowestPriority)},
	})

	register(Setting{
		name:        "FireLess",
		displayName: lang.ScenarioFireLessDisplayName.Build(),
		description: lang.ScenarioFireLessDescription.BuildMany(),

		h: &FireLess{newState(peex.LowestPriority)},
	})

	register(Setting{
		name:        "CutClean",
		displayName: lang.ScenarioCutCleanDisplayName.Build(),
		description: lang.ScenarioCutCleanDescription.BuildMany(),

		h: &CutClean{newState(peex.NormalPriority), 1, 1},
	})
}
