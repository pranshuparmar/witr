package app

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/pranshuparmar/witr/pkg/model"
)

// --port completes each listening port once, with what holds it; a list keeps
// what was typed before its last comma.
func TestPortCompletions(t *testing.T) {
	ports := []model.OpenPort{
		{PID: 20, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 20, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 21, Port: 8080, Protocol: "TCP", State: "LISTEN"},
		{PID: 30, Port: 53, Protocol: "UDP", State: "OPEN"},
		{Port: 22, Protocol: "TCP", State: "LISTEN"},
		{PID: 40, Port: 51000, Protocol: "TCP", State: "ESTABLISHED", RemotePort: 443},
		{PID: 50, Port: 8443, Protocol: "UDP", State: "OPEN", RemotePort: 443},
	}
	if got, want := portCompletions(ports, "", ""), []string{"22\towner not visible", "53\tpid 30", "8080\tpid 20, 21"}; !slices.Equal(got, want) {
		t.Errorf("all: %q, want %q", got, want)
	}
	if got, want := portCompletions(ports, "53,", "80"), []string{"53,8080\tpid 20, 21"}; !slices.Equal(got, want) {
		t.Errorf("after a comma: %q, want %q", got, want)
	}
}

func TestSplitListValue(t *testing.T) {
	for in, want := range map[string][2]string{"": {"", ""}, "12": {"", "12"}, "1,2": {"1,", "2"}, "1,": {"1,", ""}} {
		if done, typing := splitListValue(in); done != want[0] || typing != want[1] {
			t.Errorf("splitListValue(%q) = %q, %q; want %q", in, done, typing, want)
		}
	}
}

// PowerShell ends a word at a comma, so a list being continued comes as a new
// argument after it; the list's flag completes it, on either command.
func TestListAfterComma(t *testing.T) {
	root, all := rootCmd, allCmd
	cases := []struct {
		cmd        *cobra.Command
		raw        []string
		toComplete string
		flag       string // whose completion is used; "" for none
	}{
		{root, []string{"witr", "__complete", "--pid", "4,", ""}, "", "pid"},
		{root, []string{"witr", "__complete", "-p", "4,", ""}, "", "pid"},
		{root, []string{"witr", "__complete", "-sp4,", ""}, "", "pid"},
		{root, []string{"witr", "__complete", "--pid=4,", ""}, "", "pid"},
		{root, []string{"witr", "__completeNoDesc", "--pid", "4,", ""}, "", "pid"},
		{root, []string{"witr", "__complete", "--port", "80,443,", ""}, "", "port"},
		{all, []string{"witr", "__complete", "all", "--parent", "1,", ""}, "", "parent"},
		{root, []string{"witr", "__complete", "--pid", "4", ""}, "", ""},
		{root, []string{"witr", "__complete", "nginx,", ""}, "", ""},
		{root, []string{"witr", "__complete", "--pid", "4,", "ng"}, "ng", ""},
		{root, []string{"witr", "__complete", "--container", "a,", ""}, "", ""},
		{root, []string{"witr", "__complete", ""}, "", ""},
		{root, []string{"witr"}, "", ""},
	}
	for _, c := range cases {
		got := listAfterComma(c.cmd, c.raw, c.toComplete)
		want, _ := c.cmd.GetFlagCompletionFunc(c.flag)
		if (got == nil) != (want == nil) || (got != nil && reflect.ValueOf(got).Pointer() != reflect.ValueOf(want).Pointer()) {
			t.Errorf("%q: got completion %v, want %q's", c.raw, got != nil, c.flag)
		}
	}
}

// A positional word gets what cobra gives a command without a completion of its
// own: no file names for the first word, where subcommands are offered.
func TestArgsDirective(t *testing.T) {
	root := &cobra.Command{Use: "witr", Run: func(*cobra.Command, []string) {}}
	root.Flags().Bool("exact", false, "")
	root.PersistentFlags().Bool("no-color", false, "")
	sub := &cobra.Command{Use: "all", Run: func(*cobra.Command, []string) {}}
	root.AddCommand(sub)
	if d := argsDirective(root, nil); d != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("first word: %v, want no file names", d)
	}
	if d := argsDirective(root, []string{"nginx"}); d != cobra.ShellCompDirectiveDefault {
		t.Errorf("second word: %v, want the default", d)
	}
	if d := argsDirective(sub, nil); d != cobra.ShellCompDirectiveDefault {
		t.Errorf("subcommand's first word: %v, want the default", d)
	}
	_ = root.PersistentFlags().Set("no-color", "true")
	if d := argsDirective(root, nil); d != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("after a persistent flag: %v, want no file names", d)
	}
	_ = root.Flags().Set("exact", "true")
	if d := argsDirective(root, nil); d != cobra.ShellCompDirectiveDefault {
		t.Errorf("after a local flag: %v, want the default", d)
	}
}

// `witr completion powershell` escapes a list's trailing comma before the
// script's request; the line it hooks must still be in cobra's script.
func TestPowerShellKeepsComma(t *testing.T) {
	ps, _, err := rootCmd.Find([]string{"completion", "powershell"})
	if err != nil {
		t.Fatal(err)
	}
	defer ps.SetOut(nil)
	defer func() { _ = ps.Flags().Set("no-descriptions", "false") }()
	for _, noDesc := range []string{"false", "true"} {
		var script bytes.Buffer
		ps.SetOut(&script)
		if err := ps.Flags().Set("no-descriptions", noDesc); err != nil {
			t.Fatal(err)
		}
		if err := ps.RunE(ps, nil); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(script.String(), psRequest) {
			t.Fatalf("no-descriptions=%s: cobra's PowerShell script lacks %q", noDesc, psRequest)
		}
		if n := strings.Count(script.String(), "'`,'"); n != 1 {
			t.Errorf("no-descriptions=%s: the script escapes a trailing comma %d times, want once", noDesc, n)
		}
	}
}

// `witr completion bash` compares and inserts a list's values with plain
// commas; every line it replaces must still be in cobra's script.
func TestBashKeepsComma(t *testing.T) {
	bash, _, err := rootCmd.Find([]string{"completion", "bash"})
	if err != nil {
		t.Fatal(err)
	}
	defer bash.SetOut(nil)
	defer func() { _ = bash.Flags().Set("no-descriptions", "false") }()
	for _, noDesc := range []string{"false", "true"} {
		var script bytes.Buffer
		bash.SetOut(&script)
		if err := bash.Flags().Set("no-descriptions", noDesc); err != nil {
			t.Fatal(err)
		}
		if err := bash.RunE(bash, nil); err != nil {
			t.Fatal(err)
		}
		var cobraScript bytes.Buffer
		if err := rootCmd.GenBashCompletionV2(&cobraScript, noDesc == "false"); err != nil {
			t.Fatal(err)
		}
		for _, l := range bashCommaLines {
			if n := strings.Count(cobraScript.String(), l.old); n != 1 {
				t.Errorf("no-descriptions=%s: cobra's bash script has %q %d times, want once", noDesc, l.old, n)
			}
			if n := strings.Count(script.String(), l.new); n != 1 {
				t.Errorf("no-descriptions=%s: witr's bash script has %q %d times, want once", noDesc, l.new, n)
			}
		}
	}
}
