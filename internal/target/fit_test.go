package target

import (
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFitOf(t *testing.T) {
	const copilot = "/Applications/Copilot.app/Contents/Resources/app/node_modules.asar.unpacked/bin/copilot-runtime"
	for _, tc := range []struct {
		query string
		c     Candidate
		want  Fit
	}{
		// The name itself.
		{"nginx", Candidate{Names: []string{"nginx"}, Cmdline: "nginx: master process"}, IsName},
		{"NGINX", Candidate{Names: []string{"nginx"}}, IsName},
		{"postgres", Candidate{Names: []string{"postgres: writer"}}, IsName},
		{"tmux", Candidate{Names: []string{"tmux: server"}}, IsName},
		{"next-server", Candidate{Names: []string{"next-server (v14.1)"}}, IsName},
		{"zsh", Candidate{Names: []string{"-zsh"}}, IsName},
		{"notepad", Candidate{Names: []string{"Notepad.exe"}}, IsName},
		{"python", Candidate{Names: []string{"python3.12"}}, IsName},
		{"python3.12", Candidate{Names: []string{"python3.12"}}, IsName},
		{"node", Candidate{Names: []string{"node-22"}}, IsName},
		{"visual studio code", Candidate{Names: []string{"Code", "Visual Studio Code"}}, IsName},
		// The script an interpreter or a shell runs.
		{"app.py", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app.py --port 80"}, IsName},
		{"app", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app.py --port 80"}, IsName},
		{"vite", Candidate{Names: []string{"node"}, Cmdline: "node /app/node_modules/vite/bin/vite.js"}, IsName},
		{"backup.sh", Candidate{Names: []string{"bash"}, Cmdline: "bash /srv/backup.sh"}, IsName},
		{"deploy", Candidate{Names: []string{"bash"}, Cmdline: "bash -euo pipefail /srv/deploy.sh -c x"}, IsName},
		{"http.server", Candidate{Names: []string{"python3"}, Cmdline: "python3 -m http.server 8000"}, IsName},
		{"http.server", Candidate{Names: []string{"python3"}, Cmdline: "python3 -mhttp.server 8000"}, IsName},
		{"worker", Candidate{Names: []string{"ruby"}, Cmdline: "ruby -rdate /srv/worker.rb"}, IsName},
		{"worker", Candidate{Names: []string{"ruby"}, Cmdline: "ruby -r date /srv/worker.rb"}, IsName},
		{"worker", Candidate{Names: []string{"perl"}, Cmdline: "perl -MStorable -I/opt/share /srv/worker.pl"}, IsName},
		{"deploy", Candidate{Names: []string{"cmd.exe"}, Cmdline: `cmd.exe /c C:\srv\deploy.bat`}, IsName},
		// A whole word of the name.
		{"code", Candidate{Names: []string{"Code Helper (Renderer)"}}, NameWord},
		{"signing", Candidate{Names: []string{"CodeSigningHelper"}}, NameWord},
		{"gpu", Candidate{Names: []string{"GPUProcess"}}, NameWord},
		{"go", Candidate{Names: []string{"go-build"}}, NameWord},
		{"fpm", Candidate{Names: []string{"php-fpm8.2"}}, NameWord},
		// Part of a word.
		{"ssh", Candidate{Names: []string{"sshd"}}, NameWord},
		{"update", Candidate{Names: []string{"softwareupdated"}}, NamePart},
		{"postgr", Candidate{Names: []string{"postgres"}}, NameStart},
		{"code", Candidate{Names: []string{"VTDecoderXPCService"}}, NamePart},
		{"ode", Candidate{Names: []string{"node"}}, NamePart},
		{"sh", Candidate{Names: []string{"crashpad_handler"}}, InsideName},
		{"go", Candidate{Names: []string{"CategoriesService"}}, InsideName},
		// Two Chinese letters are a word, two Latin ones aren't.
		{"音乐", Candidate{Names: []string{"网易云音乐"}}, NamePart},
		{"wo", Candidate{Names: []string{"kworker/0:1"}}, InsideName},
		// Part of a macOS app.
		{"visual studio code", Candidate{Names: []string{"rg"}, Path: "/Applications/Visual Studio Code.app/Contents/Resources/bin/rg", Cmdline: "rg x"}, InApp},
		{"studio", Candidate{Names: []string{"rg"}, Path: "/Applications/Visual Studio Code.app/Contents/Resources/bin/rg", Cmdline: "rg x"}, InApp},
		{"tudio", Candidate{Names: []string{"rg"}, Path: "/Applications/Visual Studio Code.app/Contents/Resources/bin/rg", Cmdline: "/Applications/Visual Studio Code.app/Contents/Resources/bin/rg"}, InCommandLine},
		// A path, or a part of one.
		{"/srv/app", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app/main.py"}, Argument},
		{"/srv/app/", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app/main.py"}, Argument},
		{"src/server.js", Candidate{Names: []string{"node"}, Cmdline: "node /srv/src/server.js"}, Argument},
		{"src/server", Candidate{Names: []string{"node"}, Cmdline: "node /srv/src/server.js"}, Argument},
		{"./server.js", Candidate{Names: []string{"node"}, Cmdline: "node server.js"}, Argument},
		{"bin/python3", Candidate{Names: []string{"python3.12"}, Cmdline: "/usr/bin/python3 -q"}, Argument},
		{`c:\srv\web`, Candidate{Names: []string{"java.exe"}, Cmdline: `java.exe -cp C:\srv\web\lib Main`}, Argument},
		{"/System/Library/CoreServices/Finder.app", Candidate{Names: []string{"Finder"}, Path: "/System/Library/CoreServices/Finder.app/Contents/MacOS/Finder"}, Argument},
		{"/app", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app/main.py"}, InCommandLine},
		{"srv/ap", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app/main.py"}, InCommandLine},
		{"/", Candidate{Names: []string{"python3"}, Cmdline: "python3 /srv/app/main.py"}, NoFit},
		{"/", Candidate{Names: []string{"logd"}, Path: "/usr/libexec/logd", Cmdline: "/usr/libexec/logd"}, NoFit}, // macOS has the path too
		// An option's value, after a space or an equals sign.
		{"checkout", Candidate{Names: []string{"envoy"}, Cmdline: "envoy --config /etc/checkout.yml"}, Argument},
		{"checkout", Candidate{Names: []string{"envoy"}, Cmdline: "envoy --config=/etc/checkout.yml"}, Argument},
		{"checkout", Candidate{Names: []string{"envoy"}, Cmdline: "envoy --config=checkout.yml"}, Argument},
		{"checkout", Candidate{Names: []string{"java"}, Cmdline: "java -Dspring.application.name=checkout-service Main"}, Argument},
		{"sandbox", Candidate{Names: []string{"Helper"}, Cmdline: "Helper --no-sandbox"}, InCommandLine},
		{"code", Candidate{Names: []string{"Helper"}, Cmdline: "Helper --enable-features=CodeCache,Fonts"}, InCommandLine},
		{"en", Candidate{Names: []string{"Helper"}, Cmdline: "Helper --lang=en-GB"}, InCommandLine},
		// A pair or a list with colons. In a longer list only whole names count.
		{"checkout", Candidate{Names: []string{"docker"}, Cmdline: "docker run checkout:1.2"}, Argument},
		{"checkout", Candidate{Names: []string{"x"}, Cmdline: "x --image=checkout-service:1.2"}, Argument},
		{"checkout", Candidate{Names: []string{"x"}, Cmdline: "x --image=team/checkout-service:1.2"}, Argument},
		{"team/checkout-service:1.2", Candidate{Names: []string{"x"}, Cmdline: "x --image=team/checkout-service:1.2"}, Argument},
		{"checkout", Candidate{Names: []string{"envoy"}, Cmdline: "envoy --upstream=checkout:8080"}, Argument},
		{"/srv/app", Candidate{Names: []string{"podman"}, Cmdline: "podman run -v /srv/app:/data web"}, Argument},
		{"checkout", Candidate{Names: []string{"java"}, Cmdline: "java -cp checkout.jar:lib/x.jar com.acme.Main"}, Argument},
		{"jackson", Candidate{Names: []string{"java"}, Cmdline: "java -cp a.jar:lib/jackson-core.jar:lib/x.jar com.acme.Main"}, InCommandLine},
		{"jackson-core", Candidate{Names: []string{"java"}, Cmdline: "java -cp a.jar:lib/jackson-core.jar:lib/x.jar com.acme.Main"}, Argument},
		{"checkout", Candidate{Names: []string{"java.exe"}, Cmdline: `java.exe -cp C:\srv\lib\x.jar;D:\srv\checkout.jar;y Main`}, Argument},
		{"d", Candidate{Names: []string{"java.exe"}, Cmdline: `java.exe -cp C:\srv\x.jar;D:\srv\y.jar Main`}, InCommandLine},
		// What is only called like an interpreter is given no code.
		{"checkout", Candidate{Names: []string{"docker"}, Cmdline: "docker run --rm --name node -e PORT=80 checkout-api"}, Argument},
		{"checkout", Candidate{Names: []string{"docker"}, Cmdline: "docker run --name sh -c 512 checkout-api"}, Argument},
		{"checkout", Candidate{Names: []string{"docker"}, Cmdline: "docker exec node -e X=1 checkout"}, Argument},
		{"checkout", Candidate{Names: []string{"rsync"}, Cmdline: "rsync -az build/node -e ssh host:/srv/checkout"}, Argument},
		{"checkout", Candidate{Names: []string{"rsync"}, Cmdline: "rsync -a dotfiles/bash -c host:/srv/checkout"}, Argument},
		{"app", Candidate{Names: []string{"docker"}, Cmdline: "docker run --rm web sh -c echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"find"}, Cmdline: "find . -exec sh -c echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"tini"}, Cmdline: "tini -- /bin/sh -c echo app"}, InCommandLine},
		// Text that isn't UTF-8.
		{"app", Candidate{Names: []string{"perl"}, Cmdline: "perl -\xff app"}, IsName},
		{"app", Candidate{Names: []string{"python"}, Cmdline: "/x/python -\xe9t\xe9 app"}, IsName},
		// An argument, a file or a folder.
		{"checkout", Candidate{Names: []string{"java"}, Cmdline: "java -jar /opt/checkout.jar"}, Argument},
		{"checkout.jar", Candidate{Names: []string{"java"}, Cmdline: "java -jar /opt/checkout.jar"}, Argument},
		{"checkout", Candidate{Names: []string{"java"}, Cmdline: "java -jar checkout-service-1.4.jar"}, Argument},
		{"tomcat", Candidate{Names: []string{"java"}, Cmdline: "java -Dcatalina.home=/opt/apache-tomcat-9.0.1 org.apache.Main"}, Argument},
		{"kafka", Candidate{Names: []string{"java"}, Cmdline: "java -Dname=kafka Main"}, Argument},
		{"8080", Candidate{Names: []string{"server"}, Cmdline: "server -p8080"}, Argument},
		{"sh", Candidate{Names: []string{"zsh"}, Cmdline: "-zsh"}, InsideName},
		{"top", Candidate{Names: []string{"nginx"}, Cmdline: "nginx -stop"}, InCommandLine},
		{"nginx", Candidate{Names: []string{"bash"}, Cmdline: "bash -s -- nginx"}, Argument}, // what the script it reads is given
		{"nginx", Candidate{Names: []string{"python3"}, Cmdline: "python3 - nginx"}, Argument},
		{"manage.py runserver", Candidate{Names: []string{"python3"}, Cmdline: "python3 manage.py runserver"}, Argument},
		{"web", Candidate{Names: []string{"conmon"}, Cmdline: "/usr/bin/conmon -c 2095 -u 2095 -n web-1"}, Container},
		{"manage.py runserver", Candidate{Names: []string{"uwsgi"}, Cmdline: "uwsgi --run /srv/manage.py runserver"}, Argument},
		{"devserver", Candidate{Names: []string{"sh"}, Cmdline: "sh -c devserver --port 3000"}, Argument},
		{"checkout", Candidate{Names: []string{"bash"}, Cmdline: "bash -lc /opt/checkout/run"}, Argument},
		{"backup", Candidate{Names: []string{"vim"}, Cmdline: "vim backup.sh"}, Argument},
		// Anywhere else.
		{"node", Candidate{Names: []string{"Helper"}, Cmdline: "Helper --type=utility --sub-type=node.mojom.NodeService"}, InCommandLine},
		{"checkout", Candidate{Names: []string{"zsh"}, Cmdline: "/bin/zsh -c for q in checkout web; do echo $q; done"}, InCommandLine},
		{"app", Candidate{Names: []string{"python3"}, Cmdline: "python3 -c import app"}, InCommandLine},
		{"app", Candidate{Names: []string{"perl"}, Cmdline: "perl -ne print app x"}, InCommandLine},
		{"app", Candidate{Names: []string{"perl"}, Cmdline: "perl -eprint app"}, InCommandLine},
		{"app", Candidate{Names: []string{"python3"}, Cmdline: "python3 -Ic import app"}, InCommandLine},
		{"app", Candidate{Names: []string{"python3"}, Cmdline: "python3 -W ignore -c import app"}, InCommandLine},
		{"app", Candidate{Names: []string{"node"}, Cmdline: "node -r ts-node -pe app x"}, InCommandLine},
		{"app", Candidate{Names: []string{"node"}, Cmdline: "node --eval=run app"}, InCommandLine},
		{"app", Candidate{Names: []string{"bash"}, Cmdline: "bash --rcfile /etc/rc -c echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"fish"}, Cmdline: "fish --command=echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"pwsh"}, Cmdline: "pwsh -NoProfile -Command echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"script"}, Cmdline: "script -q /dev/null bash -c echo app"}, InCommandLine},
		{"app", Candidate{Names: []string{"timeout"}, Cmdline: "timeout 60 python3 -c import app"}, InCommandLine},
		{"app", Candidate{Names: []string{"sudo"}, Cmdline: "sudo bash -c app --port 80"}, Argument},
		{"node", Candidate{Names: []string{"copilot-runtime"}, Path: copilot, Cmdline: copilot + " --stdio"}, InCommandLine},
		{"node", Candidate{Names: []string{"esbuild"}, Cmdline: "/app/node_modules/esbuild/bin/esbuild --service"}, InCommandLine},
		{"example", Candidate{Names: []string{"curl"}, Cmdline: "curl https://example.com/x"}, InCommandLine},
		{"redis", Candidate{Names: []string{"nginx"}, Cmdline: "nginx"}, NoFit},
		{"", Candidate{Names: []string{"nginx"}}, NoFit},
	} {
		if got := FitOf(tc.query, tc.c); got != tc.want {
			t.Errorf("FitOf(%q, %v %q) = %d (%s), want %d (%s)", tc.query, tc.c.Names, tc.c.Cmdline, got, got, tc.want, tc.want)
		}
	}
}

func TestLookupFind(t *testing.T) {
	candidates := []Candidate{
		{PID: 10, Names: []string{"sshd"}, Cmdline: "sshd: /usr/sbin/sshd -D"},
		{PID: 11, Names: []string{"ssh"}, Cmdline: "ssh host"},
		{PID: 12, Names: []string{"ssh-agent"}, Cmdline: "ssh-agent -l"},
		{PID: 13, Names: []string{"vim"}, Cmdline: "vim /etc/ssh/config"},
		{PID: 14, Names: []string{"grep"}, Cmdline: "grep ssh"},
		{PID: 15, Names: []string{"sudo"}, Cmdline: "sudo witr ssh"},
		{PID: 16, Names: []string{"bash"}, Cmdline: "bash -c 'witr ssh'"},
	}
	l := lookup{name: "ssh", candidates: candidates,
		skip: map[int]bool{15: true}, nameOnly: map[int]bool{16: true},
		pipeline: func(map[int]bool, []int) map[int]bool { return map[int]bool{14: true} }}
	found := l.find()
	if got, want := fmt.Sprint(found), fmt.Sprint([]Found{{11, IsName}, {10, NameWord}, {12, NameWord}, {13, Argument}}); got != want {
		t.Errorf("find = %s, want %s", got, want)
	}
	if got := fmt.Sprint(pidsOf(Matching(found))); got != "[11 10 12]" {
		t.Errorf("Matching = %s", got)
	}

	// The service manager is asked only when no process is called that.
	asked := 0
	l.services = func(string) []int { asked++; return []int{99, 98} }
	if l.find(); asked != 0 {
		t.Error("asked for a service although a process has the name")
	}
	l.name = "config"
	if found := l.find(); asked != 1 || !slices.Equal(found[:2], []Found{{98, IsName}, {99, IsName}}) {
		t.Errorf("service lookup: asked %d, found %v", asked, found)
	}

	// Only mentions answer nothing.
	l = lookup{name: "node", candidates: []Candidate{{PID: 20, Names: []string{"esbuild"}, Cmdline: "/app/node_modules/esbuild"}}}
	if found := l.find(); len(found) != 1 || len(Answers(found)) != 0 {
		t.Errorf("mentions: found %v, answers %v", found, Answers(found))
	}
}

// Any user can start a process with any bytes on its command line.
// Command lines are other users' text: however long one is, a lookup reads it
// about once.
func TestFitOfLongCommandLines(t *testing.T) {
	// On a busy FreeBSD machine the garbage collector's threads hold each other
	// up, and the lookups take many times as long.
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	lookUp := func(size int) time.Duration {
		at := time.Now()
		for _, part := range []string{"sh ", "sh -x ", "python -W ", "bash -o ", "pwsh ", "alpha ", "a.b/", "/a", "a:", "a."} {
			long := strings.Repeat(part, size/len(part))
			for _, query := range []string{"web", "srv/web", "alpha beta"} {
				for _, cmdline := range []string{"env " + long, "x " + long, long, "env " + long + " webs srv/webs alpha betas", "java /srv/webs" + long} {
					FitOf(query, Candidate{Names: []string{"x"}, Cmdline: cmdline})
				}
			}
		}
		return time.Since(at)
	}
	// Eight times as long takes about eight times as long, however busy the
	// machine is, not 64 times.
	short, long := lookUp(32<<10), lookUp(256<<10)
	if long > 5*time.Second && long > 30*short {
		t.Errorf("took %v, and %v for lines an eighth as long", long, short)
	}
}

func FuzzFitOf(f *testing.F) {
	for _, s := range []string{"perl -\xff app", "node --eval=\xe9", "C:\\a;b:c:", "sudo -u x sh -c a", "-", "\x80=\x80/", "a:b:c/d.e"} {
		f.Add("app", "perl", s)
		f.Add(s, s, "sh -c "+s)
	}
	f.Fuzz(func(t *testing.T, name, command, cmdline string) {
		if FitOf(name, Candidate{Names: []string{command}, Cmdline: cmdline}) == Argument && MatchedArgument(name, cmdline) == "" {
			t.Errorf("%q in %q: no argument matches", name, cmdline)
		}
		FitOf(name, Candidate{Names: []string{command}, Path: cmdline, Cmdline: cmdline})
	})
}

func TestMentionIn(t *testing.T) {
	for _, tc := range []struct{ name, cmdline, want string }{
		{"node", "fuse /snap/a -o ro,nodev,suid", "ro,nodev,suid"},
		{" NODE ", "sh -c /app/node_modules/x node", "/app/node_modules/x"},
		{`src\app`, "x --dir=/srv/src/app2", "--dir=/srv/src/app2"},
		{"two words", "x two words", "x two words"},
	} {
		if got := MentionIn(tc.name, tc.cmdline); got != tc.want {
			t.Errorf("MentionIn(%q, %q) = %q, want %q", tc.name, tc.cmdline, got, tc.want)
		}
	}
}
