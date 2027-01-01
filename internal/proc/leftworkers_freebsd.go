package proc

import (
	"slices"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

// listenerHolders tells which of pids hold a listening TCP or UDP socket that
// p holds. sockstat lists every process's sockets, so none is unknown unless
// it fails. A variable for tests.
var listenerHolders = func(p model.Process, pids []int) (holders, unknown []int) {
	rows := listenerRows.Get(struct{}{}, func() []SockstatRow {
		rows, _ := Sockstat("-l", "-P", "tcp,udp")
		return rows
	})
	if len(rows) == 0 {
		return nil, pids
	}
	return sharingListener(rows, p.PID, pids), nil
}

// listenerRows keeps the list for a run, where each orphan needs it.
var listenerRows batch.Memo[struct{}, []SockstatRow]

// forkedBelow has nothing to tell: init, the only one witr knows to adopt
// orphans here, is alone in its session.
func forkedBelow(_, _ model.Process, _ []int) bool { return false }

// sharingListener is those of pids that hold a listener of rows which pid
// holds, known by its socket ID.
func sharingListener(rows []SockstatRow, pid int, pids []int) []int {
	held := make(map[string]bool)
	key := func(r SockstatRow) string {
		// Without an ID (an old sockstat), a socket can't be told from
		// another on the same port. A jail's ID has the jail before it.
		if r.ID == "" || strings.HasSuffix(r.ID, " ") || r.Foreign != "*:*" {
			return ""
		}
		return r.Proto + " " + r.ID
	}
	for _, r := range rows {
		if k := key(r); k != "" && r.PID == pid {
			held[k] = true
		}
	}
	var holders []int
	for _, r := range rows {
		if held[key(r)] && slices.Contains(pids, r.PID) && !slices.Contains(holders, r.PID) {
			holders = append(holders, r.PID)
		}
	}
	return holders
}
