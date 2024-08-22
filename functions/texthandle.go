package functions

import "regexp"

// TextHandle checks if the input text contains only valid characters
func TextHandle(userText string) bool {
	match, _ := regexp.MatchString(`^[A-Za-z0-9 \{\}\|\~\[\]\\^_ ':;<>?=!@#",\$%&'\(\)\*\+,\-./\\n]+$`, userText)
	return match
}