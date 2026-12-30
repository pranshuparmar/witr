//go:build linux

package source

import (
	"path"
	"testing"
)

func TestUnitPattern(t *testing.T) {
	for _, tt := range []struct {
		name, unit string
		want       bool
	}{
		{"nginx", "nginx.service", true},
		{"NGINX", "nginx.service", true},
		{"networkmanager", "NetworkManager.service", true},
		{"redis", "redis-server.service", true},
		{"php8.3-fpm", "php8.3-fpm.service", true},
		{"getty@", "getty@.service", true},
		{"nginx.service", "nginx.service", true},
		{"nginx", "ssh.service", false},
		{"*", "ssh.service", true}, // only what matches the name itself is used
		{"[a", "ssh.service", false},
	} {
		if got, err := path.Match("*"+unitPattern(tt.name)+"*", tt.unit); err != nil || got != tt.want {
			t.Errorf("%s matches %s: %v, %v, want %v", unitPattern(tt.name), tt.unit, got, err, tt.want)
		}
	}
}
