package lang

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"log/slog"
	"math"
	"os"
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

	BoardOnlineCounter             = newMessageAsset("board.online_counter", "online_count", "max_slots")
	BoardGameType                  = newMessageAsset("board.game_type", "value")
	BoardMatchHost                 = newMessageAsset("board.match_host", "name")
	BoardScatteringCountdown       = newMessageAsset("board.scattering_countdown", "remaining")
	BoardScenarios                 = newMessageAsset("board.scenarios.content", "first_scenario", "second_scenario", "third_scenario")
	BoardScenariosMoreThanExpected = newMessageAsset("board.scenarios.more_than_expected", "exceeded_count")

	registry map[string]any // payload is the raw data from the assets/messages.yml file.

	colors = []string{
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
	msg    string   // msg is the translation message itself, fetched from the registry.
	params []string // params are the parameters for the translation message.
}

func newMessageAsset(path string, params ...string) MessageAsset {
	return MessageAsset{
		path:   path,
		msg:    Colour(msg(path)),
		params: params,
	}
}

func (msgAsset MessageAsset) Build(replacements ...any) string {
	if msgAsset.msg == "" {
		return fmt.Sprintf(defaultMissingKey, msgAsset.path)
	}

	if len(msgAsset.params) > len(replacements) {
		panic(fmt.Sprintf("lang/message_asset > %s: not enough replacements provided for parameters. Expected %d, got %d", msgAsset.path, len(msgAsset.params), len(replacements)))
	}

	var replacers []string
	for i, param := range msgAsset.params {
		replacers = append(replacers, fmt.Sprintf("<%s>", param))
		replacers = append(replacers, fmt.Sprint(replacements[i]))
	}

	return strings.NewReplacer(replacers...).Replace(msgAsset.msg)
}

func (msgAsset MessageAsset) BuildMany(replacements ...any) []string {
	if len(replacements) == 0 {
		return []string{msgAsset.Build()}
	}

	if msgAsset.msg == "" {
		return []string{fmt.Sprintf(defaultMissingKey, msgAsset.path)}
	}

	if len(msgAsset.params) > len(replacements) {
		panic(fmt.Sprintf("lang/message_asset > %s: not enough replacements provided for parameters. Expected %d, got %d", msgAsset.path, len(msgAsset.params), len(replacements)))
	}

	var replacers []string
	for i, param := range msgAsset.params {
		replacers = append(replacers, fmt.Sprintf("<%s>", param))
		replacers = append(replacers, fmt.Sprint(replacements[i]))
	}

	return strings.Split("\n", strings.NewReplacer(replacers...).Replace(msgAsset.msg))
}

func msg(path string) string {
	if str, ok := registry[path].(string); ok {
		return str
	}

	base, ok := registry[path].(map[string]any)
	if !ok {
		return ""
	}

	split := strings.Split(path, ".")
	for i := 0; i < len(split); i++ {
		if reg, ok := base[split[i]].(map[string]any); ok {
			base = reg
		} else if str, ok := base[split[i]].(string); ok {
			return Colour(str)
		} else if m2, ok := base[split[i]].([]any); ok {
			var m2Strings []string
			for _, v := range m2 {
				if str, ok := v.(string); ok {
					m2Strings = append(m2Strings, str)
				}
			}

			if len(m2Strings) == 0 {
				panic("lang/message_asset: msg called with a path that resolves to an empty string slice, this should not happen")
			}

			slog.Info("lang/message_asset: msg called with path", "path", path, "output", m2Strings, "length", len(m2Strings))

			return Colour(strings.Join(m2Strings, "\n"))
		}
	}

	return ""
}

// minecraftReplacer and ansiReplacer are used to translate ANSI formatting codes to Minecraft formatting
// codes and vice versa.
var minecraftReplacer *strings.Replacer

func adjust() {
	if _, err := os.Stat("assets/messages.yml"); os.IsNotExist(err) {
		panic("lang/message_asset: assets/messages.yml does not exist, please create it with the required fields")
	}

	payloadAsBytes, err := os.ReadFile("assets/messages.yml")
	if err != nil {
		panic("lang/message_asset: read assets/messages.yml: " + err.Error())
	}

	if err := yaml.Unmarshal(payloadAsBytes, &registry); err != nil {
		panic("lang/message_asset: unmarshal assets/messages.yml: " + err.Error())
	}

	slog.Info("printing message assets from assets/messages.yml")
	slog.Info("output: ", "payloadAsBytes", registry)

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
