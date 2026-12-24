package app

import (
	"reflect"
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
	"github.com/spf13/cobra"
)

func tgt(tp model.TargetType, v string) model.Target { return model.Target{Type: tp, Value: v} }

// collectTargetsInOrder is the order-preserving CLI target parser. It duplicates
// some of cobra's flag semantics (it reads raw argv to keep the user's typed
// order), so these cases pin that behavior down before any future refactor.
func TestCollectTargetsInOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		rawArgs    []string
		positional []string
		valueFlags []string // non-target flags that consume the next token
		want       []model.Target
	}{
		{
			name:       "single name",
			rawArgs:    []string{"nginx"},
			positional: []string{"nginx"},
			want:       []model.Target{tgt(model.TargetName, "nginx")},
		},
		{
			name:    "pid long flag, space form",
			rawArgs: []string{"--pid", "1234"},
			want:    []model.Target{tgt(model.TargetPID, "1234")},
		},
		{
			name:    "pid short flag",
			rawArgs: []string{"-p", "1234"},
			want:    []model.Target{tgt(model.TargetPID, "1234")},
		},
		{
			name:    "equals form",
			rawArgs: []string{"--port=8080"},
			want:    []model.Target{tgt(model.TargetPort, "8080")},
		},
		{
			name:    "comma split, space form",
			rawArgs: []string{"--port", "80,443"},
			want:    []model.Target{tgt(model.TargetPort, "80"), tgt(model.TargetPort, "443")},
		},
		{
			// A blank item is kept, for Validate to reject.
			name:    "comma split, equals form, blanks trimmed",
			rawArgs: []string{"--pid=1, ,2"},
			want:    []model.Target{tgt(model.TargetPID, "1"), tgt(model.TargetPID, ""), tgt(model.TargetPID, "2")},
		},
		{
			name:       "interleaved order preserved",
			rawArgs:    []string{"nginx", "--pid", "1234", "node"},
			positional: []string{"nginx", "node"},
			want: []model.Target{
				tgt(model.TargetName, "nginx"),
				tgt(model.TargetPID, "1234"),
				tgt(model.TargetName, "node"),
			},
		},
		{
			name:       "boolean flags skipped",
			rawArgs:    []string{"--json", "nginx", "--verbose", "-x"},
			positional: []string{"nginx"},
			want:       []model.Target{tgt(model.TargetName, "nginx")},
		},
		{
			name:       "mixed flag types",
			rawArgs:    []string{"--port", "8080", "redis", "-f", "/tmp/x", "-c", "web"},
			positional: []string{"redis"},
			want: []model.Target{
				tgt(model.TargetPort, "8080"),
				tgt(model.TargetName, "redis"),
				tgt(model.TargetFile, "/tmp/x"),
				tgt(model.TargetContainer, "web"),
			},
		},
		{
			name:       "remaining positionals appended",
			rawArgs:    []string{},
			positional: []string{"a", "b"},
			want:       []model.Target{tgt(model.TargetName, "a"), tgt(model.TargetName, "b")},
		},
		{
			// Regression for the latent argv bug: a space-form string-valued
			// flag must consume its value, or that value steals a positional
			// slot and corrupts the interleaved target order. Fails without the
			// flag-arity fix (would yield alpha, beta, pid:5).
			name:       "value-flag value not mistaken for a target",
			rawArgs:    []string{"alpha", "--config", "nginx", "--pid", "5", "beta"},
			positional: []string{"alpha", "beta"},
			valueFlags: []string{"--config"},
			want: []model.Target{
				tgt(model.TargetName, "alpha"),
				tgt(model.TargetPID, "5"),
				tgt(model.TargetName, "beta"),
			},
		},
		{
			name:       "value-flag in equals form needs no lookahead",
			rawArgs:    []string{"--config=app.yml", "nginx"},
			positional: []string{"nginx"},
			valueFlags: []string{"--config"},
			want:       []model.Target{tgt(model.TargetName, "nginx")},
		},
		{
			name:       "short value-flag, space form",
			rawArgs:    []string{"-C", "app.yml", "redis"},
			positional: []string{"redis"},
			valueFlags: []string{"-C"},
			want:       []model.Target{tgt(model.TargetName, "redis")},
		},
		{
			name:    "target flag without a value yields no target",
			rawArgs: []string{"--pid"},
			want:    nil,
		},
		{
			name:    "empty value via equals is an empty target",
			rawArgs: []string{"--port="},
			want:    []model.Target{tgt(model.TargetPort, "")},
		},
		{
			// "--" ends option parsing: following tokens are positional names even
			// when they look like flags.
			name:       "double dash ends option parsing",
			rawArgs:    []string{"--", "nginx"},
			positional: []string{"nginx"},
			want:       []model.Target{tgt(model.TargetName, "nginx")},
		},
		{
			name:       "double dash forces flaglike tokens to names",
			rawArgs:    []string{"--", "--pid", "5"},
			positional: []string{"--pid", "5"},
			want:       []model.Target{tgt(model.TargetName, "--pid"), tgt(model.TargetName, "5")},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			takesValue := func(a string) bool {
				for _, f := range tc.valueFlags {
					if a == f {
						return true
					}
				}
				return false
			}
			got := collectTargetsInOrder(tc.rawArgs, tc.positional, takesValue)
			if len(got) == 0 && len(tc.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("collectTargetsInOrder(%v, %v)\n got: %v\nwant: %v", tc.rawArgs, tc.positional, got, tc.want)
			}
		})
	}
}

