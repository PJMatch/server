package utils

import (
	"strings"
	"unicode"
)

const RequiredSecurityQuestionCount = 2

type SecurityQuestion struct {
	ID   string
	Text string
}

var SecurityQuestionCatalog = []SecurityQuestion{
	{ID: "first_pet", Text: "Jak miał na imię Twój pierwszy pies lub kot?"},
	{ID: "favorite_food", Text: "Jaka jest Twoja ulubiona potrawa?"},
	{ID: "childhood_friend", Text: "Jak się nazywał Twój najlepszy kolega z dzieciństwa?"},
	{ID: "favorite_city", Text: "Jakie jest Twoje ulubione miasto?"},
}

func SecurityQuestionText(id string) (string, bool) {
	for _, q := range SecurityQuestionCatalog {
		if q.ID == id {
			return q.Text, true
		}
	}
	return "", false
}

func IsKnownSecurityQuestion(id string) bool {
	_, ok := SecurityQuestionText(id)
	return ok
}

func NormalizeSecurityAnswer(answer string) string {
	answer = strings.TrimSpace(strings.ToLower(answer))
	var b strings.Builder
	prevSpace := false
	for _, r := range answer {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return b.String()
}
