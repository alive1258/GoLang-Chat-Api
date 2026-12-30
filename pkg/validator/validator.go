package validator

import (
	"regexp"
	"strings"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)
var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func Username(s string) bool { return usernameRe.MatchString(s) }
func Email(s string) bool    { return emailRe.MatchString(s) }
func Password(s string) bool { return len(s) >= 6 }
func NotEmpty(s string) bool { return strings.TrimSpace(s) != "" }