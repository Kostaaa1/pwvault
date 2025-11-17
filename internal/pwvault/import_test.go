package pwvault_test

import "testing"

type record struct {
	name     string
	url      string
	username string
	password string
	note     string
}

func TestDetectColumns(t *testing.T) {
	// inputColumns := map[string]struct {
	// 	headers  []string
	// 	values   []string
	// 	expected record
	// }{
	// 	"Google Password Manager": {
	// 		headers:  []string{"name", "url", "username", "password", "note"},
	// 		values:   []string{"name", "url", "username", "password", "note"},
	// 		expected: []string{"name", "url", "username", "password", "note"},
	// 	},
	// 	"Apple Passwords": {"Title", "URL", "Username", "Password", "Notes", "OTPAuth"},
	// 	"1Password":       {"title", "website", "username", "password", "notes", "otp"},
	// 	"Bitwarden":       {"folder", "favorite", "type", "name", "notes", "fields", "reprompt", "login_uri", "login_username", "login_password", "login_totp"},
	// 	"LastPass":        {"url", "username", "password", "extra", "name", "grouping", "fav"},
	// 	"KeePass":         {"Group", "Title", "UserName", "Password", "URL", "Notes"},
	// }
}
