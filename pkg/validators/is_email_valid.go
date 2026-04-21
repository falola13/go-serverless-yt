package validators

import "regexp"

// Use backticks (`) for the raw string to avoid escaping issues
var rxEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})$`)

func IsEmailValid(email string) bool {
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	return rxEmail.MatchString(email)
}
