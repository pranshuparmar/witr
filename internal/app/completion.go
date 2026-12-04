package app

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/pranshuparmar/witr/internal/output"
	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

// registerTargetCompletions offers running PIDs for the PID flags and
// listening ports for --port, instead of the shell's file names.
func registerTargetCompletions(cmd *cobra.Command, pidFlags ...string) {
	for _, name := range pidFlags {
		_ = cmd.RegisterFlagCompletionFunc(name, completePIDs)
	}
	_ = cmd.RegisterFlagCompletionFunc("port", completePorts)
	cmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if complete := listAfterComma(cmd, os.Args, toComplete); complete != nil {
			return complete(cmd, args, "")
		}
		return nil, argsDirective(cmd, args)
	}
}

// argsDirective is what cobra answers for a positional word when the command
// has no completion of its own: where it offers subcommand names (the first
// word, before any of the command's own flags), no file names; elsewhere the
// shell's default.
func argsDirective(cmd *cobra.Command, args []string) cobra.ShellCompDirective {
	if len(args) > 0 || !cmd.HasAvailableSubCommands() {
		return cobra.ShellCompDirectiveDefault
	}
	if !cmd.Root().TraverseChildren {
		local := cmd.LocalNonPersistentFlags()
		changed := false
		cmd.NonInheritedFlags().VisitAll(func(f *pflag.Flag) {
			changed = changed || (f.Changed && local.Lookup(f.Name) != nil)
		})
		if changed {
			return cobra.ShellCompDirectiveDefault
		}
	}
	return cobra.ShellCompDirectiveNoFileComp
}

// listAfterComma finds the comma list a completion continues when PowerShell
// split it: PowerShell ends a word at a comma, so `--pid 4,<Tab>` asks for a
// new argument after "--pid 4,", which would get file names. The flag's own
// completion then offers the next values alone, which PowerShell inserts after
// the comma. It returns nil when the word before isn't a list ending in a comma.
func listAfterComma(cmd *cobra.Command, raw []string, toComplete string) cobra.CompletionFunc {
	i := slices.IndexFunc(raw, func(a string) bool {
		return a == cobra.ShellCompRequestCmd || a == cobra.ShellCompNoDescRequestCmd
	})
	if toComplete != "" || i < 0 || len(raw) < i+3 {
		return nil
	}
	words := expandShortFlags(raw[i+1:len(raw)-1], shortFlagArity(cmd))
	value := words[len(words)-1]
	if !strings.HasSuffix(value, ",") {
		return nil
	}
	var f *pflag.Flag
	if name, _, ok := strings.Cut(value, "="); ok && strings.HasPrefix(name, "--") {
		f = cmd.Flags().Lookup(name[2:])
	} else if len(words) >= 2 {
		prev := words[len(words)-2]
		if name, ok := strings.CutPrefix(prev, "--"); ok {
			f = cmd.Flags().Lookup(name)
		} else if sh, ok := strings.CutPrefix(prev, "-"); ok && len(sh) == 1 {
			f = cmd.Flags().ShorthandLookup(sh)
		}
	}
	if f == nil {
		return nil
	}
	complete, _ := cmd.GetFlagCompletionFunc(f.Name)
	return complete
}

