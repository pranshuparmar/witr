//go:build linux || darwin || freebsd

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/pranshuparmar/witr/internal/app"
	"github.com/spf13/cobra/doc"
)

func main() {
	out := flag.String("out", "./docs/cli", "output directory")
	format := flag.String("format", "markdown", "markdown|man|rest")
	front := flag.Bool("frontmatter", false, "prepend simple YAML front matter to markdown")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	root := app.Root()
	root.DisableAutoGenTag = true // stable, reproducible files (no timestamp footer)
	root.InitDefaultVersionFlag() // cobra only adds -v/--version when the command runs

	switch *format {
	case "markdown":
		if *front {
			prep := func(filename string) string {
				base := filepath.Base(filename)
				name := strings.TrimSuffix(base, filepath.Ext(base))
				title := strings.ReplaceAll(name, "_", " ")
				return fmt.Sprintf("---\ntitle: %q\nslug: %q\ndescription: \"CLI reference for %s\"\n---\n\n", title, name, title)
			}
			link := func(name string) string { return strings.ToLower(name) }
			if err := doc.GenMarkdownTreeCustom(root, *out, prep, link); err != nil {
				log.Fatal(err)
			}
		} else {
			if err := doc.GenMarkdownTree(root, *out); err != nil {
				log.Fatal(err)
			}
		}
		for _, p := range exitPages {
			var md strings.Builder
			md.WriteString("\n### Exit codes\n\n| Code | Meaning |\n|------|---------|\n")
			for _, c := range p.codes {
				fmt.Fprintf(&md, "| %s | %s |\n", c[0], c[1])
			}
			md.WriteString("\n" + p.note + "\n")
			insertSection(filepath.Join(*out, strings.ReplaceAll(p.command, " ", "_")+".md"), "", md.String())
		}
	case "man":
		hdr := &doc.GenManHeader{Title: strings.ToUpper(root.Name()), Section: "1"}
		if err := doc.GenManTree(root, hdr, *out); err != nil {
			log.Fatal(err)
		}
		for _, p := range exitPages {
			var man strings.Builder
			man.WriteString(".SH EXIT STATUS\n")
			for _, c := range p.codes {
				fmt.Fprintf(&man, ".TP\n\\fB%s\\fP\n%s\n", c[0], c[1])
			}
			man.WriteString(".PP\n" + p.note + "\n\n\n")
			insertSection(filepath.Join(*out, strings.ReplaceAll(p.command, " ", "-")+".1"), ".SH EXAMPLE", man.String())
		}
	case "rest":
		if err := doc.GenReSTTree(root, *out); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown format: %s", *format)
	}
}

// exitCodes mirrors the exit codes in internal/app and the README's Exit codes
// table; cobra has no exit-status section of its own.
var exitCodes = [][2]string{
	{"0", "Clean: process found, no warnings (it may have notes)"},
	{"1", "Warnings: process found but has one or more warnings"},
	{"2", "Not found: no matching process, service or container, or none you may see (the message then says so)"},
	{"3", "Permission denied: insufficient privileges, or a container runtime that refuses you (retry with sudo)"},
	{"4", "Invalid input: bad arguments, or several separate programs match"},
	{"5", "Internal error: an unexpected failure occurred, or a container runtime, a network disk, or macOS's lsof, didn't answer in time"},
	{"6", "Cause unknown: process found, but what started it can't be traced (its warnings say why)"},
}

const severityNote = "With several targets, the most severe result wins. Cause unknown ranks above warnings but below every failure (2 to 5)."

// allExitCodes mirrors runAll in internal/app: witr all reports whether it
// ran, not what it found.
var allExitCodes = [][2]string{
	{"0", "Ran: every matching process explained (warnings don't change it)"},
	{"2", "Not found: the names, --pid, --port, --file or --container match no process"},
	{"3", "Permission denied: a matching process may be hidden from you, a container runtime refuses you, or the process list can't be read (retry with sudo)"},
	{"4", "Invalid input: bad arguments"},
	{"5", "Internal error: the process list couldn't be read, or a container runtime, a network disk, or macOS's lsof, didn't answer in time"},
}

const allNote = "Processes witr couldn't read are listed at the end of the output (Errors in JSON) and don't change the exit code."

// downExitCodes mirrors runDown in internal/app.
var downExitCodes = [][2]string{
	{"0", "Nothing is down"},
	{"1", "Something is down"},
	{"4", "Invalid input"},
}

const downNote = "What witr couldn't read is said at the end of the output (Notes in JSON) and doesn't change the exit code."

// exitPages are the generated pages that get an exit-status section.
var exitPages = []struct {
	command string
	codes   [][2]string
	note    string
}{
	{"witr", exitCodes, severityNote},
	{"witr all", allExitCodes, allNote},
	{"witr down", downExitCodes, downNote},
}

// insertSection adds text to a generated page just before marker, or at the
// end when marker is empty or missing.
func insertSection(path, marker, text string) {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	s := string(b)
	if i := strings.Index(s, marker); marker != "" && i >= 0 {
		s = s[:i] + text + s[i:]
	} else {
		s += text
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		log.Fatal(err)
	}
}
