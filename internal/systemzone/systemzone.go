// Package systemzone is the time zone the system's own logs are written in.
package systemzone

import (
	"os"
	"sync"
	"time"
)

// Location is the zone that the system's daemons write local times in. It's
// time.Local unless TZ gives witr one of its own.
var Location = sync.OnceValue(func() *time.Location {
	if _, set := os.LookupEnv("TZ"); !set {
		return time.Local
	}
	data, err := os.ReadFile("/etc/localtime")
	if err != nil {
		return time.Local
	}
	loc, err := time.LoadLocationFromTZData("system", data)
	if err != nil {
		return time.Local
	}
	return loc
})

// Parse reads a time that a system's log gives without its zone. The time is
// in witr's own.
func Parse(layout, value string) (time.Time, error) {
	t, err := time.ParseInLocation(layout, value, Location())
	return t.Local(), err
}
