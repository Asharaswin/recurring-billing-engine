package helper

import (
	"encoding/json"
	"fmt"
	"os"
)

var messages map[string]map[string]string

func LoadMessages() {
	loadMessageForLang("en")
	loadMessageForLang("id")
}

func loadMessageForLang(lang string) {
	filePath := fmt.Sprintf("lang/message_%s.json", lang)
	file, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	var msgs map[string]string
	err = json.Unmarshal(file, &msgs)
	if err != nil {
		panic(err)
	}

	if messages == nil {
		messages = make(map[string]map[string]string)
	}
	messages[lang] = msgs
}

func GetMessage(lang, key string) string {
	if msgs, exists := messages[lang]; exists {
		if msg, found := msgs[key]; found {
			return msg
		}
	}
	return messages["en"][key]
}
