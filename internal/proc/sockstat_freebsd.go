//go:build freebsd

package proc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
)

// SockstatRow is one row of sockstat: one descriptor of one socket.
// Processes that share a socket (a master and its workers) each have a row
// with the same ID.
type SockstatRow struct {
	PID     int
	Command string
	Proto   string // tcp4, tcp6, udp4, udp6, tcp46…
	Local   string // as sockstat's text prints it: "*:80", "127.0.0.1:8080", "[::1]:8080"
	Foreign string // "*:*" for none
	ID      string // the socket's inp_gencnt (sockstat -i); "" where sockstat can't show it
	State   string // the TCP state (sockstat -s); "" for UDP, or where sockstat can't show it
	Jailed  bool   // in the network of a jail with its own (VNET), not the host's
}

// JailSocketsError is Sockstat's error for jails whose sockets sockstat
// couldn't list, next to the rows it did.
type JailSocketsError struct {
	Jails []string // their JIDs
	Err   error    // why, for the first
}

func (e *JailSocketsError) Error() string {
	return fmt.Sprintf("sockstat couldn't list the sockets of jail %s: %v", strings.Join(e.Jails, ", "), e.Err)
}

func (e *JailSocketsError) Unwrap() error { return e.Err }

// Sockstat lists IPv4 and IPv6 sockets (sockstat -46 with args, such as -l,
// -P tcp or -p 80), with each socket's ID and TCP state. It reads sockstat's
// JSON where it has one (FreeBSD 15), so a command with a blank can't shift
// the columns, else its text from the newest form this sockstat takes. The
// host's list leaves out the sockets of jails with a network stack of their
// own (VNET); root reads those too, as sockstat -j <jail> attaches to it. Each
// list has its own time limit, so a slow one takes none of another's; a
// running jail whose list fails is a *JailSocketsError beside the rest.
func Sockstat(args ...string) ([]SockstatRow, error) {
	args = append([]string{"-46"}, args...)
	rows, err := sockstatRows(args)
	if err != nil || geteuid() != 0 {
		return rows, err
	}
	jails := vnetJails()
	lists, errs := make([][]SockstatRow, len(jails)), make([]error, len(jails))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, jid := range jails {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			lists[i], errs[i] = sockstatRows(append([]string{"-j", jid}, args...))
		})
	}
	wg.Wait()
	var failed *JailSocketsError
	for i, jid := range jails {
		if errs[i] == nil {
			rows = append(rows, inJailStack(jid, lists[i])...)
			continue
		}
		// A jail that stopped meanwhile has no sockets to miss.
		if slices.Contains(vnetJails(), jid) {
			if failed == nil {
				failed = &JailSocketsError{Err: errs[i]}
			}
			failed.Jails = append(failed.Jails, jid)
		}
	}
	if failed != nil {
		return rows, failed
	}
	return rows, nil
}

// geteuid is os.Geteuid; a variable for tests.
var geteuid = os.Geteuid

// VnetSocketsHidden reports whether a jail with its own network stack runs
// while witr isn't root: only root can read that jail's sockets.
func VnetSocketsHidden() bool {
	return os.Geteuid() != 0 && len(vnetJails()) > 0
}

// inJailStack marks rows read from jail jid's own network stack, whose socket
// IDs are counted apart from the host's: one is grouped only with its own.
func inJailStack(jid string, rows []SockstatRow) []SockstatRow {
	for i := range rows {
		rows[i].ID = "jail " + jid + " " + rows[i].ID
		rows[i].Jailed = true
	}
	return rows
}

// vnetJails lists the JIDs of the running jails with a network stack of
// their own (vnet=new in jls -n). A variable for tests.
var vnetJails = func() []string {
	out, err := sysbin.Command("jls", "-n", "jid", "vnet").Output()
	if err != nil {
		return nil
	}
	return parseVnetJails(string(out))
}

func parseVnetJails(out string) []string {
	var jids []string
	for line := range strings.Lines(out) {
		var jid string
		vnet := false
		for _, f := range strings.Fields(line) {
			k, v, _ := strings.Cut(f, "=")
			switch k {
			case "jid":
				jid = v
			case "vnet":
				vnet = v == "new" || v == "1"
			}
		}
		if jid != "" && vnet {
			jids = append(jids, jid)
		}
	}
	return jids
}

// sockstatForms are the options for sockstat's most telling output, the newest
// first: FreeBSD 13 and 14 have no JSON. -w keeps the columns apart: without it,
// FreeBSD 13 runs a foreign address of 22 characters or more into the ID, and
// the state is lost.
var sockstatForms = [][]string{{"--libxo=json", "-s", "-i"}, {"-w", "-s", "-i"}, {"-s", "-i"}, {"-s"}, nil}

