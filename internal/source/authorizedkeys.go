package source

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/internal/safefile"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

const authorizedKeysMax = 1 << 20

// homeOf is a user's home folder. A variable for tests, which must not read
// the keys of whoever runs them.
var homeOf = func(name string) string {
	u, err := sysbin.LookupUser(name)
	if err != nil {
		return ""
	}
	return u.HomeDir
}

// keyComment is the comment of user's authorized key with this fingerprint,
// in the files sshd looks in by default. It is whatever the user wrote
// there, most often the user and the machine the key was made on.
func keyComment(user, fingerprint string) string {
	dir := filepath.Join(homeOf(user), ".ssh")
	if !filepath.IsAbs(dir) || !mayLook(dir) {
		return ""
	}
	// Not through a link, which could lead root into another user's folder.
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return ""
	}
	for _, name := range []string{"authorized_keys", "authorized_keys2"} {
		file := filepath.Join(dir, name)
		if !mayLook(file) {
			continue
		}
		data, err := safefile.Read(file, authorizedKeysMax)
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(data)) {
			if comment, ok := matchKeyLine(line, fingerprint); ok {
				return clip(comment)
			}
		}
	}
	return ""
}

// matchKeyLine returns the comment of an authorized_keys line that holds the
// key with this fingerprint: "[options] type key [comment]".
func matchKeyLine(line, fingerprint string) (comment string, ok bool) {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "#") {
		return "", false
	}
	// The options may hold blanks between quotes, so the key is the first
	// field that is one, of the type the field before it names.
	typ := ""
	for rest := line; rest != ""; {
		field := rest
		if i := strings.IndexAny(rest, " \t"); i >= 0 {
			field = rest[:i]
		}
		rest = strings.TrimLeft(rest[len(field):], " \t")
		if typ != "" && keyFingerprint(typ, field, fingerprint) {
			return strings.TrimSpace(rest), true
		}
		typ = field
	}
	return "", false
}

// keyFingerprint reports whether blob is a key of type typ with this
// fingerprint.
func keyFingerprint(typ, blob, fingerprint string) bool {
	if len(blob) < 16 || !strings.HasPrefix(blob, "AAAA") {
		return false
	}
	key, err := base64.StdEncoding.DecodeString(blob)
	if err != nil || len(key) < 4 {
		return false
	}
	if n := binary.BigEndian.Uint32(key); uint64(n) > uint64(len(key)-4) || string(key[4:4+n]) != typ {
		return false
	}
	hash, want, _ := strings.Cut(fingerprint, ":")
	switch hash {
	case "SHA256":
		sum := sha256.Sum256(key)
		return base64.RawStdEncoding.EncodeToString(sum[:]) == want
	case "MD5":
		sum := md5.Sum(key)
		return hex.EncodeToString(sum[:]) == strings.ReplaceAll(want, ":", "")
	}
	return false
}
