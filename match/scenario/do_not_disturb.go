package scenario

import (
	"github.com/aabstractt/moose"
	"github.com/aabstractt/moose/lang"
	"github.com/aabstractt/moose/match"
	"github.com/aabstractt/moose/participant"
	"github.com/aabstractt/peex/player/context"
	"github.com/df-mc/dragonfly/server/player"
)

type DoNotDisturb struct {
	set *Setting // The setting associated with the Do Not Disturb scenario
}

// Setting returns the setting associated with the Do Not Disturb scenario.
func (dnd *DoNotDisturb) Setting() *Setting {
	if dnd.set == nil {
		panic("scenario/do_not_disturb: Setting called on a DoNotDisturb without 'set' initialized")
	}
	
	return dnd.set
}

func (dnd *DoNotDisturb) HandleAttackEntity(attacker *player.Player, ctx *context.AttackEntityContext) {
	if ctx.Cancelled() || attacker.Tx().World() == moose.SpawnWorld {
		return // We don't need to handle attacks in the spawn world.
	}

	prac := match.Current().Practice()
	if prac == nil {
		panic("scenario/do_not_disturb: HandleHurt called with nil practice in HurtContext")
	}

	// Check if the Do Not Disturb setting is enabled in the practice mode.
	var enabled bool
	if attacker.Tx().World() == moose.PracticeWorld {
		enabled = prac.DoNotDisturb()
	} else {
		enabled = dnd.set.Enabled()
	}

	if !enabled {
		return // If the Do Not Disturb setting is not enabled, do nothing.
	}

	victim, ok := ctx.Entity().(*player.Player)
	if !ok {
		return
	}

	victimParticipant := participant.ByXUID(victim.XUID())
	if victimParticipant == nil {
		panic("scenario/do_not_disturb: HandleHurt called with nil participant for victim in HurtContext")
	}

	attackerParticipant := participant.ByXUID(attacker.XUID())
	if attackerParticipant == nil {
		panic("scenario/do_not_disturb: HandleHurt called with nil participant for attacker in HurtContext")
	}

	attackerDndTracker := attackerParticipant.DoNotDisturbTrackable()
	victimDndTracker := victimParticipant.DoNotDisturbTrackable()
	if attackerDndTracker == nil || victimDndTracker == nil {
		panic("scenario/do_not_disturb: HandleHurt called with nil DoNotDisturbTrackable for attacker or victim")
	}

	attackerTargetXUID := attackerDndTracker.TargetXUID()
	victimTargetXUID := victimDndTracker.TargetXUID()

	// If the attacker and victim are already linked to each other, allow the attack to proceed.
	if attackerTargetXUID == victim.XUID() || victimTargetXUID == attacker.XUID() {
		victimDndTracker.Start(attacker.XUID())
		attackerDndTracker.Start(victim.XUID())

		return
	}

	// If both attacker and victim do not have a target set, start the Do Not Disturb effect for both.
	if attackerTargetXUID == "" && victimTargetXUID == "" {
		victim.Message(lang.ScenarioDoNotDisturbSuccessLinked.Build(attacker.Name()))
		attacker.Message(lang.ScenarioDoNotDisturbSuccessLinked.Build(victim.Name()))

		victimDndTracker.Start(attacker.XUID())
		attackerDndTracker.Start(victim.XUID())
		return
	}

	var msgAsset lang.MessageAsset
	// If either the attacker or victim is linked to another player, do not allow the attack.
	if victimTargetXUID != "" && victimTargetXUID != attacker.XUID() {
		msgAsset = lang.ScenarioDoNotDisturbVictimCannotBeAttacked // If the victim is linked to another player, do not allow the attack.
	} else if attackerTargetXUID != "" && attackerTargetXUID != victim.XUID() {
		msgAsset = lang.ScenarioDoNotDisturbCannotAttack // If the attacker is linked to another player, do not allow the attack.
	}

	attacker.Message(msgAsset.Build(victim.Name()))
	ctx.Cancel()
}
