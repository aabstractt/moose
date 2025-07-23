package lang

import (
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"
)

var (
	PracticePrefix = newMessageAsset("practice.prefix")
	Prefix         = newMessageAsset("prefix")

	ScenarioNoCleanDisplayName           = newMessageAsset("scenario.no_clean.display_name")
	ScenarioNoCleanDescription           = newMessageAsset("scenario.no_clean.description")
	ScenarioNoCleanVictimUnderProtection = newMessageAsset(
		"scenario.no_clean.victim_under_protection",
		"player",
	)
	ScenarioNoCleanPlayerLossProtection = newMessageAsset("scenario.no_clean.player_loss_protection")
	ScenarioNoCleanGivenProtection      = newMessageAsset("scenario.no_clean.given_protection")

	ScenarioDoNotDisturbSuccessLinked = newMessageAsset(
		"scenario.do_not_disturb.success_linked",
		"player",
	)
	ScenarioDoNotDisturbVictimCannotBeAttacked = newMessageAsset(
		"scenario.do_not_disturb.victim_cannot_be_attacked",
		"player",
	)
	ScenarioDoNotDisturbCannotAttack = newMessageAsset(
		"scenario.do_not_disturb.cannot_attack",
		"player",
	)

	PracticeJoinedSuccess = newMessageAsset(
		"practice.joined_success",
	)
	PracticeLeftSuccess = newMessageAsset(
		"practice.left_success",
	)
	PracticePlayerJoined = newMessageAsset(
		"practice.player_joined",
		"player", "online_count",
	)
	PracticePlayerLeft = newMessageAsset(
		"practice.player_left",
		"player", "online_count",
	)

	BoardOnlineCounter       = newMessageAsset("board.online_counter", "online_count", "max_slots")
	BoardGameType            = newMessageAsset("board.game_type", "value")
	BoardScatteringCountdown = newMessageAsset("board.scattering_countdown", "remaining")
	BoardScenarios           = newMessageAsset(
		"board.scenarios",
		"first_scenario", "second_scenario", "third_scenario",
	)

	registry map[string]string
	colors   = []string{
		"&0",
		"&1",
		"&2",
		"&3",
		"&4",
		"&5",
		"&7",
		"&6",
		"&8",
		"&9",
		"&a",
		"&b",
		"&d",
		"&c",
		"&e",
		"&f",
		"&g",
		"&h",
		"&i",
		"&j",
		"&k",
		"&l",
		"&m",
		"&n",
		"&o",
		"&p",
		"&q",
		"&r",
		"&s",
		"&t",
		"&u",
	}
	defaultMissingKey = Colour("&f<Missing key '&a%s&f'>")
)

type MessageAsset struct {
	path   string   // path is the key for the translation message.
	params []string // params are the parameters for the translation message.
}

func newMessageAsset(msgKey string, params ...string) MessageAsset {
	return MessageAsset{
		path:   msgKey,
		params: params,
	}
}

func (msgAsset MessageAsset) Build(replacements ...any) string {
	if registry == nil {
		panic("lang/message_asset: resources map is nil, ensure it is initialized before using MessageAsset")
	}

	msg, ok := registry[msgAsset.path]
	if !ok {
		return defaultMissingKey
	}

	if len(msgAsset.params) > len(replacements) {
		panic(fmt.Sprintf("lang/message_asset: not enough replacements provided for parameters. Expected %d, got %d", len(msgAsset.params), len(replacements)))
	}

	var replacers []string
	for i, param := range msgAsset.params {
		replacers = append(replacers, fmt.Sprintf("<%s>", param))
		replacers = append(replacers, fmt.Sprint(replacements[i]))
	}

	return strings.NewReplacer(replacers...).Replace(msg)
}

func (msgAsset MessageAsset) BuildMany(replacements ...any) []string {
	if len(replacements) == 0 {
		return []string{msgAsset.Build()}
	}

	msg, ok := registry[msgAsset.path]
	if !ok {
		return []string{defaultMissingKey}
	}

	if len(msgAsset.params) > len(replacements) {
		panic(fmt.Sprintf("lang/message_asset: not enough replacements provided for parameters. Expected %d, got %d", len(msgAsset.params), len(replacements)))
	}

	var replacers []string
	for i, param := range msgAsset.params {
		replacers = append(replacers, fmt.Sprintf("<%s>", param))
		replacers = append(replacers, fmt.Sprint(replacements[i]))
	}

	return strings.Split("\n", strings.NewReplacer(replacers...).Replace(msg))
}

// minecraftReplacer and ansiReplacer are used to translate ANSI formatting codes to Minecraft formatting
// codes and vice versa.
var minecraftReplacer *strings.Replacer

func adjust() {
	slog.Info("lang/message_asset: Adjusting internal message assets for Minecraft formatting")

	var stringToMinecraft []string
	for _, color := range colors {
		stringToMinecraft = append(stringToMinecraft, color, strings.Replace(color, "&", "§", -1))
	}

	minecraftReplacer = strings.NewReplacer(stringToMinecraft...)
}

func Colour(s string) string {
	if minecraftReplacer == nil {
		adjust()
	}

	return minecraftReplacer.Replace(s)
}

func FormatCountdown(dur time.Duration) string {
	if dur < 100*time.Millisecond { // If the duration is less than 100 milliseconds, return "00:00"
		return "00:00"
	}

	totalSeconds := float64(dur.Milliseconds()) / 1000.0

	minutes := int(totalSeconds) / 60
	seconds := totalSeconds - float64(minutes*60)

	secondsInt := int(math.Floor(seconds))
	if minutes > 0 {
		// Format with minutes: "m:ss.d"
		return fmt.Sprintf("%d:%02d", minutes, secondsInt)
	}

	// Format with just seconds: "ss.d"
	return fmt.Sprintf("%d.%d", secondsInt, int((seconds-float64(secondsInt))*10))
}
