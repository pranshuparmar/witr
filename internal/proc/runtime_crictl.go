package proc

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/pranshuparmar/witr/internal/sysbin"
	"github.com/pranshuparmar/witr/pkg/model"
)

func init() { registerRuntime(crictlRuntime{}) }

type crictlRuntime struct{}

func (crictlRuntime) Name() string    { return "k8s" }
func (crictlRuntime) Available() bool { return binAvailable("crictl") }

func (crictlRuntime) List() []*model.ContainerMatch {
	ms, _ := crictlList()
	return ms
}

func (crictlRuntime) listChecked() ([]*model.ContainerMatch, error) { return crictlList() }

// crictlList lists the containers crictl knows; the error is as
// ResolveContainer's.
func crictlList() ([]*model.ContainerMatch, error) {
	out, err := toolListing("crictl", "crictl", "ps", "-o", "json")
	if err != nil {
		return nil, unanswered(err)
	}

	var payload struct {
		Containers []struct {
			ID        string                 `json:"id"`
			Image     struct{ Image string } `json:"image"`
			ImageRef  string                 `json:"imageRef"`
			Metadata  struct{ Name string }  `json:"metadata"`
			Labels    map[string]string      `json:"labels"`
			State     string                 `json:"state"`
			CreatedAt string                 `json:"createdAt"`
		} `json:"containers"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		return nil, nil
	}

	var matches []*model.ContainerMatch
	for _, c := range payload.Containers {
		started, _ := time.Parse(time.RFC3339Nano, c.CreatedAt)
		matches = append(matches, &model.ContainerMatch{
			Runtime:   "k8s",
			ID:        c.ID,
			Name:      c.Metadata.Name,
			Image:     c.Image.Image,
			State:     strings.TrimPrefix(c.State, "CONTAINER_"),
			Status:    strings.TrimPrefix(c.State, "CONTAINER_"),
			StartedAt: started,
		})
	}
	fullListings.keep("k8s", matches) // crictl's own are those that are up
	return matches, nil
}

func (crictlRuntime) HostPID(id string) int {
	info, _ := crictlInspect(id)
	return info.Info.Pid
}

// Enrich populates Command, Mounts, and a more precise StartedAt by calling
// `crictl inspect` for the resolved container. Skips fields the inspect
// payload doesn't carry; partial enrichment is fine.
func (crictlRuntime) Enrich(match *model.ContainerMatch) {
	payload, ok := crictlInspect(match.ID)
	if !ok {
		return
	}
	if args := payload.Info.RuntimeSpec.Process.Args; len(args) > 0 {
		match.Command = strings.Join(args, " ")
	}
	if len(payload.Status.Mounts) > 0 {
		var parts []string
		for _, m := range payload.Status.Mounts {
			entry := m.HostPath + " → " + m.ContainerPath
			if m.Readonly {
				entry += " (ro)"
			}
			parts = append(parts, entry)
		}
		match.Mounts = strings.Join(parts, ", ")
	}
	if payload.Status.StartedAt != "" {
		if t, err := time.Parse(time.RFC3339Nano, payload.Status.StartedAt); err == nil {
			match.StartedAt = t
		}
	}
	// The kubelet starts a restarted container as a new attempt.
	match.RestartCount = payload.Status.Metadata.Attempt
}

type crictlInspectPayload struct {
	Status struct {
		Metadata struct {
			Attempt int `json:"attempt"`
		} `json:"metadata"`
		StartedAt string `json:"startedAt"`
		Mounts    []struct {
			ContainerPath string `json:"containerPath"`
			HostPath      string `json:"hostPath"`
			Readonly      bool   `json:"readonly"`
		} `json:"mounts"`
	} `json:"status"`
	Info struct {
		Pid         int `json:"pid"`
		RuntimeSpec struct {
			Process struct {
				Args []string `json:"args"`
			} `json:"process"`
		} `json:"runtimeSpec"`
	} `json:"info"`
}

func crictlInspect(id string) (crictlInspectPayload, bool) {
	var p crictlInspectPayload
	stalled := runtimeStalled("crictl")
	if stalled.Load() {
		return p, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
	defer cancel()
	out, err := runtimeOutput(sysbin.Tool(ctx, "crictl", "inspect", id))
	if err != nil {
		if ctx.Err() != nil {
			stalled.Store(true)
		}
		return p, false
	}
	if err := json.Unmarshal(out, &p); err == nil {
		return p, true
	}
	// Older crictl versions wrap the `info` field as a JSON-encoded string;
	// unwrap and try again.
	var wrapper struct {
		Status json.RawMessage `json:"status"`
		Info   string          `json:"info"`
	}
	if json.Unmarshal(out, &wrapper) != nil {
		return p, false
	}
	if len(wrapper.Status) > 0 {
		_ = json.Unmarshal(wrapper.Status, &p.Status)
	}
	if wrapper.Info != "" {
		_ = json.Unmarshal([]byte(wrapper.Info), &p.Info)
	}
	return p, true
}
