// Package wording gives the server the sentences of the app in all its
// languages, for the mails and notices it writes to people. They are messages
// of the web app (apps/web/messages); scripts/generate-server-wording.mjs copies
// the ones the server uses into words/.
package wording

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// English is used where a language is unknown or a translation is missing.
const English = "en"

//go:embed words/*.json
var files embed.FS

var languages = load()

// Key names a message. Spell it out in the call: the generator finds the keys
// by reading Say("…") and Key("…") in the code.
type Key string

// Words are the app's sentences in one language.
type Words struct {
	language string
	messages map[Key]string
}

func load() map[string]map[Key]string {
	entries, err := files.ReadDir("words")
	if err != nil {
		panic(fmt.Sprintf("read the server's words: %v", err))
	}
	result := make(map[string]map[Key]string, len(entries))
	for _, entry := range entries {
		content, err := files.ReadFile("words/" + entry.Name())
		if err != nil {
			panic(fmt.Sprintf("read %s: %v", entry.Name(), err))
		}
		var messages map[Key]string
		if err := json.Unmarshal(content, &messages); err != nil {
			panic(fmt.Sprintf("read %s: %v", entry.Name(), err))
		}
		result[strings.TrimSuffix(entry.Name(), ".json")] = messages
	}
	return result
}

// In returns the words of a language, English when PostMovo does not speak it.
func In(language string) Words {
	messages, spoken := languages[language]
	if !spoken {
		language, messages = English, languages[English]
	}
	return Words{language: language, messages: messages}
}

// Language is the tag of these words, as HTML's lang takes it.
func (w Words) Language() string { return w.language }

// RightToLeft reports whether the language is written that way.
func (w Words) RightToLeft() bool { return w.language == "ar" }

// Say returns a message with its {names} filled in from name and value pairs.
func (w Words) Say(key Key, pairs ...string) string {
	message, translated := w.messages[key]
	if !translated {
		message = languages[English][key]
	}
	for index := 0; index+1 < len(pairs); index += 2 {
		pairs[index] = "{" + pairs[index] + "}"
	}
	return strings.NewReplacer(pairs...).Replace(message)
}

// Time writes a moment so that no reader takes the day for the month.
func (w Words) Time(moment time.Time) string {
	if w.language == English {
		return moment.UTC().Format("January 2, 2006 at 15:04 UTC")
	}
	return moment.UTC().Format("2006-01-02 15:04 UTC")
}

// Date writes the moment's day, in the time zone it carries, so that no reader
// takes the day for the month.
func (w Words) Date(moment time.Time) string {
	if w.language == English {
		return moment.Format("January 2, 2006")
	}
	return moment.Format(time.DateOnly)
}

// List joins names the way the language separates them.
func (w Words) List(names []string) string {
	switch w.language {
	case "ja", "zh", "zh-TW":
		return strings.Join(names, "、")
	case "ar":
		return strings.Join(names, "، ")
	}
	return strings.Join(names, ", ")
}
