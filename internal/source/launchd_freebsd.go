//go:build freebsd

package source

import "github.com/pranshuparmar/witr/pkg/model"

func detectLaunchd(_ []model.Process) *model.Source {
	// FreeBSD doesn't use launchd
	return nil
}

// SocketJobSource finds socket-activated launchd jobs, which only macOS has.
func SocketJobSource(_ int) (*model.Source, string) {
	return nil, ""
}
