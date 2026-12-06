//go:build windows

package source

import "github.com/pranshuparmar/witr/pkg/model"

func detectLaunchd(ancestry []model.Process) *model.Source {
	return nil
}

// SocketJobSource finds socket-activated launchd jobs, which only macOS has.
func SocketJobSource(_ int) (*model.Source, string) {
	return nil, ""
}
