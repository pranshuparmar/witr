<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · **Deutsch** · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Dies ist eine Übersetzung des [englischen README](../README.md), das als Referenz gilt und möglicherweise aktueller ist.</sub>

# witr

### Warum läuft das?
Verfolgt Prozesse, Ports, Container und Dateien bis zu der genauen Kette zurück, die sie gestartet hat.<br>
Ein Befehl, maschinenlesbares JSON oder eine [interaktive TUI](#5-interaktiver-modus-tui).

[![Neueste Version](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr-Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Plattformen](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-plattformunterstützung) <br> [![Paketmanager](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr auf Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-Repository des Monats auf Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN des Monats auf Hacker News, Dezember 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Warum läuft das? Prozess, Port, Container oder Datei zurückverfolgen. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-alle-prozesse-witr-all) für alle Prozesse zugleich &nbsp;·&nbsp; 🤖 [**KI-Agenten**](#3-witr-mit-ki-coding-agenten-verwenden) mit JSON und Skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-witr-in-github-actions-verwenden) mit setup-witr

### 🎮 [**witr im Browser ausprobieren →**](https://pranshuparmar.github.io/witr/?lang=de)
*Untersuchen Sie einen simulierten Linux-Rechner in einem geführten Tutorial oder in einer freien Sandbox, ganz ohne Installation.*<br>
*Oder führen Sie das echte witr auf einem [**echten Linux-Rechner direkt in Ihrem Browser-Tab**](https://pranshuparmar.github.io/tabserver/?machine=witr) aus.*

<a href="https://pranshuparmar.github.io/witr/?lang=de"><img width="1232" alt="Die interaktive TUI von witr; witr all --listening --summary --tree, das zeigt, was jeden lauschenden Prozess gestartet hat; witr --port 5000 --short, das einen Port über PM2 bis zu node zurückverfolgt; und ein GitHub-Actions-Workflow, der setup-witr verwendet" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Zweck**](#1-zweck) • [**Installation**](#2-installation) • [**KI-Agenten**](#3-witr-mit-ki-coding-agenten-verwenden) • [**GitHub Actions**](#4-witr-in-github-actions-verwenden) • [**TUI**](#5-interaktiver-modus-tui)
<br>
[**Beispiele**](#6-beispielausgaben) • [**Flags**](#7-flags--optionen) • [**Ausgabeverhalten**](#8-ausgabeverhalten) • [**Plattformen**](#9-plattformunterstützung) • [**Sponsoren**](#10-sponsoren)

</div>

---

## 1. Zweck

**witr** gibt es, um eine einzige Frage zu beantworten:

> **Warum läuft das?**

Wenn auf einem System etwas läuft, gibt es immer eine Ursache. Sie ist oft indirekt oder über Supervisoren, Container, Dienste und Shells verteilt.

Vorhandene Tools (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) zeigen, _was_ läuft, und überlassen es Ihnen, das _Warum_ aus ihren kombinierten Ausgaben zu erschließen.

**witr** macht diese Ursache explizit. Ports, Dienste, Container und Dateien lassen sich alle auf eine **PID** zurückführen, und witr beantwortet:

1. Was läuft?
2. Was hat es gestartet?
3. Was verwaltet es?
4. Zu welchem Kontext gehört es?
5. Was läuft sonst noch auf diesem System, und warum?

Die Antwort kommt als einzelner, für Menschen lesbarer Bericht, als JSON für Skripte und KI-Agenten oder in einem **interaktiven TUI-Dashboard**.

```bash
witr node                 # warum läuft dieser node-Prozess?
witr --port 8080          # was belegt Port 8080, und warum?
witr --pid 1234 --tree    # seine Vorfahren und Kindprozesse als Baum
witr --container redis    # ein Container, über Docker, Podman, Kubernetes und weitere hinweg
witr all --summary --tree # alle Prozesse auf dem Rechner, und warum jeder davon läuft
witr --port 8080 --json   # dieselbe Antwort für Skripte und KI-Agenten
witr                      # alles in der interaktiven TUI durchsehen
```

witr liest nur und enthält keine Telemetrie. Es beendet oder verändert einen Prozess nur, wenn Sie es in der interaktiven Ansicht dazu anweisen.

> 📖 Neugierig, wie witr entstanden ist? [Lesen Sie die Geschichte](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Installation

witr wird als einzelne statische Binärdatei für Linux, macOS, FreeBSD und Windows ausgeliefert. Ab 0.4.0 trägt jede Datei, die ein Release in seiner `SHA256SUMS` aufführt, zusätzlich eine [Build-Attestierung](https://github.com/pranshuparmar/witr/attestations): einen signierten Nachweis, dass der Release-Workflow von witr selbst sie gebaut hat. Wie man sie prüft, zeigt [Manuelle Installation](#23-quellcode--manuelle-installation).

Außerdem wird es von vielen Distributionen und Paketmanagern paketiert (Stand auf [Repology](https://repology.org/project/witr/versions)); Community-Pakete können hinter den GitHub-Releases zurückliegen.

> [!TIP]
> Wenn Sie einen Paketmanager verwenden (Homebrew, Conda, Winget usw.), empfehlen wir, darüber zu installieren, damit Updates einfacher sind. Andernfalls ist das Installationsskript der schnellste Einstieg.

---

### 2.1 Schnellinstallation

#### Unix (Linux, macOS & FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Details zum Skript</summary>

Das Skript:
- Erkennt Ihr Betriebssystem (`linux`, `darwin` oder `freebsd`)
- Erkennt Ihre CPU-Architektur (`amd64` oder `arm64`; unter Linux auch `loong64`, `386` für 32-Bit-x86 und `armv6` für 32-Bit-ARM einschließlich ARMv7)
- Lädt die neueste veröffentlichte Binärdatei und die Manpages herunter
- Prüft sie anhand der `SHA256SUMS` des Releases und bricht ab, wenn sie nicht übereinstimmen
- Installiert die Binärdatei nach `/usr/local/bin/witr`
- Installiert die Manpages (`witr.1` und eine pro Unterbefehl, etwa `witr-all.1`) nach `/usr/local/share/man/man1/`

Unter FreeBSD benötigt das Skript `bash` und `curl`, die im Basissystem fehlen: Führen Sie zuerst `pkg install bash curl` aus, oder installieren Sie witr mit `pkg install witr` (siehe unten).

Um an einem anderen Ort zu installieren, etwa in `~/.local` (ohne sudo), setzen Sie `INSTALL_PREFIX` für `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Details zum Skript</summary>

Das Skript:
- Erkennt Ihre CPU-Architektur (`amd64` oder `arm64`)
- Lädt das Zip-Archiv des neuesten Releases herunter
- Prüft es anhand der `SHA256SUMS` des Releases und bricht ab, wenn es nicht übereinstimmt
- Entpackt `witr.exe` nach `%LocalAppData%\witr\bin`
- Fügt dieses Verzeichnis Ihrem Benutzer-`PATH` hinzu

</details>

---

### 2.2 Paketmanager

<details>
<summary><strong>APT (Debian, Ubuntu & Derivate)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Installieren Sie **witr** aus seinem eigenen apt-Repository, das jedes neue Release sofort enthält (ab Debian 11 und Ubuntu 20.04 sowie Derivate; amd64, arm64, loong64, i386 und armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

`sudo apt upgrade` hält es danach aktuell. Das Repository ist Teil der GitHub-Releases von witr und enthält nur die neueste Version. apt prüft jeden Download anhand der signierten Paketliste des Releases.

Auch Debian und Ubuntu selbst paketieren **witr** (Ubuntu 26.04+, Debian testing und sid), ebenso abgeleitete Distributionen wie Kali Linux, Devuan und Raspbian. Ein Distributions-Release behält die Version, mit der es erschienen ist, daher kann dieses Paket mehrere Versionen zurückliegen:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS & Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Sie können **witr** unter macOS oder Linux mit [Homebrew](https://brew.sh/) installieren:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Sie können **witr** unter macOS mit [MacPorts](https://www.macports.org/) installieren:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux & Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Sie können **witr** unter macOS, Linux und Windows mit [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) oder [pixi](https://pixi.prefix.dev/latest/) installieren:

```bash
conda install -c conda-forge witr
# alternativ mit mamba
mamba install -c conda-forge witr
# alternativ mit pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Unter Arch Linux und Derivaten installieren Sie witr aus dem [AUR-Paket](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# alternativ mit paru
paru -S witr-bin
# oder Ihren bevorzugten AUR-Helper verwenden
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Sie können **witr** über [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) installieren:

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (plattformübergreifend)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Sie können **witr** mit [npm](https://www.npmjs.com/package/@pranshuparmar/witr) installieren:

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


Sie können **witr** unter FreeBSD über den [FreshPorts-Port](https://www.freshports.org/sysutils/witr/) installieren:

```bash
pkg install witr
# oder
pkg install sysutils/witr
```

Oder aus den Ports bauen:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Sie können **witr** mit [Chocolatey](https://community.chocolatey.org) installieren:

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Sie können **witr** mit [Scoop](https://scoop.sh) installieren:

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Sie können **witr** aus dem [AOSC-OS-Repository](https://packages.aosc.io/packages/witr) installieren:

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Sie können **witr** aus dem [GNU-Guix-Repository](https://packages.guix.gnu.org/packages/witr/) installieren:

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS & Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Sie können **witr** aus [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) installieren:

```bash
# In einer temporären Shell ausprobieren
nix-shell -p witr

# Oder in Ihr Profil installieren
nix profile install nixpkgs#witr
```

Unter NixOS fügen Sie es Ihrer Systemkonfiguration hinzu:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (gentoo-zh-Overlay)</strong></summary>
<br>


Unter Gentoo ist **witr** im Community-Overlay [gentoo-zh](https://github.com/microcai/gentoo-zh) ([Paket](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) enthalten und wird aus dem Quellcode gebaut:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Das Paket ist nur für den Testzweig freigegeben; auf einem stabilen System akzeptieren Sie es zuerst:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Sie können **witr** mit [uniget](https://uniget.dev/) installieren:

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux & Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Sie können **witr** mit [aqua](https://aquaproj.github.io/) installieren:

```bash
# Paket hinzufügen
aqua g -i pranshuparmar/witr

# Die in aqua.yaml aufgeführten Pakete installieren
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Sie können **witr** mit [brioche](https://brioche.dev/) installieren:

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Sie können **witr** mit [mise](https://mise.jdx.dev/) installieren:

```bash
mise use -g witr
# bei mise vor Version 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS & Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Sie können **witr** mit `pkgm` von [pkgx](https://pkgx.sh/) installieren:

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Vorgefertigte Pakete (deb, rpm, apk)</strong></summary>
<br>

**witr** stellt native Pakete für die gängigen Linux-Distributionen bereit: `.deb`-, `.rpm`- und `.apk`-Dateien für amd64, arm64, loong64, 32-Bit-x86 (`386`) und 32-Bit-ARM (`armv6`, läuft auch auf ARMv7) auf der [GitHub-Releases-Seite](https://github.com/pranshuparmar/witr/releases/latest). Ihre Namen enthalten die Version, daher sucht das folgende Snippet das neueste Paket in den `SHA256SUMS` des Releases heraus und prüft den Download dagegen:

```bash
FORMAT=deb   # deb, rpm oder apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS
PKG=$(grep -o "witr-[^ ]*-linux-${ARCH}\.${FORMAT}\$" SHA256SUMS)
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/${PKG}" -o "${PKG}"
grep " ${PKG}\$" SHA256SUMS | sha256sum -c -
```

Installieren Sie es anschließend:

- **Debian/Ubuntu (.deb):**
  ```bash
  sudo apt install "./${PKG}"
  ```
- **Fedora/RHEL/CentOS (.rpm):**
  ```bash
  sudo dnf install "./${PKG}"
  ```
- **Alpine Linux (.apk):**
  ```bash
  sudo apk add --allow-untrusted "./${PKG}"
  ```

Auf ARM und x86 mit 32 Bit:

- Ein 32-Bit-System kann auf einem 64-Bit-Kernel laufen, so wie das 32-Bit-Raspberry-Pi-OS auf neueren Modellen. `uname -m` nennt dann den Kernel; setzen Sie `ARCH="armv6"` oder `ARCH="386"` daher selbst.
- Alpine akzeptiert nur Pakete, die für genau seine Architektur gebaut wurden, daher lehnt die ARMv7-Ausgabe das `armv6`-Paket ab. Verwenden Sie dort das Installationsskript.
</details>

---

### 2.3 Quellcode & manuelle Installation

<details>
<summary><strong>Go (plattformübergreifend)</strong></summary>
<br>

Sie können die neueste Version direkt aus dem Quellcode installieren:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Dafür ist Go 1.26 oder neuer nötig. `witr` landet in `$(go env GOBIN)` oder, falls dieser Wert nicht gesetzt ist, in `$(go env GOPATH)/bin`; das Verzeichnis muss in Ihrem `PATH` liegen.
</details>

<details>
<summary><strong>Manuelle Installation</strong></summary>
<br>

Wenn Sie lieber manuell installieren, folgen Sie diesen einfachen Schritten für Ihre Plattform:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Betriebssystem und Architektur ermitteln
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Die Binärdatei unter dem Namen herunterladen, unter dem SHA256SUMS sie führt, dazu SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Prüfsumme verifizieren (optional; hier abbrechen, wenn nicht OK ausgegeben wird)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Mit der GitHub CLI zusätzlich prüfen, dass der Release-Workflow von witr die Datei gebaut hat (witr 0.4.0 und neuer)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Umbenennen und installieren
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Manpages installieren (optional): witr.1 und eine pro Unterbefehl, etwa witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Aufräumen
rm SHA256SUMS
```

Wenn Sie witr als Teil eines eigenen Produkts ausliefern, legen Sie `witr-licenses.txt` aus demselben Release bei: Die Datei enthält die Lizenztexte von witr und von allem, was darin eingebaut ist. In den Paketen und den Windows-Zip-Archiven ist sie bereits enthalten.

**Windows (PowerShell)**

```powershell
# 1. Architektur ermitteln
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Zip-Datei herunterladen
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Prüfsumme verifizieren (optional; hier abbrechen, wenn nicht OK ausgegeben wird)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Mit der GitHub CLI zusätzlich prüfen, dass der Release-Workflow von witr die Datei gebaut hat (witr 0.4.0 und neuer)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Zip-Datei in einen eigenen Ordner entpacken
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. In das lokale bin-Verzeichnis installieren
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Zum Benutzer-Path hinzufügen (dauerhaft)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Aufräumen
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Ohne Installation ausführen

<details>
<summary><strong>Nix</strong></summary>
<br>

Wenn Sie Nix verwenden, können Sie **witr** ohne Installation aus dem vorgefertigten Paket von nixpkgs ausführen:

```bash
nix run nixpkgs#witr -- --help
```

Oder bauen Sie es mit dem eigenen Flake von witr aus dem Quellcode:

```bash
nix run github:pranshuparmar/witr -- --help
```

Um stattdessen den Build des Flakes samt Manpages und Shell-Vervollständigung in Ihr Profil zu installieren:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Wenn Sie [pixi](https://pixi.prefix.dev/latest/) verwenden, können Sie witr unter Linux, macOS oder Windows ohne Installation ausführen:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Wenn Sie [pkgx](https://pkgx.sh/) verwenden, können Sie witr unter macOS oder Linux ohne Installation ausführen:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Weitere Aufgaben

<details>
<summary><strong>Installation überprüfen</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS und FreeBSD
```
</details>

<details>
<summary><strong>Shell-Vervollständigung</strong></summary>
<br>

`witr` vervollständigt seine Unterbefehle und Flags, laufende PIDs für `--pid` und `--parent`, lauschende Ports für `--port` sowie die Werte von `witr all --source`. Die deb-, rpm- und apk-Pakete, Homebrew und das Nix-Flake installieren die Skripte für Bash, Zsh und Fish; andernfalls fügen Sie die Zeile für Ihre Shell hinzu:

**Bash** (benötigt das Paket `bash-completion`; unter macOS verwenden Sie Zsh oder die `bash` von Homebrew mit `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

Die erste Zeile aktiviert `compinit`; lassen Sie sie weg, wenn Ihre `~/.zshrc` es bereits ausführt.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Dauerhaft einrichten:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Dauerhaft einrichten:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Melden neue Fenster danach, dass die Ausführung von Skripten deaktiviert ist, erlauben Sie Ihr eigenes Profil mit `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Deinstallation</strong></summary>
<br>

Wenn Sie über einen Paketmanager installiert haben (Homebrew, Conda usw.), verwenden Sie bitte dessen Deinstallationsbefehl (z. B. `brew uninstall witr`). Haben Sie das apt-Repository von witr verwendet, entfernen Sie auch dessen zwei Dateien:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

So entfernen Sie eine per Skript oder manuell vorgenommene Installation von **witr** vollständig:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Wenn Sie mit `INSTALL_PREFIX` installiert haben, verwenden Sie diesen Ordner anstelle von `/usr/local` (ohne `sudo`, wenn der Ordner Ihnen gehört).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Installationsverzeichnis aus Ihrem Benutzer-PATH entfernen
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. witr mit KI-Coding-Agenten verwenden

KI-Coding-Agenten (Claude Code, Codex, Cursor und andere) stoßen regelmäßig auf belegte Ports, übrig gebliebene Dev-Server und undurchsichtige Container und rufen `lsof`, `ps`, `netstat` und `docker ps` hintereinander auf, um ihnen auf den Grund zu gehen. witr antwortet mit einem einzigen Befehl:

- **`--json`** gibt den vollständigen Bericht aus, eine fehlgeschlagene Suche als `{Target, Error}`. `witr all --json` tut dasselbe für alle Prozesse oder für alle, die zu einem Namen oder Filter passen. Siehe [8.3 JSON-Ausgabe](#83-json-ausgabe).
- **Exit-Codes** zeigen, was passiert ist, ohne dass Text geparst werden muss. Exit-Code `1` bedeutet, dass der Prozess gefunden wurde und Warnungen hat, nicht, dass witr fehlgeschlagen ist. Siehe [8.1 Exit-Codes](#81-exit-codes).
- **Dokumentation für Agenten:** [llms.txt](../llms.txt) listet jede Seite als reines Markdown auf, und [witr im Detail](../docs/reference.md) enthält die genauen Regeln sowie alle JSON-Strukturen und beschreibt, was jedes System verbirgt.

Fügen Sie den Agent-Anweisungen Ihres Projekts (`AGENTS.md`, `CLAUDE.md` o. Ä.) einen kurzen Hinweis wie diesen hinzu:

```markdown
## Process and port debugging

Use `witr` instead of chaining lsof/ps/netstat/docker commands:

- Port already in use: `witr --port <PORT> --json`
- Unknown or stuck process: `witr <name> --json`, or `witr --pid <PID> --tree`
- Container: `witr --container <name or ID> --json`
- Every match of a name, or everything running: `witr all <name> --json`,
  `witr all --json` (filters: --user, --source, --listening, --since, --parent)

Exit codes: 0 found, 1 found with warnings (not a failure), 2 not found,
3 permission denied (retry with sudo), 4 ambiguous name or bad input
(re-run with --pid, or witr all <name>), 5 internal error (retry),
6 found but what started it can't be traced. witr all exits 0 whenever
it ran, and 2 when its targets match nothing. Run `witr --help` for all
options.
```

### Offizieller Agent-Skill

Für eine ausführlichere Anleitung installieren Sie den offiziellen Skill: Er sagt einem Agenten, welcher Befehl zur Situation passt, wie JSON und Exit-Codes zu lesen sind und dass er nachfragen soll, bevor er etwas beendet, das witr findet. Die `witr`-Binärdatei muss trotzdem installiert sein.

- **Claude Code:** Führen Sie `/plugin marketplace add pranshuparmar/witr` aus, dann `/plugin install witr@witr`.
- **Andere Agenten, die Agent Skills lesen, oder manuelle Installation:** Kopieren Sie [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) in den Skills-Ordner des Agenten (bei Claude Code `~/.claude/skills/`).

---

## 4. witr in GitHub Actions verwenden&nbsp;[![setup-witr-Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI-Jobs scheitern oft aus Gründen, die witr mit einem Befehl erklärt, etwa ein Port, den der Server eines früheren Schritts noch belegt, oder Prozesse, die sich auf einem selbst gehosteten Runner ansammeln.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installiert und verifiziert witr auf Linux-, macOS- und Windows-Runnern. So erklären Sie zum Beispiel einen belegten Port, wenn ein Schritt fehlschlägt:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` verhindert, dass der Exit-Code von witr selbst den Schritt fehlschlagen lässt (siehe [8.1 Exit-Codes](#81-exit-codes)).

Auf einem selbst gehosteten Runner listet `witr all` auf, was ein Job laufen gelassen hat und was jeden dieser Prozesse gestartet hat. Sein Exit-Code ist bei jedem Lauf 0, daher braucht es kein `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

Das [README von setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) enthält weitere Rezepte, etwa wie Sie einen Snapshot aller Prozesse zusammen mit den Ergebnissen des Jobs aufbewahren.

---

## 5. Interaktiver Modus (TUI)

Wenn Sie `witr` ohne Argumente oder mit `-i` aufrufen, öffnet sich ein Live-Dashboard im Terminal. Geben Sie ein Ziel an, um es direkt dort zu öffnen: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` oder `witr -i --file <path>`.

- **Processes:** alle Prozesse, sortier- und durchsuchbar, mit Quelle und Vorfahren des markierten Prozesses daneben.
- **Ports:** lauschende Ports und die Prozesse, denen sie gehören; `a` zeigt alle Sockets.
- **Containers:** laufende Container aller Runtimes, die witr findet, in einer Liste.
- **Locks:** Dateisperren im gesamten System; `a` nimmt alle geöffneten Dateien hinzu. Nicht unter Windows.
- **Details:** Enter öffnet den vollständigen Bericht mit Kindprozessen, geöffneten Dateien und Umgebungsvariablen.
- **Aktionen:** einen Prozess per Kill oder Terminate beenden, ihm ein Hangup oder Interrupt senden, ihn anhalten, fortsetzen oder per Renice umpriorisieren, jeweils nach einer Bestätigung, die ihn nennt. witr wendet keine Aktion auf sich selbst an, ebenso wenig auf die Shell und das Terminal, in denen es läuft. Unter Windows gibt es weder Hangup noch Interrupt.

Jeder Tab aktualisiert sich alle 3 Sekunden selbst, seltener, wenn der Rechner zu ausgelastet ist, um mitzuhalten. Die Farben passen sich einem hellen oder dunklen Terminal an.

### Tastenbelegung

| Wo | Tasten |
|-------|------|
| Überall | `1`–`4` wechseln den Tab (`1`–`3` unter Windows); `/` durchsucht den aktuellen Tab nach Zeilen, die alle eingegebenen Wörter in beliebiger Reihenfolge enthalten (`python 8000`); `q` oder Esc geht zurück oder beendet witr; Strg+C beendet witr immer |
| Listen | ↑/↓ oder `j`/`k` bewegen die Auswahl; Enter öffnet die Zeile; Tab, ←/→ oder `h`/`l` wechseln zwischen der Liste und ihrer Seitenleiste; `a` öffnet die Aktionen (Processes) oder zeigt alle Sockets (Ports) bzw. alle geöffneten Dateien (Locks) |
| Sortieren (erneut drücken kehrt um) | Processes: `p` PID, `n` Name, `u` Benutzer, `c` CPU, `m` Speicher, `t` Startzeit · Ports: `p` Port, `t` Protokoll, `n` Adresse, `s` Zustand · Containers: `i` ID, `n` Name, `r` Runtime, `g` Image, `s` Status · Locks: `p` PID, `n` Prozess, `t` Typ, `m` Modus, `f` Pfad |
| Prozessdetails | ↑/↓ scrollen; Tab, ←/→ oder `h`/`l` wechseln zwischen dem Bericht und den Umgebungsvariablen; `a` öffnet die Aktionen |
| Aktionen (nach `a`) | `k` Kill, `t` Terminate, `h` Hangup (SIGHUP), `i` Interrupt (SIGINT, wie Strg+C), `p` Pause, `r` Resume, `n` Renice; danach bestätigt `y`, `n` oder Esc bricht ab. Renice fragt stattdessen nach einem Nice-Wert (−20 bis 19) |

Die Maus funktioniert ebenfalls: Ein Klick wählt aus, ein Doppelklick öffnet, ein Klick auf einen Spaltenkopf sortiert.

---

## 6. Beispielausgaben

> 💡 Lernen Sie lieber durch Ausprobieren? Diese Beispiele stammen vom simulierten Rechner im [interaktiven Browser-Tutorial](https://pranshuparmar.github.io/witr/?lang=de), wo Sie sie selbst ausführen können. Für das echte witr gibt es einen [echten Linux-Rechner in Ihrem Browser-Tab](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Abfrage nach Name

```bash
witr node
```

```
Target      : node

Process     : node (pid 14233)
User        : deploy
Command     : node /srv/expense-manager/index.js
Started     : 2 days ago (Fri 2026-10-02 10:28:38 +00:00)

Why It Exists :
  systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)

Source      : pm2 (supervisor)
Description : Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service
Logs        : pm2 logs

Working Dir : /srv/expense-manager
Git Repo    : expense-manager (main)
Sockets     : 127.0.0.1:5000 (TCP | LISTENING, 2 connections)
              127.0.0.1:51744 → 127.0.0.1:5432 (TCP | ESTABLISHED)
```

---

### 6.2 Kurzausgabe

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Baumausgabe

```bash
witr --pid 40141 --tree
```

```
systemd (pid 1)
  └─ sshd (pid 711)
    └─ sshd (pid 40122)
      └─ sshd (pid 40140)
        └─ bash (pid 40141)
          ├─ python3 (pid 8123)
          └─ ngrok (pid 14290)
```

Der Baum enthält auch die direkten Kindprozesse des Ziels (bis zu 10).

---

### 6.4 Mehrere Treffer

```bash
witr ssh
```

```
Multiple matching processes found:

[1] sshd (pid 711), and 2 under it (pid 40122, 40140)
    sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups
[2] ssh (pid 27311)
    ssh -l backup 10.0.4.20 rsync --server -logDtpre.iLsfxCIvu --partial . /backups/uploads/

Re-run with:
  witr --pid <pid>

Or explain every match:
  witr all ssh
```

witr fragt nur nach, wenn die Treffer eigenständige Programme sind. Hat einer davon die anderen gestartet, so wie ein Server seine Worker startet, erklärt witr diesen und nennt die übrigen:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` und `--file` machen es genauso. `witr all nginx` erklärt jeden einzelnen Treffer.

Namen werden als Teilstrings abgeglichen, daher findet `ssh` auch jeden `sshd`; `witr ssh -x` trifft nur den ganzen Namen. Die genauen Regeln stehen unter [Einen Prozess finden](../docs/reference.md#finding-a-process).

---

### 6.5 Abfrage nach Datei

```bash
witr --file /var/lib/dpkg/lock
```

```
Target      : unattended-upgr

Process     : unattended-upgr (pid 33871)
User        : root
Command     : /usr/bin/python3 /usr/bin/unattended-upgrade --download-only
Started     : 4 min ago (Sun 2026-10-04 10:24:38 +00:00)

Why It Exists :
  systemd (pid 1) → unattended-upgr (pid 33871)

Source      : apt-daily-upgrade.service (systemd)
Description : Daily apt upgrade and clean activities
Unit File   : /lib/systemd/system/apt-daily-upgrade.service
Logs        : journalctl -u apt-daily-upgrade.service

Notes       : running as root
```

`--file` findet die Prozesse, die eine Datei geöffnet halten: eine Lock-Datei, ein Log, ein laufendes Programm (darum geht es bei „Text file busy“) oder den Server hinter einem Unix-Socket.

---

### 6.6 Abfrage nach Container

```bash
witr --container api
```

```
Target      : gunicorn

Process     : gunicorn (pid 3141)
User        : root
Container   : docker: expense-manager-api-1 (id 7c41e0b9a2d3)
Image       : expense-manager-api:1.4.2
Published   : 0.0.0.0:8081->8080/tcp
Compose File: /srv/expense-manager/docker-compose.yml
Compose Dir : /srv/expense-manager
Command     : /usr/local/bin/python /usr/local/bin/gunicorn app:app --bind 0.0.0.0:8080 --workers 2
Started     : 5 days ago (Tue 2026-09-29 10:28:38 +00:00)
Restarts    : 1 (policy: unless-stopped)

Why It Exists :
  systemd (pid 1) → containerd-shim (pid 3120) → gunicorn (pid 3141)

Source      : docker (container)
Logs        : docker logs expense-manager-api-1

Working Dir : /app

Notes       : running as root, no container healthcheck
```

Sucht einen Container nach Name, ID, Image, Befehl oder Compose-Projekt/-Service in jeder Runtime, die witr findet. Läuft der Container in einer VM (Docker Desktop, einer Podman-Machine, Apples `container`), zeigt witr stattdessen die Sicht der Runtime auf ihn.

---

### 6.7 Mehrere Eingaben

```bash
witr node --port 5432 --pid 8123
```

```
----- [name: node] -----
Target      : node

Process     : node (pid 14233)
...

----- [port: 5432] -----
Target      : postgres

Process     : postgres (pid 2010)
...

----- [pid: 8123] -----
Target      : python3

Process     : python3 (pid 8123)
...
```

Ziel-Flags lassen sich wiederholen und kombinieren, und jeder Ausgabemodus funktioniert mit mehreren Zielen. Ein fehlgeschlagenes Ziel zeigt seinen Fehler in einem eigenen Abschnitt.

---

### 6.8 Warnungen, Verbose und JSON

Der Standardbericht endet mit Hinweisen (Notes) und Warnungen (Warnings), sofern es welche gibt. Hinweise sind wissenswerte Fakten, die für viele Prozesse normal sind, etwa dass ein Prozess als root läuft (siehe 6.6). Warnungen sind Anzeichen dafür, dass etwas nicht stimmt, und lassen witr mit `1` enden. `--warnings` zeigt nur diese beiden:

```bash
witr --pid 5034 --pid 8123 --warnings
```

```
----- [pid: 5034] -----
Process     : PM2 v5.3.1: God (pid 5034)
Command     : PM2 v5.3.1: God Daemon (/home/deploy/.pm2)
Warnings    :
  • Process is running from a deleted binary (potential library injection or pending update)

----- [pid: 8123] -----
Process     : python3 (pid 8123)
Command     : python3 -m http.server 8000
Warnings    : No warnings.
Notes       : listening on all interfaces
```

Hier wurde Node.js aktualisiert, während PM2 weiterlief, daher läuft PM2 noch mit der alten Kopie.

<details>
<summary><strong><code>--verbose</code></strong>: ergänzt den Standardbericht um CPU, Speicher, I/O, geöffnete Dateien und Sperren, Dateideskriptoren, Threads und Kindprozesse</summary>
<br>

```bash
witr node --verbose
```

```
...                       (the report from 6.1)

CPU (avg)   : 2.3%

Memory:
  Virtual  : 1.1 GB
  Resident : 179.0 MB
  Shared   : 40.0 MB
  Code     : 80.0 MB
  Data     : 140.0 MB

I/O Statistics:
  Read  : 15.0 MB (2140 ops)
  Write : 4.0 MB (512 ops)

File Descriptors: 34/1024

Threads: 11
```
</details>

<details>
<summary><strong><code>--json</code></strong>: derselbe Bericht für Skripte und KI-Agenten (gekürzt)</summary>
<br>

```bash
witr --port 5000 --json
```

```
{
  "Target": { "Type": "port", "Value": "5000" },
  "ResolvedTarget": "node",
  "Process": {
    "PID": 14233,
    "PPID": 5034,
    "Command": "node",
    "Cmdline": "node /srv/expense-manager/index.js",
    "StartedAt": "2026-10-02T10:28:38Z",
    "User": "deploy",
    "WorkingDir": "/srv/expense-manager",
    "GitRepo": "expense-manager",
    "GitBranch": "main",
    "Sockets": [
      { "Port": 5000, "Address": "127.0.0.1", "State": "LISTEN", "Protocol": "TCP" },
      ...
    ],
    ...
  },
  "RestartCount": 0,
  "Ancestry": [
    { "PID": 1, "Command": "systemd", ... },
    { "PID": 5034, "Command": "PM2 v5.3.1: God", ... },
    { "PID": 14233, "Command": "node", ... }
  ],
  "Source": {
    "Type": "supervisor",
    "Name": "pm2",
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Worauf sich Skripte verlassen können, steht unter [8.3 JSON-Ausgabe](#83-json-ausgabe).
</details>

---

### 6.9 Alle Prozesse (`witr all`)

`witr all` erklärt jeden laufenden Prozess zu einem einzigen Zeitpunkt oder jeden, der zu einem Namen oder Filter passt. `--summary` zeigt den ganzen Rechner auf einen Blick, gruppiert danach, was den jeweiligen Prozess gestartet hat:

```bash
witr all --summary
```

```
Snapshot    : webbox · Sun 2026-11-29 10:15:02 +00:00

systemd · 20 processes
  postgresql@16-main.service      4  postgres
  nginx.service                   3  nginx
  ssh.service                     3  sshd
  containerd.service              2  containerd, containerd-shim
  session-3.scope                 2  rsync, ssh
  apt-daily-upgrade.service       1  unattended-upgr
  cron.service                    1  cron
  docker.service                  1  dockerd
  pm2-deploy.service              1  PM2 v5.3.1: God  ⚠ 1
  systemd-journald.service        1  systemd-journald
  systemd-logind.service          1  systemd-logind
ssh · 3 processes
  sshd                            3  python3, ngrok, bash
container · 1 process
  expense-manager-api-1 (docker)  1  gunicorn
init · 1 process
  systemd                         1  systemd
supervisor · 1 process
  pm2                             1  node

Processes   : 26
Warnings    : 1 process with warnings (witr all --warnings)
```

<details>
<summary><strong><code>--summary --tree</code></strong>: alle Prozesse in einem einzigen Baum, jeweils mit der Angabe, was sie gestartet hat</summary>
<br>

```bash
witr all --summary --tree
```

```
Snapshot    : webbox · Sun 2026-11-29 10:15:02 +00:00

systemd (pid 1)  init: systemd
├─ systemd-journald (pid 402)  systemd: systemd-journald.service
├─ systemd-logind (pid 455)  systemd: systemd-logind.service
├─ cron (pid 690)  systemd: cron.service
├─ sshd (pid 711)  systemd: ssh.service
│  └─ sshd (pid 40122)
│     └─ sshd (pid 40140)
│        └─ bash (pid 40141)  ssh: sshd
│           ├─ python3 (pid 8123)
│           └─ ngrok (pid 14290)
├─ nginx (pid 1201)  systemd: nginx.service
│  ├─ nginx (pid 1202)
│  └─ nginx (pid 1203)
├─ containerd (pid 1450)  systemd: containerd.service
├─ dockerd (pid 1480)  systemd: docker.service
├─ postgres (pid 2010)  systemd: postgresql@16-main.service
│  ├─ postgres (pid 2011)
│  ├─ postgres (pid 2012)
│  └─ postgres (pid 2013)
├─ containerd-shim (pid 3120)  systemd: containerd.service
│  └─ gunicorn (pid 3141)  container: expense-manager-api-1 (docker)
├─ PM2 v5.3.1: God (pid 5034)  systemd: pm2-deploy.service  ⚠ 1
│  └─ node (pid 14233)  supervisor: pm2
├─ ? (original parent exited)
│  └─ rsync (pid 27310)  systemd: session-3.scope
│     └─ ssh (pid 27311)
└─ unattended-upgr (pid 33871)  systemd: apt-daily-upgrade.service

Processes   : 26
Warnings    : 1 process with warnings (witr all --warnings)
```
</details>

Ohne `--summary` erhält jeder Prozess seinen eigenen Bericht oder die Ausgabe von `--short`, `--tree`, `--warnings` (nur Prozesse mit Warnungen) oder `--env`. Einige Anwendungsfälle:

```bash
witr all nginx                      # jeder nginx-Prozess, nicht nur der, der die übrigen gestartet hat
witr all --source unknown --short   # was nichts erklärt, je eine Zeile
witr all --listening                # alles, was lauscht, und warum es läuft
witr all --user postgres --since 1h # Prozesse eines Benutzers, die in der letzten Stunde gestartet wurden
witr all --parent 1234 --tree       # alles, was ein Prozess gestartet hat, direkt oder über andere
witr all --json | gzip > snapshot.json.gz   # ein Snapshot zum Aufbewahren und späteren Prüfen
```

witr führt keine Historie: Snapshots zu speichern und zu vergleichen, bleibt Ihnen überlassen. Die Filter finden Sie unter [7.1](#71-witr-all).

---

## 7. Flags & Optionen

```
  -c, --container strings   container(s) to look up (repeatable)
      --env                 show environment variables for the process
  -x, --exact               match the whole name, or a whole command-line argument (no substring search)
  -f, --file strings        file(s) held open by a process (repeatable)
      --force-color         colorize output even in a pipe or a file
  -h, --help                help for witr
  -i, --interactive         interactive mode (TUI)
      --json                show result as JSON
      --no-color            disable colorized output
  -p, --pid strings         pid(s) to look up (repeatable)
  -o, --port strings        port(s) to look up (repeatable)
  -s, --short               show only ancestry
  -t, --tree                show only ancestry as a tree
      --verbose             show extended process information
  -v, --version             version for witr
      --warnings            show only warnings and notes
```

- **Namen** werden als Teilstrings abgeglichen, zuerst mit den Prozessnamen und nur dann mit den Befehlszeilen, wenn kein Prozess den Namen hat.
- **Listen:** `--pid`, `--port` und `--container` akzeptieren auch kommagetrennte Werte (`--pid 1234,5678`). `--file` nimmt einen Pfad pro Flag, da ein Pfad ein Komma enthalten kann.
- **Ohne Ziel** öffnet sich die TUI. In einem Skript, einer Pipe oder in CI sowie mit einem Ausgabemodus wie `--json` ist das stattdessen ein Fehler (Exit-Code `4`).
- **Farbe** wird nur in einem Terminal verwendet. `--no-color` oder eine Umgebungsvariable `NO_COLOR` schaltet sie ab. `--force-color` behält sie in einer Pipe bei, etwa für einen Pager (`witr nginx --force-color | less -R`) oder die Vorschau von [fzf oder skim](../docs/reference.md#fzf-and-skim).

### 7.1 `witr all`

```
  -c, --container strings   only processes in these containers (repeatable)
      --env                 show environment variables for each process
  -x, --exact               match whole names, command-line arguments and container names (no substring search)
  -f, --file strings        only processes holding these files open (repeatable)
      --force-color         colorize output even in a pipe or a file
  -h, --help                help for all
      --json                show result as JSON
      --listening           only processes with a listening socket
      --no-color            disable colorized output
      --parent strings      only processes started by these pids, directly or through others (repeatable)
  -p, --pid strings         only these pids (repeatable)
  -o, --port strings        only processes on these ports, as witr --port finds them (repeatable)
  -s, --short               show only ancestry
      --since string        only processes started at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)
      --source strings      only processes started by these sources: container, ssh, shell, systemd, launchd, bsdrc, supervisor, cron, windows_service, init, unknown (repeatable)
      --summary             show the processes as a whole: grouped by source, or one tree with --tree
  -t, --tree                show only ancestry as a tree
  -u, --user strings        only processes owned by these users, by name or uid (repeatable)
      --verbose             show extended process information
      --warnings            show only processes with warnings
```

- Wird ein Filter wiederholt, genügt es, wenn einer seiner Werte zutrifft (`--user root --user www-data`); verschiedene Filter müssen alle zutreffen.
- Ein leerer Wert (`--pid "$PID"` bei nicht gesetztem `PID`) ist ein Fehler, niemals ein Filter, der stillschweigend auf alles passt.
- `--container` setzt voraus, dass die Prozesse des Containers auf diesem Host laufen (Linux, FreeBSD). Für einen Container in einer VM (Docker Desktop, macOS, Windows) verwenden Sie `witr --container <name>`.
- witr selbst und Kernel-Threads werden ausgelassen. Prozesse, die nicht gelesen werden können, stehen am Ende.

---

## 8. Ausgabeverhalten

### 8.1 Exit-Codes

| Code | Bedeutung |
|------|---------|
| 0 | Sauber: Prozess gefunden, keine Warnungen (Hinweise sind möglich) |
| 1 | Warnungen: Prozess gefunden, aber mit einer oder mehreren Warnungen |
| 2 | Nicht gefunden: kein passender Prozess, Dienst oder Container bzw. keiner, den Sie sehen dürfen (die Meldung sagt das dann) |
| 3 | Zugriff verweigert: unzureichende Berechtigungen oder eine Container-Runtime, die Sie abweist (mit sudo erneut versuchen; siehe [9.2](#92-hinweis-zu-berechtigungen)) |
| 4 | Ungültige Eingabe: fehlerhafte Argumente, oder mehrere eigenständige Programme passen |
| 5 | Interner Fehler: Ein unerwarteter Fehler ist aufgetreten, oder eine Container-Runtime hat nicht rechtzeitig geantwortet |
| 6 | Ursache unbekannt: Prozess gefunden, aber es lässt sich nicht zurückverfolgen, was ihn gestartet hat (die Warnungen nennen den Grund) |

Bei mehreren Zielen gewinnt das schwerwiegendste Ergebnis. „Ursache unbekannt“ rangiert über Warnungen, aber unter jedem Fehler (2 bis 5).

`witr all` endet immer mit `0`, wenn es gelaufen ist, ob mit oder ohne Warnungen. Es endet mit `2`, wenn seine Namen, `--pid`, `--port`, `--file` oder `--container` auf nichts passen (`3`, wenn Ihnen das Gesuchte möglicherweise verborgen ist), mit `4` bei ungültiger Eingabe und mit `5` oder `3`, wenn es die Prozessliste nicht lesen kann.

---

### 8.2 Abschnitte der Standardausgabe

| Abschnitt | Was er zeigt |
|---------|---------------|
| **Process** | Name, PID, Benutzer, Befehl, Startzeit und Zustand (`zombie`, `stopped`, `high-cpu`, `high-mem`). Sofern zutreffend: Neustarts mit der Restart-Policy, der Container mit seinem Image, seinen Ports und seinem Compose-Projekt sowie die Einschränkungen, denen der Prozess unterliegt (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | Die Kette der Prozesse, die zu diesem geführt hat. `? (original parent exited)` markiert, wo ein Glied fehlt, statt den Prozess als Urheber anzugeben, der ihn adoptiert hat |
| **Source** | Was den Prozess gestartet hat oder verwaltet, mit Unit-Datei, Zeitplan und Neustarteinstellung, sofern vorhanden |
| **Logs** | Wo seine Logs zu finden sind: die Dateien, in die seine Ausgabe geht, oder der Befehl, der sie anzeigt, etwa `journalctl -u nginx.service` |
| **Kontext** | Arbeitsverzeichnis, Git-Repository und -Branch sowie Sockets: zuerst lauschende Sockets, dann Verbindungen als `local → remote` |
| **Notes** | Fakten, die für viele Prozesse normal sind |
| **Warnings** | Anzeichen dafür, dass etwas nicht stimmt |

#### Source

witr nennt eine einzige primäre Quelle:

- systemd-Unit, launchd-Job, Windows-Dienst oder rc.d-Dienst unter FreeBSD
- Container (Docker, Podman, Kubernetes und andere) oder Snap-/Flatpak-Sandbox (Linux)
- Prozessmanager (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- Cronjob
- SSH-Sitzung, mit Remote-IP und Terminal
- interaktive Shell, mit ihrer tmux- oder screen-Sitzung
- `unknown`, wenn sich der startende Prozess beendet hat und nichts anderes die Herkunft erklärt

Neustarteinstellungen (`Restart=` von systemd, KeepAlive von launchd, die Wiederherstellungsaktionen eines Windows-Dienstes, die Policy eines Containers) werden so angezeigt, wie sie gespeichert sind. Sie versprechen nicht, dass ein beendeter Prozess neu gestartet wird.

#### Warnings

Jede dieser Warnungen lässt witr mit `1` enden (oder mit `6`, wenn sich nicht zurückverfolgen lässt, was den Prozess gestartet hat):

- Zombie-Prozess (defunct) oder gestoppter Prozess
- Dienst oder Container mehr als 5-mal neu gestartet
- Kein bekannter Supervisor oder Dienstmanager
- Ursprünglicher Elternprozess hat sich beendet
- Ausführbare Datei in einem temporären Verzeichnis oder seit dem Start gelöscht
- `LD_PRELOAD` (Linux, FreeBSD) oder `DYLD_*` (macOS) gesetzt, womit sich eine Bibliothek einschleusen lässt

#### Notes

Sie ändern den Exit-Code nicht:

- Läuft als root oder mit erhöhten Capabilities (Linux)
- Lauscht auf allen Schnittstellen
- Ungewöhnliches Arbeitsverzeichnis (`/tmp`, `/var/tmp` oder `/` ohne Dienstmanager)
- Mehr als 2 Stunden CPU-Zeit verbraucht, mehr als 1 GB Speicher belegt oder Laufzeit von mehr als 90 Tagen
- Kein Healthcheck für seinen Container konfiguriert
- Angehalten (Windows)

[Den Bericht lesen](../docs/reference.md#reading-the-report) erklärt jeden Teil im Detail.

---

### 8.3 JSON-Ausgabe

`--json` ist für Skripte und Tools gedacht, und seine Ausgabe ist ein Vertrag:

- **Stabil:** Feldnamen, ihre Bedeutung und ihre Typen. Neue Releases können Felder hinzufügen; ignorieren Sie also Felder, die Sie nicht kennen.
- **Nicht Teil des Vertrags:** Reihenfolge der Felder, Whitespace und der Wortlaut von Meldungen (`Error`, `Note`, `Notes`, `Description`, Warnungen). Werten Sie Felder und Exit-Codes aus, nicht Sätze.
- **Leere Werte** können `null` oder eine leere Liste sein oder ganz fehlen. Fehlt eine Zahl, konnte witr sie nicht lesen, oder das System liefert sie nicht; 0 ist eine echte 0.
- **Breaking Changes** erscheinen nur in einem Release, dessen Release Notes sie ausdrücklich nennen.

| Befehl | Ausgabe |
|---------|--------|
| `witr <target> --json` | Der vollständige Bericht: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` und der Rest. Umgebungsvariablen fehlen: Verwenden Sie dafür `--env --json` |
| `--short`, `--tree`, `--warnings` oder `--env` mit `--json` | Nur dieser Teil des Berichts |
| Eine fehlgeschlagene Suche | `{Target, Error}`, dazu `Matches`, wenn mehrere Programme passen |
| Mehrere Ziele | Eine Liste mit einem Eintrag pro Ziel, in der angegebenen Reihenfolge |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; mit `--summary` steht `Sources` anstelle von `Processes`, mit `--summary --tree` stattdessen `Tree` |

[JSON-Strukturen](../docs/reference.md#json-shapes) führt sie alle vollständig auf.

---

## 9. Plattformunterstützung

- **Linux:** x86_64, arm64, loong64, 32-Bit-x86, 32-Bit-ARM (ab ARMv6)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Kompatibilitätsmatrix

#### Auf allen Systemen

| Funktion | Linux | macOS | Windows | FreeBSD | Hinweise |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Suche nach Name, PID, Port, Datei oder Container | ✅ | ✅ | ✅ | ✅ | Mehrere auf einmal, beliebig kombiniert |
| Alle Prozesse auf einmal (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Vorfahren, beendete Elternprozesse | ✅ | ✅ | ✅ | ✅ | |
| Befehlszeile, Startzeit, Arbeitsverzeichnis | ✅ | ✅ | ✅ | ✅ | |
| Git-Repository und -Branch | ✅ | ✅ | ✅ | ✅ | |
| Lauschende Ports, Verbindungen | ✅ | ✅ | ✅ | ✅ | |
| Veröffentlichte Container-Ports | ✅ | ✅ | ✅ | ✅ | Werden auf den Container dahinter zurückgeführt |
| Dienstmanager | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows-Dienste, rc.d; mit Unit-Datei, Plist, Registrierungsschlüssel bzw. rc-Skript |
| Prozessmanager | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM und andere |
| Container | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl und Kubernetes (crictl) über ihre eigenen Befehle; Colima unter Linux und macOS; Incus, LXC und LXD unter Linux; Jails unter FreeBSD; Apples `container` unter macOS |
| SSH-Sitzungen | ✅ | ✅ | ✅ | ✅ | |
| CPU, Speicher, Zustand | ✅ | ✅ | ✅ | ✅ | |
| Einschränkungen eines Prozesses | ✅ | ✅ | ✅ | ✅ | AppArmor oder SELinux; App Sandbox, Hardened Runtime; Integritätsstufe; Capsicum, MAC-Label |
| Warnungen und Hinweise, JSON-Ausgabe | ✅ | ✅ | ✅ | ✅ | |
| Processes-, Ports- und Containers-Tab (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Je nach System

| Funktion | Linux | macOS | Windows | FreeBSD | Hinweise |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Cronjobs | ✅ | ✅ | ❌ | ✅ | |
| Zeitpläne | ✅ | ✅ | ❌ | ❌ | systemd-Timer, launchd-Intervalle und -Kalender |
| Neustarteinstellung | ✅ | ✅ | ✅ | ❌ | `Restart=` von systemd, KeepAlive von launchd, Wiederherstellungsaktionen von Windows. Die Restart-Policy eines Containers überall |
| Anzahl der Neustarts | ✅ | ⚠️ | ⚠️ | ⚠️ | systemd-Dienste unter Linux, Container überall. Unter FreeBSD nur Podman-Container von root, die mit `--container` abgefragt werden |
| Log-Speicherort | ✅ | ✅ | ⚠️ | ✅ | Windows: Ereignisanzeige für Dienste, aber nicht die Dateien, in die ein Prozess schreibt |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Name der tmux-/screen-Sitzung | ✅ | ✅ | ❌ | ✅ | |
| Umgebungsvariablen | ✅ | ⚠️ | ⚠️ | ✅ | macOS hält die seiner eigenen Programme privat, Windows die geschützter Prozesse |
| Erhöhte Capabilities | ✅ | ❌ | ❌ | ❌ | |
| Geöffnete Dateien (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: die Anzahl und die ersten zehn. Windows und FreeBSD: die Anzahl |
| Dateisperren, Locks-Tab | ✅ | ✅ | ❌ | ✅ | macOS: Einige Ordner erfordern Festplattenvollzugriff. FreeBSD: ab 13.2 |
| Prozessaktionen (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate ist dasselbe wie Kill, und es gibt weder Hangup noch Interrupt |

✅ Volle Unterstützung | ⚠️ Teilweise Unterstützung | ❌ Nicht verfügbar

### 9.2 Hinweis zu Berechtigungen

witr funktioniert ohne root, aber das System verbirgt möglicherweise die Prozesse anderer Benutzer vor ihm. Wenn sich das auf die Antwort auswirkt, weist witr darauf hin (oft mit Exit-Code `3`). Führen Sie es dann mit `sudo` aus, unter Windows in einem Terminal als **Administrator**, um auch den Rest zu sehen:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` unter sudo:** sudo durchsucht den Ordner nicht, in dem witr liegt (oft `~/go/bin`). Geben Sie den vollständigen Pfad an: `sudo "$(command -v witr)" [your arguments]`.
- **In einem Container** kann root die Prozesse anderer Benutzer meist ebenfalls nicht sehen. Starten Sie den Container mit `--cap-add SYS_PTRACE`.
- **Unter macOS** bleiben manche Systemprozesse selbst mit sudo privat. macOS 27 verbirgt außerdem die Sockets anderer Benutzer vor einer Kopie von witr, die neu signiert wurde oder in einem von Homebrew gebauten tmux läuft. witr weist dann darauf hin, und mit sudo sind sie sichtbar.
- **Container unter sudo:** witr fragt sowohl Ihr eigenes rootless Podman oder nerdctl als auch das von root ab.

> [!WARNING]
> Erlauben Sie niemandem, witr ohne Passwort mit `sudo` auszuführen, dem Sie nicht auch root anvertrauen würden: Der interaktive Modus kann jeden Prozess beenden oder anhalten.

Was jedes System verbirgt und wie witr Hilfsprogramme als root ausführt, steht unter [Was witr sehen kann](../docs/reference.md#what-witr-can-see).

---

## 10. Sponsoren

Besonderer Dank gilt allen, die **witr** unterstützt haben ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
