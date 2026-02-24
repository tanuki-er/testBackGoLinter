package analyzer

import "strings"

// sensitiveWords — базовый список ключевых слов,
// которые могут указывать на потенциально чувствительные данные.
var sensitiveWords = []string{
	"password",
	"passwd",
	"pwd",
	"token",
	"secret",
	"apikey",
	"api_key",
	"auth",
	"authorization",
	"creditcard",
	"card_number",
	"cvv",
	"ssn",
}

// containsSensitiveData проверяет,
// содержит ли сообщение потенциально чувствительные данные.
func containsSensitiveData(msg string) bool {
	lower := strings.ToLower(msg)

	for _, word := range sensitiveWords {
		if strings.Contains(lower, word) {
			return true
		}
	}

	return false
}
