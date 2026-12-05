<div align="center">

# witr

### Why is this running?
Trace any process, port, container, or file back to the exact chain that started it —<br>
one command, machine-readable JSON, or an [interactive TUI](#5-interactive-mode-tui).

[![Latest Release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Platforms](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-platform-support) <br> [![Package Managers](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://hackergit.org/r/pranshuparmar/witr" target="_blank"><img src="https://hackergit.org/badge/pranshuparmar/witr.svg?style=rank" alt="Hacker News rank via HackerGit" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr on Trendshift" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Why is this running? Trace process, port, container or file. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

### 🎮 [**Try witr in your browser →**](https://pranshuparmar.github.io/witr/)
*Investigate a simulated Linux box — a guided tutorial and free-play sandbox, no install required.*

<a href="https://pranshuparmar.github.io/witr/"><img width="1232" alt="witr's interactive TUI and CLI answering why a node process is running — the same systemd → PM2 → node chain in both" src="https://github.com/user-attachments/assets/dbe271ad-25e5-425b-b414-392d0c4eee37" /></a>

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

**witr** makes that causality explicit. Ports, services, containers and files all map back to a **PID**, and for that PID witr answers:

1. What is running?
2. How did it start?
3. What is keeping it running?
4. What context does it belong to?

The answer comes as a single human-readable report, as JSON for scripts and AI agents, or in an **interactive TUI dashboard**.

```bash
witr node                 # why is this node process running?
witr --port 8080          # what is holding port 8080, and why?
witr --pid 1234 --tree    # its ancestry and children as a tree
witr --container redis    # a container, across Docker, Podman, Kubernetes and more
witr --port 8080 --json   # the same answer for scripts and AI agents
witr                      # browse everything in the interactive TUI
```

> 📖 Curious how witr came to be? [Read the story](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Installation

witr is distributed as a single static binary for Linux, macOS, FreeBSD, and Windows.

witr is also independently packaged and maintained across multiple operating systems and ecosystems. An up-to-date overview of packaging status is available on [Repology](https://repology.org/project/witr/versions). Please note that community packages may lag GitHub releases due to independent review and validation.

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
- Detect your CPU architecture (`amd64`, `arm64` or `loong64` on Linux)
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
- Download the latest release (zip) and verify checksum.
- Extract `witr.exe` to `%LocalAppData%\witr\bin`.
- Add the bin directory to your User `PATH`.

</details>

---

### 2.2 Package Managers

<details>
<summary><strong>APT (Debian, Ubuntu & Derivatives)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


You can install **witr** from the official Debian and Ubuntu repositories (Ubuntu 26.04+, Debian sid and later), as well as derivative distributions like Kali Linux, Devuan, and Raspbian:

```bash
sudo apt install witr
```

> Note: The apt-shipped version may lag the latest GitHub release. For the newest features, use the install script or another installation method.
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
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/pranshuparmar/witr/releases/latest"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

You can install **witr** using [mise](https://mise.jdx.dev/):

```bash
mise use github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>Prebuilt Packages (deb, rpm, apk)</strong></summary>
<br>

**witr** provides native packages for major Linux distributions. You can download the latest `.deb`, `.rpm`, or `.apk` package from the [GitHub releases page](https://github.com/pranshuparmar/witr/releases/latest).

- Generic download command using `curl`:
  ```bash
  # Replace <package name with the actual package that you need>
  curl -LO https://github.com/pranshuparmar/witr/releases/latest/download/<package-name>
  ```

- **Debian/Ubuntu (.deb):**
  ```bash
  sudo dpkg -i ./witr-*.deb
  # Or, using apt for dependency resolution:
  sudo apt install ./witr-*.deb
  ```
- **Fedora/RHEL/CentOS (.rpm):**
  ```bash
  sudo rpm -i ./witr-*.rpm
  ```
- **Alpine Linux (.apk):**
  ```bash
  sudo apk add --allow-untrusted ./witr-*.apk
  ```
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

It needs Go 1.26 or later. This will place the `witr` binary in your `$GOPATH/bin` or `$HOME/go/bin` directory. Make sure this directory is in your `PATH`.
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

# 2. Download the binary, under the name SHA256SUMS lists it by, and SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verify checksum (Optional; stop here if it doesn't say OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi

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
<summary><strong>Nix Flake</strong></summary>
<br>

If you use Nix, you can build **witr** from source and run without installation:

```bash
nix run github:pranshuparmar/witr -- --help
```

To install it into your profile instead, with its man pages and shell completions:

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

`witr` supports tab completion for its subcommands and flags, and for some values: running PIDs for `--pid` and `--parent`, listening ports for `--port`, and source types for `witr all --source`. The deb, rpm and apk packages and the Nix flake install completion scripts for Bash, Zsh and Fish. Fish picks them up as is; Bash needs the `bash-completion` package and Zsh needs `compinit` enabled, which frameworks such as Oh My Zsh turn on but macOS's default setup doesn't. Otherwise, or when installed another way, add the appropriate line to your shell configuration:

**Bash**
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

The Bash script needs the `bash-completion` package however it's loaded; without it, every TAB prints `_get_comp_words_by_ref: command not found`. macOS ships Bash 3.2 without it: use Zsh (the default shell), or Homebrew's `bash` with `bash-completion@2`.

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

If you installed via a package manager (Homebrew, Conda, etc.), please use the respective uninstall command (e.g., `brew uninstall witr`).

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

- **`--json`** prints the full report (the process, its ancestry chain, the source that started it and any warnings), and a failed lookup as `{Target, Error}`. `witr all --json` does the same for every process at once, or every one matching a name or filter. Every shape is listed in [8.3 JSON Output](#83-json-output).
- **Exit codes** say what happened without parsing any text (see [8.1 Exit Codes](#81-exit-codes)). Exit code `1` means the process was found and has warnings; it is not a failure.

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
3 permission denied (retry with sudo, or as root in a container add
CAP_SYS_PTRACE), 4 ambiguous name or bad input (re-run with --pid, or
witr all <name>), 5 internal error or a container runtime that didn't
answer (retry), 6 found but what started it can't be traced. witr all
exits 0 whenever it ran, 2 when its names, --pid, --port, --file or
--container match nothing, 3 when what they look for may be hidden
(sudo), 4 on bad input, 5 when it couldn't run (retry). Run
`witr --help` for all options.
```

### Official agent skill

For fuller guidance, install the official skill: it tells an agent which command fits the situation, how to read the JSON and exit codes, and to ask before stopping anything witr finds. The `witr` binary still needs to be installed.

- **Claude Code:** run `/plugin marketplace add pranshuparmar/witr`, then `/plugin install witr@witr`.
- **Other agents that read Agent Skills, or a manual install:** copy [`plugins/witr/skills/witr`](plugins/witr/skills/witr) into the agent's skills folder (for Claude Code, `~/.claude/skills/`).

---

## 4. Using witr in GitHub Actions

CI jobs often fail for reasons witr explains in one command: a port already taken by a service container or by a server an earlier step left running, processes piling up on a self-hosted runner, or a build starting something unexpected.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installs witr on Linux, macOS and Windows runners, checked against the release's checksums. For example, to explain a busy port when a step fails:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` keeps witr's own exit code from failing the step (see [8.1 Exit Codes](#81-exit-codes)). setup-witr's README has more recipes: listing what a job left running on a self-hosted runner, keeping a snapshot of every process with the job's results, and running witr with sudo to see other users' processes.

---

## 5. Interactive Mode (TUI)

Running `witr` without any arguments or with the `-i` flag launches the **Interactive Mode (TUI)**. This provides a real-time, terminal-based dashboard with four tabs (three on Windows, which has no Locks tab) for exploring processes, ports, containers, and file locks. Combine `-i` with a target to open the TUI already focused on it: `witr -i -p 1234` selects that PID, `witr -i nginx` pre-fills the process filter, and `witr -i -o 5432` / `-c web` / `-f /path` open the Ports / Containers / Locks tab with the filter set (the Locks tab lists locked files; press `a` there to include files that are only open). It uses one target of each kind and names the rest in its status line. `-i` takes no output mode: with `--json`, `--short`, `--tree`, `--warnings`, `--env` or `--verbose` it exits with code 4.

### Key Features:
- **Processes Tab**: Live, sortable, filterable list of all running processes with a side panel showing the ancestry tree of the highlighted process.
- **Ports Tab**: Open/listening ports with the owning processes attached in a side panel. Toggle between LISTEN-only and ALL with `a`. Enter on an owner opens it, or the container a port is published for; an owner hidden from your user shows the user it runs as (run with sudo to see the process).
- **Containers Tab**: All running containers across Docker, Podman, nerdctl, K8s/crictl, Incus, LXC, LXD, FreeBSD jails and Apple's `container` (macOS) in one list - name, image, status, ports, command, plus a per-container detail view: the container's main process with its image, published ports and Compose project, or, when its processes aren't visible, the runtime's view of the container with its mounts and networks.
- **Locks Tab**: System-wide file locks (POSIX/FLOCK on Linux, by asking the kernel (`F_GETLKPID`) about each open file on macOS, and from the kernel's lock table on FreeBSD 13.2 and later). A note under the list says what a scan couldn't cover, such as other users' locks without sudo. Press `a` to switch into "all open files" mode, where locked entries are merged with every interesting open fd; type into `/` to search across the merged set.
- **Process Details**: Deep-dive into a process to see its full ancestry tree, child processes, environment variables, working directory, sockets, file context, and more.
- **Process Actions**: Kill, Terminate, Pause, Resume or Renice processes directly from the UI. On Windows, Terminate is the same as Kill, and Renice sets the process's priority class. Press `a` on a process in the list or in its detail view; the confirmation names the exact process before anything is done. witr won't act on itself or on what it runs under (its shell, `sudo`, tmux, the terminal and their parents, up to but not including PID 1; on Windows, also its console host).
- **Mouse Support**: Navigate, sort columns, and click rows using your mouse.
- **Adaptive Theme**: Colors adapt automatically to light and dark terminal backgrounds on 256-color and truecolor terminals. 8-color terminals get a fixed palette, and `NO_COLOR` or `--no-color` turns color off; either way the selection stays visible in reverse video.
- **Auto-Refresh**: The process, port, container, and lock lists refresh automatically on an adaptive cadence (starts at 3 seconds, backing off under load).

On FreeBSD the TUI runs with at most 2 Go processors, as more can make keys take seconds to show there. Set `GOMAXPROCS` to choose another number.

### Keys

| Where | Keys |
|-------|------|
| Everywhere | `1`–`4` switch tabs (`1`–`3` on Windows); `/` searches the current tab (Enter or Esc leaves the search box); `q` or Esc quits, and Ctrl+C always does |
| Lists | ↑/↓ move; Enter opens the highlighted process, a port's owner or a container; Tab, Shift+Tab, ←/→ or `h`/`l` move between the list and its side panel (Processes and Ports tabs); `a` opens the actions (Processes), toggles LISTEN/ALL (Ports) or all open files (Locks) |
| Sorting (again to reverse) | Processes: `p` PID, `n` name, `u` user, `c` CPU, `m` memory, `t` start time · Ports: `p` port, `t` protocol, `n` address, `s` state · Containers: `i` ID, `n` name, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` process, `t` type, `m` mode, `f` path |
| Process details | ↑/↓ scroll; ←/→, `h`/`l` or Tab switch between the details and the environment variables; `a` opens the actions; Esc, `q` or Backspace go back |
| Actions (after `a`) | `k` kill, `t` terminate, `p` pause, `r` resume, `n` renice; then `y` confirms, and `n` or Esc cancels. Renice asks for a nice value instead (−20 to 19): Enter applies it, Esc cancels |

The mouse works too: click a row to select it, double-click to open it, click a column header to sort, and scroll with the wheel.

---

## 6. Example Outputs

> 💡 Prefer learning by doing? These examples come from the simulated box in the [interactive browser tutorial](https://pranshuparmar.github.io/witr/), where you can run them yourself — no install required.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

[1] sshd (pid 711)
    sshd: /usr/sbin/sshd -D [listener] 0 of 10-100 startups
[2] ssh (pid 27311)
    ssh -l backup 10.0.4.20 rsync --server -logDtpre.iLsfxCIvu --partial . /backups/uploads/
[3] sshd (pid 40122)
    sshd: deploy [priv]
[4] sshd (pid 40140)
    sshd: deploy@pts/0

Re-run with:
  witr --pid <pid>

Or explain every match:
  witr all ssh
```

Names match as substrings, so `ssh` also finds every `sshd`. To match only processes named exactly `ssh`, use the `--exact` flag:

```bash
witr ssh -x
```

To explain every match at once, use `witr all ssh` (see [6.9](#69-every-process-witr-all)).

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
```

A named pipe's holders are the processes that have it open. On macOS, Linux and FreeBSD, a Unix socket's are the processes with a socket bound to it: the server and the connections it accepted, not its clients. A socket bound by a relative name is looked up from its process's working directory, so a process that changed directory after binding is missed; on Linux, witr sees the sockets of its own network namespace.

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
```

Looks up a container by name, ID, image, command, or compose project/service across every detected runtime (Docker, Podman, nerdctl, K8s/crictl, Incus, LXC, LXD, FreeBSD jails, and Apple's `container` on macOS). The output includes the container's image and, for Compose services, the Compose file and project directory on the host. When the container's processes aren't visible from here (Docker Desktop, a Podman machine, Apple's `container`, whose containers run in their own VMs), witr shows the runtime's view of the container instead, with its network, and `--verbose` adds its mounts. With `--json`, both views carry the container's mounts and networks.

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

All target flags are repeatable and can be mixed. Results appear in the order you typed them. All output modes (`--short`, `--tree`, `--json`, `--env`, `--warnings`, `--verbose`) work with multiple inputs. A target that fails shows its error, and what to try next, in its own section on stdout (with `--json`, as its `{Target, Error}` entry); with a single target, errors go to stderr. An empty value, such as `--pid "$PID"` with `PID` unset, or one that is only spaces, is an error (exit code 4), never skipped. A `--file` path is otherwise taken as given, spaces included.

---

### 6.8 Warnings, Verbose and JSON

Warnings close the standard report (see 6.6). `--warnings` shows only them:

```bash
witr --pid 8123 --warnings
```

```
Process     : python3 (pid 8123)
Command     : python3 -m http.server 8000
Warnings    :
  • Process is listening on a public interface
```

<details>
<summary><strong><code>--verbose</code></strong>: adds average CPU, memory, I/O, open files and locks, file descriptors, threads and child processes to the standard report (and the socket's state for a port; energy and thermal state on macOS)</summary>
<br>

```bash
witr node --verbose
```

```
...                       (the report from 5.1)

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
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
  pm2-deploy.service              1  PM2 v5.3.1: God
  systemd-journald.service        1  systemd-journald
  systemd-logind.service          1  systemd-logind
shell · 2 processes
  bash                            2  python3, ngrok  ⚠ 1
container · 1 process
  expense-manager-api-1 (docker)  1  gunicorn  ⚠ 1
init · 1 process
  systemd                         1  systemd
ssh · 1 process
  sshd                            1  bash
supervisor · 1 process
  pm2                             1  node

Processes   : 26
Warnings    : 2 processes with warnings (witr all --warnings)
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
│           ├─ python3 (pid 8123)  shell: bash  ⚠ 1
│           └─ ngrok (pid 14290)  shell: bash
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
│  └─ gunicorn (pid 3141)  container: expense-manager-api-1 (docker)  ⚠ 2
├─ PM2 v5.3.1: God (pid 5034)  systemd: pm2-deploy.service
│  └─ node (pid 14233)  supervisor: pm2
├─ ? (original parent exited)
│  └─ rsync (pid 27310)  systemd: session-3.scope
│     └─ ssh (pid 27311)
└─ unattended-upgr (pid 33871)  systemd: apt-daily-upgrade.service

Processes   : 26
Warnings    : 2 processes with warnings (witr all --warnings)
```

Without `--summary`, each process gets the main command's output under a divider, as with multiple inputs: the full report, or `--short` (one line each), `--tree`, `--warnings` (only processes with warnings) or `--env`. Some uses:

```bash
witr all nginx                      # every nginx process, where witr nginx would ask you to pick one
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

witr stays stateless: storing and comparing snapshots is up to your own tools. Each process's report repeats its whole ancestry, so a snapshot compresses well: gzip shrinks a typical one by more than 90%. Each process is explained while it runs, and a process that exits before its turn is left out. See [7.1](#71-witr-all) for the filters.

---

## 7. Flags & Options

```
  -c, --container strings container(s) to look up (repeatable)
      --env              show environment variables for the process
  -x, --exact            match the whole name, or a whole command-line argument (no substring search)
  -f, --file strings     file(s) held open by a process (repeatable)
  -h, --help             help for witr
  -i, --interactive      interactive mode (TUI)
      --json             show result as JSON
      --no-color         disable colorized output
  -p, --pid strings      pid(s) to look up (repeatable)
  -o, --port strings     port(s) to look up (repeatable)
  -s, --short            show only ancestry
  -t, --tree             show only ancestry as a tree
      --verbose          show extended process information
  -v, --version          version for witr
      --warnings         show only warnings
```

Positional arguments (without flags) are treated as process or service names. Multiple names can be passed. By default, name matching uses substring matching (fuzzy search). A process is found by its own name first; command lines (a script's name, an argument) are searched only when no process has that name. `--exact` applies to both: a process whose whole name is the one given, or else one with a whole command-line argument, or a segment of a path in one (`app.py` in `/srv/app.py`), equal to it.

All target flags (`--pid`, `--port`, `--file`, `--container`) are repeatable and can be mixed with each other and with positional name arguments. `--pid`, `--port` and `--container` also take comma-separated lists (`--pid 1234,5678`); `--file` takes one path per flag, since a path may contain a comma. When multiple targets are provided, results are shown sequentially with labeled dividers. All output modes (standard, short, tree, JSON, env, warnings, verbose) work with multiple inputs.

The `--container` flag searches across Docker, Podman, nerdctl, K8s/crictl, Incus, LXC, LXD, FreeBSD jails and Apple's `container` (macOS), and matches against container name, image, command, and compose project/service labels, or a container ID (full, short, or a prefix of at least 4 characters). A container two runtimes list (Docker's command talking to Podman) is shown once. When no running container matches, witr names the stopped ones that do (`container migrate (docker) is not running: Exited (0) 2 hours ago`, exit `2`). When a container's processes aren't visible (Docker Desktop, a Podman machine), its view still carries the container's own warnings: no healthcheck, or more than 5 restarts. Each runtime gets 10 seconds to answer; when one doesn't and nothing else matches, witr says it can't tell (`podman didn't answer within 10s`, exit `5`) rather than that no container exists.

The TUI is launched if no arguments or relevant flags (`--pid`, `--port`, `--file`, `--container`) are provided, or if the `--interactive` flag is explicitly used. It needs a terminal: run without one (from a script, a pipe or CI) and witr exits with code 4 and asks for a target instead. An output mode with no target (`witr --json`, `--short`, `--tree`, `--warnings`, `--verbose` or `--env`) also exits with code 4 and asks for a target, rather than opening the TUI. `-i` itself takes no output mode: with any of them it exits with code 4.

Color is used only when the output is a terminal. `--no-color`, or a `NO_COLOR` environment variable with any value, turns it off, in the TUI too.

### 7.1 `witr all`

```
  -c, --container strings   only processes in these containers (repeatable)
      --env                 show environment variables for each process
  -x, --exact               match whole names, command-line arguments and container names (no substring search)
  -f, --file strings        only processes holding these files open (repeatable)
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

- Positional arguments are process names, matched as in the main command (`--exact` for exact names).
- Repeating a filter matches any of its values (`--user root --user www-data`); different filters must all match. An empty value (`--pid ""`, as an unset shell variable gives) is an error, exit `4`, rather than a filter that quietly drops out and lets every process match.
- Names, `--pid`, `--port`, `--file` and `--container` pick the processes before witr explains them, so `witr all nginx` costs about as much as explaining the nginx processes alone. The other filters are checked on each explanation.
- `--container` takes every process in the container, not only its main one. It needs the container's processes to be visible on this host (Linux, FreeBSD jails); for a container whose processes aren't (Docker Desktop, or any container on macOS and Windows), the error points to `witr --container <name>`, which shows the container from what its runtime reports.
- `--port` follows `witr --port`: a port published for a container (through `docker-proxy`, Docker Desktop, `rootlessport`, Podman machine's `gvproxy` and the like, or with no visible process holding it) stands for the container's processes.
- `--warnings` always narrows to processes with warnings, whatever the view.
- Output modes combine as on the main command: `--env` comes first; with `--json`, `--short` beats `--tree`, which beats `--warnings`; in text, `--warnings` beats `--tree`, which beats `--short`. `--summary` comes right after `--env`, and with `--tree` shows one tree.
- Kernel threads (Linux), kernel processes (FreeBSD), witr itself and what it started (its console host on Windows) are left out. A `--pid` the run doesn't list is reported with the reason (under `Not read`, or in `Errors` with `--json`): the kernel's own, a Linux thread (named with its process, which `witr all` explains as a whole), or a process witr can't see without root (exit `3`).
- Without root, other users' processes are explained as far as they can be read, as with the main command; ones that can't be read at all are listed at the end (`Not read`), as are environments that can't be read under `--env`. A `Note` says when a filter may miss processes for lack of access: listening sockets whose process witr can't see (`--listening`), or owners it couldn't read (`--user`, which never matches an owner shown as `unknown`). A `Note` also names a value that can match nothing: a `--user` that no process runs as and no user on the system has (a typo, say), or a `--parent` that isn't running.

---

## 8. Output Behavior

### 8.1 Exit Codes

witr returns meaningful exit codes for use in scripts, CI pipelines, and monitoring:

| Code | Meaning |
|------|---------|
| 0 | Clean: process found, no warnings |
| 1 | Warnings: process found but has one or more warnings |
| 2 | Not found: no matching process or service (also a port no process on this system holds, wherever witr sees every socket's owner: on Windows; on macOS and FreeBSD, unless the system hides other users' sockets from witr; and as root, on Linux only with `CAP_SYS_PTRACE`) |
| 3 | Permission denied: insufficient privileges (retry with sudo, or as root in a container add `CAP_SYS_PTRACE`: see [9.2](#92-permissions-note)) |
| 4 | Invalid input: bad arguments or ambiguous match |
| 5 | Internal error: an unexpected failure occurred, or a container runtime didn't answer in time |
| 6 | Cause unknown: process found, but what started it can't be traced (its warnings say why). Not used on Windows, where this is routine |

With several targets, the most severe result wins. Cause unknown ranks above warnings but below every failure (2 to 5).

These codes come from witr itself. A Go program that can't start at all, such as under `ulimit -v` below about 1.2 GB of address space, fails in the Go runtime ("fatal error: failed to reserve page summary memory", exit code 2) before witr runs.

`witr all` exits `0` whenever it ran, whatever it found: almost every machine has a process with warnings, so a scheduled snapshot would otherwise always look failed. It exits `2` when names, `--pid`, `--port`, `--file` or `--container` match no process at all (`3` when a port's owner, a file's holder or a `--pid` may be hidden from a user without root, or from root without `CAP_SYS_PTRACE`), `4` on bad input, and `5` (or `3`) when the process list itself can't be read. It also exits `5` when nothing else matched and a container runtime didn't answer in time, or a published port's container couldn't be identified. With `--json`, stdout is the snapshot document in every case, with the reason in `Errors` when the run couldn't start, an unknown flag included.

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

Executable, PID, user, command, start time and restart count, and for a process in a container its container, image, published ports and Compose project. The restart count comes from the managing system: a systemd unit, or the container runtime (Docker, Podman, nerdctl and Kubernetes), which also shows the container's restart policy, e.g. `Restarts : 12 (policy: unless-stopped)`.

On Windows the user carries the process's integrity level when it isn't the normal Medium: `(elevated)` for a process run as administrator, `(system integrity)`, `(low integrity)` or `(untrusted integrity)` for sandboxed ones. On Linux, a `Security` line shows the AppArmor profile or SELinux context confining the process; unconfined processes have none.

Times are shown in the local time zone. On Linux, macOS and FreeBSD, the `TZ` variable picks another one (a zone name such as `Europe/Berlin`, or a POSIX rule such as `UTC+3`; a value witr can't read shows UTC, as `date` does). Windows always uses the system's time zone and ignores `TZ`.

#### Why It Exists

A causal ancestry chain showing how the process came to exist.
This is the core value of witr.

When the process that started it has exited, the chain marks the break with `? (original parent exited)` (or `? (parent pid N exited)` when that parent's PID no longer exists or now belongs to an unrelated process) instead of crediting whatever adopted it.

#### Source

The primary system responsible for starting or supervising the process (best effort).

Examples:

- systemd unit with schedule info for timer-triggered services (Linux)
- launchd service with schedule/trigger details (macOS)
- SSH session (with remote IP and terminal)
- docker container
- process manager (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- interactive shell (detects tmux/screen sessions)
- Snap/Flatpak sandbox (Linux)

A cron job, or a program a process manager keeps running, is credited to cron or that manager rather than to the shell it runs in or the service manager behind it; the description says what runs the manager itself (for example `which systemd runs as cron.service`).

When the source says where its logs are, a **Logs** line names it, from what witr already found (nothing extra is read, but for PM2's pid files when an app's environment doesn't name it): `journalctl -u <unit>` for systemd (`--user` for your own user units; another user's unit by that user's ID and the unit's name, which root and the `adm` or `systemd-journal` groups can read), the container runtime's `logs` command, a launchd job's output files (or the unified log when it has none), Event Viewer for Windows services, `/var/log/messages` for FreeBSD rc.d services, cron's own log for a cron job (`/var/log/cron` on FreeBSD), `pm2 logs <app>` for PM2 (with `PM2_HOME` when the app's pm2 isn't your own, written for PowerShell on Windows), and `supervisorctl tail <program>` for supervisord.

Only **one primary source** is selected. If the original parent has exited and nothing about the process itself (its container, service unit, login session or app scope, or launchd job) explains it, the source is reported as `unknown` rather than guessed. On systems without such a service manager it stays `init`, with a note that init only adopted it.

#### Context (best effort)

- Working directory
- Git repository name and branch
- Sockets: listeners first, each with the number of connections it accepted, then other sockets; a connection shows `local → remote`
- Public vs private bind

#### Warnings

Non‑blocking observations:

- Process is a zombie (defunct) or stopped (T state; suspended on Windows)
- Process is using high CPU (more than 2 hours of CPU time in total) or high memory (>1GB RSS)
- Process is listening on a public interface (0.0.0.0 / ::, TCP or UDP; on Windows, not for a UDP socket on port 49152 or above, see [Windows](#windows))
- Process is running as root
- Dangerous Linux capabilities on a non-root process (CAP_SYS_ADMIN, CAP_SYS_PTRACE, etc.)
- Service or container has restarted more than 5 times
- No known supervisor or service manager detected
- Original parent process has exited, so what started the process can't be traced (shown instead of the one above). When it's an ancestor's starter that exited, the warning names that ancestor.
- Process has been running for over 90 days
- Process is running from a suspicious working directory (`/tmp` or `/var/tmp`, or `/` for one no service manager started)
- Process is running an executable from a temporary directory (`/tmp`, `/var/tmp` or `/dev/shm`; not an AppImage's own mount)
- Container has no healthcheck configured
- Service name and process name do not match (for the process a service runs, not for what that process starts, such as a CI runner's job steps; not for Windows services, whose names aren't program names)
- Process is running from a deleted binary
- Library injection indicators (`LD_PRELOAD` on Linux and FreeBSD, `DYLD_*` on macOS)

---

### 8.3 JSON Output

`--json` is meant for scripts and tools, and its output is a contract:

- **Stable:** field names, what they mean, and their types. Releases may add fields, so ignore any you don't recognise.
- **Not part of the contract:** field order, whitespace, and the wording of human-readable text (`Error`, `Note`, `Description` and warning messages). Match on fields and exit codes, not on sentences.
- **Empty values** may be `null`, an empty list, or left out.
- **Breaking changes** (renaming, removing or retyping a field) only ship in a release whose notes call them out.

| Command | Output |
|---------|--------|
| `witr <target> --json` | The full report: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` and the rest. Environment variables are left out: use `--env --json` |
| `--short --json` | A list of `{PID, Command}` from the top of the chain to the process, with `PPID` and `ParentExited` where the process that started it has exited; the process's own entry also names the `Target` it answers |
| `--tree --json` | `{Target, Ancestry, Children}`, each a list of the same entries |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| A container whose processes aren't visible | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; here `Target` is a text label (`container <name>` or `port <n>`), not `{Type, Value}` |
| A failed lookup | `{Target, Error}`, plus `Matches` when the target was ambiguous |
| Several targets | A list of the above, one entry per target, in the order given |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors}`. `Processes` holds the per-process shape of the mode used: the full report, whose `Target` is the process's PID, or the `--short`, `--tree`, `--warnings` or `--env` one without its `Target` (the `PID` says which process each is; in the `--short` and `--tree` ones it's the last entry of the chain, or of `Ancestry`), one entry per process in PID order. `Total` counts the processes running before any filter; `Filters` records the filters given; `Errors` lists processes that couldn't be read (`{PID, Command, Error}`) and filters that found nothing (`{Target, Error}`), or why the run couldn't start (a bad value, as `{Target, Error}` when it was a target, a flag it doesn't take, or a process list that can't be read); `Notes`, when present, says what the results may be missing for lack of access, or which `--user` or `--parent` value can match nothing |
| `witr all --summary --json` | The same, with `Sources` in place of `Processes`: one `{Type, Name, Count, PIDs, WarningPIDs, Commands}` per source |
| `witr all --summary --tree --json` | The same, with `Tree` in place of `Processes`: nested `{PID, Command, Source, Warnings, Children}`, with `PPID` and `ParentExited` where the parent exited, and `Context` on ancestors shown only to connect the processes that matched |

A test pins every field of every shape, so an accidental rename fails the build.

---

## 9. Platform Support

- **Linux** (x86_64, arm64, loong64) - Full feature support (`/proc`).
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
| By Container | ✅ | ✅ | ✅ | ✅ | Requires the runtime CLI on PATH (docker/podman/nerdctl/crictl/incus/lxc/lxc-ls/jls, and `container` on macOS). |
| Multiple/mixed inputs | ✅ | ✅ | ✅ | ✅ | Repeatable flags, mixed types. |
| Every process (`witr all`) | ✅ | ✅ | ✅ | ✅ | With filters, a summary and one tree of the machine. `--container` finds processes only where they run on this host (Linux, FreeBSD jails). |
| Exact Match | ✅ | ✅ | ✅ | ✅ | |
| Full command line | ✅ | ✅ | ✅ | ✅ | |
| Process start time | ✅ | ✅ | ✅ | ✅ | |
| Working directory | ✅ | ✅ | ✅ | ✅ | One removed after the process went there is marked `(deleted)`: after its path on Linux and macOS, and alone on FreeBSD, whose kernel no longer names it. |
| Environment variables | ✅ | ⚠️ | ⚠️ | ✅ | macOS: its own programs' (`/bin/zsh`) are kept private; Windows: protected and isolated (VBS) processes' are kept even from administrators, and `--env` says so. Windows' kernel processes (System, Registry, Memory Compression) have none. |
| **Network** |
| Listening ports | ✅ | ✅ | ✅ | ✅ | |
| Connections (remote end) | ✅ | ✅ | ✅ | ✅ | Connections show their remote end; connections a listener accepted are counted on its row. |
| Bind addresses | ✅ | ✅ | ✅ | ✅ | |
| Port → PID resolution | ✅ | ✅ | ✅ | ✅ | |
| Port → Container fallback | ✅ | ✅ | ✅ | ✅ | A port held by PID 1 (socket activation), a port forwarder (`docker-proxy`, Docker Desktop, `rootlessport`, `pasta`, Podman machine's `gvproxy`, RootlessKit, rootful Podman's `conmon`) or no process at all is traced to the service or container behind it, in the CLI and the TUI's Ports tab. With `--env`, a container's port shows its main process's environment, not the forwarder's. |
| **Service Detection** |
| Service Manager | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| Service Description | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: `rc` header |
| Configuration Source | ✅ | ✅ | ✅ | ✅ | Linux: Unit File, macOS: Plist, Windows: Registry Key, FreeBSD: Rc Script |
| Log location | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: launchd output files or the unified log, Windows: Event Viewer, FreeBSD: `/var/log/messages`; containers and PM2 everywhere. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Containers | ✅ | ✅ | ✅ | ✅ | Docker (plus compose mappings), Podman, nerdctl, K8s (Kubepods/crictl), Containerd. Colima on macOS/Linux. Incus/LXC/LXD on Linux. Jails on FreeBSD. Apple's `container` on macOS, from the runtime's view (its containers run in their own VMs). |
| SSH session detection | ✅ | ✅ | ✅ | ✅ | Detects remote IP and terminal. |
| tmux/screen detection | ✅ | ✅ | ❌ | ✅ | Shows session name in source; a tmux session's id (`$3`) where its server can't be asked, such as a socket in a folder other users can change. |
| Schedule detection | ✅ | ✅ | ❌ | ❌ | Linux: systemd timers, macOS: launchd intervals/calendar. |
| Restart count | ✅ | ⚠️ | ⚠️ | ⚠️ | systemd restarts on Linux; container restart count and policy wherever Docker, Podman, nerdctl or Kubernetes runs. On FreeBSD, root's Podman containers looked up with `--container`: by PID, a Podman container reads as its jail. |
| Exited parent detection | ✅ | ✅ | ⚠️ | ✅ | Marks where the process that started it exited. Windows shows the break but doesn't treat it as a finding (no exit code 6): its launchers routinely exit. |
| Snap/Flatpak detection | ✅ | ❌ | ❌ | ❌ | Snaps are recognised without root too, from their program's path or their own mount namespace. |
| **Health & Diagnostics** |
| CPU usage detection | ✅ | ✅ | ✅ | ✅ | |
| Memory usage detection | ✅ | ✅ | ✅ | ✅ | |
| Health status detection | ✅ | ✅ | ✅ | ✅ | |
| Open Files / Handles | ✅ | ⚠️ | ⚠️ | ✅ | macOS: count only (macOS doesn't let witr read another process's limit); Windows: count only. |
| File Locks | ✅ | ✅ | ❌ | ✅ | Linux: `/proc/locks`; macOS: each open file is checked with `F_GETLKPID` for each process that has it open, except, without Full Disk Access, files in folders macOS guards with a privacy prompt (Desktop, Documents, Downloads, iCloud, other apps' data), on other volumes or on network file systems, which a note counts; FreeBSD: the kernel's lock table (`kern.lockf`, 13.2 and later); a flock lock whose holder only root outside a jail can tell is counted in a note instead of credited to a process. |
| Deleted binary detection | ✅ | ✅ | ✅ | ✅ | Warns if executable is missing. |
| Capability warnings | ✅ | ❌ | ❌ | ❌ | Warns about dangerous capabilities on non-root processes. |
| Security context | ✅ | ❌ | ✅ | ❌ | Linux: AppArmor profile or SELinux context; Windows: integrity level (elevated, system, low). |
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

On Linux without root, a port held by another user's process still shows which user it belongs to (`it belongs to postgres`), but not the process. FreeBSD shows every user's sockets and their processes without root, unless `security.bsd.see_other_uids=0` (or `see_other_gids=0`): then the kernel hides other users' sockets altogether, so witr says no process it can see is on the port, and that sudo can check (exit 2). Likewise, a file that isn't yours and that no process you can see holds may be held by another user's process: witr says so, with the file's owner, and exits `3`. A path that doesn't exist is reported as such (exit `2`). With root (and on FreeBSD without it, unless those settings are 0), a port that no process on the system holds is reported as such (exit code 2): on WSL that's usually a process in another distro, since all distros share one network. Rootless Podman and nerdctl containers belong to the user who runs them: under `sudo`, witr asks that user's runtime, and root's own as well when root has rootful containers; as root without `sudo` (a root shell, `su -`, root's cron), it asks the runtime of every user who has rootless containers running. On FreeBSD, where Podman has no rootless mode, witr runs Podman only as root, and under `sudo` as root itself rather than the sudo user: without root it doesn't run Podman at all, which would fail and leave its storage folders in your home.

In a container, root usually runs without `CAP_SYS_PTRACE` (Docker's and Podman's default capabilities leave it out), and Linux then hides other users' open files, working directories and environments from root as from any other user. witr says so: a port or file that another user's process may hold is reported as hidden (exit `3`), with that capability as the next step instead of sudo, and `witr all --listening` counts the listeners it can't see. Start the container with `--cap-add SYS_PTRACE` to let witr see every process.

#### macOS

Some operations may require elevated permissions:

```bash
sudo witr [your arguments]
```

Note: Due to macOS System Integrity Protection (SIP), some system process details may not be accessible even with sudo.

Without root, witr reads macOS's socket tables itself, so it sees every user's listeners and their owners. macOS 27 hides them from a copy of witr that was re-signed (ad-hoc or with a self-signed certificate), or that runs under a program that is only ad-hoc signed, such as a Homebrew-built tmux or a Go program, and from the Intel (x86_64) build running under Rosetta on Apple silicon, however it's signed (use the arm64 build). There, a port none of your processes uses reads `no process of yours is listening on port N, and other users' sockets are hidden from witr` (exit `3`), and `witr all --listening` says so in its `Notes`. macOS also keeps the environment of its own programs (such as `/bin/zsh`) from witr, so `--env` says that instead of showing an empty environment.

#### Running witr as root (Linux, macOS, FreeBSD)

As root, witr runs a helper program such as `docker`, `crictl` or `tmux` as root only from a folder that only root can change. A copy that comes first in your `PATH` from anywhere else, such as Homebrew's or one in your home folder, is passed over for a root-only copy further down `PATH`. NixOS's `/nix/store` counts only through a link root made outside it, such as `/run/current-system/sw/bin` or a profile's `bin`: any user can have files added to the store, so a `PATH` entry naming a store folder directly doesn't count. When there's none, it runs as the user who ran `sudo`, or not at all without `sudo`. On a Mac, that means Docker Desktop's and Homebrew's `docker` run as you under `sudo`, which is also where your containers are.

Don't let anyone run witr with `sudo` without a password unless you'd trust them with root: its interactive mode can stop or pause any process.

#### Windows

On Windows, witr talks directly to Win32 APIs (ToolHelp32, PSAPI, Service Control Manager) rather than spawning PowerShell or WMI, so startup is fast and there's no `Get-CimInstance` hang. To see details for processes owned by other users or system services, you must run the terminal as **Administrator**.

```powershell
# Run in Administrator PowerShell
.\witr.exe [your arguments]
```

Windows doesn't say whether a UDP socket is connected to one peer, so witr can't tell a UDP client from a UDP server there. A UDP socket on port 49152 or above (Windows' default dynamic port range, where the system binds clients' sockets; witr doesn't read a range changed with `netsh`) isn't counted as listening: it doesn't raise the public-interface warning or match `witr all --listening`. A UDP service on a fixed port below 49152 still counts.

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
