//go:build linux

package proc

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
)

func socketsForPID(pid int) []string {
	inodes, _ := socketInodes(pid)
	return inodes
}

// SocketInodes are the inodes of the sockets pid holds, each once; none when
// its descriptors can't be read.
func SocketInodes(pid int) []string { return socketsForPID(pid) }

// socketInodes is socketsForPID with the reason when pid's descriptors can't
// be read. A run reads them once: each worker of a server is asked for what it
// shares with every other one.
func socketInodes(pid int) ([]string, error) {
	h := heldSockets.Get(pid, func() socketsHeld {
		inodes, err := readSocketInodes(pid)
		return socketsHeld{inodes, err}
	})
	return h.inodes, h.err
}

type socketsHeld struct {
	inodes []string
	err    error
}

var heldSockets batch.Memo[int, socketsHeld]

func readSocketInodes(pid int) ([]string, error) {
	var inodes []string
	seen := make(map[string]bool)
	fdPath := "/proc/" + strconv.Itoa(pid) + "/fd"

	entries, err := os.ReadDir(fdPath)
	if err != nil {
		return nil, err
	}

	for _, e := range entries {
		link, err := os.Readlink(filepath.Join(fdPath, e.Name()))
		if err != nil {
			continue
		}

		if strings.HasPrefix(link, "socket:[") {
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if !seen[inode] {
				seen[inode] = true
				inodes = append(inodes, inode)
			}
		}
	}

	return inodes, nil
}
