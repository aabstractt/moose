package lang

import (
	"fmt"
	"strings"
)

var (
	PracticePrefix = newMessageAsset("practice.prefix")
	Prefix         = newMessageAsset("prefix")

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
		panic("lang/message_asset: assets map is nil, ensure it is initialized before using MessageAsset")
	}

	msg, ok := registry[msgAsset.path]
	if !ok {
		return "Fatal error: translation key not found: " + msgAsset.path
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

// minecraftReplacer and ansiReplacer are used to translate ANSI formatting codes to Minecraft formatting
// codes and vice versa.
var minecraftReplacer *strings.Replacer

func AdjustInternal() {
	var stringToMinecraft []string
	for _, color := range colors {
		stringToMinecraft = append(stringToMinecraft, color, strings.Replace(color, "&", "§", -1))
	}

	minecraftReplacer = strings.NewReplacer(stringToMinecraft...)
}

func Colour(s string) string {
	return minecraftReplacer.Replace(s)
}
