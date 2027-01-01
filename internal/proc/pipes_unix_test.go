//go:build linux || darwin || freebsd

package proc

import (
	"os"
	"os/exec"
	"testing"
)

// Both ends of a pipe have one ID, and which of them is written to is told
// for every descriptor, as in "a | b 3> >(c)".
func TestPipeEnds(t *testing.T) {
	// Every program inherits the pipes that what runs the tests left open, as
	// GitHub's runner does.
	inherited := map[string]bool{}
	before, err := PipeEnds(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range before {
		inherited[e.ID] = true
	}
	pipe := func() (r, w *os.File) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		return r, w
	}
	start := func(in, out, extra *os.File) map[int]PipeEnd {
		c := exec.Command("sleep", "30")
		if in != nil {
			c.Stdin = in
		}
		if out != nil {
			c.Stdout = out
		}
		if extra != nil {
			c.ExtraFiles = []*os.File{extra}
		}
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
		ends, err := PipeEnds(c.Process.Pid)
		if err != nil {
			t.Fatal(err)
		}
		byFD := map[int]PipeEnd{}
		for _, e := range ends {
			if !inherited[e.ID] {
				byFD[e.FD] = e
			}
		}
		return byFD
	}
	r1, w1 := pipe()
	r2, w2 := pipe()
	a, b, c := start(nil, w1, nil), start(r1, nil, w2), start(r2, nil, nil)
	for _, f := range []*os.File{r1, w1, r2, w2} {
		defer f.Close()
	}
	if len(a) != 1 || len(b) != 2 || len(c) != 1 {
		t.Fatalf("a has %v, b %v, c %v", a, b, c)
	}
	if !a[1].Write || b[0].Write || !b[3].Write || c[0].Write {
		t.Errorf("the ends written to: a %v, b %v, c %v", a, b, c)
	}
	if a[1].ID == "" || a[1].ID != b[0].ID || b[3].ID != c[0].ID || a[1].ID == c[0].ID {
		t.Errorf("a %v, b %v, c %v: want a's to be b's, and b's other one c's", a, b, c)
	}
	if ends, err := PipeEnds(1 << 30); err == nil {
		t.Errorf("a process that isn't there has %v", ends)
	}
}
