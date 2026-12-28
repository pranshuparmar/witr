//go:build linux || darwin || freebsd

package target

import (
	"maps"
	"slices"
	"testing"
	"time"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
)

// What reads witr's output is its pipeline, not a service the same script
// started, even one that writes to the same pipe.
func TestPipeline(t *testing.T) {
	const runner, shell, witr = 10, 20, 30
	type process struct {
		pipeUser
		after time.Duration
	}
	r := func(fd int, id string) procpkg.PipeEnd { return procpkg.PipeEnd{FD: fd, ID: id} }
	w := func(fd int, id string) procpkg.PipeEnd { return procpkg.PipeEnd{FD: fd, ID: id, Write: true} }
	proc := func(parent int, after time.Duration, pipes ...procpkg.PipeEnd) process {
		return process{pipeUser{parent: parent, pipes: pipes}, after}
	}
	closed := func(parent int, after time.Duration) process {
		return process{pipeUser{parent: parent, closed: true}, after}
	}
	tests := []struct {
		name      string
		procs     map[int]process
		launchers []int
		want      []int
	}{
		{"no pipe", map[int]process{witr: proc(shell, 0), 40: closed(shell, 0), 41: proc(shell, 0, r(0, "a"))}, nil, nil},
		{"witr | tee | grep", map[int]process{
			witr: proc(shell, 0, w(1, "a")), 40: proc(shell, 0, r(0, "a"), w(1, "b")), 41: proc(shell, 0, r(0, "b")),
			42: proc(shell, 0, w(1, "a")), 43: proc(shell, 0, r(0, "c")),
		}, nil, []int{40, 41}},
		{"witr 2>&1 >file | tee >(grep)", map[int]process{
			witr: proc(shell, 0, w(2, "a")), 40: proc(shell, 0, r(0, "a"), w(63, "b")), 41: proc(shell, 0, r(0, "b")),
		}, nil, []int{40, 41}},
		{"grep <(witr), whose shell has the pipe open too", map[int]process{
			shell: proc(1, 0, r(63, "a")), witr: proc(shell, 0, w(1, "a")), 40: proc(shell, 0, r(63, "a")), 41: proc(shell, 0),
		}, nil, []int{40}},
		{"sudo witr | sudo tee, with terminals of their own", map[int]process{
			25: proc(shell, 0, w(1, "a")), witr: proc(25, time.Second), 40: closed(shell, 0), 41: proc(40, time.Second),
		}, []int{25}, []int{40, 41}},
		{"witr | sudo tee, and services sudo runs", map[int]process{
			witr: proc(shell, 0, w(1, "a")), 40: closed(shell, 10*time.Millisecond),
			41: closed(shell, -time.Second), 42: closed(shell, time.Minute), 43: closed(1, 0),
		}, nil, []int{40}},
		{"witr | sudo tee | cat | grep, and what else the script runs", map[int]process{
			shell: proc(1, -time.Second, r(0, "in")), witr: proc(shell, 0, r(0, "in"), w(1, "a")), 40: closed(shell, 10*time.Millisecond),
			41: proc(shell, 20*time.Millisecond, r(0, "b"), w(1, "c")), 42: proc(shell, 30*time.Millisecond, r(0, "c")),
			43: proc(shell, 40*time.Millisecond, r(0, "in")), // reads the script's own input
			44: proc(shell, 40*time.Millisecond, r(0, "d")), 45: proc(1, 0, w(1, "d")),
			46: proc(shell, time.Minute, r(0, "e")), 47: proc(1, 0, r(0, "e")),
		}, nil, []int{40, 41, 42}},
		{"witr | grep, and a reader of a pipe nobody is seen to write to", map[int]process{
			witr: proc(shell, 0, w(1, "a")), 40: proc(shell, 0, r(0, "a")), 41: proc(shell, 0, r(0, "b")),
		}, nil, []int{40}},
		{"su alice -c witr | tee, run by root", map[int]process{
			25: closed(shell, 0), witr: proc(25, time.Second, w(1, "a")), 40: closed(shell, 0), 41: closed(shell, -time.Second),
		}, []int{25}, []int{40}},
		{"a runner that reads the script's output, and started services", map[int]process{
			runner: proc(1, -time.Hour, r(9, "a"), w(8, "b")), shell: proc(runner, 0, w(1, "a")), witr: proc(shell, 0, w(1, "a")),
			40: proc(runner, 0, r(0, "b")), 41: closed(runner, 0), 42: closed(shell, 0),
		}, []int{shell}, nil},
	}
	for _, tt := range tests {
		launchers := map[int]bool{witr: true}
		for _, pid := range tt.launchers {
			launchers[pid] = true
		}
		procs := map[int]pipeUser{}
		for pid, p := range tt.procs {
			procs[pid] = p.pipeUser
		}
		started := func(pid int) time.Time {
			return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC).Add(tt.procs[pid].after)
		}
		if got := slices.Sorted(maps.Keys(pipeline(witr, launchers, procs, started))); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
