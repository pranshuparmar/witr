//go:build freebsd

package proc

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/pkg/model"
)

func TestParseSockstatJSON(t *testing.T) {
	out := []byte(`{"__version": "1", "sockstat": {"socket": [
{"user":"root","command":"sshd-session","pid":13831,"fd":7,"proto":"tcp4", "local": {"address":"10.0.2.15","port":22}, "foreign": {"address":"10.0.2.2","port":54583},"id":"1923","conn-state":"ESTABLISHED"},
{"user":"root","command":"sshd","pid":2883,"fd":6,"proto":"tcp6", "local": {"address":"*","port":22}, "foreign": {"address":"*","port":0},"id":"1","conn-state":"LISTEN"},
{"user":"u","command":"witre2e two","pid":40,"fd":3,"proto":"tcp4", "local": {"address":"127.0.0.1","port":18096}, "foreign": {"address":"127.0.0.1","port":18097},"id":"77","conn-state":"CLOSE_WAIT"},
{"user":"root","command":"syslogd","pid":2504,"fd":6,"proto":"udp6", "local": {"address":"::1","port":514}, "foreign": {"address":"*","port":0},"id":"5","conn-state":"??"}]}}`)
	rows, err := parseSockstatJSON(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []SockstatRow{
		{PID: 13831, Command: "sshd-session", Proto: "tcp4", Local: "10.0.2.15:22", Foreign: "10.0.2.2:54583", ID: "1923", State: "ESTABLISHED"},
		{PID: 2883, Command: "sshd", Proto: "tcp6", Local: "*:22", Foreign: "*:*", ID: "1", State: "LISTEN"},
		{PID: 40, Command: "witre2e two", Proto: "tcp4", Local: "127.0.0.1:18096", Foreign: "127.0.0.1:18097", ID: "77", State: "CLOSE_WAIT"},
		{PID: 2504, Command: "syslogd", Proto: "udp6", Local: "[::1]:514", Foreign: "*:*", ID: "5"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("parseSockstatJSON =\n%+v\nwant\n%+v", rows, want)
	}
}

func TestParseSockstatText(t *testing.T) {
	// FreeBSD 13/14 text with -s -i; a command with a blank; a socket with
	// no owner.
	out := `USER     COMMAND    PID   FD PROTO  LOCAL ADDRESS         FOREIGN ADDRESS       ID CONN STATE
www      nginx      812   6  tcp4   *:80                  *:*                    3 LISTEN
u        witre2e tw 40    3  tcp4   127.0.0.1:18096       127.0.0.1:18097       77 CLOSE_WAIT
root     syslogd    2504  6  udp4   *:514                 *:*                    5 ??
?        ?          ?     ?  tcp4   10.0.0.5:80           10.0.0.9:51000        81 TIME_WAIT
`
	rows := parseSockstatText(out)
	want := []SockstatRow{
		{PID: 812, Command: "nginx", Proto: "tcp4", Local: "*:80", Foreign: "*:*", ID: "3", State: "LISTEN"},
		{PID: 40, Command: "witre2e tw", Proto: "tcp4", Local: "127.0.0.1:18096", Foreign: "127.0.0.1:18097", ID: "77", State: "CLOSE_WAIT"},
		{PID: 2504, Command: "syslogd", Proto: "udp4", Local: "*:514", Foreign: "*:*", ID: "5"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("parseSockstatText =\n%+v\nwant\n%+v", rows, want)
	}
	// -w: a long IPv6 foreign address keeps its own column.
	wide := parseSockstatText("USER     COMMAND    PID   FD  PROTO  LOCAL ADDRESS                                   FOREIGN ADDRESS                                 ID   CONN STATE\n" +
		"u        ssh        900   3   tcp6   [2001:db8:85a3::8a2e:370:7334]:51000           [2001:db8:85a3::8a2e:370:7335]:22              1923 ESTABLISHED\n")
	if len(wide) != 1 || wide[0].ID != "1923" || wide[0].State != "ESTABLISHED" || wide[0].Foreign != "[2001:db8:85a3::8a2e:370:7335]:22" {
		t.Errorf("wide text = %+v", wide)
	}
	// Without -s and -i (old sockstat): no ID, no state.
	old := parseSockstatText("USER COMMAND PID FD PROTO LOCAL ADDRESS FOREIGN ADDRESS\nwww nginx 812 6 tcp4 *:80 *:*\n")
	if len(old) != 1 || old[0].ID != "" || old[0].State != "" || old[0].PID != 812 {
		t.Errorf("old text = %+v", old)
	}
}

// The text sockstat witr reads first, with -w, which keeps a long foreign
// address out of the ID column: this sockstat takes it, and witr reads it.
func TestSockstatWideText(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	out, err := exec.Command("sockstat", "-w", "-s", "-i", "-46", "-P", "tcp", "-p", port).Output()
	if err != nil {
		t.Fatalf("sockstat -w -s -i: %v", err)
	}
	for _, r := range parseSockstatText(string(out)) {
		if r.PID == os.Getpid() && r.Local == "127.0.0.1:"+port {
			if r.State != "LISTEN" || r.ID == "" {
				t.Errorf("own listener: %+v, want LISTEN with an ID", r)
			}
			return
		}
	}
	t.Errorf("own listener on %s not in:\n%s", port, out)
}

// B10 in the FreeBSD regression: a CLOSE_WAIT socket is CLOSE_WAIT, not
// guessed to be ESTABLISHED.
func TestSockstatStateKept(t *testing.T) {
	sockets := map[string]model.Socket{}
	addSockstatRow(SockstatRow{PID: 40, Proto: "tcp4", Local: "127.0.0.1:18096", Foreign: "127.0.0.1:18097", State: "CLOSE_WAIT"}, sockets)
	addSockstatRow(SockstatRow{PID: 41, Proto: "tcp4", Local: "*:18080", Foreign: "*:*"}, sockets)
	for _, s := range sockets {
		if s.Port == 18096 && s.State != "CLOSE_WAIT" || s.Port == 18080 && s.State != "LISTEN" {
			t.Errorf("socket %+v", s)
		}
	}
}

// A DNS server's TCP and UDP sockets on one address and port are two
// sockets, not one.
func TestSockstatTCPAndUDPOnOnePort(t *testing.T) {
	sockets := map[string]model.Socket{}
	addSockstatRow(SockstatRow{PID: 53, Proto: "udp4", Local: "127.0.0.1:53", Foreign: "*:*"}, sockets)
	addSockstatRow(SockstatRow{PID: 53, Proto: "tcp4", Local: "127.0.0.1:53", Foreign: "*:*"}, sockets)
	var got []string
	for _, s := range sockets {
		got = append(got, s.Protocol+" "+s.State)
		if extractPID(s.Inode) != 53 {
			t.Errorf("socket %+v: PID %d", s, extractPID(s.Inode))
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"TCP LISTEN", "UDP OPEN"}) {
		t.Errorf("sockets = %q, want TCP LISTEN and UDP OPEN", got)
	}
}

func TestListOpenPortsOrder(t *testing.T) {
	a, err := ListOpenPorts()
	if err != nil {
		t.Skip("sockstat:", err)
	}
	for i := 1; i < len(a); i++ {
		if a[i-1].PID > a[i].PID {
			t.Fatalf("ListOpenPorts isn't ordered by PID: %d before %d", a[i-1].PID, a[i].PID)
		}
	}
}

func TestParseVnetJails(t *testing.T) {
	out := "jid=1 vnet=inherit\njid=3 vnet=new\njid=4 vnet=1\njid=5\n"
	if got := parseVnetJails(out); !slices.Equal(got, []string{"3", "4"}) {
		t.Errorf("parseVnetJails = %v, want [3 4]", got)
	}
}

// Socket IDs count per network stack: a VNET jail's are kept apart from the
// host's.
func TestInJailStack(t *testing.T) {
	rows := inJailStack("3", []SockstatRow{{PID: 9, ID: "77"}, {PID: 10}})
	if rows[0].ID != "jail 3 77" || rows[1].ID != "jail 3 " {
		t.Errorf("inJailStack = %+v", rows)
	}
	if !rows[0].Jailed || !rows[1].Jailed {
		t.Errorf("inJailStack doesn't mark the jail's own sockets: %+v", rows)
	}
}

// A jail whose sockets can't be listed is reported beside every other list's
// rows, unless it stopped meanwhile.
func TestSockstatJailFails(t *testing.T) {
	oldRows, oldJails, oldUID := sockstatRows, vnetJails, geteuid
	t.Cleanup(func() { sockstatRows, vnetJails, geteuid = oldRows, oldJails, oldUID })
	geteuid = func() int { return 0 }
	broken := errors.New("no answer within 10s")
	sockstatRows = func(args []string) ([]SockstatRow, error) {
		switch {
		case args[0] != "-j":
			return []SockstatRow{{PID: 1, ID: "5"}}, nil
		case args[1] == "3":
			return []SockstatRow{{PID: 3, ID: "5"}}, nil
		}
		return nil, broken
	}
	asked := 0
	vnetJails = func() []string {
		if asked++; asked == 1 {
			return []string{"3", "4", "7"}
		}
		return []string{"3", "7"} // 4 has stopped
	}
	rows, err := Sockstat("-l")
	if len(rows) != 2 || rows[0].PID != 1 || rows[1].PID != 3 || !rows[1].Jailed {
		t.Errorf("rows = %+v, want the host's and jail 3's", rows)
	}
	var jails *JailSocketsError
	if !errors.As(err, &jails) || !slices.Equal(jails.Jails, []string{"7"}) || !errors.Is(err, broken) {
		t.Errorf("err = %v, want jail 7's", err)
	}
	asked = 0
	if ports, err := ListOpenPorts(); err != nil {
		t.Errorf("ListOpenPorts = %v, %v: one jail takes nothing from the rest", ports, err)
	}
	geteuid = func() int { return 1001 }
	if rows, err := Sockstat("-l"); len(rows) != 1 || err != nil {
		t.Errorf("without root: %+v, %v, want the host's alone", rows, err)
	}
}

// A sockstat without JSON (FreeBSD 13 and 14) is asked for it once; one that
// changes, or no longer takes what it took, still gets an answer.
func TestSockstatFormRemembered(t *testing.T) {
	old := sockstatTook.Load()
	t.Cleanup(func() { sockstatTook.Store(old) })
	sockstatTook.Store(nil)
	asked := filepath.Join(t.TempDir(), "asked")
	text := func(refused string) string {
		return "#!/bin/sh\necho \"$1\" >>'" + asked + "'\ncase \"$1\" in " + refused + ") exit 1;; esac\n" +
			"echo 'USER COMMAND PID FD PROTO LOCAL ADDRESS FOREIGN ADDRESS ID STATE'\necho 'root sshd 42 3 tcp4 *:22 *:* ff LISTEN'\n"
	}
	launches := func() string {
		rows, err := sockstatRows([]string{"-46"})
		if err != nil || len(rows) != 1 || rows[0].PID != 42 {
			t.Fatalf("%+v, %v", rows, err)
		}
		data, _ := os.ReadFile(asked)
		_ = os.Remove(asked)
		return strings.Join(strings.Fields(string(data)), " ")
	}
	fakeTool(t, "sockstat", text("--libxo=json"))
	if got := launches(); got != "--libxo=json -w" {
		t.Errorf("first asked with %s", got)
	}
	if got := launches(); got != "-w" {
		t.Errorf("then asked with %s", got)
	}
	batch.Expire() // another question to witr mcp
	if got := launches(); got != "--libxo=json -w" {
		t.Errorf("for a new question asked with %s", got)
	}
	fakeTool(t, "sockstat", text("--libxo=json|-w"))
	if got := launches(); got != "-w -s" {
		t.Errorf("one that refuses -w asked with %s", got)
	}
}
