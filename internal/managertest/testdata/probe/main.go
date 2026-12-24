// Probe is the program the tests in internal/managertest have service
// managers and container runtimes run. It does what its flags say, then waits
// to be stopped; it ends by itself after a while, so nothing a failed test
// leaves behind stays.
package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const lifetime = 10 * time.Minute

var (
	pidFile   = flag.String("pidfile", "", "write the process's PID to this file")
	hold      = flag.String("hold", "", "keep this file open, creating it")
	listen    = flag.String("listen", "", "listen on this TCP address")
	run       = flag.Bool("run", false, "start the arguments as a command")
	daemonize = flag.Bool("daemonize", false, "go to the background, as a daemon of its own does")
	service   = flag.String("service", "", "run as this Windows service")
	failUntil = flag.String("fail-until", "", "exit 1 until this file has 7 lines, adding one each time")
)

func main() {
	flag.Parse()
	switch {
	case *daemonize:
		detach()
	case *service != "":
		runService(*service)
	default:
		work()
		wait()
	}
}

// work does everything the flags ask for that comes before waiting.
func work() {
	if *failUntil != "" {
		tries, _ := os.ReadFile(*failUntil)
		if len(tries) < 7 {
			check(os.WriteFile(*failUntil, append(tries, '\n'), 0o644))
			os.Exit(1)
		}
	}
	if *hold != "" {
		check(os.MkdirAll(filepath.Dir(*hold), 0o755))
		f, err := os.OpenFile(*hold, os.O_CREATE|os.O_RDWR, 0o644)
		check(err)
		held = append(held, f)
	}
	if *listen != "" {
		l, err := net.Listen("tcp", *listen)
		check(err)
		held = append(held, l)
	}
	if *run {
		cmd := exec.Command(flag.Arg(0), flag.Args()[1:]...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		check(cmd.Start())
	}
	if *pidFile != "" {
		writePID(*pidFile)
	}
}

// held keeps what the process holds open from being collected.
var held []any

// writePID writes the file whole: a reader never sees it empty.
func writePID(path string) {
	tmp := path + ".tmp"
	check(os.WriteFile(tmp, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644))
	check(os.Rename(tmp, path))
}

func wait() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case <-stop:
	case <-time.After(lifetime):
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "probe:", err)
		os.Exit(1)
	}
}
