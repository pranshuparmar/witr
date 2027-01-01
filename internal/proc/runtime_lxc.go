package proc

import (
	"context"
	"strconv"
	"strings"

	"github.com/pranshuparmar/witr/internal/batch"
	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

func init() { registerRuntime(lxcRuntime{}) }

type lxcRuntime struct{}

func (lxcRuntime) Name() string    { return "lxc" }
func (lxcRuntime) Available() bool { return binAvailable("lxc-ls") }

// List uses lxc-ls's table of the containers that are up: name, state and
// addresses (lxc-ls has no JSON output). Image and PID aren't part of the
// listing — PID is filled in lazily via HostPID, image is left empty since
// classic LXC doesn't track image metadata after create.
func (lxcRuntime) List() []*model.ContainerMatch {
	ms, _ := lxcRuntime{}.listChecked()
	return ms
}

// listChecked is List with ResolveContainer's error.
func (lxcRuntime) listChecked() ([]*model.ContainerMatch, error) {
	all, err := lxcListAll()
	up, _ := instancesByState(all)
	return up, err
}

// listStopped is lxc-ls's containers that aren't up.
func (lxcRuntime) listStopped() ([]*model.ContainerMatch, error) {
	all, err := lxcListAll()
	_, stopped := instancesByState(all)
	return stopped, err
}

// lxcListAll is every container lxc-ls lists, whatever its state.
func lxcListAll() ([]*model.ContainerMatch, error) {
	out, err := toolListing("lxc-ls", "lxc-ls", "--fancy", "--fancy-format", "NAME,STATE,IPV4,IPV6")
	if err != nil {
		return nil, unanswered(err)
	}
	all := parseLXCList(out)
	fullListings.keep("lxc", all)
	return all, nil
}

func (lxcRuntime) HostPID(id string) int {
	ctx, cancel := context.WithTimeout(batch.Context(), runtimeQueryTimeout)
	defer cancel()
	out, err := runtimeOutput(sysbin.Tool(ctx, "lxc-info", "-n", id, "-p", "-H"))
	if err != nil {
		return 0
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return pid
}

// parseLXCList reads lxc-ls's table: a header naming the columns, then a row
// per container with each value left-aligned under its column's name. A
// value may hold spaces (several addresses are joined with ", "), so a row is
// cut where the header's columns start, not at spaces; "-" is no value.
func parseLXCList(out []byte) []*model.ContainerMatch {
	var columns []lxcColumn
	var matches []*model.ContainerMatch
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, " \r")
		if line == "" {
			continue
		}
		if columns == nil {
			columns = lxcColumns(line)
			continue
		}
		e := map[string]string{}
		for i, c := range columns {
			end := len(line)
			if i+1 < len(columns) {
				end = min(columns[i+1].start, end)
			}
			if c.start < end {
				if v := strings.TrimSpace(line[c.start:end]); v != "-" {
					e[c.name] = v
				}
			}
		}
		if e["NAME"] == "" {
			continue
		}
		state := strings.ToLower(e["STATE"])
		networks := ""
		switch {
		case e["IPV4"] != "" && e["IPV6"] != "":
			networks = e["IPV4"] + ", " + e["IPV6"]
		case e["IPV4"] != "":
			networks = e["IPV4"]
		case e["IPV6"] != "":
			networks = e["IPV6"]
		}
		matches = append(matches, &model.ContainerMatch{
			Runtime:  "lxc",
			ID:       e["NAME"],
			Name:     e["NAME"],
			State:    state,
			Status:   e["STATE"],
			Networks: networks,
		})
	}
	return matches
}

// lxcColumn is one column of lxc-ls's table: its name, and where in a line
// its values start.
type lxcColumn struct {
	name  string
	start int
}

// lxcColumns reads the columns of lxc-ls's header line.
func lxcColumns(header string) []lxcColumn {
	var columns []lxcColumn
	for i := 0; i < len(header); i++ {
		if header[i] != ' ' && (i == 0 || header[i-1] == ' ') {
			name, _, _ := strings.Cut(header[i:], " ")
			columns = append(columns, lxcColumn{name, i})
		}
	}
	return columns
}
