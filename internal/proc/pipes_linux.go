//go:build linux

package proc

import (
	"os"
	"strconv"
	"strings"
)

func pipeEnds(pid int) ([]PipeEnd, error) {
	dir := "/proc/" + strconv.Itoa(pid) + "/fd"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []PipeEnd
	for _, e := range entries {
		link, err := os.Readlink(dir + "/" + e.Name())
		if err != nil || !strings.HasPrefix(link, "pipe:[") {
			continue
		}
		fd, _ := strconv.Atoi(e.Name())
		info, err := e.Info() // the link's permissions are how it is open
		if err != nil {
			continue
		}
		out = append(out, PipeEnd{fd, link, info.Mode().Perm()&0o200 != 0})
	}
	return out, nil
}
