package source

import (
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestWithInit(t *testing.T) {
	initProc := model.Process{PID: 1, Command: "init"}
	child := model.Process{PID: 10, PPID: 1, Command: "cron"}
	tests := []struct {
		name  string
		chain []model.Process
		added bool
	}{
		{"PID 1 hidden", []model.Process{child}, true},
		{"PID 1 hidden, below its child", []model.Process{child, {PID: 11, PPID: 10}}, true},
		{"PID 1 there", []model.Process{initProc, child}, false},
		{"PID 1 itself", []model.Process{initProc}, false},
		{"another parent hidden", []model.Process{{PID: 11, PPID: 10}}, false},
		{"nothing", nil, false},
	}
	for _, tt := range tests {
		got := withInit(tt.chain)
		if want := len(tt.chain); tt.added && (len(got) != want+1 || got[0].PID != 1 || got[1].PID != tt.chain[0].PID) || !tt.added && len(got) != want {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
}