// sockstatTook is the first of sockstatForms that this system's sockstat took,
// and when. It is tried first for a while.
var sockstatTook atomic.Pointer[sockstatForm]

type sockstatForm struct {
	index int
	at    time.Time
}

// sockstatRows runs sockstat with args, within runtimeQueryTimeout. A variable
// for tests.
var sockstatRows = func(base []string) ([]SockstatRow, error) {
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	first := 0
	if f := sockstatTook.Load(); f != nil && batch.Fresh(f.at, time.Minute) {
		first = f.index
	}
	var err error
	for i := range sockstatForms {
		form := (first + i) % len(sockstatForms)
		var out []byte
		out, err = sysbin.CommandContext(ctx, "sockstat", append(slices.Clone(sockstatForms[form]), base...)...).Output()
		if err != nil {
			continue
		}
		var rows []SockstatRow
		if form == 0 {
			if rows, err = parseSockstatJSON(out); err != nil {
				continue
			}
		} else {
			rows = parseSockstatText(string(out))
		}
		if i > 0 || first == 0 {
			sockstatTook.Store(&sockstatForm{form, time.Now()})
		}
		return rows, nil
	}
	if ctx.Err() != nil {
		err = fmt.Errorf("no answer within %v", runtimeQueryTimeout)
	}
	return nil, err
}

func parseSockstatJSON(out []byte) ([]SockstatRow, error) {
	type end struct {
		Address string `json:"address"`
		Port    int    `json:"port"`
	}
	var doc struct {
		Sockstat struct {
			Socket []struct {
				Command string `json:"command"`
				PID     int    `json:"pid"`
				Proto   string `json:"proto"`
				Local   end    `json:"local"`
				Foreign end    `json:"foreign"`
				ID      string `json:"id"`
				State   string `json:"conn-state"`
			} `json:"socket"`
		} `json:"sockstat"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, err
	}
	join := func(e end) string {
		switch {
		case e.Address == "*" && e.Port == 0:
			return "*:*"
		case strings.Contains(e.Address, ":"):
			return "[" + e.Address + "]:" + strconv.Itoa(e.Port)
		}
		return e.Address + ":" + strconv.Itoa(e.Port)
	}
	rows := make([]SockstatRow, 0, len(doc.Sockstat.Socket))
	for _, s := range doc.Sockstat.Socket {
		if s.PID <= 0 {
			continue
		}
		rows = append(rows, SockstatRow{
			PID: s.PID, Command: s.Command, Proto: s.Proto,
			Local: join(s.Local), Foreign: join(s.Foreign),
			ID: s.ID, State: tcpState(s.Proto, s.State),
		})
	}
	return rows, nil
}

// sockProto is sockstat's PROTO column, which anchors the columns around it:
// the COMMAND before it may hold blanks.
var sockProto = regexp.MustCompile(`^(tcp|udp|sctp|udplite)(4|6|46)$`)

// parseSockstatText reads sockstat's text: USER COMMAND PID FD PROTO LOCAL
// FOREIGN, then ID (-i) and the state (-s) where the header names them.
func parseSockstatText(out string) []SockstatRow {
	hasID, hasState := false, false
	var rows []SockstatRow
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "USER" {
			hasID = strings.Contains(line, " ID ")
			hasState = strings.Contains(line, "STATE")
			continue
		}
		p := -1
		for i := 3; i < len(fields); i++ {
			if sockProto.MatchString(fields[i]) {
				p = i
				break
			}
		}
		if p < 0 || p+2 >= len(fields) {
			continue
		}
		pid, err := strconv.Atoi(fields[p-2])
		if err != nil || pid <= 0 {
			continue
		}
		r := SockstatRow{
			PID: pid, Command: strings.Join(fields[1:p-2], " "), Proto: fields[p],
			Local: fields[p+1], Foreign: fields[p+2],
		}
		rest := fields[p+3:]
		if hasID && len(rest) > 0 {
			r.ID, rest = rest[0], rest[1:]
		}
		if hasState && len(rest) > 0 {
			r.State = tcpState(r.Proto, rest[0])
		}
		rows = append(rows, r)
	}
	return rows
}

// tcpState keeps a TCP socket's state; UDP has none ("??" in older text).
func tcpState(proto, state string) string {
	if !strings.HasPrefix(proto, "tcp") || state == "??" {
		return ""
	}
	return state
}
