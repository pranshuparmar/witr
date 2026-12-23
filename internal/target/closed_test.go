package target

import (
	"errors"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

// A port with no process on it that a closed connection still holds says so;
// any other failure, and a port with nothing on it, stay as they are.
func TestHeldByClosed(t *testing.T) {
	orig := socketState
	defer func() { socketState = orig }()
	none := NotFound("no process listening on port 80")
	const held = "no process listening on port 80; a closed connection still holds it (TIME_WAIT)"
	for _, c := range []struct {
		state string
		err   error
		want  string
	}{
		{"TIME_WAIT", none, held},
		{"FIN_WAIT_2", none, "no process listening on port 80; a closed connection still holds it (FIN_WAIT_2)"},
		{"LISTEN", none, none.Error()},
		{"CLOSE_WAIT", none, none.Error()},
		{"", none, none.Error()},
		{"TIME_WAIT", ErrSocketOwnerUnknown, ErrSocketOwnerUnknown.Error()},
	} {
		socketState = func(int) *model.SocketInfo {
			if c.state == "" {
				return nil
			}
			return &model.SocketInfo{Port: 80, State: c.state}
		}
		err := heldByClosed(80, c.err)
		if err.Error() != c.want {
			t.Errorf("%s: %q, want %q", c.state, err, c.want)
		}
		if errors.Is(c.err, ErrNotFound) != errors.Is(err, ErrNotFound) {
			t.Errorf("%s: %v no longer reads as the same kind of failure", c.state, err)
		}
	}
	if err := heldByClosed(80, nil); err != nil {
		t.Errorf("a port with a process: %v", err)
	}
}