// completePIDs offers the running processes' PIDs, each described by its
// command.
func completePIDs(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	done, prefix := splitListValue(toComplete)
	procs, _ := procpkg.ListProcessSnapshot()
	var out []string
	for _, p := range procs {
		pid := strconv.Itoa(p.PID)
		if p.PID > 0 && strings.HasPrefix(pid, prefix) {
			out = append(out, done+pid+"\t"+output.SanitizeTerminalLine(p.Command))
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

// completePorts offers the ports something listens on, each described by
// what holds it.
func completePorts(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	done, prefix := splitListValue(toComplete)
	ports, _ := procpkg.ListOpenPorts()
	return portCompletions(ports, done, prefix), cobra.ShellCompDirectiveNoFileComp
}

// portCompletions lists each listening port once, in order, described by its
// holders' PIDs.
func portCompletions(ports []model.OpenPort, done, prefix string) []string {
	holders := map[int][]string{}
	var order []int
	for _, p := range ports {
		s := model.Socket{Port: p.Port, State: p.State, RemotePort: p.RemotePort}
		port := strconv.Itoa(p.Port)
		if !s.Listening() || !strings.HasPrefix(port, prefix) {
			continue
		}
		if _, ok := holders[p.Port]; !ok {
			order = append(order, p.Port)
			holders[p.Port] = nil
		}
		if pid := strconv.Itoa(p.PID); p.PID > 0 && !slices.Contains(holders[p.Port], pid) {
			holders[p.Port] = append(holders[p.Port], pid)
		}
	}
	slices.Sort(order)
	out := make([]string, len(order))
	for i, port := range order {
		desc := "owner not visible"
		if pids := holders[port]; len(pids) > 0 {
			desc = "pid " + strings.Join(pids, ", ")
		}
		out[i] = done + strconv.Itoa(port) + "\t" + desc
	}
	return out
}

// splitListValue splits a comma-separated flag value being completed into the
// values already given (with their trailing comma) and the one being typed.
func splitListValue(s string) (done, typing string) {
	i := strings.LastIndex(s, ",")
	return s[:i+1], s[i+1:]
}

// psRequest starts the line of cobra's PowerShell script that builds the
// completion request from the command line typed so far.
const psRequest = `    $RequestComp="$Program __complete`

// keepListCompletion makes the bash and PowerShell scripts of `witr
// completion` continue a comma list (`--pid 4,<TAB>`). The zsh and fish
// scripts go out as cobra writes them, but through the command's output like
// the others: cobra's own commands write to the stdout it found before
// Execute wrapped it, so a write that failed would go unseen (exit 4, not 5).
func keepListCompletion(root *cobra.Command) {
	patchCompletionScript(root, "powershell", func(c *cobra.Command, w io.Writer, desc bool) error {
		if desc {
			return c.GenPowerShellCompletionWithDesc(w)
		}
		return c.GenPowerShellCompletion(w)
	}, withTrailingComma)
	patchCompletionScript(root, "bash", func(c *cobra.Command, w io.Writer, desc bool) error {
		return c.GenBashCompletionV2(w, desc)
	}, withPlainCommas)
	patchCompletionScript(root, "zsh", func(c *cobra.Command, w io.Writer, desc bool) error {
		if desc {
			return c.GenZshCompletion(w)
		}
		return c.GenZshCompletionNoDesc(w)
	}, unchanged)
	patchCompletionScript(root, "fish", func(c *cobra.Command, w io.Writer, desc bool) error {
		return c.GenFishCompletion(w, desc)
	}, unchanged)
}

func unchanged(script string) string { return script }

// patchCompletionScript makes `witr completion <shell>` print cobra's script
// for that shell as patch changes it, to the command's output.
func patchCompletionScript(root *cobra.Command, shell string, gen func(*cobra.Command, io.Writer, bool) error, patch func(string) string) {
	c, _, err := root.Find([]string{"completion", shell})
	if err != nil || c.Name() != shell {
		return
	}
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		noDesc, _ := cmd.Flags().GetBool("no-descriptions")
		var script bytes.Buffer
		if err := gen(cmd.Root(), &script, !noDesc); err != nil {
			return err
		}
		_, err := io.WriteString(cmd.OutOrStdout(), patch(script.String()))
		return err
	}
}

// withTrailingComma escapes a trailing comma in the arguments before the
// PowerShell script's completion request is built. The script runs the command
// line through Invoke-Expression, where `--pid 4,` is an unfinished array, so
// witr would get "4" and no sign of the list. Escaped, witr gets "4," and a
// new word, which listAfterComma continues.
func withTrailingComma(script string) string {
	escape := "    if (\"$Arguments\" -like '*,') { $Arguments = $Arguments.Substring(0, $Arguments.Length - 1) + '`,' }\n"
	return strings.Replace(script, psRequest, escape+psRequest, 1)
}

// bashCommaLines are the lines of cobra's bash script that compare a value,
// quoted with printf %q, with the word typed so far, and insert the values
// left. Bash quotes a comma ("4\,12"), so a list being typed ("4,") matched
// none of its values. The replacements compare and insert commas plain, which
// is safe: a comma is special only inside braces, and %q quotes those.
var bashCommaLines = []struct{ old, new string }{
	{
		`        [[ $comp == "$cur"* ]] || continue`,
		`        [[ ${comp//\\,/,} == "${cur//\\,/,}"* ]] || continue`,
	},
	{
		`        COMPREPLY[0]=$(printf "%q" "${COMPREPLY[0]%%$tab*}")`,
		`        COMPREPLY[0]=$(printf "%q" "${COMPREPLY[0]%%$tab*}"); COMPREPLY[0]=${COMPREPLY[0]//\\,/,}`,
	},
	{
		`            COMPREPLY[0]=$(printf "%q" "${COMPREPLY[0]}")`,
		`            COMPREPLY[0]=$(printf "%q" "${COMPREPLY[0]}"); COMPREPLY[0]=${COMPREPLY[0]//\\,/,}`,
	},
	{
		`        IFS=$'\n' read -ra COMPREPLY -d '' < <(printf "%q\n" "${COMPREPLY[@]}")`,
		`        IFS=$'\n' read -ra COMPREPLY -d '' < <(printf "%q\n" "${COMPREPLY[@]}"); COMPREPLY=("${COMPREPLY[@]//\\,/,}")`,
	},
}

// withPlainCommas makes cobra's bash script match and insert values of a
// comma list.
func withPlainCommas(script string) string {
	for _, l := range bashCommaLines {
		script = strings.Replace(script, l.old, l.new, 1)
	}
	return script
}
