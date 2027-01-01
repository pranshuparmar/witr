// Package systemzone is the time zone the system's own logs are written in.
package systemzone

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"sync"
	"time"
)

// Location is the zone that the system's daemons write local times in. It's
// time.Local unless TZ gives witr one of its own.
var Location = sync.OnceValue(func() *time.Location {
	if _, set := os.LookupEnv("TZ"); !set {
		return time.Local
	}
	return zoneOf("/etc/localtime")
})

// zoneOf is the zone that file sets for a Unix system, which is UTC without
// it. Windows has its own way, and none for TZ to change.
func zoneOf(file string) *time.Location {
	if runtime.GOOS == "windows" {
		return time.Local
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return time.UTC
	}
	loc, err := time.LoadLocationFromTZData("system", data)
	if err != nil {
		return time.Local
	}
	return loc
}

// Parse reads a time that a system's log gives without its zone. The time is
// in witr's own.
func Parse(layout, value string) (time.Time, error) {
	t, err := time.ParseInLocation(layout, value, Location())
	return t.Local(), err
}
