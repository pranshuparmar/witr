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

🖥️ [**`witr all`**](#69-every-process-witr-all) for every process at once &nbsp;·&nbsp; 🤖 [**AI agents**](#3-using-witr-with-ai-coding-agents) with JSON and a skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-using-witr-in-github-actions) with setup-witr

### 🎮 [**Try witr in your browser →**](https://pranshuparmar.github.io/witr/)
*Investigate a simulated Linux box in a guided tutorial or a free-play sandbox, no install required.*

<a href="https://pranshuparmar.github.io/witr/"><img width="1232" alt="witr's interactive TUI, witr all --listening --summary --tree explaining every listening process and what keeps it running, and witr --port 5000 --short tracing a port to node through PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

When something is running on a system, whether it is a process, a service, or something bound to a port, there is always a cause. That cause is often indirect, non-obvious, or spread across multiple layers such as supervisors, containers, services, or shells.

Existing tools (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) expose state and metadata. They show _what_ is running, but leave the user to infer _why_ by manually correlating outputs across tools.

**witr** makes that causality explicit. Ports, services, containers and files all map back to a **PID**, and witr answers:

1. What is running?
2. How did it start?
3. What is keeping it running?
4. What context does it belong to?
5. What else is running on this system, and why?

The answer comes as a single human-readable report, as JSON for scripts and AI agents, or in an **interactive TUI dashboard**.

```bash
witr node                 # why is this node process running?
witr --port 8080          # what is holding port 8080, and why?
witr --pid 1234 --tree    # its ancestry and children as a tree
witr --container redis    # a container, across Docker, Podman, Kubernetes and more
witr all --summary --tree # every process on the machine, and why each one runs
witr --port 8080 --json   # the same answer for scripts and AI agents
witr                      # browse everything in the interactive TUI
```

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
# To make it permanent, add the above line to your $PROFILE
```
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

AI coding agents (Claude Code, Codex, Cursor and others) regularly run into ports that are already in use, leftover dev servers and confusing containers, and work around them by chaining `lsof`, `ps`, `netstat` and `docker ps`. witr answers the same questions in one command, and two things make it easy for an agent to use:

- **`--json`** prints the full report (the process, its ancestry chain, the source that started it and any warnings and notes), and a failed lookup as `{Target, Error}`. `witr all --json` does the same for every process at once, or every one matching a name or filter. Every shape is listed in [8.3 JSON Output](#83-json-output).
- **Exit codes** say what happened without parsing any text (see [8.1 Exit Codes](#81-exit-codes)). Exit code `1` means the process was found and has warnings, signs that something is wrong with it; it is not a failure of witr. Notes, such as running as root, never change the exit code.

Add a short note like this to your project's agent instructions (`AGENTS.md`, `CLAUDE.md` or similar):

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

### Official agent skill

For fuller guidance, install the official skill: it tells an agent which command fits the situation, how to read the JSON and exit codes, and to ask before stopping anything witr finds. The `witr` binary still needs to be installed.

- **Claude Code:** run `/plugin marketplace add pranshuparmar/witr`, then `/plugin install witr@witr`.
- **Other agents that read Agent Skills, or a manual install:** copy [`plugins/witr/skills/witr`](plugins/witr/skills/witr) into the agent's skills folder (for Claude Code, `~/.claude/skills/`).

---

## 4. Using witr in GitHub Actions&nbsp;[![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI jobs often fail for reasons witr explains in one command: a port already taken by a service container or by a server an earlier step left running, processes piling up on a self-hosted runner, or a build starting something unexpected.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installs witr on Linux, macOS and Windows runners, checked against the release's checksums and, from 0.4.0 on, its build attestations. For example, to explain a busy port when a step fails:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` keeps witr's own exit code from failing the step (see [8.1 Exit Codes](#81-exit-codes)).

On a self-hosted runner, `witr all` lists what a job left running, and why each process is still there. It exits 0 whenever it runs, so it needs no `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

setup-witr's README has more recipes, such as keeping a snapshot of every process with the job's results.

---

## 5. Interactive Mode (TUI)

Running `witr` with no arguments, or with `-i`, opens a live terminal dashboard with tabs for processes, ports, containers and file locks (no Locks tab on Windows). Add a target to open it focused: `witr -i -p 1234` selects that PID, `witr -i nginx` filters the process list, `-o 5432` and `-c web` open the Ports or Containers tab filtered to it (with `-o`, every socket on the port when nothing listens there, as `--port` finds them), and `-f <path>` opens the Locks tab on the processes holding that file, as `--file` finds them. With several targets, the status line names the ones waiting in other tabs, and says when a PID doesn't exist.

### Key Features:
- **Processes Tab**: Live, sortable, filterable list of every process, with the highlighted one's source and ancestry in a side panel.
- **Ports Tab**: Listening (or, with `a`, all) ports, with their owning processes in a side panel. Listening means what `witr all --listening` counts: a TCP listener or a UDP socket with no fixed peer, not a program's outgoing UDP socket. Ports inside a container's own network aren't listed, only the ones it publishes. Enter opens the port's owner, or the container it's published for; a port with several owners moves to them first, to pick one.
- **Containers Tab**: Running containers from every runtime witr finds (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, FreeBSD jails, Apple's `container`) in one list, each with a detail view.
- **Locks Tab**: File locks across the system; `a` adds every open file, the programs processes run included (Linux, macOS, FreeBSD). A note says what the scan couldn't cover, such as other users' locks without sudo, or in a FreeBSD jail, locks on file systems the jail can't see.
- **Process Details**: The full ancestry tree, child processes, environment variables, working directory, sockets, open files and more.
- **Process Actions**: Kill, terminate, hang up, interrupt (these two not on Windows), pause, resume or renice from the list or the details (`a`); the confirmation names the exact process first. witr won't act on itself or on the shell, `sudo`, tmux or terminal it runs under, nor end or pause a process Windows would crash without.
- **Adaptive Theme**: Colors follow a light or dark terminal background; `NO_COLOR` or `--no-color` turns them off.
- **Auto-Refresh**: Every tab refreshes on its own, every 3 seconds, backing off under load.

### Keys

| Where | Keys |
|-------|------|
| Everywhere | `1`–`4` switch tabs (`1`–`3` on Windows), from a detail view too; `/` searches the current tab for rows with every word typed, in any order, such as `python 8000` (Enter or Esc leaves the search box); `q` or Esc quits, and Ctrl+C always does |
| Lists | ↑/↓ or `j`/`k` move; Enter opens the highlighted process, a port's owner or a container; Tab, Shift+Tab, ←/→ or `h`/`l` move between the list and its side panel (Processes and Ports tabs); `a` opens the actions (Processes), toggles LISTEN/ALL (Ports) or all open files (Locks) |
| Sorting (again to reverse) | Processes: `p` PID, `n` name, `u` user, `c` CPU, `m` memory, `t` start time · Ports: `p` port, `t` protocol, `n` address, `s` state · Containers: `i` ID, `n` name, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` process, `t` type, `m` mode, `f` path |
| Process details | ↑/↓ scroll; ←/→, `h`/`l` or Tab switch between the details and the environment variables; `a` opens the actions; Esc, `q` or Backspace go back |
| Actions (after `a`) | `k` kill, `t` terminate, `h` hangup (SIGHUP, which many services take as "read your settings again"), `i` interrupt (SIGINT, as Ctrl+C), `p` pause, `r` resume, `n` renice; then `y` confirms, and `n` or Esc cancels. Renice asks for a nice value instead (−20 to 19): Enter applies it, Esc cancels |

The mouse works too: click a row to select it, double-click to open it, click a column header to sort, and scroll with the wheel.

---

## 6. Example Outputs

> 💡 Prefer learning by doing? These examples come from the simulated box in the [interactive browser tutorial](https://pranshuparmar.github.io/witr/), where you can run them yourself, no install required.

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

Note: _Tree view includes the target's direct child processes (up to 10) and highlights the target process._

---

### 6.4 Multiple Matches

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

witr asks only when the matches are separate programs. When one of them started the others (a server and its workers, a browser and the helpers it started), `witr nginx` explains that one and names the rest:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--file` does the same. Programs that an init system or a process manager (supervisord, pm2) started are always separate, and so are those started from a shell, unless the shell runs a script of that name. A shell or wrapper that matches only because of the command it was given (`sh -c "devserver --port 3000"`, `flock /tmp/lock python3 app.py`, `npx vite`), or because it was told the name (Podman's `conmon -n web`, FreeBSD's `daemon -t web`), gives way to the program it runs. The report and its warnings are about the process shown; `witr all nginx` explains each one.

Names match as substrings, so `ssh` also finds every `sshd`. `witr ssh -x` matches only the whole name (or a whole argument), and `witr all ssh` explains every match (see [6.9](#69-every-process-witr-all)).

A port is one answer even when a server's workers share its listener (nginx, Apache, gunicorn, php-fpm): `witr --port 80` explains the process that opened it, not each worker. When that process was killed and its workers still hold the port, witr explains one of them, says that its original parent has exited, and names the rest (`Also matched: 3 more orphaned nginx processes sharing its socket (pid …)`, below the tree with `--tree`): the port is free once all of them have stopped. A socket a manager opens and hands to the program it starts (systemd's or launchd's socket activation, inetd, supervisord's `fcgi-program`, circus, einhorn) is that program's. Servers that each opened a socket of their own on the port (`SO_REUSEPORT`) are listed as matches.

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

`--file` finds the processes holding a file open: a lock file, a log, a named pipe, a program that is running (what "Text file busy" is about; the file itself, so a container's program at the same path isn't counted), or the server behind a Unix socket (the server and the connections it accepted, not its clients).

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

Target flags repeat and mix, results follow the order you typed them, and every output mode works with several targets. A target that fails shows its error in its own section.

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

Every JSON shape is listed in [8.3 JSON Output](#83-json-output).
</details>

---

### 6.9 Every Process (`witr all`)

`witr all` explains every running process at one moment, with the same answer witr gives for one process. Names and filters narrow it to the processes that match, and every output mode works with it. `--summary` shows the whole machine at a glance, grouped by what keeps each process running:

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

`--summary --tree` draws every process as one tree, labelled with what started each one where that changes:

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

Without `--summary`, each process gets the main command's output under a divider, as with multiple inputs: the full report, or `--short` (one line each), `--tree`, `--warnings` (only processes with warnings) or `--env`. Some uses:

```bash
witr all nginx                      # every nginx process, not only the one that started the rest
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

witr keeps no history: storing and comparing snapshots is up to you. See [7.1](#71-witr-all) for the filters.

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

Positional arguments are process names, matched as substrings. A process is found by its own name first, and by its command line (a script's name, an argument) only when no process has that name. `--exact` matches a whole name, or a whole argument or path segment (`app.py` in `/srv/app.py`). On Linux and FreeBSD it also takes the start of a longer name as the kernel keeps it, as `ps`, `top` and `pgrep` show it: 15 characters on Linux (`systemd-resolve` for `systemd-resolved`), 19 on FreeBSD.

`--pid`, `--port` and `--container` also take comma-separated lists (`--pid 1234,5678`); `--file` takes one path per flag, since a path may contain a comma.

`--container` matches a container's name, image, command, Compose project or service, or its ID (or a prefix of at least 4 characters). When only stopped containers match, witr names them (exit `2`). Each runtime gets 10 seconds to answer; when one doesn't and nothing else matches, witr says it can't tell (exit `5`) rather than that no container exists.

Without a target, witr opens the TUI. Without a terminal (a script, a pipe, CI), or with an output mode such as `--json` but no target, it exits `4` and asks for a target instead; `-i` with an output mode exits `4` too.

Color is used only when the output is a terminal. `--no-color`, or a `NO_COLOR` environment variable with any value, turns it off, in the TUI too. `--force-color` keeps it in a pipe or a file, even with `NO_COLOR` set, for a pager (`witr nginx --force-color | less -R`) or [fzf's preview](#72-fzf-and-skim); `--json` is never colored.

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

- Positional arguments are process names, matched as in the main command.
- Repeating a filter matches any of its values (`--user root --user www-data`); different filters must all match. An empty value (`--pid "$PID"` with `PID` unset) is an error (exit `4`), never a filter that quietly matches everything.
- Names, `--pid`, `--port`, `--file` and `--container` pick the processes up front, so `witr all nginx` costs about as much as `witr nginx`.
- `--container` takes every process in the container. It needs them to run on this host (Linux, FreeBSD); for a container in a VM (Docker Desktop, macOS, Windows), use `witr --container <name>`. On macOS and Windows, where witr ties no process to a container (process-isolated Windows containers included), the error says so.
- `--port` finds what `witr --port` finds, including the container behind a published port.
- `--warnings` always narrows to processes with warnings, whatever the view; `--summary --tree` draws one tree.
- witr itself and kernel threads are left out. Processes that can't be read are listed at the end (`Not read`), and a `Note` says when a filter may miss processes for lack of access, or names a `--user` that doesn't exist or a `--parent` that isn't running.

### 7.2 fzf and skim

witr works as the preview of a fuzzy finder: move through the processes and read why each one runs. In [fzf](https://github.com/junegunn/fzf), or in [skim](https://github.com/skim-rs/skim) with `sk` instead of `fzf`:

```bash
ps -axo user,pid,args | fzf --header-lines 1 --preview 'witr --pid {2} --force-color' --preview-window down:60%:wrap
```

With `witr all --short` as the list, the search covers what started each process too, so `cron python` finds the Python scripts cron started:

```bash
witr all --short | fzf --delimiter '[ )]' --preview 'witr --pid {-1} --force-color' --preview-window down:60%:wrap
```

skim counts the fields of these lines differently: use `{-2}` instead of `{-1}` there. `witr all`'s filters narrow the list first (`witr all --listening --short`).

---

## 8. Output Behavior

### 8.1 Exit Codes

witr returns meaningful exit codes for use in scripts, CI pipelines, and monitoring:

| Code | Meaning |
|------|---------|
| 0 | Clean: process found, no warnings (it may have notes) |
| 1 | Warnings: process found but has one or more warnings |
| 2 | Not found: no matching process, service or container, or none you may see (the message then says so) |
| 3 | Permission denied: insufficient privileges, or a container runtime that refuses you, so witr can't tell whether the container exists (retry with sudo; see [9.2](#92-permissions-note)) |
| 4 | Invalid input: bad arguments or ambiguous match (several separate programs) |
| 5 | Internal error: an unexpected failure occurred, or a container runtime didn't answer in time |
| 6 | Cause unknown: process found, but what started it can't be traced (its warnings say why) |

With several targets, the most severe result wins. Cause unknown ranks above warnings but below every failure (2 to 5).

`witr all` exits `0` whenever it ran, with or without warnings. It exits `2` when its names, `--pid`, `--port`, `--file` or `--container` match no process (`3` when a port's owner or a file's holder is hidden from you, a container runtime refuses you, or a process can't be read), `4` on bad input, and `5` (or `3`) when it can't read the process list. With `--json`, stdout is always the snapshot document, with the reason in `Errors`.

#### Example Usage:

```bash
witr nginx --short
case $? in
  0) echo "All clear" ;;
  1) echo "Warnings detected" ;;
  2) echo "Process not running" ;;
  3) echo "Need elevated privileges" ;;
  4) echo "Invalid input or ambiguous match" ;;
  5) echo "Internal error" ;;
  6) echo "Cannot tell what started it" ;;
esac
```

---

### 8.2 Standard Output Sections

#### Target

What the user asked about.

#### Process

Executable, PID, user, command, start time and restart count (from systemd or the container runtime, with the unit's `Restart=` or the container's restart policy, as in `Restarts : 0 (policy: on-failure)`), and for a process in a container its container, image, published ports and Compose project. On Windows the user shows the integrity level when it isn't the normal Medium (`(elevated)` for administrator); on Linux, a `Security` line shows the AppArmor profile or SELinux context of a confined process; on macOS, the App Sandbox and the hardened runtime from the program's code signing; on FreeBSD, Capsicum's capability mode and a MAC label when a MAC policy labels processes.

Times are in the local time zone; `TZ` picks another (`Europe/Berlin`, or a POSIX rule such as `UTC+3`), except on Windows.

#### Why It Exists

A causal ancestry chain showing how the process came to exist.
This is the core value of witr.

When the process that started it has exited, the chain marks the break with `? (original parent exited)` instead of crediting whatever adopted it.

#### Source

The primary system responsible for starting or supervising the process (best effort).

Examples:

- systemd unit with the schedule of the timers that start it, each setting as systemd writes it (`OnBootSec=15min; OnUnitActiveSec=1d`), and when they last and next start it (Linux)
- launchd service with schedule/trigger details and its kind as launchd gives it: Launch Agent, Launch Daemon, Launch Angel, XPC service, Submitted job or App (macOS)
- SSH session (with remote IP and terminal)
- docker container
- process manager (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- interactive shell (detects tmux/screen sessions), but not one a service runs its own commands through; a program started from an interpreter, build tool, editor or terminal names what that is, as in `python3 (script)`, `java (runtime)`, `make (tool)` or `code (editor)`, while its JSON `Type` stays `shell`
- Snap/Flatpak sandbox (Linux)

A cron job, or a program a process manager started, is credited to cron or that manager (whether the manager restarts it is its own setting, which witr doesn't read); the description says what runs the manager (for example `which systemd runs as cron.service`).

A launchd job's **KeepAlive** detail is its setting as launchd reports it for the loaded job (`launchctl print`): `true`, or its conditions, such as `after a crash`, `after an unsuccessful exit` or `while <path> exists`, plus `launch only once` when set. A Windows service's **Recovery** line lists its stored recovery actions, one for each failure in turn, such as `restart, restart, none` (`own restart` where the service restarts itself, as Task Scheduler does); it's left out when none are stored or when the process runs other services too. For a process the job's or service's process started, either names that process, as the setting is for it. These are the settings, not a promise that a killed process comes back: exit codes, start limits and failure counts decide that. In JSON they are the Source's `Details` (`Restart` for systemd, `keepalive`, `recovery`).

A **Logs** line says where to read the process's logs. When its stdout or stderr writes to a file, it names that file with the stream, such as `/var/log/app.log (stdout, stderr)`, since a file on stdout may be data rather than a log; a deleted (rotated) file, or one in the process's own mount namespace such as a service's private `/tmp`, is named by `/proc/<pid>/fd/<n>`, where it can still be read on Linux; macOS and FreeBSD, which have no such path, name a deleted file by its old path, marked `deleted`, or say only `a deleted file` when FreeBSD's kernel no longer has its name. On FreeBSD a program whose output `daemon -o` writes to a file gets that file. Otherwise it's the source's: `journalctl` for systemd (with `--namespace` for a unit that logs to its own journal namespace; for another user's service whose output goes to a file, which file its unit sets is all systemd says), the runtime's `logs` command for a container (none when the container keeps no logs: the `none` and `passthrough` log drivers), a launchd job's output files (marked `its job's` for a process the job started) or, for a job without any or whose process now sends its output elsewhere, that process's messages in the unified log, Event Viewer for Windows services (where Windows records their crashes and setting changes only, not their output), cron's log, `pm2 logs <app>` (for every pm2 app, whatever its descriptors say, as pm2 takes the output itself) or `supervisorctl tail <program>` (and `supervisorctl tail <program> stderr` when supervisord keeps stderr apart; neither for a stream it says it keeps no log of). An rc.d service gets no line of its own: services log through syslog to a file its configuration picks (postfix to `/var/log/maillog`), or to their own.

Only **one primary source** is selected. If the original parent has exited and nothing about the process itself (its container, service unit, session or launchd job) explains it, the source is `unknown` rather than a guess; where init is the source, it stays `init`, noting that init only adopted it, except for the workers of a killed server, which are `unknown`.

#### Context (best effort)

- Working directory
- Git repository name and branch (none for a working folder that was deleted, which may have been a repository of its own)
- Sockets: listeners first, each with the number of connections it accepted, then other sockets; a connection shows `local → remote`. Each socket is listed as the system lists it: an IPv6 listener on `::` is one entry, whether or not it also takes IPv4. A listener in a network of its own (a container's, a `PrivateNetwork=yes` service's, a VNET jail's) is marked `own network` (JSON `OwnNetwork`): its port isn't this machine's
- Socket state, for a port with `--verbose`: its listener's, or without one, that of a closed connection on the port (`CLOSE_WAIT`, `TIME_WAIT`), with what the state means. When only `TIME_WAIT` connections are left, the port belongs to no process: witr says so, and that a closed connection still holds it
- Whether a socket listens on all interfaces (`0.0.0.0` or `::`) of this machine, not of a container's own network

#### Warnings

Signs that something is wrong. Any of them makes witr exit `1` (or `6` when what started the process can't be traced):

- Process is a zombie (defunct) or stopped (T state)
- Service or container has restarted more than 5 times
- No known supervisor or service manager detected
- Original parent process has exited, so what started the process can't be traced (shown instead of the one above)
- Original parent process has exited, leaving this process and others that share its socket: the workers of a killed server whose service or container is still known (Linux and FreeBSD)
- Process is running an executable from a temporary directory (`/tmp`, `/var/tmp`, `/dev/shm` or macOS's per-user `/var/folders/…/T`; not an AppImage's own mount, or an app macOS runs from its App Translocation mount after it was opened from Downloads)
- Process is running from a deleted binary
- Library injection indicators (`LD_PRELOAD` on Linux and FreeBSD, `DYLD_*` on macOS)

#### Notes

Facts worth knowing that are normal for many processes, on one line. They don't change the exit code, and `witr all` doesn't count or mark them:

- Running as root, or on Linux, elevated capabilities on a non-root process (CAP_SYS_ADMIN, CAP_SYS_PTRACE, etc.)
- Listening on all interfaces (0.0.0.0 or ::), whether or not any of them is public
- Working directory in `/tmp` or `/var/tmp`, or `/` for a process no service manager started (sshd's own processes aside)
- Over 2 hours of CPU time used since it started, or over 1 GB of memory in use
- Running for over 90 days
- No healthcheck configured for its container
- Suspended, on Windows, which does this to background apps itself

---

### 8.3 JSON Output

`--json` is meant for scripts and tools, and its output is a contract:

- **Stable:** field names, what they mean, and their types. Releases may add fields, so ignore any you don't recognise.
- **Not part of the contract:** field order, whitespace, and the wording of human-readable text (`Error`, `Note`, `Notes`, `Description` and warning messages). Match on fields and exit codes, not on sentences.
- **Empty values** may be `null`, an empty list, or left out. `Memory` and `IO` come only with `--verbose`, and only on the process itself; `MemoryRSS` is always there. In both, a number that's left out is one witr couldn't read or the system doesn't give, and 0 is a real 0.
- **`Forked`** (on each process) is `forked` when its parent isn't PID 1, `not-forked` when it is (or the process is itself the init system: `systemd`, `launchd`, `init`), and always `unknown` on Windows. It doesn't say whether the process put itself in the background: a service systemd started reads `not-forked`.
- **Breaking changes** (renaming, removing or retyping a field) only ship in a release whose notes call them out. A test pins every field of every shape, so an accidental rename fails the build.

| Command | Output |
|---------|--------|
| `witr <target> --json` | The full report: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` (left out when there are none) and the rest. Environment variables are left out: use `--env --json` |
| `--short --json` | A list of `{PID, Command}` from the top of the chain to the process, with `PPID` and `ParentExited` where the process that started it has exited; the process's own entry also names the `Target` it answers |
| `--tree --json` | `{Target, Ancestry, Children}`, each a list of the same entries |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings, Notes}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| A container whose processes aren't visible | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Notes, Note}`; here `Target` is a text label (`container <name>` or `port <n>`), not `{Type, Value}`, and `Note` says why only the container is shown |
| A name, file or port that several processes of one program match | Any of the above, plus `AlsoMatched`: the others, as `{PID, Command, Cmdline}` (with `--short`, on the process's own entry). For a port they carry `SharesSocket: true`: workers holding the same socket, left by a server that exited |
| A failed lookup | `{Target, Error}`, plus `Matches` when the target was ambiguous: every match, as `{PID, Command, Cmdline}` for processes, with `Under` naming the PID of the match it belongs to |
| Several targets | A list of the above, one entry per target, in the order given |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` has one entry per process, in PID order, in the shape of the mode used (the `--short`, `--tree`, `--warnings` and `--env` ones without `Target`; the full report's `Target` is the PID, or the `--port` that launchd holds for a job, on macOS). `Total` counts every process before filtering; `Errors` lists processes that couldn't be read (`{PID, Command, Error}`), targets that found nothing (`{Target, Error}`), or why the run couldn't start; the document's own `Notes` says what the results may miss for lack of access (each process's `Notes` are about that process) |
| `witr all --summary --json` | The same, with `Sources` in place of `Processes`: one `{Type, Name, Count, PIDs, WarningPIDs, Commands}` per source |
| `witr all --summary --tree --json` | The same, with `Tree` in place of `Processes`: nested `{PID, Command, Source, Warnings, Children}`, with `PPID` and `ParentExited` where the parent exited, and `Context` on ancestors shown only to connect the processes that matched |

---

## 9. Platform Support

- **Linux** (x86_64, arm64, loong64, 32-bit x86, 32-bit ARM from ARMv6) - Full feature support (`/proc`).
- **macOS** (x86_64, arm64) - Uses `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - Native Win32 APIs (ToolHelp32, PSAPI, Service Control Manager). No PowerShell or WMI dependency.
- **FreeBSD** (x86_64, arm64) - Reads the kernel's process tables (`kern.proc.*`, `kern.lockf`) and uses `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Feature Compatibility Matrix

| Feature | Linux | macOS | Windows | FreeBSD | Notes |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Process Selection** |
| By Name | ✅ | ✅ | ✅ | ✅ | |
| By PID | ✅ | ✅ | ✅ | ✅ | |
| By Port | ✅ | ✅ | ✅ | ✅ | |
| By File | ✅ | ✅ | ✅ | ✅ | |
| By Container | ✅ | ✅ | ✅ | ✅ | Needs the runtime's CLI on PATH. |
| Multiple/mixed inputs | ✅ | ✅ | ✅ | ✅ | |
| Exact Match | ✅ | ✅ | ✅ | ✅ | |
| Full command line | ✅ | ✅ | ✅ | ✅ | |
| Process start time | ✅ | ✅ | ✅ | ✅ | |
| Working directory | ✅ | ✅ | ✅ | ✅ | |
| Environment variables | ✅ | ⚠️ | ⚠️ | ✅ | macOS keeps its own programs' (`/bin/zsh`) private; Windows keeps protected processes' even from administrators. |
| **Network** |
| Listening ports | ✅ | ✅ | ✅ | ✅ | |
| Connections (remote end) | ✅ | ✅ | ✅ | ✅ | |
| Bind addresses | ✅ | ✅ | ✅ | ✅ | |
| Port → PID resolution | ✅ | ✅ | ✅ | ✅ | |
| Port → Container fallback | ✅ | ✅ | ✅ | ✅ | A port held by PID 1 (socket activation), a container port forwarder (`docker-proxy`, Docker Desktop, Podman, RootlessKit) or no process is traced to the service or container behind it. |
| **Service Detection** |
| Service Manager | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| Service Description | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: `rc` header |
| Configuration Source | ✅ | ✅ | ✅ | ✅ | Linux: Unit File, macOS: Plist, Windows: Registry Key, FreeBSD: Rc Script |
| Log location | ✅ | ✅ | ✅ | ✅ | Linux, macOS, FreeBSD: the files a process's output goes to; else journalctl on Linux, launchd output files or the unified log on macOS; Windows: Event Viewer (crashes and setting changes); containers and PM2 everywhere. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Containers | ✅ | ✅ | ✅ | ✅ | Docker (with Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima on macOS and Linux; Incus, LXC and LXD on Linux; jails on FreeBSD; Apple's `container` on macOS. |
| SSH session detection | ✅ | ✅ | ✅ | ✅ | Detects remote IP and terminal. |
| tmux/screen detection | ✅ | ✅ | ❌ | ✅ | Shows the session name in the source. |
| Schedule detection | ✅ | ✅ | ❌ | ❌ | Linux: systemd timers, macOS: launchd intervals/calendar. |
| Restart count | ✅ | ⚠️ | ⚠️ | ⚠️ | systemd services on Linux, with their `Restart=`; containers wherever Docker, Podman, nerdctl or Kubernetes runs, with their restart policy. On FreeBSD, only root's Podman containers looked up with `--container`. |
| Exited parent detection | ✅ | ✅ | ✅ | ✅ | Windows' own session processes (csrss, wininit, winlogon, explorer, from the Windows folder), whose launchers exit by design, are credited to Windows' startup. |
| Snap/Flatpak detection | ✅ | ❌ | ❌ | ❌ | |
| **Health & Diagnostics** |
| CPU usage detection | ✅ | ✅ | ✅ | ✅ | |
| Memory usage detection | ✅ | ✅ | ✅ | ✅ | |
| Health status detection | ✅ | ✅ | ✅ | ✅ | |
| Open Files / Handles | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: the count and the first ten. Windows and FreeBSD: count only. |
| File Locks | ✅ | ✅ | ❌ | ✅ | macOS: without Full Disk Access, files in privacy-protected folders (Desktop, Documents, Downloads, iCloud), on other volumes or on network file systems aren't checked; a note counts them. FreeBSD: 13.2 and later; a jail isn't shown locks on file systems it can't see, and a note says so. |
| Deleted binary detection | ✅ | ✅ | ✅ | ✅ | Warns if executable is missing. |
| Capability notes | ✅ | ❌ | ❌ | ❌ | Notes elevated capabilities on non-root processes. |
| Security context | ✅ | ✅ | ✅ | ✅ | Linux: AppArmor profile or SELinux context; macOS: App Sandbox, hardened runtime; Windows: integrity level (elevated, system, low); FreeBSD: Capsicum capability mode, MAC label. |
| **Context** |
| Git repo/branch detection | ✅ | ✅ | ✅ | ✅ | |
| **Interactive Mode (TUI)** |
| Processes Tab | ✅ | ✅ | ✅ | ✅ | |
| Ports Tab | ✅ | ✅ | ✅ | ✅ | |
| Containers Tab | ✅ | ✅ | ✅ | ✅ | |
| Locks Tab | ✅ | ✅ | ❌ | ✅ | Toggle (`a`) shows all open files. |
| Process Details | ✅ | ✅ | ✅ | ✅ | |
| Process Actions | ✅ | ✅ | ✅ | ✅ | Windows: Terminate is the same as Kill; Renice sets the priority class. |

**Legend:** ✅ Full support | ⚠️ Partial/limited support | ❌ Not available

---

### 9.2 Permissions Note

#### Linux/FreeBSD

witr inspects system directories which may require elevated permissions.

If you are not seeing the expected information, try running witr with sudo:

```bash
sudo witr [your arguments]
```

If sudo says `witr: command not found`, it doesn't search the folder witr is in (often `~/go/bin`): give the full path, as in `sudo "$(command -v witr)" [your arguments]`. When witr suggests a sudo command, it already uses the full path where that's needed.

On Linux without root, a port held by another user's process shows which user it belongs to, but not the process, and when no process you can see holds a file you don't own, witr says another user's process may hold it (exit `3`). FreeBSD shows every user's sockets without root, unless `security.bsd.see_other_uids` or `see_other_gids` is 0, or `see_jail_proc` is 0 while a jail runs: then witr says which sockets it can't see and exits `2` (sudo can check), and a name or PID it can't find may be hidden, as on Linux when `/proc` is mounted with `hidepid`. A jail with a network stack of its own (VNET) keeps its sockets out of the host's list: witr reads them as root, and without root a port it can't find says so. With root, a port no process holds is reported as not found (exit `2`): on WSL, that's usually a process in another distro, since all distros share one network. Rootless Podman and nerdctl containers belong to the user who runs them: under `sudo` witr asks that user's runtime as well as root's, and as root without `sudo`, the runtime of every user with rootless containers running. On FreeBSD, where Podman has no rootless mode, witr runs Podman only as root.

On Linux, `--port` looks at the network witr runs in. When nothing uses the port there but a process with a network of its own (a container, a `PrivateNetwork=yes` service) listens on it, the port is still not found (exit `2`), and the message names that process. `witr all --listening` includes such processes.

When a container runtime refuses you (Docker without membership of the `docker` group, for example), a `--container` that finds nothing says it can't tell whether the container exists (exit `3`) rather than that there is none, a `--port` that finds nothing says a container may publish it, and the Containers tab says whose containers are missing.

In a container, root usually runs without `CAP_SYS_PTRACE`, so Linux hides other users' processes' details from it as from anyone else; witr then names that capability instead of sudo (exit `3`). Start the container with `--cap-add SYS_PTRACE` to let witr see every process.

#### macOS

Some operations may require elevated permissions:

```bash
sudo witr [your arguments]
```

Note: Due to macOS System Integrity Protection (SIP), some system process details may not be accessible even with sudo.

Without root, witr reads macOS's socket tables itself, so it sees every user's listeners. macOS 27 hides them from a copy of witr that's only ad-hoc or self-signed (a `go install` or `go build` copy, or one re-signed), from one run under an ad-hoc-signed program (such as a Homebrew-built tmux), and from the Intel build under Rosetta (use the arm64 build); witr then says other users' sockets are hidden (exit `3`). macOS also keeps its own programs' environments (such as `/bin/zsh`) private, and `--env` says so. For a socket of another user's server, macOS names only the process that used it last, often a worker: witr explains the main process instead when the worker runs as a different user from the one that opened the socket, as nginx's and Apache's do; under `sudo` it always can.

#### Running witr as root (Linux, macOS, FreeBSD)

As root, witr runs helper programs such as `docker`, `crictl` or `tmux` as root only from folders that only root can change, passing over copies in Homebrew's folder or your home. Without such a copy, it runs them as the user who ran `sudo` (and without `sudo`, not at all). On a Mac, that means Docker Desktop's `docker` runs as you under `sudo`, which is where your containers are.

Don't let anyone run witr with `sudo` without a password unless you'd trust them with root: its interactive mode can stop or pause any process.

#### Windows

To see details of other users' processes and of system services, run the terminal as **Administrator**.

```powershell
# Run in Administrator PowerShell
.\witr.exe [your arguments]
```

Windows doesn't say whether a UDP socket is connected, so a UDP socket on port 49152 or above, the range Windows gives clients, isn't counted as listening (no all-interfaces note, no `witr all --listening` match).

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
