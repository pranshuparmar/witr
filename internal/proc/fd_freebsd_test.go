package proc

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A sockstat that fails, as one that hangs does in the end, isn't asked again
// for the next process.
func TestFailedSockstatIsAskedOnce(t *testing.T) {
	asked := filepath.Join(t.TempDir(), "asked")
	fakeTool(t, "sockstat", "#!/bin/sh\necho >>'"+asked+"'\nexit 1\n")
	reset := func() { openPortsCache, openPortsCacheErr, openPortsCacheTime = nil, nil, time.Time{} }
	reset()
	t.Cleanup(reset)
	count := func() int {
		text, err := os.ReadFile(asked)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(text), "\n")
	}
	if got := socketsForPID(os.Getpid()); got != nil {
		t.Fatalf("sockets without a sockstat: %v", got)
	}
	once := count() // it's tried with fewer and fewer options
	socketsForPID(os.Getpid())
	if got := count(); got != once {
		t.Errorf("sockstat ran %d times for two processes, %d for one", got, once)
	}
	if SocketsUnread(0) == nil {
		t.Error("nothing says that the sockets are missing")
	}
	fakeTool(t, "sockstat", fakeSockstat)
	openPortsCacheTime = time.Now().Add(-time.Hour)
	if got := socketsForPID(812); len(got) != 1 || SocketsUnread(0) != nil {
		t.Errorf("once it answers again: %v, %v", got, SocketsUnread(0))
	}
}

// Where only a jail's sockets couldn't be read, its processes lack theirs and
// the others don't.
func TestUnreadSocketsOfAJail(t *testing.T) {
	old := openPortsCacheErr
	t.Cleanup(func() { openPortsCacheErr = old })
	self := os.Getpid()
	jid, ok := kernelJID(self)
	if !ok {
		t.Fatal("no JID for this process")
	}
	why := errors.New("no answer within 10s")
	openPortsCacheErr = &JailSocketsError{Jails: []string{strconv.Itoa(jid + 1)}, Err: why}
	if err := SocketsUnread(self); err != nil {
		t.Errorf("another jail's: %v", err)
	}
	if err := SocketsUnread(0); err == nil || !strings.Contains(err.Error(), "jail "+strconv.Itoa(jid+1)+": "+why.Error()) {
		t.Errorf("for all processes: %v", err)
	}
	openPortsCacheErr = &JailSocketsError{Jails: []string{"9999", strconv.Itoa(jid)}, Err: why}
	if err := SocketsUnread(self); !errors.Is(err, why) {
		t.Errorf("its own jail's: %v", err)
	}
}
