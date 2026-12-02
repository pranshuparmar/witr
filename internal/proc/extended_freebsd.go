//go:build freebsd

package proc

import (
	"context"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

// ReadExtendedInfo reads extended process information for verbose output on FreeBSD.
// Child PID discovery is handled by the caller to avoid redundant process scans.
func ReadExtendedInfo(pid int) (model.MemoryInfo, model.IOStats, []string, int, uint64, int, error) {
	var memInfo model.MemoryInfo
	var ioStats model.IOStats
	var fileDescs []string
	var threadCount int
	var fdCount int
	var fdLimit uint64

	// 1. Get Memory info using ps
	// rss = resident set size in 1024 byte blocks
	// vsz = virtual size in 1024 byte blocks
	cmd := sysbin.Command("ps", "-o", "rss,vsz", "-p", strconv.Itoa(pid))
	out, err := cmd.Output()
	if err == nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) >= 2 {
			fields := strings.Fields(lines[1])
			if len(fields) >= 2 {
				// RSS
				if rss, err := strconv.ParseUint(fields[0], 10, 64); err == nil {
					memInfo.RSS = rss * 1024
					memInfo.RSSMB = float64(memInfo.RSS) / (1024 * 1024)
				}
				// VSZ
				if vsz, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					memInfo.VMS = vsz * 1024
					memInfo.VMSMB = float64(memInfo.VMS) / (1024 * 1024)
				}
			}
		}
	}

	// 2. Count threads using ps -H (threads) check
	// `ps -H`
	threadCmd := sysbin.Command("ps", "-H", "-p", strconv.Itoa(pid))
	if threadOut, err := threadCmd.Output(); err == nil {
		lines := strings.Split(strings.TrimSpace(string(threadOut)), "\n")
		if len(lines) > 1 {
			threadCount = len(lines) - 1
		}
	}

	// 3. Get file descriptors using lsof (best effort)
	// lsof lists one line per descriptor after its header.
	fdOut, _ := sysbin.Tool(context.Background(), "lsof", "-p", strconv.Itoa(pid)).Output()
	if count := strings.Count(string(fdOut), "\n"); count > 0 {
		fdCount = count - 1
	}

	return memInfo, ioStats, fileDescs, fdCount, fdLimit, threadCount, nil
}
