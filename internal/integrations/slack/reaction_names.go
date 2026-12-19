package slack

import "strings"

// Slack names its emoji, as :thumbsup:; kam keeps the characters. These are the common ones. Any other name, such as
// a workspace's own emoji, is kept as :name: and shown so.

// slackEmojiNames are the names, the first of each emoji being the one kam sends.
var slackEmojiNames = [][2]string{
	{"+1", "👍"}, {"thumbsup", "👍"}, {"-1", "👎"}, {"thumbsdown", "👎"}, {"smile", "😄"}, {"tada", "🎉"},
	{"confused", "😕"}, {"heart", "❤️"}, {"rocket", "🚀"}, {"eyes", "👀"}, {"joy", "😂"}, {"laughing", "😆"},
	{"satisfied", "😆"}, {"grinning", "😀"}, {"smiley", "😃"}, {"slightly_smiling_face", "🙂"}, {"wink", "😉"},
	{"blush", "😊"}, {"heart_eyes", "😍"}, {"sweat_smile", "😅"}, {"rolling_on_the_floor_laughing", "🤣"},
	{"upside_down_face", "🙃"}, {"thinking_face", "🤔"}, {"face_with_rolling_eyes", "🙄"}, {"neutral_face", "😐"},
	{"grimacing", "😬"}, {"sunglasses", "😎"}, {"hugging_face", "🤗"}, {"partying_face", "🥳"},
	{"exploding_head", "🤯"}, {"sob", "😭"}, {"cry", "😢"}, {"scream", "😱"}, {"rage", "😡"}, {"pray", "🙏"},
	{"clap", "👏"}, {"raised_hands", "🙌"}, {"muscle", "💪"}, {"ok_hand", "👌"}, {"wave", "👋"},
	{"handshake", "🤝"}, {"point_up", "☝️"}, {"point_right", "👉"}, {"fire", "🔥"}, {"100", "💯"},
	{"white_check_mark", "✅"}, {"heavy_check_mark", "✔️"}, {"x", "❌"}, {"warning", "⚠️"}, {"question", "❓"},
	{"exclamation", "❗"}, {"bangbang", "‼️"}, {"star", "⭐"}, {"sparkles", "✨"}, {"zap", "⚡"}, {"boom", "💥"},
	{"bulb", "💡"}, {"memo", "📝"}, {"pushpin", "📌"}, {"link", "🔗"}, {"mag", "🔍"}, {"bell", "🔔"},
	{"lock", "🔒"}, {"key", "🔑"}, {"hourglass", "⌛"}, {"calendar", "📆"}, {"speech_balloon", "💬"},
	{"trophy", "🏆"}, {"gift", "🎁"}, {"coffee", "☕"}, {"beers", "🍻"}, {"pizza", "🍕"}, {"bug", "🐛"},
	{"see_no_evil", "🙈"}, {"skull", "💀"}, {"ghost", "👻"}, {"robot_face", "🤖"}, {"construction", "🚧"},
	{"heavy_plus_sign", "➕"}, {"stopwatch", "⏱️"}, {"chart_with_upwards_trend", "📈"}, {"package", "📦"},
}

var (
	emojiOfName = map[string]string{}
	nameOfEmoji = map[string]string{}
)

func init() {
	for _, pair := range slackEmojiNames {
		emojiOfName[pair[0]] = pair[1]
		if _, ok := nameOfEmoji[pair[1]]; !ok {
			nameOfEmoji[pair[1]] = pair[0]
		}
	}
}

// emojiFromSlack is what kam keeps of a reaction that Slack names: the characters, or :name: for one kam does not
// know. A skin tone, as in +1::skin-tone-3, is left out.
func emojiFromSlack(name string) string {
	name, _, _ = strings.Cut(name, "::")
	if emoji, ok := emojiOfName[name]; ok {
		return emoji
	}
	return ":" + name + ":"
}

// slackName is Slack's name of an emoji that kam keeps, when it has one.
func slackName(emoji string) (string, bool) {
	if name, ok := strings.CutPrefix(emoji, ":"); ok {
		name, ok = strings.CutSuffix(name, ":")
		return name, ok && name != ""
	}
	name, ok := nameOfEmoji[emoji]
	if !ok {
		// Slack's names have no variation selector, so ❤ and ❤️ are both heart.
		name, ok = nameOfEmoji[strings.TrimSuffix(emoji, "\uFE0F")+"\uFE0F"]
	}
	return name, ok
}