func TestTargetLabel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   model.Target
		want string
	}{
		{tgt(model.TargetPID, "1234"), "pid: 1234"},
		{tgt(model.TargetPort, "80"), "port: 80"},
		{tgt(model.TargetFile, "/x"), "file: /x"},
		{tgt(model.TargetContainer, "c"), "container: c"},
		{tgt(model.TargetName, "n"), "name: n"},
	}
	for _, c := range cases {
		if got := targetLabel(c.in); got != c.want {
			t.Errorf("targetLabel(%+v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestJSONErrorEntry(t *testing.T) {
	t.Parallel()

	s := jsonErrorEntry(tgt(model.TargetPort, "8080"), "boom")
	for _, want := range []string{`"Error"`, "boom", "8080", "port"} {
		if !strings.Contains(s, want) {
			t.Errorf("jsonErrorEntry missing %q in:\n%s", want, s)
		}
	}
}

// flagCmd defines the same target and short flags as witr's root command.
func flagCmd() *cobra.Command {
	cmd := &cobra.Command{}
	for _, f := range [][2]string{{"pid", "p"}, {"port", "o"}, {"container", "c"}} {
		cmd.Flags().StringSliceP(f[0], f[1], nil, "")
	}
	addPathsFlag(cmd.Flags(), "file", "f", "")
	for _, f := range [][2]string{{"short", "s"}, {"tree", "t"}, {"exact", "x"}, {"interactive", "i"}} {
		cmd.Flags().BoolP(f[0], f[1], false, "")
	}
	return cmd
}

func TestExpandShortFlags(t *testing.T) {
	t.Parallel()

	arity := shortFlagArity(flagCmd())
	cases := []struct {
		in, want []string
	}{
		{[]string{"-sp", "1"}, []string{"-s", "-p", "1"}},
		{[]string{"-p1"}, []string{"-p", "1"}},
		{[]string{"-p=1"}, []string{"-p", "1"}},
		{[]string{"-sxp1", "nginx"}, []string{"-s", "-x", "-p", "1", "nginx"}},
		{[]string{"-sq"}, []string{"-s", "-q"}},
		{[]string{"-s", "--pid=1"}, []string{"-s", "--pid=1"}},
		{[]string{"--", "-sp"}, []string{"--", "-sp"}},
	}
	for _, c := range cases {
		if got := expandShortFlags(c.in, arity); !reflect.DeepEqual(got, c.want) {
			t.Errorf("expandShortFlags(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestOrderedTargets(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw  []string
		want []model.Target
	}{
		{[]string{"nginx", "-p1", "-o=80"}, []model.Target{tgt(model.TargetName, "nginx"), tgt(model.TargetPID, "1"), tgt(model.TargetPort, "80")}},
		{[]string{"-sp", "1", "nginx"}, []model.Target{tgt(model.TargetPID, "1"), tgt(model.TargetName, "nginx")}},
		{[]string{"-xc", "web", "-p", "2,3"}, []model.Target{tgt(model.TargetContainer, "web"), tgt(model.TargetPID, "2"), tgt(model.TargetPID, "3")}},
		// A file value is one path, as given: commas, quotes, spaces and
		// non-ASCII characters are part of the name.
		{[]string{"--file", "/tmp/witr a,b.dat", "-p", "1,2"}, []model.Target{tgt(model.TargetFile, "/tmp/witr a,b.dat"), tgt(model.TargetPID, "1"), tgt(model.TargetPID, "2")}},
		{[]string{"-f", `/tmp/witr q"x.dat`}, []model.Target{tgt(model.TargetFile, `/tmp/witr q"x.dat`)}},
		{[]string{`--file="/tmp/quoted,csv"`}, []model.Target{tgt(model.TargetFile, `"/tmp/quoted,csv"`)}},
		{[]string{"-f/tmp/ünï,1.dat", "-f", " /tmp/lead space"}, []model.Target{tgt(model.TargetFile, "/tmp/ünï,1.dat"), tgt(model.TargetFile, " /tmp/lead space")}},
		{[]string{"-sf", "/tmp/a,b", "nginx"}, []model.Target{tgt(model.TargetFile, "/tmp/a,b"), tgt(model.TargetName, "nginx")}},
		// "" as typed is one empty value, kept for Validate to refuse.
		{[]string{"--pid", `""`, "--port", "22"}, []model.Target{tgt(model.TargetPID, ""), tgt(model.TargetPort, "22")}},
	}
	for _, c := range cases {
		cmd := flagCmd()
		if err := cmd.ParseFlags(c.raw); err != nil {
			t.Fatalf("ParseFlags(%q): %v", c.raw, err)
		}
		if got := orderedTargets(cmd, c.raw, cmd.Flags().Args()); !reflect.DeepEqual(got, c.want) {
			t.Errorf("orderedTargets(%q) = %v, want %v", c.raw, got, c.want)
		}
	}
}

// When the raw walk disagrees with cobra, cobra's parsed targets are used.
func TestOrderedTargetsFallsBackToParsed(t *testing.T) {
	t.Parallel()

	cmd := flagCmd()
	if err := cmd.ParseFlags([]string{"-p", "1", "nginx"}); err != nil {
		t.Fatal(err)
	}
	want := []model.Target{tgt(model.TargetName, "nginx"), tgt(model.TargetPID, "1")}
	if got := orderedTargets(cmd, nil, cmd.Flags().Args()); !reflect.DeepEqual(got, want) {
		t.Errorf("orderedTargets with unreadable raw args = %v, want %v", got, want)
	}
}
