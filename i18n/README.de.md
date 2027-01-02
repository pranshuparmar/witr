<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · **Deutsch** · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Dies ist eine Übersetzung des [englischen README](../README.md), das als Referenz gilt und möglicherweise aktueller ist.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Warum läuft das? Und warum das andere nicht?

Fragen Sie nach einem Port, einem Prozess, einem Container oder einer Datei.<br>
witr zeigt, was dahintersteckt: was den Prozess gestartet hat, was ihn verwaltet und wo seine Logs liegen.<br>
[`witr all`](#der-ganze-rechner-auf-einmal) macht dasselbe auf einmal für alles, was läuft.<br>
Und wenn etwas *nicht* läuft, sagt [`witr down`](#wenn-etwas-nicht-läuft), wie es geendet hat und was ihm im Weg steht.

[![Neuestes Release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr-Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Plattformen](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#plattformen)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr auf Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-Repository des Monats auf Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN des Monats auf Hacker News, Dezember 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Warum läuft das? Prozess, Port, Container oder Datei zurückverfolgen. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Installation](#installation) &nbsp;·&nbsp; [Fragen an witr](#fragen-sie-witr) &nbsp;·&nbsp; [Dashboard](#das-dashboard) &nbsp;·&nbsp; [KI-Agenten](#für-ki-agenten) &nbsp;·&nbsp; [GitHub Actions](#in-github-actions) &nbsp;·&nbsp; [Nachschlagen](#nachschlagen)

<a href="https://pranshuparmar.github.io/witr/?lang=de"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 meldet den Prozess node (pid 14233), vor 2 Tagen gestartet über die Kette systemd, PM2, node. Seine Quelle ist pm2, das von systemd als pm2-pranshu.service ausgeführt wird. Der Bericht nennt außerdem seine Logs, seinen Arbeitsordner, sein Git-Repository und seine Verbindungen.">
</picture></a>

**Im Browser ausprobieren:** [eine geführte Tour](https://pranshuparmar.github.io/witr/?lang=de) oder [ein echter Linux-Rechner](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Eine Frage statt fünf

Port 5000 ist belegt, und Sie möchten wissen, wovon. Meist läuft das so ab:

```bash
sudo lsof -i :5000         # node, PID 14233. Welches node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Wer hat es gestartet?
docker ps                  # kein Container
systemctl status node      # auch kein Dienst dieses Namens
sudo kill 14233            # und kurz darauf ist es wieder da, mit neuer PID
```

`witr --port 5000` beantwortet das auf einmal, wie im Bild oben: PM2 hat den Prozess gestartet, und systemd führt PM2 als `pm2-pranshu.service` aus. Beenden lässt er sich also mit `pm2 stop`, nicht mit `kill`. Der Befehl ist unter Linux, macOS, Windows und FreeBSD derselbe.

<details>
<summary>Der Bericht aus dem Bild als Text</summary>
<br>

```console
$ witr --port 5000
Target      : node

Process     : node (pid 14233)
User        : pranshu
Command     : node /srv/expense-manager/index.js
Started     : 2 days ago (Wed 2026-12-30 10:15:02 +00:00)

Why It Exists :
  systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)

Source      : pm2 (supervisor)
Description : Started by pm2 (pid 5034), which systemd runs as pm2-pranshu.service
Logs        : pm2 logs

Working Dir : /srv/expense-manager
Git Repo    : expense-manager (main)
Sockets     : 127.0.0.1:5000 (TCP | LISTENING, 2 connections)
              127.0.0.1:51744 → 127.0.0.1:5432 (TCP | ESTABLISHED)
```
</details>

witr kennt systemd, launchd, Windows-Dienste und rc.d; Docker, Podman, Kubernetes und andere Container; cron; Prozessmanager wie PM2 und supervisord; SSH-Anmeldungen, tmux und einfache Shells.

- **Es liest nur.** Nichts wird beendet oder verändert, es sei denn, Sie verlangen es im [Dashboard](#das-dashboard).
- **Es verschickt nichts.** Keine Telemetrie und keine eigenen Aufzeichnungen: Jede Antwort stammt aus dem, was das System ohnehin schon weiß.
- **Es ist eine einzige Datei.** Eine statische Binärdatei ohne Abhängigkeiten, die ohne root funktioniert.
- **Es erfindet nichts.** Fehlt ein Glied der Kette, sagt es das.

Neugierig, wie es dazu kam? [Lesen Sie die Geschichte](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Installation

**Linux, macOS und FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

Unter FreeBSD ist zuerst `pkg install bash curl` nötig. Oder Sie installieren witr selbst mit `pkg install witr`.

**Windows**, in der PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, unter macOS und Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian und Ubuntu**, aus dem eigenen apt-Repository von witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Mehr zum apt-Repository</b>: im Dockerfile, unterstützte Versionen, Updates</summary>
<br>

In einem Dockerfile führen Sie die obigen Befehle ohne `sudo` aus, nach `apt-get install -y curl ca-certificates`, und schließen mit `apt-get install -y witr` ab.

Das Repository unterstützt Debian ab 11, Ubuntu ab 20.04 und verwandte Distributionen, auf jedem Prozessor, für den witr gebaut wird. `sudo apt upgrade` hält witr aktuell.

Debian testing und Ubuntu 26.04 enthalten witr auch selbst (`sudo apt install witr`), meist in einer älteren Version.
</details>

<details>
<summary><b>Alle Paketmanager</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise und weitere</summary>
<br>

| | Befehl | Version |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · jedes Linux | [Datei herunterladen](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · alle Systeme | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh-Overlay](https://github.com/gentoo-zh/overlay) | [drei Befehle](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, dann `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Die meisten davon pflegen Freiwillige, daher liegen manche ein oder zwei Releases zurück. [Repology](https://repology.org/project/witr/versions) zeigt, welche Version von witr die einzelnen Distributionen haben.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Ohne Installation ausführen</b>: mit Nix, Pixi oder pkgx oder als einzelne heruntergeladene Datei</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Haben Sie nichts davon, [laden Sie das Programm selbst herunter](../docs/install.md#without-installing), eine einzelne Datei, und führen Sie es dort aus, wo es liegt. Löschen Sie die Datei, wenn Sie fertig sind: witr hinterlässt sonst nichts.
</details>

<a id="with-an-ai-coding-agent"></a>

**Mit einem KI-Coding-Agenten** (Claude Code, Codex, Cursor und andere): Geben Sie ihm diesen Satz, dann installiert er witr und lernt, damit umzugehen.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Die Installation von Hand, das Prüfen der Signatur eines Downloads, die Shell-Vervollständigung und das Entfernen von witr sind unter [witr installieren](../docs/install.md) beschrieben.

<a id="6-example-outputs"></a>

## Fragen Sie witr

| Sie fragen sich | Sie geben ein |
|------------|----------|
| Was belegt Port 8080? | `witr --port 8080` |
| Warum läuft nginx? | `witr nginx` |
| Was ist Prozess 14233? | `witr --pid 14233` |
| Welcher Prozess hält diese Datei, dieses Log oder diese Sperre? | `witr --file /var/lib/dpkg/lock` |
| Was ist das für ein Container, und wo liegt seine Compose-Datei? | `witr --container api` |
| Warum läuft mein Dienst nicht mehr? | `witr certbot` |
| Ein `certbot` läuft, aber was ist mit dem, der fehlgeschlagen ist? | `witr down certbot` |
| Was ist ausgefallen, während ich weg war? | `witr down` |
| Was lauscht auf diesem Rechner? | `witr all --listening --summary --tree` |
| Was wurde über SSH gestartet? | `witr all --source ssh` |
| Was hat `deploy` in der letzten Stunde gestartet? | `witr all --since 1h --user deploy` |
| Welche Prozesse lassen sich nicht zurückverfolgen? | `witr all --source unknown` |
| Kann ich mich einfach umsehen? | `witr` |

Fragen Sie nach mehreren Zielen auf einmal, beliebig gemischt: `witr nginx --port 5432 --pid 8123`. Wählen Sie dann, wie viel Sie lesen möchten:

| Zusatz | Sie erhalten |
|-----|---------|
| `--short` | Nur die Kette, in einer Zeile: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | Die Kette als Baum, dazu die Prozesse, die der gesuchte Prozess gestartet hat |
| `--verbose` | Den Bericht, dazu CPU, Speicher, I/O, Threads, geöffnete Dateien, Sperren und Kindprozesse |
| `--warnings` | Nur die Warnungen und Hinweise |
| `--env` | Die Umgebungsvariablen des Prozesses, die Passwörter oder Tokens enthalten können |
| `--json` | Der Bericht als JSON, für [Skripte](#json) und KI-Agenten. Speicher und I/O kommen mit `--verbose` dazu |

<a id="610-what-isnt-running-witr-down"></a>

### Wenn etwas nicht läuft

Die Antwort auf „Warum läuft das?“ lautet manchmal, dass es gar nicht läuft. witr sucht dann danach, wie es geendet hat:

```console
$ witr certbot
Target      : certbot

Not Running : certbot.service [failed]
Description : Certbot
Command     : /usr/bin/python3 /usr/bin/certbot -q renew --no-random-sleep-on-renew
Started     : 5 hours ago (Fri 2027-01-01 04:34:49 +00:00)
Ended       : 5 hours ago (Fri 2027-01-01 04:34:52 +00:00), after 3.4 s

Why It Isn't Running :
  nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1

Source      : certbot.service (systemd)
Unit File   : /lib/systemd/system/certbot.service
Starts      : on a timer: OnCalendar=*-*-* 00,12:00:00, next: in 6h
Logs        : journalctl -u certbot.service
```

Darunter folgt die letzte Ausgabe des Programms selbst. Der [Exit-Code](#exit-codes) ist 2, wie bei allem, was nicht läuft.

Läuft etwas anderes mit diesem Namen, erhalten Sie dessen Bericht, mit einer Zeile über das, was fehlgeschlagen ist. `witr down certbot` betrachtet nur, was nicht läuft, und erklärt bis zu zehn Treffer vollständig, mit `--verbose` alle.

`witr down` ohne Namen listet alles auf, was seit dem Systemstart fehlgeschlagen, abgestürzt oder gewaltsam beendet worden ist und nicht wieder läuft:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr führt dafür keine Aufzeichnungen. Es liest, was das System ohnehin schon hat: den Dienstmanager, dessen Logs, die Meldungen des Kernels, Absturzberichte und die Container-Runtimes. Ist dort nichts zu finden, [weiß es auch witr nicht](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Der ganze Rechner auf einmal

`witr all` erklärt alle Prozesse oder nur die, die zu einem Namen oder Filter passen. Hier sehen Sie alles, was auf einem kleinen Webserver lauscht, und was es gestartet hat:

```console
$ witr all --listening --summary --tree
Snapshot    : webbox · Fri 2027-01-01 10:15:02 +00:00

systemd (pid 1)
├─ sshd (pid 711)  :22  systemd: ssh.service
│  └─ sshd (pid 40122)
│     └─ sshd (pid 40140)
│        └─ bash (pid 40141)
│           ├─ python3 (pid 8123)  :8000  ssh: sshd
│           └─ ngrok (pid 14290)  localhost:4040  ssh: sshd
├─ nginx (pid 1201)  :80, :443  systemd: nginx.service
├─ dockerd (pid 1480)  :2375  systemd: docker.service
├─ postgres (pid 2010)  localhost:5432  systemd: postgresql@16-main.service
└─ PM2 v5.3.1: God (pid 5034)
   └─ node (pid 14233)  localhost:5000  supervisor: pm2

Processes   : 7 of 26 match
```

Zwei Dinge fallen hier auf: Die API von Docker lauscht auf allen Netzwerkschnittstellen (`:2375`), und die SSH-Sitzung von irgendjemandem stellt noch immer einen Ordner auf Port 8000 bereit. Genau dafür ist diese Ansicht da. Als JSON liefert `witr all --listening --summary --json` dasselbe, mit den `Ports` jeder Quelle. Um einen Snapshot aufzubewahren und später zu vergleichen, speichern Sie die Ausgabe von `witr all --json`.

### Wenn witr sich nicht sicher ist

**Mehrere Programme heißen so.** witr zeigt, was jedes davon gestartet hat, und lässt Sie auswählen:

```console
$ witr node
Multiple matching processes found:

[1] systemd (pid 1) → systemd (pid 2200) → gnome-terminal- (pid 2280) → bash (pid 2281) → node (pid 2400)
    node /home/pranshu/projects/shop/node_modules/.bin/vite
[2] systemd (pid 1) → systemd (pid 2200) → code (pid 3400) → code (pid 3520) → node (pid 3560)
    node /home/pranshu/.vscode/extensions/typescript/tsserver.js

Re-run with:
  witr --pid <pid>

Or explain every match:
  witr all node
```

Ein Server und die Worker, die er gestartet hat, zählen als eins: Sie erhalten den Server und die PIDs der Worker.

**Nichts heißt so.** Sie erhalten den Befehl, den Sie gemeint haben könnten:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Was den Prozess gestartet hat, läuft nicht mehr.** In der Kette steht `? (original parent exited)`, und witr sucht nach dem, was noch da ist: nach der Anmeldesitzung, dem Dienst und dem, was die Umgebung des Prozesses darüber sagt, wo er gestartet wurde, etwa von einem npm-Skript, einem KI-Agenten oder einem CI-Job.

Wie Namen zugeordnet werden und welche Regeln sonst noch gelten, steht in [witr im Detail](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## Das Dashboard

`witr` allein öffnet es. Mit `-i` öffnet es sich direkt bei einem Ziel: `witr -i nginx` oder `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Das Dashboard: Tabs für Prozesse, Ports, Container, Sperren und Ausgefallenes, eine Liste der Prozesse mit ihrem CPU- und Speicherverbrauch und daneben Quelle, Vorfahren und Befehl des ausgewählten Prozesses.">
</picture></p>

- **Fünf Tabs:** Prozesse, Ports, Container, Dateisperren (nicht unter Windows) und was ausgefallen ist. Sie aktualisieren sich von selbst.
- **Enter** öffnet den vollständigen Bericht. **/** sucht, **Tab** wechselt zwischen den Bereichen, und **?** zeigt alle Tasten der Ansicht, in der Sie gerade sind. Die Maus funktioniert auch.
- **a** beendet einen Prozess, hält ihn an, setzt ihn fort oder ändert seine Priorität (renice), jeweils nach einer Bestätigung, die ihn nennt. Auf sich selbst und auf die Shell, in der es läuft, wendet witr keine Aktion an.

Die Tasten und das Verhalten der einzelnen Tabs sind unter [Interaktiver Modus](../docs/reference.md#interactive-mode) beschrieben.

<a id="3-using-witr-with-ai-coding-agents"></a>

## Für KI-Agenten

Coding-Agenten stoßen den ganzen Tag auf belegte Ports und übrig gebliebene Dev-Server und setzen sich die Antwort aus `lsof`, `ps` und `docker ps` zusammen. witr antwortet mit einem einzigen Aufruf, als JSON, das [Feld für Feld beschrieben](#json) ist, und mit einem Exit-Code, der sagt, was passiert ist.

Ist witr noch nicht da, genügt [ein Satz](#with-an-ai-coding-agent), und der Agent installiert es und liest seine Anleitung. Andernfalls wählen Sie, was für Sie passt.

<a id="official-agent-skill"></a>

### Ein Skill

Er bringt einem Agenten bei, welcher Befehl passt, wie die Antwort zu lesen ist und dass er nachfragen soll, bevor er etwas beendet:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, dann `/plugin install witr@witr`
- Andere Agenten: Kopieren Sie [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) in den Skills-Ordner des Agenten
- Überall: `witr skill` gibt die Anleitung für Ihre Version von witr aus, ohne Netzwerk. Zum Aufbewahren: `witr skill > SKILL.md` oder in Windows PowerShell 5.1 `cmd /c "witr skill > SKILL.md"`

### MCP-Server

Für Apps, die das [Model Context Protocol](https://modelcontextprotocol.io) sprechen. Sie fragen in ganz normalen Worten: „Was läuft auf Port 3000?“, „Warum läuft nginx auf web1 nicht mehr?“ In Claude Code:

```bash
claude mcp add witr -- witr mcp
```

In den meisten anderen Apps tragen Sie den Server in den Einstellungen ein. Der zweite Eintrag fragt einen anderen Rechner ab, und zwar über die SSH-Anmeldung, die Sie ohnehin verwenden (mit einem Schlüssel, denn ein Passwort kann die App nicht eingeben):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Der Server bietet drei Tools, `explain`, `list` und `down`, die alle nur lesen. Er öffnet keinen Port, zeigt nie Umgebungsvariablen und hat die Rechte des Benutzers, der die App ausführt. Befehlszeilen sieht die App allerdings, und die enthalten manchmal Passwörter oder Tokens. [Mehr dazu](../docs/reference.md#mcp-server).

### Eine Notiz für Ihr Projekt

<details>
<summary>Was in <code>AGENTS.md</code> oder <code>CLAUDE.md</code> gehört, damit Agenten an witr denken</summary>
<br>

```markdown
## Process and port debugging

Use `witr` instead of chaining lsof/ps/netstat/docker commands:

- Port already in use: `witr --port <PORT> --json`
- Unknown or stuck process: `witr <name> --json`, or `witr --pid <PID> --tree`
- Container: `witr --container <name or ID> --json`
- Every match of a name, or everything running: `witr all <name> --json`,
  `witr all --json` (filters: --user, --source, --listening, --since, --parent)
- A service, container or process that should be running and isn't:
  `witr <name> --json` says why in `NotRunning`. `witr down <name> --json` does
  so even if something else of that name runs; `witr down --json` lists all
- To stop something, go through what manages it (`Source` in the JSON:
  systemctl stop, docker stop, pm2 stop, ...), and ask first. witr only reads

Exit codes: 0 found, 1 found with warnings (not a failure), 2 not found
or not running (`NotRunning` says how it ended, `Error` whether it may be
hidden from you), 3 permission denied (retry with sudo), 4 ambiguous name
or bad input (re-run with --pid, or witr all <name>), 5 something failed
or didn't answer in time (retry), 6 found but what started it can't be
traced. witr all exits 0 whenever it ran, and 2 (3 when they may be
hidden) when its targets match nothing. witr down exits 1 when anything is
down, 0 when nothing is, and 2 for a name that nothing has. Run
`witr --help` for all options.
```
</details>

[llms.txt](../llms.txt) listet die Dokumentation von witr als reines Markdown auf.

<a id="4-using-witr-in-github-actions"></a>

## In GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) installiert witr auf Linux-, macOS- und Windows-Runnern. Wenn ein Test fehlschlägt, weil etwas seinen Port schon belegt, steht im Log dann auch, was es ist:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` verhindert, dass der [Exit-Code](#exit-codes) von witr selbst den Schritt fehlschlagen lässt. setup-witr hat [weitere Rezepte](https://github.com/pranshuparmar/setup-witr#recipes), etwa um aufzulisten, was ein Job auf einem selbst gehosteten Runner laufen gelassen hat.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Nachschlagen

### Optionen

```text
witr <name>                  der beste Treffer; mit -x, --exact nur der ganze Name
  -o, --port <number>        wer diesen Port belegt
  -p, --pid <number>         dieser Prozess
  -f, --file <path>          wer diese Datei hält
  -c, --container <name>     dieser Container
      --short, --tree, --verbose, --warnings, --env, --json     wie viel Sie erhalten
  -i, --interactive          das Dashboard öffnen

witr all                     alle Prozesse oder die, die zu allen angegebenen Filtern passen:
                             ein Name, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              gruppiert nach dem, was sie gestartet hat; mit --tree als ein Baum
      --short, --tree, --verbose, --env, --json     wie viel Sie erhalten

witr down                    was ausgefallen ist und noch immer nicht läuft
witr down <name>             alles mit diesem Namen, was nicht läuft
      --since 1d             nur, was in diesem Zeitraum geendet hat
      --short, --verbose, --json     wie viel Sie erhalten

witr skill, witr mcp         für KI-Agenten
witr completion <shell>      für bash, zsh, fish und powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Ziele lassen sich wiederholen und mischen. Alle außer `--file` nehmen auch eine Liste an: `--port 80,443`.
- Farbe gibt es nur im Terminal. `--no-color` oder `NO_COLOR` schaltet sie aus, und `--force-color` behält sie in einer Pipe bei, für `less -R` oder [fzf](../docs/reference.md#fzf-and-skim).
- Heißt ein Prozess wie einer der Befehle von witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`), gehört `--` davor: `witr -- down`.

Alle Optionen stehen in der [CLI-Referenz](../docs/cli/witr.md) und in `man witr`.

<a id="81-exit-codes"></a>

### Exit-Codes

| Code | Bedeutung |
|:----:|---------|
| 0 | Gefunden, und nichts sieht nach einem Problem aus |
| 1 | Gefunden, mit Warnungen |
| 2 | Nicht gefunden, oder es läuft nicht, auch wenn witr sagen kann, wie es endete. Ist es vielleicht nur vor Ihnen verborgen, sagt die Meldung das |
| 3 | Es ist da oder könnte da sein, aber das System oder eine Container-Runtime lässt es Sie nicht sehen, etwa einen Port, den der Prozess eines anderen Benutzers belegt: Versuchen Sie es noch einmal mit `sudo` |
| 4 | Ungültige Eingabe, oder mehrere Programme passen gleich gut |
| 5 | Etwas ist fehlgeschlagen, oder eine Container-Runtime, ein Netzlaufwerk oder das `lsof` von macOS hat nicht rechtzeitig geantwortet |
| 6 | Gefunden, aber was es gestartet hat, lässt sich nicht zurückverfolgen |

Bei mehreren Zielen zählt das schwerwiegendste Ergebnis; 6 steht über 1 und unter 2 bis 5. `witr all` endet immer mit 0, wenn es gelaufen ist, es sei denn, zu den angegebenen Zielen findet sich nichts (2, oder 3, wenn sie verborgen sein könnten). `witr down` endet mit 1, wenn etwas ausgefallen ist und noch immer nicht läuft, mit 0, wenn das auf nichts zutrifft, und mit 2, wenn Sie einen Namen angeben, den nichts trägt.

<a id="82-standard-output-sections"></a>

### Warnungen und Hinweise

**Warnungen** sind Anzeichen dafür, dass etwas nicht stimmt. Sie setzen den Exit-Code auf 1, oder auf 6, wenn sich nicht zurückverfolgen lässt, was den Prozess gestartet hat:

- ein Zombie oder ein angehaltener Prozess
- mehr als 5 automatische Neustarts
- kein Dienstmanager oder Supervisor dahinter
- der Prozess, der diesen gestartet hat, hat sich beendet
- ein Programm, das seit seinem Start gelöscht wurde oder aus einem temporären Ordner läuft
- `LD_PRELOAD` oder `DYLD_*` ist gesetzt, womit sich eine Bibliothek einschleusen lässt

**Hinweise** sind wissenswert, aber normal: Ausführung als root, Lauschen auf allen Schnittstellen, ein Container ohne Healthcheck, mehr als 90 Tage Laufzeit und [einiges mehr](../docs/reference.md#warnings-and-notes).

Unter [Den Bericht lesen](../docs/reference.md#reading-the-report) wird jede Zeile erklärt.

<a id="83-json-output"></a>

### JSON

`--json` funktioniert mit jeder Ansicht. Das hier ist `witr --port 5000 --json`, nur mit den Feldern, die die meisten Fragen beantworten:

```json
{
  "$schema": "https://pranshuparmar.github.io/witr/schema/1/report.json",
  "Target": { "Type": "port", "Value": "5000" },
  "Process": {
    "PID": 14233,
    "Command": "node",
    "Cmdline": "node /srv/expense-manager/index.js",
    "User": "pranshu"
  },
  "Ancestry": [
    { "PID": 1, "Command": "systemd" },
    { "PID": 5034, "Command": "PM2 v5.3.1: God" },
    { "PID": 14233, "Command": "node" }
  ],
  "Source": {
    "Type": "supervisor",
    "Name": "pm2",
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-pranshu.service",
    "Logs": "pm2 logs"
  },
  "Warnings": []
}
```

`Source` ist, was den Prozess verwaltet, und `Ancestry` die Kette, die ihn gestartet hat, vom ersten Prozess bis zu diesem.

Auch eine Suche ohne eindeutige Antwort ergibt JSON: `{Target, Error}`, mit `Matches`, wenn mehrere zur Auswahl stehen, `Suggestions` für das, was Sie gemeint haben könnten, und `NotRunning` dafür, wie es geendet hat. Jeder Eintrag darin hat einen `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` oder `ended`), eine `Chain` mit dem, was dazu geführt hat, und mit `LastOutput` die letzte Ausgabe. [Alle Strukturen](../docs/reference.md#json-shapes) sind mit ihren Feldern aufgeführt.

Die Ausgabe ist ein Vertrag:

- **Namen, Typen und Bedeutung der Felder ändern sich nicht.** Neue Releases fügen nur Felder hinzu; ignorieren Sie also die, die Sie nicht kennen. Alles andere würde in den Release Notes ausdrücklich genannt.
- **Der Wortlaut kann sich ändern.** Werten Sie Felder und Exit-Codes aus, nicht den Text von Fehlern, Hinweisen, Warnungen oder Beschreibungen.
- **Jedes Dokument nennt sein Schema.** `$schema`, das erste Feld, ist die Adresse eines [JSON-Schemas](https://json-schema.org), das sagt, was jedes Feld bedeutet.
- **Fehlend heißt nicht 0.** Eine Zahl, die witr nicht lesen konnte, wird weggelassen; eine 0 ist eine echte 0, mit einer [Ausnahme](../docs/reference.md#json-shapes). Eine Liste ohne Einträge ist `[]` oder wird weggelassen, niemals `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Plattformen

**Linux** auf x86_64, arm64, loong64, 32-Bit-x86 und 32-Bit-ARM (ab ARMv6). **macOS, Windows und FreeBSD** auf x86_64 und arm64.

Jede Art von Suche funktioniert auf allen vier, ebenso die Kette, Dienst- und Prozessmanager, Container, SSH-Anmeldungen, Sockets, Git, Warnungen, JSON und das Dashboard. Der Rest hängt davon ab, was das System bietet:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Warum etwas nicht läuft, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: keine letzte Ausgabe. FreeBSD: Ein Dienst, der sich von selbst beendet oder den root ohne `sudo` beendet, hinterlässt keine Aufzeichnung |
| Wie der vorige Lauf geendet hat | ✅ | ✅ | ✅ | ◐ | FreeBSD: nur Container |
| Cronjobs | ✅ | ✅ | – | ✅ | Windows: Aufgaben aus der Aufgabenplanung werden nicht als geplante Aufgaben erkannt |
| Zeitpläne | ✅ | ✅ | – | – | systemd-Timer, launchd-Intervalle und -Kalender |
| Neustarteinstellung | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, Wiederherstellungsaktionen. Die von Containern überall |
| Anzahl der Neustarts | ✅ | ◐ | ◐ | ◐ | Linux: Dienste und Container. Die anderen: Container |
| Log-Speicherort | ✅ | ✅ | ◐ | ✅ | Windows: Ereignisanzeige, nicht die Dateien, in die ein Prozess schreibt |
| Umgebungsvariablen | ✅ | ◐ | ◐ | ✅ | macOS und Windows halten die von geschützten Programmen privat |
| Dateisperren | ✅ | ✅ | – | ✅ | FreeBSD: ab 13.2 |
| Geöffnete Dateien (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: die Anzahl und die ersten zehn. Die anderen: die Anzahl |
| Wessen Anmeldung dahintersteckt, etwa bei `sudo` | ✅ | – | – | ✅ | |
| Welcher Schlüssel bei einer SSH-Anmeldung verwendet wurde | ✅ | ◐ | – | ✅ | Mit `sudo`, unter macOS zusätzlich mit `--verbose` |
| tmux- oder screen-Sitzung | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, erhöhte Capabilities | ✅ | – | – | – | |
| Anhalten, Priorität ändern (renice) und Signale | ✅ | ✅ | ◐ | ✅ | Windows: weder Hangup noch Interrupt, und Terminate ist dasselbe wie Kill |

✅ ja &nbsp; ◐ teilweise &nbsp; – nein

Container: Docker, Podman, nerdctl und Kubernetes überall; Colima unter Linux und macOS; Incus, LXC und LXD unter Linux; Jails unter FreeBSD; Apples `container` unter macOS.

<a id="92-permissions-note"></a>

### Berechtigungen

witr funktioniert ohne root, aber das System verbirgt möglicherweise die Prozesse anderer Benutzer vor ihm. Wenn das für die Antwort wichtig ist, sagt witr es, und `sudo` (oder ein als Administrator ausgeführtes Terminal) zeigt meist auch den Rest.

- **`sudo: witr: command not found`:** sudo sucht nicht in dem Ordner, in dem witr liegt. Verwenden Sie stattdessen `sudo "$(command -v witr)"`.
- **In einem Container** sieht selbst root die Prozesse anderer Benutzer möglicherweise nicht. Starten Sie den Container mit `--cap-add SYS_PTRACE`.
- **Um zu erfahren, warum unter Linux etwas nicht läuft,** muss das Journal des Systems gelesen werden. Dafür braucht es `sudo` oder die Mitgliedschaft in der Gruppe `adm` oder `systemd-journal`.

Was jedes System verbirgt, steht unter [Was witr sehen kann](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Jetzt wissen Sie, warum es läuft. Und warum das andere nicht.**

witr liegt falsch oder konnte nichts sagen? [Öffnen Sie ein Issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Fragen und Ideen sind in den [Discussions](https://github.com/pranshuparmar/witr/discussions) willkommen, Code als [Pull Request](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Sicherheit](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/?lang=de) &nbsp;·&nbsp; [Echter Linux-Rechner](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
