package analyzer

import (
	"go/token"
	"regexp"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

var specialCharRegex = regexp.MustCompile(`[^\w\s.,:]`)

func checkRules(pass *analysis.Pass, msg string, pos token.Pos) {

	if err := checkEnglish(msg); err != "" {
		pass.Reportf(pos, "%s", err)
		return
	}

	if err := checkSensitive(msg); err != "" {
		pass.Reportf(pos, "%s", err)
		return
	}

	if err := checkSpecialChars(msg); err != "" {
		pass.Reportf(pos, "%s", err)
		return
	}

	if err := checkLowercase(msg); err != "" {
		pass.Reportf(pos, "%s", err)
		return
	}
}

func checkLowercase(msg string) string {
	if len(msg) == 0 {
		return ""
	}
	if unicode.IsUpper(rune(msg[0])) {
		return "log message must start with lowercase letter"
	}
	return ""
}

func checkEnglish(msg string) string {
	for _, r := range msg {
		if r > unicode.MaxASCII {
			return "log message must contain only English characters"
		}
	}
	return ""
}

func checkSpecialChars(msg string) string {
	if specialCharRegex.MatchString(msg) {
		return "log message contains forbidden special characters or emoji"
	}
	return ""
}

func checkSensitive(msg string) string {
	if containsSensitiveData(msg) {
		return "log message may contain sensitive data"
	}
	return ""
}
