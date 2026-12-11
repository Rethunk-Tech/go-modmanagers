// Package galefile holds the parts of package gale that need no SQLite driver: where Gale keeps its database and
// how a pasted sync code is read. A caller that only locates Gale's folder imports this and does not link the driver.
package galefile

import (
	"encoding/base64"
	"path/filepath"
	"regexp"
	"strings"

	safefs "github.com/Rethunk-Tech/go-safefs"
)

// AppID is the folder Gale keeps its data in below the user's data directory (Kesomannen/gale
// src-tauri/src/util/path.rs, APP_GUID and default_app_data_dir).
const AppID = "com.kesomannen.gale"

// databaseFile is Gale's database file (src-tauri/src/db/mod.rs:24).
const databaseFile = "data.sqlite3"

// HasDatabase reports <dir>/data.sqlite3 as a regular file.
func HasDatabase(dir string) bool { return safefs.IsFile(Database(dir)) }

// Database is <dir>/data.sqlite3.
func Database(dir string) string { return filepath.Join(dir, databaseFile) }

// codeID is the id Gale's server makes: six upper-case letters or digits.
var codeID = regexp.MustCompile(`^[A-Z0-9]{6}$`)

// legacyID is the id older Gale profiles have: a UUID in unpadded URL-safe base64, case-sensitive.
func legacyID(text string) bool {
	b, err := base64.RawURLEncoding.DecodeString(text)
	return err == nil && len(text) == 22 && len(b) == 16
}

// links are the prefixes Gale puts before a sync id: its "Copy link" address and its own deep link.
var links = []string{"https://gale.kesomannen.com/api/desktop/profile/sync/clone/", "gale://profile/sync/clone/"}

// CodeID is pasted text as the id Gale's server knows: a six-character code, upper-cased (people retype codes,
// and the server stores them upper-case), or an older profile's 22-character base64url UUID, unchanged. Gale's
// copied sync link and its gale:// deep link are read for the id at their end. ok is false for any other text.
func CodeID(text string) (id string, ok bool) {
	text = strings.TrimSpace(text)
	for _, prefix := range links {
		if rest, found := strings.CutPrefix(text, prefix); found {
			text = strings.TrimSuffix(rest, "/")
			break
		}
	}
	if legacyID(text) {
		return text, true
	}
	if up := strings.ToUpper(text); codeID.MatchString(up) {
		return up, true
	}
	return "", false
}
