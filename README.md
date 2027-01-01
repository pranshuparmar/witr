<div align="center">

<!-- i18n-languages:start -->
**English** · [简体中文](i18n/README.zh-CN.md) · [Русский](i18n/README.ru.md) · [Français](i18n/README.fr.md) · [繁體中文](i18n/README.zh-TW.md) · [Español](i18n/README.es.md) · [日本語](i18n/README.ja.md) · [Português (Brasil)](i18n/README.pt-BR.md) · [한국어](i18n/README.ko.md) · [Deutsch](i18n/README.de.md) · [Українська](i18n/README.uk.md) · [Bahasa Indonesia](i18n/README.id.md) · [ไทย](i18n/README.th.md) · [עברית](i18n/README.he.md) · [Türkçe](i18n/README.tr.md) · [Italiano](i18n/README.it.md) · [العربية](i18n/README.ar.md)
<!-- i18n-languages:end -->

# witr

### Why is this running?
Trace any process, port, container, or file back to the exact chain that started it.<br>
One command, machine-readable JSON, or an [interactive TUI](#5-interactive-mode-tui).

[![Latest Release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Platforms](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-platform-support) <br> [![Package Managers](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr on Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go repository of the month on Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN of the Month on Hacker News, December 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Why is this running? Trace process, port, container or file. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-every-process-witr-all) for every process at once &nbsp;·&nbsp; 💥 [**`witr down`**](#610-what-isnt-running-witr-down) for what isn't running, and why &nbsp;·&nbsp; 🤖 [**AI agents**](#3-using-witr-with-ai-coding-agents) with JSON, a skill and an MCP server &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-using-witr-in-github-actions) with setup-witr

### 🎮 [**Try witr in your browser →**](https://pranshuparmar.github.io/witr/)
*Investigate a simulated Linux box in a guided tutorial or a free-play sandbox, no install required.*<br>
*Or run the real witr on a [**real Linux machine inside your browser tab**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/"><img width="1232" alt="witr's interactive TUI, witr all --listening --summary --tree showing what started every listening process, witr --port 5000 --short tracing a port to node through PM2, and a GitHub Actions workflow using setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Purpose**](#1-purpose) • [**Installation**](#2-installation) • [**AI Agents**](#3-using-witr-with-ai-coding-agents) • [**GitHub Actions**](#4-using-witr-in-github-actions) • [**TUI**](#5-interactive-mode-tui)
<br>
[**Examples**](#6-example-outputs) • [**Flags**](#7-flags--options) • [**Output Behavior**](#8-output-behavior) • [**Platforms**](#9-platform-support) • [**Sponsors**](#10-sponsors)

</div>

---

## 1. Purpose

**witr** exists to answer a single question:

> **Why is this running?**

When something is running on a system, there is always a cause. It is often indirect, or spread across supervisors, containers, services and shells.

Existing tools (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) show _what_ is running and leave you to work out _why_ by combining their outputs.

**witr** makes that cause explicit. Ports, services, containers and files all map back to a **PID**, and witr answers:

1. What is running?
2. What started it?
3. What manages it?
4. What context does it belong to?
5. What else is running on this system, and why?
6. If it isn't running: how did it end, who or what ended it, and what is in its way now?

The answer comes as a single human-readable report, as JSON for scripts and AI agents, or in an **interactive TUI dashboard**.

```bash
witr node                 # why is this node process running?
witr --port 8080          # what is holding port 8080, and why?
witr --pid 1234 --tree    # its ancestry and children as a tree
witr --container redis    # a container, across Docker, Podman, Kubernetes and more
witr all --summary --tree # every process on the machine, and why each one runs
witr nginx                # nginx isn't running? how it ended, and what ended it
witr down                 # everything that failed, crashed or was killed since the system started
witr --port 8080 --json   # the same answer for scripts and AI agents
witr                      # browse everything in the interactive TUI
```

witr only reads, and it has no telemetry. It stops or changes a process only when you tell it to in the interactive view.

> 📖 Curious how witr came to be? [Read the story](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Installation

witr is distributed as a single static binary for Linux, macOS, FreeBSD, and Windows. From 0.4.0 on, every file a release lists in its `SHA256SUMS` also carries a [build attestation](https://github.com/pranshuparmar/witr/attestations): a signed record that witr's own release workflow built it. [Manual Installation](#23-source--manual-installation) shows how to check it.

It's also packaged by many distributions and package managers (status on [Repology](https://repology.org/project/witr/versions)); community packages may lag GitHub releases.

> [!TIP]
> If you use a package manager (Homebrew, Conda, Winget, etc.), we recommend installing via that for easier updates. Otherwise, the install script is the quickest way to get started.

---

### 2.1 Quick Install

#### Unix (Linux, macOS & FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Script Details</summary>

The script will:
- Detect your operating system (`linux`, `darwin` or `freebsd`)
- Detect your CPU architecture (`amd64` or `arm64`; on Linux also `loong64`, `386` for 32-bit x86, and `armv6` for 32-bit ARM, ARMv7 included)
- Download the latest released binary and man pages
- Verify them against the release's `SHA256SUMS`, and stop if they don't match
- Install it to `/usr/local/bin/witr`
- Install the man pages (`witr.1` and one per subcommand, such as `witr-all.1`) to `/usr/local/share/man/man1/`

On FreeBSD the script needs `bash` and `curl`, which the base system doesn't have: `pkg install bash curl` first, or install witr with `pkg install witr` (below).

To install somewhere else, such as `~/.local` (no sudo needed), set `INSTALL_PREFIX` on `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Script Details</summary>

The script will:
- Detect your CPU architecture (`amd64` or `arm64`)
- Download the latest release's zip
- Verify it against the release's `SHA256SUMS`, and stop if it doesn't match
- Extract `witr.exe` to `%LocalAppData%\witr\bin`
- Add that folder to your user `PATH`

</details>

#### With an AI coding agent

Paste this into your agent (Claude Code, Codex, Cursor and others). It installs witr and learns how to use it:

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

An agent can't type the password that `sudo` asks for. It can install without one through a package manager such as Homebrew, or with the script and `INSTALL_PREFIX="$HOME/.local"` (see Script Details above). Then `witr skill` prints the guide to read.

---

### 2.2 Package Managers

<details>
<summary><strong>APT (Debian, Ubuntu & Derivatives)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Install **witr** from its own apt repository, which has every new release right away (Debian 11, Ubuntu 20.04 and later, and derivatives; amd64, arm64, loong64, i386 and armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

`sudo apt upgrade` then keeps it up to date. The repository is part of witr's GitHub releases and has only the latest version. apt checks each download against the release's signed package list.

Debian and Ubuntu also package **witr** themselves (Ubuntu 26.04+, Debian testing and sid), as do derivatives like Kali Linux, Devuan, and Raspbian. A distribution release keeps the version it came out with, so this one can be several versions behind:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS & Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


You can install **witr** using [Homebrew](https://brew.sh/) on macOS or Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


You can install **witr** using [MacPorts](https://www.macports.org/) on macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux & Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


You can install **witr** using [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/), or [pixi](https://pixi.prefix.dev/latest/) on macOS, Linux, and Windows:

```bash
conda install -c conda-forge witr
# alternatively using mamba
mamba install -c conda-forge witr
# alternatively using pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


On Arch Linux and derivatives, install from the [AUR package](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# alternatively using paru
paru -S witr-bin
# or use your preferred AUR helper
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


You can install **witr** via [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (Cross-platform)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

You can install **witr** using [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


You can install **witr** on FreeBSD from the [FreshPorts port](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# or
pkg install sysutils/witr
```

Or build from Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


You can install **witr** using [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


You can install **witr** using [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


You can install **witr** from the [AOSC OS repository](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


You can install **witr** from the [GNU Guix repository](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS & Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

You can install **witr** from [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Try it in a temporary shell
nix-shell -p witr

# Or install it into your profile
nix profile install nixpkgs#witr
```

On NixOS, add it to your system configuration:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (gentoo-zh overlay)</strong></summary>
<br>


On Gentoo, **witr** is in the [gentoo-zh](https://github.com/microcai/gentoo-zh) community overlay ([package](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), built from source:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

It's keyworded for testing; on a stable system, accept it first:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

You can install **witr** using [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux & Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

You can install **witr** using [aqua](https://aquaproj.github.io/):

```bash
# Add package
aqua g -i pranshuparmar/witr

# Install the packages aqua.yaml lists
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

You can install **witr** using [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

You can install **witr** using [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# on mise older than 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS & Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

You can install **witr** using [pkgx](https://pkgx.sh/)'s `pkgm`:

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Prebuilt Packages (deb, rpm, apk)</strong></summary>
<br>

**witr** provides native packages for major Linux distributions: `.deb`, `.rpm` and `.apk` files for amd64, arm64, loong64, 32-bit x86 (`386`) and 32-bit ARM (`armv6`, which also runs on ARMv7) on the [GitHub releases page](https://github.com/pranshuparmar/witr/releases/latest). Their names carry the version, so this looks the latest one up in the release's `SHA256SUMS` and checks the download against it:

```bash
FORMAT=deb   # deb, rpm or apk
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

Then install it:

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

On 32-bit ARM and x86:

- A 32-bit system can run on a 64-bit kernel, as 32-bit Raspberry Pi OS does on newer models. `uname -m` then names the kernel, so set `ARCH="armv6"` or `ARCH="386"` yourself.
- Alpine takes only packages made for its exact architecture, so its ARMv7 edition refuses the `armv6` one. Use the install script there.
</details>

---

### 2.3 Source & Manual Installation

<details>
<summary><strong>Go (cross-platform)</strong></summary>
<br>

You can install the latest version directly from source:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

It needs Go 1.26 or later, and puts `witr` in `$(go env GOBIN)`, or `$(go env GOPATH)/bin` when that's unset, which must be on your `PATH`.
</details>

<details>
<summary><strong>Manual Installation</strong></summary>
<br>

If you prefer manual installation, follow these simple steps for your platform:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Determine OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Download the binary, under the name SHA256SUMS lists it by, and SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verify checksum (Optional; stop here if it doesn't say OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# With the GitHub CLI, also check that witr's release workflow built it (witr 0.4.0 and later)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Rename and install
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Install the man pages (Optional): witr.1 and one per subcommand, such as witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Cleanup
rm SHA256SUMS
```

If you ship witr inside something of your own, ship `witr-licenses.txt` from the same release with it: it holds the license texts of witr and of everything built into it. The packages and the Windows zips already contain it.

**Windows (PowerShell)**

```powershell
# 1. Determine Architecture
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Download the zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verify checksum (Optional; stop here if it doesn't say OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# With the GitHub CLI, also check that witr's release workflow built it (witr 0.4.0 and later)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Extract the zip into a folder of its own
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Install to local bin directory
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Add to User Path (Persistent)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Cleanup
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Run Without Installation

<details>
<summary><strong>Download the file and run it</strong></summary>
<br>

witr is a single file that needs nothing else, so you can download it, run it, and delete it when you're done.

**Unix (Linux, macOS, FreeBSD)**

```bash
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o witr
chmod +x witr
./witr --port 8080
```

The Linux file runs on every distribution, Alpine included. You can also copy it to another Linux machine with the same kind of processor, such as a server without internet access:

```bash
scp witr user@server:/tmp/witr
ssh user@server /tmp/witr all --summary
```

**Windows (PowerShell)**

```powershell
$Arch = $env:PROCESSOR_ARCHITECTURE.ToLower()
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/witr-windows-$Arch.zip" -OutFile witr.zip
Expand-Archive witr.zip -DestinationPath witr
.\witr\witr.exe --port 8080
```

To check a download before running it, see step 3 of the manual installation in [2.3](#23-source--manual-installation).

</details>

<details>
<summary><strong>Nix</strong></summary>
<br>

If you use Nix, you can run **witr** without installation from nixpkgs' prebuilt package:

```bash
nix run nixpkgs#witr -- --help
```

Or build it from source with witr's own flake:

```bash
nix run github:pranshuparmar/witr -- --help
```

To install the flake's build into your profile instead, with its man pages and shell completions:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

If you use [pixi](https://pixi.prefix.dev/latest/), you can run without installation on Linux, macOS or Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

If you use [pkgx](https://pkgx.sh/), you can run without installation on macOS or Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Other Operations

<details>
<summary><strong>Verify Installation</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS and FreeBSD
```
</details>

<details>
<summary><strong>Shell Completions</strong></summary>
<br>

`witr` completes its subcommands and flags, running PIDs for `--pid` and `--parent`, listening ports for `--port`, and `witr all --source` values. The deb, rpm and apk packages, Homebrew and the Nix flake install the scripts for Bash, Zsh and Fish; otherwise add the line for your shell:

**Bash** (needs the `bash-completion` package; on macOS, use Zsh or Homebrew's `bash` with `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

The first line enables `compinit`; leave it out if your `~/.zshrc` already runs it.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# To make it permanent:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# To make it permanent:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

If new windows then say that running scripts is disabled, allow your own profile with `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Uninstallation</strong></summary>
<br>

If you installed via a package manager (Homebrew, Conda, etc.), please use the respective uninstall command (e.g., `brew uninstall witr`). With witr's apt repository, remove its two files too:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

To completely remove script/manual installation of **witr**:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

If you installed with `INSTALL_PREFIX`, use that folder in place of `/usr/local` (without `sudo` when the folder is yours).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Remove the install directory from your User PATH
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Using witr with AI Coding Agents

AI coding agents (Claude Code, Codex, Cursor and others) regularly run into busy ports, leftover dev servers and confusing containers, and chain `lsof`, `ps`, `netstat` and `docker ps` to work them out. witr answers in one command:

- **`--json`** prints the full report, and a failed lookup as `{Target, Error}`, with `NotRunning` when the system has on record how what you asked for ended. `witr all --json` does the same for every process, or every one matching a name or filter. See [8.3 JSON Output](#83-json-output).
- **Exit codes** say what happened without parsing any text. Exit code `1` means the process was found and has warnings; it is not a failure of witr. See [8.1 Exit Codes](#81-exit-codes).
- **`witr mcp`** lets an AI app ask witr directly, on this machine or on your servers. See [MCP server](#mcp-server).
- **Docs for agents:** [llms.txt](llms.txt) lists every page as plain Markdown, and [witr in detail](docs/reference.md) has the exact rules, every JSON shape and what each system hides.

If witr isn't installed yet, [one sentence](#with-an-ai-coding-agent) has your agent install it and read its guide.

Add a short note like this to your project's agent instructions (`AGENTS.md`, `CLAUDE.md` or similar):

```markdown
## Process and port debugging

Use `witr` instead of chaining lsof/ps/netstat/docker commands:

- Port already in use: `witr --port <PORT> --json`
- Unknown or stuck process: `witr <name> --json`, or `witr --pid <PID> --tree`
- Container: `witr --container <name or ID> --json`
- Every match of a name, or everything running: `witr all <name> --json`,
  `witr all --json` (filters: --user, --source, --listening, --since, --parent)
- A service, container or process that should be running and isn't:
  `witr <name> --json` says why in `NotRunning`; `witr down --json` lists all

Exit codes: 0 found, 1 found with warnings (not a failure), 2 not found,
3 permission denied (retry with sudo), 4 ambiguous name or bad input
(re-run with --pid, or witr all <name>), 5 internal error (retry),
6 found but what started it can't be traced. witr all exits 0 whenever
it ran, and 2 when its targets match nothing. witr down exits 1 when
anything is down, 0 when nothing is. Run `witr --help` for all options.
```

### Official agent skill

For fuller guidance, install the official skill: it tells an agent which command fits the situation, how to read the JSON and exit codes, and to ask before stopping anything witr finds. The `witr` binary still needs to be installed.

- **Claude Code:** run `/plugin marketplace add pranshuparmar/witr`, then `/plugin install witr@witr`.
- **Other agents that read Agent Skills, or a manual install:** copy [`plugins/witr/skills/witr`](plugins/witr/skills/witr) into the agent's skills folder (for Claude Code, `~/.claude/skills/`).
- **From witr itself:** `witr skill` prints the guide that matches the witr you have, with no network. An agent can run it, or save it with `witr skill > SKILL.md`. In Windows PowerShell 5.1, whose `>` writes UTF-16, save it with `cmd /c "witr skill > SKILL.md"`.

### MCP server

`witr mcp` lets AI apps that speak the [Model Context Protocol](https://modelcontextprotocol.io) ask witr on their own: "what is on port 3000?", "is node running on any of my servers?", "why did nginx stop on web1?". You add it to the app once, and the app starts it when needed.

In Claude Code:

```bash
claude mcp add witr -- witr mcp
```

Most other apps take the same thing in their settings:

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

The second entry is how you ask **other machines**: one entry per server that has witr, over the `ssh` login you already use. It must log in without asking anything (a key, not a password).

The app gets three tools: `explain`, for one port, PID, name, file or container, which also says why one [isn't running](#610-what-isnt-running-witr-down); `list`, for everything running or everything that matches a filter; and `down`, for what failed, crashed or was killed and is still down. They answer with the same JSON as the command line, shortened.

- **It only reads.** Nothing can be stopped or changed through it, and it never shows environment variables. It opens no port: only the app that started it can talk to it.
- **The app sees what `witr --json` prints,** command lines included, and these sometimes hold passwords or tokens.
- **It has the rights of the user who runs the app.** When something is hidden, the answer says so, with the command to run yourself.

The tools' arguments and answers are in [witr in detail](docs/reference.md#mcp-server).

---

## 4. Using witr in GitHub Actions&nbsp;[![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI jobs often fail for reasons witr explains in one command, such as a port that an earlier step's server still holds, or processes piling up on a self-hosted runner.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installs and verifies witr on Linux, macOS and Windows runners. For example, to explain a busy port when a step fails:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` keeps witr's own exit code from failing the step (see [8.1 Exit Codes](#81-exit-codes)). When it was the database that went down, `witr down || true` says why.

On a self-hosted runner, `witr all` lists what a job left running, and what started each process. It exits 0 whenever it runs, so it needs no `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[setup-witr's README](https://github.com/pranshuparmar/setup-witr#recipes) has more recipes, such as keeping a snapshot of every process with the job's results.

---

## 5. Interactive Mode (TUI)

Running `witr` with no arguments, or with `-i`, opens a live terminal dashboard. Add a target to open it there: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` or `witr -i --file <path>`.

- **Processes:** every process, sortable and searchable, with the highlighted one's source and ancestry beside it.
- **Ports:** listening ports and the processes that own them; `a` shows every socket.
- **Containers:** running containers from every runtime witr finds, in one list.
- **Locks:** file locks across the system; `a` adds every open file. Not on Windows.
- **Down:** what failed, crashed or was killed since the system started and isn't running now; Enter opens why, with its last output.
- **Details:** Enter opens the full report, with child processes, open files and environment variables.
- **Actions:** kill, terminate, hang up, interrupt, pause, resume or renice a process, after a confirmation that names it. witr won't act on itself or on the shell and terminal it runs in. Windows has no hang up or interrupt.

Every tab refreshes by itself every 3 seconds (Down every 15), less often when the machine is too busy to keep up or a list takes long to read. The colors follow the terminal's background.

### Keys

| Where | Keys |
|-------|------|
| Everywhere | `1`–`5` switch tabs (`1`–`4` on Windows); `/` searches the current tab for rows with every word typed, in any order (`python 8000`); `?` lists the keys that work on the screen you are on; `q` or Esc goes back or quits; Ctrl+C always quits |
| Lists | ↑/↓ or `j`/`k` move; Enter opens the row; Tab, ←/→ or `h`/`l` move between the list and its side panel; `a` opens the actions (Processes), or shows all sockets (Ports) or open files (Locks) |
| Sorting (again to reverse) | Processes: `p` PID, `n` name, `u` user, `c` CPU, `m` memory, `t` start time · Ports: `p` port, `t` protocol, `n` address, `s` state · Containers: `i` ID, `n` name, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` process, `t` type, `m` mode, `f` path · Down: `t` time, `n` name, `s` state, `r` source |
| Process details | ↑/↓ scroll; Tab, ←/→ or `h`/`l` switch between the report and the environment variables; `a` opens the actions |
| Actions (after `a`) | `k` kill, `t` terminate, `h` hang up (SIGHUP), `i` interrupt (SIGINT, as Ctrl+C), `p` pause, `r` resume, `n` renice; then `y` confirms, and `n` or Esc cancels. Renice asks for a nice value (−20 to 19) instead |

The mouse works too: click to select, double-click to open, click a column header to sort.

---

## 6. Example Outputs

> 💡 Prefer learning by doing? These examples come from the simulated box in the [interactive browser tutorial](https://pranshuparmar.github.io/witr/), where you can run them yourself. For the real witr, there's a [real Linux machine in your browser tab](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Name Based Query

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

### 6.2 Short Output

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Tree Output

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

The tree includes the target's direct child processes (up to 10).

---

### 6.4 Multiple Matches

```bash
witr node
```

```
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

witr asks only when separate programs match equally well, and shows what started each. Processes that the same parent started with the same command line share an entry, with every PID: `nginx (pid 1202, 1203)`.

When one match started the others, as a server starts its workers, witr explains that one and names the rest:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` and `--file` do the same. `witr all nginx` explains each one.

**The closest match wins.** A process, service or script of that name comes before one that only has it as part of a longer name. `witr ssh` explains `ssh`, and names `sshd` beside it:

```
Process     : ssh (pid 27311)
Near matches: sshd (pid 711)
```

**A mention isn't a match.** When the word is only somewhere on a command line, witr says so (exit `2`) instead of explaining the wrong process:

```
no running process or service named "expense"

1 process mentions it on its command line:
  systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
    node /srv/expense-manager/index.js

If that's what you mean, run:
  witr --pid 14233
```

**A mistype gets a hint.** When a lookup finds nothing, witr checks what else you may have meant, and gives the whole command to run:

```
no running process or service named "localhost:5432"

Did you mean:
  witr --port 5432    postgres (pid 2010) uses port 5432
```

It does the same for a mistyped name (`ngnix`), a bare port or PID, a file, a container's name and a mistyped option (`--prot`). Names, ports in use, files and containers are checked first, so what it suggests for them is there.

`witr ssh -x` matches only the whole name. [Finding a process](docs/reference.md#finding-a-process) has the exact rules.

---

### 6.5 File Based Query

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

`--file` finds the processes that hold a file open: a lock file, a log, a running program (what "Text file busy" is about), or the server behind a Unix socket.

---

### 6.6 Container Based Query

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

Looks up a container by name, ID, image, command or Compose project/service in every runtime witr finds. When the container runs inside a VM (Docker Desktop, a Podman machine, Apple's `container`), witr shows the runtime's view of it instead.

---

### 6.7 Multiple Inputs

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

Target flags repeat and mix, and every output mode works with several targets. A target that fails shows its error in its own section.

---

### 6.8 Warnings, Verbose and JSON

The standard report ends with notes and warnings, when there are any. Notes are facts worth knowing that are normal for many processes, such as running as root (see 6.6). Warnings are signs that something is wrong, and make witr exit `1`. `--warnings` shows only the two:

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

Here Node.js was updated while PM2 kept running, so PM2 still runs the old copy.

<details>
<summary><strong><code>--verbose</code></strong>: adds CPU, memory, I/O, open files and locks, file descriptors, threads and child processes to the standard report</summary>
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
<summary><strong><code>--json</code></strong>: the same report for scripts and AI agents (trimmed)</summary>
<br>

```bash
witr --port 5000 --json
```

```
{
  "$schema": "https://pranshuparmar.github.io/witr/schema/1/report.json",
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
  "Warnings": [],
  ...
}
```

[8.3 JSON Output](#83-json-output) says what scripts can rely on.
</details>

---

### 6.9 Every Process (`witr all`)

`witr all` explains every running process at one moment, or every one that matches a name or filter. `--summary` shows the whole machine at a glance, grouped by what started each process:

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
<summary><strong><code>--summary --tree</code></strong>: every process as one tree, labelled with what started it</summary>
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
│  └─ nginx (pid 1202, 1203)
├─ containerd (pid 1450)  systemd: containerd.service
├─ dockerd (pid 1480)  systemd: docker.service
├─ postgres (pid 2010)  systemd: postgresql@16-main.service
│  └─ postgres (pid 2011, 2012, 2013)
├─ containerd-shim (pid 3120)  systemd: containerd.service
│  └─ gunicorn (pid 3141)  container: expense-manager-api-1 (docker)
├─ PM2 v5.3.1: God (pid 5034)  systemd: pm2-deploy.service  ⚠ 1
│  └─ node (pid 14233)  supervisor: pm2
├─ rsync (pid 27310)  (parent exited)  systemd: session-3.scope
│  └─ ssh (pid 27311)
└─ unattended-upgr (pid 33871)  systemd: apt-daily-upgrade.service

Processes   : 26
Warnings    : 1 process with warnings (witr all --warnings)
```
</details>

Without `--summary`, each process gets its own report, or `--short`, `--tree`, `--warnings` (only processes with warnings) or `--env`. Some uses:

```bash
witr all nginx                      # every nginx process, not only the one that started the rest
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

With `--listening`, `--summary` and `--summary --tree` show each program's ports beside it, such as `nginx (pid 1201)  :80, :443`. Ports whose process your user may not see are listed apart, by owner; `sudo` may show the rest.

witr keeps no history: storing and comparing snapshots is up to you. The filters are in [7.1](#71-witr-all).

---

### 6.10 What Isn't Running (`witr down`)

When nothing you name is running, witr looks for how it ended. Here a web server can't start, because another one has its port:

```bash
witr web
```

<details>
<summary>Output</summary>

```
Target      : web

Not Running : web.service [failed]
Description : The shop's web server
Command     : /usr/bin/python3 -m http.server 8080
Started     : 2 min ago (Thu 2026-12-24 18:07:52 +00:00)
Ended       : 2 min ago (Thu 2026-12-24 18:07:52 +00:00), after 42 ms
Restarts    : 5 (policy: on-failure)

Why It Isn't Running :
  node (pid 990) holds port 8080, which its command names → python3 (pid 5428) exited with code 1 → systemd (pid 1) gave up after 5 restarts

Source      : web.service (systemd)
Unit File   : /etc/systemd/system/web.service
Starts      : at boot
Logs        : journalctl -u web.service

Last Output :
    File "/usr/lib/python3.12/socketserver.py", line 473, in server_bind
      self.socket.bind(self.server_address)
  OSError: [Errno 98] Address already in use
```
</details>

It works for services, launchd jobs, containers and plain programs, by name, `--pid`, `--container`, or the `--port` a stopped container publishes. The exit code stays `2`: it isn't running.

`witr down` lists everything that ended since the system started without anyone asking for it, and hasn't come back:

```bash
witr down
```

<details>
<summary>Output</summary>

```
Down        : shop · Thu 2026-12-24 18:10:14 +00:00

report.service [killed] systemd · just now
  it went over its memory limit of 60 MB → the kernel killed python3 (pid 5432), which had 59 MB

web.service [failed] systemd · 2 min ago
  node (pid 990) holds port 8080, which its command names → python3 (pid 5428) exited with code 1 → systemd (pid 1) gave up after 5 restarts
  │ OSError: [Errno 98] Address already in use

cache [crashed] docker · 9 min ago
  redis-server crashed with SIGSEGV (exit code 139)

Total       : 3 down since the system started
```
</details>

witr records nothing for this. It reads what the system already keeps: the service manager, its journal or event log, the kernel's messages, crash reports, `sudo`'s log and the container runtimes. Where none of them says how something ended, neither does witr. [When it isn't running](docs/reference.md#when-it-isnt-running) has the sources on each system.

---

## 7. Flags & Options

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

- **Names:** the closest match wins, from a process, service or script of that name to a part of one. An argument or file on the command line (`witr checkout.jar`) counts only when no process has the name. `witr all <name>` explains every match, the closest first.
- **A process named like one of witr's own commands** (`all`, `down`, `skill`, `mcp`, `completion`, `help`) needs `--` before its name: `witr -- all`. Other flags go before the `--`.
- **Lists:** `--pid`, `--port` and `--container` also take comma-separated values (`--pid 1234,5678`). `--file` takes one path per flag, since a path may contain a comma.
- **No target** opens the TUI. In a script, a pipe or CI, or with an output mode such as `--json`, it's an error instead (exit `4`).
- **Color** is used only in a terminal that has colors. `--no-color` or a `NO_COLOR` environment variable turns it off. `--force-color` keeps it in a pipe, for a pager (`witr nginx --force-color | less -R`) or the preview of [fzf or skim](docs/reference.md#fzf-and-skim).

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

- Repeating a filter matches any of its values (`--user root --user www-data`); different filters must all match.
- An empty value (`--pid "$PID"` with `PID` unset) is an error, never a filter that quietly matches everything.
- `--container` needs the container's processes to run on this host (Linux, FreeBSD). For a container in a VM (Docker Desktop, macOS, Windows), use `witr --container <name>`.
- witr itself and kernel threads are left out. Processes that can't be read are listed at the end.

### 7.2 `witr down`

```
      --force-color    colorize output even in a pipe or a file
  -h, --help           help for down
      --json           show result as JSON
      --no-color       disable colorized output
  -s, --short          show one line each
      --since string   only what ended at or after a time (2026-11-29 10:00) or within a duration (90m, 1h, 2d)
      --verbose        show more of each program's last output
```

It takes no names: `witr <name>` explains one thing that isn't running in full. For a process that is itself called `down`, use `witr --exact -- down`.

### 7.3 Other commands

| Command | What it does |
|---------|--------------|
| `witr skill` | Prints the [guide for AI agents](#official-agent-skill) |
| `witr mcp` | Answers an AI app, as an [MCP server](#mcp-server) |
| `witr completion <shell>` | Prints the completion script for bash, zsh, fish or PowerShell |

---

## 8. Output Behavior

### 8.1 Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Clean: process found, no warnings (it may have notes) |
| 1 | Warnings: process found but has one or more warnings |
| 2 | Not found: no matching process, service or container (a word that is only mentioned on a command line is no match), or none you may see (the message then says so) |
| 3 | Permission denied: insufficient privileges, or a container runtime that refuses you (retry with sudo; see [9.2](#92-permissions-note)) |
| 4 | Invalid input: bad arguments, or several separate programs match equally well |
| 5 | Internal error: an unexpected failure occurred, or a container runtime, or macOS's lsof, didn't answer in time |
| 6 | Cause unknown: process found, but what started it can't be traced (its warnings say why) |

With several targets, the most severe result wins. Cause unknown ranks above warnings but below every failure (2 to 5).

`witr all` exits `0` whenever it ran, with or without warnings. It exits `2` when its names, `--pid`, `--port`, `--file` or `--container` match nothing (`3` when what you asked for may be hidden from you), `4` on bad input, and `5` or `3` when it can't read the process list.

A lookup that explains why something isn't running still exits `2`. `witr down` exits `1` when anything is down, `0` when nothing is, and `4` on bad input.

---

### 8.2 Standard Output Sections

| Section | What it shows |
|---------|---------------|
| **Process** | Name, PID, user, command, start time and health (`zombie`, `stopped`, `high-cpu`, `high-mem`). Where they apply: restarts with the restart policy and how the last run ended, the container with its image, ports and Compose project, and how the process is confined (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | The chain of processes that led to this one. `? (original parent exited)` marks where a link is gone, instead of crediting whatever adopted the process |
| **Source** | What started or manages the process, with its unit file, schedule and restart setting where there are any |
| **Logs** | Where to read its logs: the files its output goes to, or the command that shows them, such as `journalctl -u nginx.service` |
| **Login** | For a process that comes from an SSH login: who logged in and from which address. With `sudo` also how: a password, or which key ([details](docs/reference.md#ssh-logins)) |
| **Clues** | For a process whose starter has exited: what its environment still says about where it was started, such as an npm script, an AI coding agent, a CI job, `sudo` or a terminal |
| **Context** | Working directory, Git repository and branch, and sockets: listeners first, then connections as `local → remote` |
| **Notes** | Facts that are normal for many processes |
| **Warnings** | Signs that something is wrong |

For something that isn't running, the report has **Not Running** (its name and state, and its last run), **Why It Isn't Running** (what led to the end, from what came first to what keeps it down now), Source, and **Last Output**.

#### Source

witr names one primary source:

- systemd unit, launchd job, Windows service or FreeBSD rc.d service
- container (Docker, Podman, Kubernetes and others), or Snap/Flatpak sandbox (Linux)
- process manager (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- SSH session, with the remote IP and terminal
- interactive shell, with its tmux or screen session
- `unknown`, when the process that started it has exited and nothing else explains it

Restart settings (systemd's `Restart=`, launchd's KeepAlive, a Windows service's recovery actions, a container's policy) are shown as they are stored. They don't promise that a killed process comes back.

#### Warnings

Any of them makes witr exit `1` (or `6` when what started the process can't be traced):

- Zombie (defunct) or stopped process
- Service or container restarted more than 5 times
- No known supervisor or service manager
- Original parent process has exited
- Executable in a temporary directory, or deleted since it started
- `LD_PRELOAD` (Linux, FreeBSD) or `DYLD_*` (macOS) set, which can inject a library

#### Notes

They don't change the exit code:

- Running as root, or with elevated capabilities (Linux)
- Listening on all interfaces
- Unusual working directory (`/tmp`, `/var/tmp`, or `/` without a service manager)
- Over 2 hours of CPU time used, over 1 GB of memory in use, or running for over 90 days
- No healthcheck configured for its container
- Suspended (Windows)

[Reading the report](docs/reference.md#reading-the-report) explains each part in detail.

---

### 8.3 JSON Output

`--json` is meant for scripts and tools, and its output is a contract:

- **Stable:** field names, what they mean, and their types. Releases may add fields, so ignore any you don't recognise.
- **Not part of the contract:** field order, whitespace, and the wording of messages (`Error`, `Note`, `Notes`, `Description`, warnings). Match on fields and exit codes, not on sentences.
- **Empty values:** a list with nothing in it is `[]` or left out, never `null`. `null` stands only for a part that a report doesn't have, such as `SocketInfo` when no port was looked up. A number that's left out is one witr couldn't read or the system doesn't give; 0 is a real 0, with two [exceptions](docs/reference.md#json-shapes).
- **Described by a schema:** `$schema`, the first field, is the address of a [JSON Schema](https://json-schema.org) with every field and what it means. Editors, validators and code generators can read it. Every shape has one ([list](docs/reference.md#schemas)), and `witr mcp`'s reports name theirs too.
- **Breaking changes** only ship in a release whose notes call them out.

| Command | Output |
|---------|--------|
| `witr <target> --json` | The full report: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` and the rest. Environment variables are left out: use `--env --json` |
| `--short`, `--tree`, `--warnings` or `--env` with `--json` | Only that part of the report |
| A failed lookup | `{Target, Error}`, plus `Matches` when several programs match, `NearMatches` for those that match less closely or only mention the name, and `Suggestions` for what else may have been meant. `NotRunning` says how what you asked for ended, when the system has that on record |
| Several targets | A list, one entry per target, in the order given |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; with `--summary`, `Sources` in place of `Processes`, and with `--summary --tree`, `Tree` |
| `witr down --json` | `{CapturedAt, Hostname, Version, BootedAt, Since, Down, Notes}` |

[JSON shapes](docs/reference.md#json-shapes) lists every one in full.

---

## 9. Platform Support

- **Linux:** x86_64, arm64, loong64, 32-bit x86, 32-bit ARM (ARMv6 and later)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Feature Compatibility Matrix

#### On every system

| Feature | Linux | macOS | Windows | FreeBSD | Notes |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Look up by name, PID, port, file or container | ✅ | ✅ | ✅ | ✅ | Several at once, in any mix |
| Every process at once (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Ancestry, exited parents | ✅ | ✅ | ✅ | ✅ | |
| Command line, start time, working directory | ✅ | ✅ | ✅ | ✅ | |
| Git repository and branch | ✅ | ✅ | ✅ | ✅ | |
| Listening ports, connections | ✅ | ✅ | ✅ | ✅ | |
| Published container ports | ✅ | ✅ | ✅ | ✅ | Traced to the container behind them |
| Service manager | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows Services, rc.d; with the unit file, plist, registry key or rc script |
| Process managers | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM and others |
| Containers | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl and Kubernetes (crictl) through their own commands; Colima on Linux and macOS; Incus, LXC and LXD on Linux; jails on FreeBSD; Apple's `container` on macOS |
| SSH sessions | ✅ | ✅ | ✅ | ✅ | |
| CPU, memory, health | ✅ | ✅ | ✅ | ✅ | |
| How a process is confined | ✅ | ✅ | ✅ | ✅ | AppArmor or SELinux; App Sandbox, hardened runtime; integrity level; Capsicum, MAC label |
| Warnings and notes, JSON output | ✅ | ✅ | ✅ | ✅ | |
| Processes, Ports, Containers and Down tabs (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Depends on the system

| Feature | Linux | macOS | Windows | FreeBSD | Notes |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Cron jobs | ✅ | ✅ | ❌ | ✅ | |
| Schedules | ✅ | ✅ | ❌ | ❌ | systemd timers, launchd intervals and calendars |
| Restart setting | ✅ | ✅ | ✅ | ❌ | systemd's `Restart=`, launchd's KeepAlive, Windows' recovery actions. A container's restart policy everywhere |
| Restart count | ✅ | ⚠️ | ⚠️ | ⚠️ | systemd services on Linux, containers everywhere. On FreeBSD, only root's Podman containers looked up with `--container` |
| Why something isn't running, `witr down` | ✅ | ✅ | ⚠️ | ⚠️ | Containers everywhere. Windows: services and crashes, but no last output. FreeBSD: rc.d services and crashes; a service that exits by itself leaves no record |
| How the last run ended (`Last Exit`) | ✅ | ✅ | ✅ | ⚠️ | For services and containers that were started again by themselves. FreeBSD: containers only |
| Log location | ✅ | ✅ | ⚠️ | ✅ | Windows: Event Viewer for services, but not the files a process writes to |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| tmux/screen session name | ✅ | ✅ | ❌ | ✅ | |
| Login user | ✅ | ❌ | ❌ | ✅ | Whose login a process run as another user comes from, as with `sudo` |
| Which key an SSH login used | ✅ | ⚠️ | ❌ | ✅ | From sshd's log. Linux and FreeBSD: `sudo`. macOS: `--verbose` |
| Environment variables | ✅ | ⚠️ | ⚠️ | ✅ | macOS keeps its own programs' private, Windows those of protected processes |
| Elevated capabilities | ✅ | ❌ | ❌ | ❌ | |
| Open files (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: the count and the first ten. Windows and FreeBSD: the count |
| File locks, Locks tab | ✅ | ✅ | ❌ | ✅ | macOS: some folders need Full Disk Access. FreeBSD: 13.2 and later |
| Process actions (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate is the same as Kill, and there's no hang up or interrupt |

✅ Full support | ⚠️ Partial support | ❌ Not available

### 9.2 Permissions Note

witr works without root, but the system may hide other users' processes from it. When that affects the answer, witr says so (often with exit `3`), and running it with `sudo`, or from an **Administrator** terminal on Windows, shows the rest:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` under sudo:** sudo doesn't search the folder witr is in (often `~/go/bin`). Give the full path: `sudo "$(command -v witr)" [your arguments]`.
- **In a container,** root usually can't see other users' processes either. Start the container with `--cap-add SYS_PTRACE`.
- **On macOS,** some system processes stay private even with sudo. macOS 27 also hides other users' sockets from a copy of witr that was re-signed, or one run inside a Homebrew-built tmux. witr then says so, and sudo shows them.
- **What isn't running:** on Linux, reading the system's journal takes `sudo` or membership of `adm` or `systemd-journal`; on FreeBSD, who stopped a service is in a log only root may read. witr says so when it matters.
- **Containers under sudo:** witr asks your own rootless Podman or nerdctl as well as root's.

> [!WARNING]
> Don't let anyone run witr with `sudo` without a password unless you'd trust them with root: its interactive mode can stop or pause any process.

What each system hides, and how witr runs helper programs as root, is in [What witr can see](docs/reference.md#what-witr-can-see).

---

## 10. Sponsors

Special thanks to the people who supported **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
