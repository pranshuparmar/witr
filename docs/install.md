# Installing witr

witr is one static binary, with nothing else to install. The [README](../README.md#install) has the quick ways; this page has every way, and what comes after: [shell completion](#shell-completion), [updating and removing](#updating-and-removing) it, and [checking a download](#checking-a-download).

- [Install scripts](#install-scripts)
- [Package managers](#package-managers)
- [apt: Debian, Ubuntu and their relatives](#apt)
- [deb, rpm and apk files](#deb-rpm-and-apk-files)
- [By hand](#by-hand)
- [Without installing](#without-installing)
- [From source](#from-source)
- [Checking a download](#checking-a-download)
- [Shell completion](#shell-completion)
- [Updating and removing](#updating-and-removing)

Binaries exist for Linux (x86_64, arm64, loong64, 32-bit x86, and 32-bit ARM from ARMv6 on), and for macOS, Windows and FreeBSD (x86_64, arm64).

---

## Install scripts

### Linux, macOS and FreeBSD

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

The script will:

- Detect your operating system (`linux`, `darwin` or `freebsd`)
- Detect your CPU architecture (`amd64` or `arm64`; on Linux also `loong64`, `386` for 32-bit x86, and `armv6` for 32-bit ARM, ARMv7 included)
- Download the latest released binary and man pages
- Verify them against the release's `SHA256SUMS`, and stop if they don't match
- Install it to `/usr/local/bin/witr`
- Install the man pages (`witr.1` and one per subcommand, such as `witr-all.1`) to `/usr/local/share/man/man1/`

On FreeBSD the script needs `bash` and `curl`, which the base system doesn't have: `pkg install bash curl` first, or install witr with `pkg install witr` ([below](#package-managers)).

To install somewhere else, such as `~/.local` (no sudo needed), set `INSTALL_PREFIX` on `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

### Windows

In PowerShell:

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

The script will:

- Detect your CPU architecture (`amd64` or `arm64`)
- Download the latest release's zip
- Verify it against the release's `SHA256SUMS`, and stop if it doesn't match
- Extract `witr.exe` to `%LocalAppData%\witr\bin`
- Add that folder to your user `PATH`

---

## Package managers

The packages at [Repology](https://repology.org/project/witr/versions) are kept by many people, each at their own pace, so some are a release or two behind. The README's [table](../README.md#install) shows each one's version.

| Package manager | Systems | Command |
|-----------------|---------|---------|
| [Homebrew](https://formulae.brew.sh/formula/witr) | macOS, Linux | `brew install witr` |
| [apt](#apt) | Debian, Ubuntu and relatives | see below |
| [AUR](https://aur.archlinux.org/packages/witr-bin) | Arch Linux and derivatives | `yay -S witr-bin`, or `paru -S witr-bin` |
| [Nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) | NixOS, and Nix anywhere | `nix profile install nixpkgs#witr` |
| [FreeBSD](https://www.freshports.org/sysutils/witr/) | FreeBSD | `pkg install witr` |
| [Winget](https://winstall.app/apps/PranshuParmar.witr) | Windows | `winget install -e --id PranshuParmar.witr` |
| [Scoop](https://scoop.sh/#/apps?q=witr) | Windows | `scoop install main/witr` |
| [Chocolatey](https://community.chocolatey.org/packages/witr) | Windows | `choco install witr` |
| [Conda](https://anaconda.org/conda-forge/witr) | macOS, Linux, Windows | `conda install -c conda-forge witr`, `mamba install -c conda-forge witr`, or `pixi global install witr` |
| [npm](https://www.npmjs.com/package/@pranshuparmar/witr) | macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` |
| [mise](https://github.com/jdx/mise/blob/main/registry/witr.toml) | macOS, Linux, Windows | `mise use -g witr` (before mise 2026.7.18, `mise use -g github:pranshuparmar/witr`) |
| [MacPorts](https://ports.macports.org/port/witr/) | macOS | `sudo port install witr` |
| [GNU Guix](https://hpc.guix.info/package/witr) | Guix System, and Guix anywhere | `guix install witr` |
| [Gentoo](https://github.com/gentoo-zh/overlay) | Gentoo | see below |
| [pkgx](https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr) | macOS, Linux | `pkgm install witr` |
| [aqua](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) | macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, then `aqua i` |
| [AOSC OS](https://packages.aosc.io/packages/witr) | AOSC OS | `oma install witr` |
| [uniget](https://github.com/uniget-org/tools/tree/main/tools/witr) | Linux | `uniget install witr` |

**NixOS:** add it to your system configuration:

```nix
environment.systemPackages = [ pkgs.witr ];
```

**FreeBSD**, built from ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```

**Gentoo:** witr is in the community overlay [gentoo-zh](https://github.com/gentoo-zh/overlay), built from source:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

It's keyworded for testing; on a stable system, accept it first:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```

<a id="apt"></a>

### apt: Debian, Ubuntu and their relatives

witr has its own apt repository, which has every release right away (Debian 11, Ubuntu 20.04 and later, and derivatives; amd64, arm64, loong64, i386 and armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

`sudo apt upgrade` then keeps it up to date. The repository is part of witr's GitHub releases and has only the latest version. apt checks each download against the release's signed package list.

Debian and Ubuntu also package witr themselves (Ubuntu 26.04+, [Debian testing and sid](https://packages.debian.org/sid/witr)), as do derivatives like Kali Linux, Devuan and Raspbian. A distribution release keeps the version it came out with, so this one can be several versions behind:

```bash
sudo apt install witr
```

### deb, rpm and apk files

Every [release](https://github.com/pranshuparmar/witr/releases/latest) has `.deb`, `.rpm` and `.apk` files for amd64, arm64, loong64, 32-bit x86 (`386`) and 32-bit ARM (`armv6`, which also runs on ARMv7). Their names carry the version, so this looks the latest one up in the release's `SHA256SUMS` and checks the download against it:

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

---

## By hand

### Linux, macOS and FreeBSD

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

### Windows

In PowerShell:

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

If you ship witr inside something of your own, ship `witr-licenses.txt` from the same release with it: it holds the license texts of witr and of everything built into it. The packages and the Windows zips already contain it.

---

## Without installing

witr is a single file, so you can download it, run it, and delete it when you're done:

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

On Windows, in PowerShell:

```powershell
$Arch = $env:PROCESSOR_ARCHITECTURE.ToLower()
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/witr-windows-$Arch.zip" -OutFile witr.zip
Expand-Archive witr.zip -DestinationPath witr
.\witr\witr.exe --port 8080
```

Some package managers run it without installing it:

```bash
nix run nixpkgs#witr -- --port 8080              # Nix, nixpkgs' prebuilt package
nix run github:pranshuparmar/witr -- --port 8080 # Nix, built from source with witr's own flake
pixi exec witr --port 8080                       # pixi, on Linux, macOS and Windows
pkgx witr --port 8080                            # pkgx, on Linux and macOS
```

---

## From source

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

It needs Go 1.26 or later, and puts `witr` in `$(go env GOBIN)`, or `$(go env GOPATH)/bin` when that's unset, which must be on your `PATH`.

With Nix, witr's own flake installs the newest code into your profile, with its man pages and shell completion:

```bash
nix profile install github:pranshuparmar/witr
```

To build from a checkout, see [Contributing](../CONTRIBUTING.md#building-from-source).

---

## Checking a download

Each release lists the SHA-256 checksum of every file in `SHA256SUMS`. The install scripts and the steps [by hand](#by-hand) compare them.

From 0.4.0 on, every file in that list also carries a [build attestation](https://github.com/pranshuparmar/witr/attestations): a signed record that witr's own release workflow built it. Check it with the [GitHub CLI](https://cli.github.com):

```bash
gh attestation verify witr-linux-amd64 --repo pranshuparmar/witr
```

After installing:

```bash
witr --version
man witr    # Linux, macOS and FreeBSD
```

---

## Shell completion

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

---

## Updating and removing

With a package manager, use its own commands, such as `brew upgrade witr` and `brew uninstall witr`. With an install script, run the script again to update.

Removing witr and its apt repository:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Removing what the script or the steps by hand installed, on Linux, macOS and FreeBSD:

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

If you installed with `INSTALL_PREFIX`, use that folder in place of `/usr/local` (without `sudo` when the folder is yours).

On Windows:

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Remove the install directory from your User PATH
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
