<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · **简体中文** · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>本文是[英文 README](../README.md) 的翻译版本。请以英文版为准，其内容可能比本译文更新。</sub>

# witr

### 它为什么在运行？
将任意进程、端口、容器或文件追溯到启动它的确切链条。<br>
一条命令即可查明，也可输出机器可读的 JSON，或打开[交互式 TUI](#5-交互模式tui)。

[![最新版本](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![平台](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-平台支持) <br> [![包管理器](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift 上的 pranshuparmar/witr" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift Go 仓库月榜第一" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025 年 12 月 Show HN 月榜第一" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 它为什么在运行？追踪进程、端口、容器或文件。| Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-所有进程witr-all) 一次查看所有进程 &nbsp;·&nbsp; 🤖 [**AI 智能体**](#3-在-ai-编程智能体中使用-witr)可用 JSON 和技能 &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-在-github-actions-中使用-witr)可用 setup-witr

### 🎮 [**在浏览器中试用 witr →**](https://pranshuparmar.github.io/witr/?lang=zh-CN)
*在引导式教程或自由模式沙盒中排查一台模拟的 Linux 主机，无需安装。*

<a href="https://pranshuparmar.github.io/witr/?lang=zh-CN"><img width="1232" alt="witr 的交互式 TUI；witr all --listening --summary --tree 解释每个正在监听的进程及其持续运行的原因；witr --port 5000 --short 将一个端口经由 PM2 追溯到 node" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**用途**](#1-用途) • [**安装**](#2-安装) • [**AI 智能体**](#3-在-ai-编程智能体中使用-witr) • [**GitHub Actions**](#4-在-github-actions-中使用-witr) • [**TUI**](#5-交互模式tui)
<br>
[**示例**](#6-输出示例) • [**标志**](#7-标志与选项) • [**输出行为**](#8-输出行为) • [**平台**](#9-平台支持) • [**赞助者**](#10-赞助者)

</div>

---

## 1. 用途

**witr** 只为回答一个问题：

> **它为什么在运行？**

系统上运行的任何东西，无论是进程、服务，还是绑定到某个端口的程序，背后总有原因。这个原因往往是间接的、不明显的，或者分散在多个层次中，例如进程管理器、容器、服务或 shell。

现有工具（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）展示的是状态和元数据。它们告诉你*什么*在运行，却要你手动对照多个工具的输出，自己推断*为什么*。

**witr** 让这种因果关系一目了然。端口、服务、容器和文件最终都对应到一个 **PID**，而 witr 会回答：

1. 什么在运行？
2. 它是如何启动的？
3. 是什么让它保持运行？
4. 它属于什么上下文？
5. 这个系统上还有哪些东西在运行，原因是什么？

答案可以是一份易读的报告，也可以是供脚本和 AI 智能体使用的 JSON，或者呈现在**交互式 TUI 仪表盘**中。

```bash
witr node                 # 这个 node 进程为什么在运行？
witr --port 8080          # 谁占用了 8080 端口，为什么？
witr --pid 1234 --tree    # 以树状显示它的祖先进程和子进程
witr --container redis    # 查询容器，支持 Docker、Podman、Kubernetes 等
witr all --summary --tree # 机器上的每个进程，以及各自运行的原因
witr --port 8080 --json   # 同样的答案，供脚本和 AI 智能体使用
witr                      # 在交互式 TUI 中浏览一切
```

> 📖 想知道 witr 是怎么诞生的？[阅读背后的故事](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

---

## 2. 安装

witr 以单个静态二进制文件的形式发布，支持 Linux、macOS、FreeBSD 和 Windows。 从 0.4.0 起，每个版本在其 `SHA256SUMS` 中列出的每个文件都附有[构建证明](https://github.com/pranshuparmar/witr/attestations)：一份签名记录，证明它由 witr 自己的发布工作流构建。[手动安装](#23-从源码安装与手动安装)介绍了如何检查。

许多发行版和包管理器也提供了 witr 软件包（状态见 [Repology](https://repology.org/project/witr/versions)）；社区维护的软件包可能落后于 GitHub 上的版本发布。

> [!TIP]
> 如果你使用包管理器（Homebrew、Conda、Winget 等），建议通过它来安装，便于日后更新。否则，安装脚本是最快的上手方式。

---

### 2.1 快速安装

#### Unix（Linux、macOS 和 FreeBSD）

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>脚本详情</summary>

该脚本会：
- 检测你的操作系统（`linux`、`darwin` 或 `freebsd`）
- 检测你的 CPU 架构（`amd64`、`arm64`，Linux 上还有 `loong64`）
- 下载最新发布的二进制文件和 man 手册页
- 根据该版本的 `SHA256SUMS` 进行校验，不匹配则停止
- 将其安装到 `/usr/local/bin/witr`
- 将 man 手册页（`witr.1`，以及每个子命令各一个，例如 `witr-all.1`）安装到 `/usr/local/share/man/man1/`

在 FreeBSD 上，该脚本需要 `bash` 和 `curl`，而基本系统并不包含它们：请先执行 `pkg install bash curl`，或者用 `pkg install witr` 安装 witr（见下文）。

如需安装到其他位置，例如 `~/.local`（无需 sudo），请为 `bash` 设置 `INSTALL_PREFIX`：

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows（PowerShell）

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>脚本详情</summary>

该脚本会：
- 检测你的 CPU 架构（`amd64` 或 `arm64`）
- 下载最新版本的 zip 包
- 根据该版本的 `SHA256SUMS` 进行校验，不匹配则停止
- 将 `witr.exe` 解压到 `%LocalAppData%\witr\bin`
- 将该目录添加到你的用户 `PATH`

</details>

---

### 2.2 包管理器

<details>
<summary><strong>APT（Debian、Ubuntu 及其衍生发行版）</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


你可以从 Debian 和 Ubuntu 官方仓库（Ubuntu 26.04+、Debian sid 及之后的版本）安装 **witr**，Kali Linux、Devuan、Raspbian 等衍生发行版同样适用：

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew（macOS 和 Linux）</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


你可以在 macOS 或 Linux 上使用 [Homebrew](https://brew.sh/) 安装 **witr**：

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts（macOS）</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


你可以在 macOS 上使用 [MacPorts](https://www.macports.org/) 安装 **witr**：

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda（macOS、Linux 和 Windows）</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


你可以在 macOS、Linux 和 Windows 上使用 [conda](https://docs.conda.io/en/latest/)、[mamba](https://mamba.readthedocs.io/en/latest/) 或 [pixi](https://pixi.prefix.dev/latest/) 安装 **witr**：

```bash
conda install -c conda-forge witr
# 或者使用 mamba
mamba install -c conda-forge witr
# 或者使用 pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux（AUR）</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


在 Arch Linux 及其衍生发行版上，可以从 [AUR 软件包](https://aur.archlinux.org/packages/witr-bin)安装：

```bash
yay -S witr-bin
# 或者使用 paru
paru -S witr-bin
# 或者使用你喜欢的其他 AUR 助手
```
</details>

<details>
<summary><strong>Winget（Windows）</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


你可以通过 [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) 安装 **witr**：

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM（跨平台）</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

你可以使用 [npm](https://www.npmjs.com/package/@pranshuparmar/witr) 安装 **witr**：

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


你可以在 FreeBSD 上通过 [FreshPorts 中的 port](https://www.freshports.org/sysutils/witr/) 安装 **witr**：

```bash
pkg install witr
# 或者
pkg install sysutils/witr
```

或者从 Ports 构建：

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey（Windows）</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


你可以使用 [Chocolatey](https://community.chocolatey.org) 安装 **witr**：

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop（Windows）</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


你可以使用 [Scoop](https://scoop.sh) 安装 **witr**：

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


你可以从 [AOSC OS 软件仓库](https://packages.aosc.io/packages/witr)安装 **witr**：

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


你可以从 [GNU Guix 软件仓库](https://packages.guix.gnu.org/packages/witr/)安装 **witr**：

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs（NixOS 和 Nix）</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

你可以从 [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) 安装 **witr**：

```bash
# 在临时 shell 中试用
nix-shell -p witr

# 或者安装到你的 profile 中
nix profile install nixpkgs#witr
```

在 NixOS 上，将其添加到你的系统配置中：

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo（gentoo-zh overlay）</strong></summary>
<br>


在 Gentoo 上，**witr** 收录在 [gentoo-zh](https://github.com/microcai/gentoo-zh) 社区 overlay 中（[软件包](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)），从源码构建：

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

它目前标记为测试关键字；在稳定系统上，请先接受它：

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget（Linux）</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

你可以使用 [uniget](https://uniget.dev/) 安装 **witr**：

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua（macOS、Linux 和 Windows）</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

你可以使用 [aqua](https://aquaproj.github.io/) 安装 **witr**：

```bash
# 添加软件包
aqua g -i pranshuparmar/witr

# 安装 aqua.yaml 中列出的软件包
aqua i
```
</details>

<details>
<summary><strong>Brioche（Linux）</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

你可以使用 [brioche](https://brioche.dev/) 安装 **witr**：

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise（macOS、Linux 和 Windows）</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

你可以使用 [mise](https://mise.jdx.dev/) 安装 **witr**：

```bash
mise use -g witr
# mise 版本早于 2026.7.18 时
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx（macOS 和 Linux）</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

你可以使用 [pkgx](https://pkgx.sh/) 的 `pkgm` 安装 **witr**：

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>预构建软件包（deb、rpm、apk）</strong></summary>
<br>

**witr** 为主流 Linux 发行版提供原生软件包：[GitHub Releases 页面](https://github.com/pranshuparmar/witr/releases/latest)上提供适用于 amd64、arm64 和 loong64 的 `.deb`、`.rpm` 和 `.apk` 文件。文件名中带有版本号，因此下面的命令会先在该版本的 `SHA256SUMS` 中查找最新的文件名，再据此校验下载的文件：

```bash
FORMAT=deb   # deb、rpm 或 apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS
PKG=$(grep -o "witr-[^ ]*-linux-${ARCH}\.${FORMAT}\$" SHA256SUMS)
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/${PKG}" -o "${PKG}"
grep " ${PKG}\$" SHA256SUMS | sha256sum -c -
```

然后安装它：

- **Debian/Ubuntu（.deb）**：
  ```bash
  sudo apt install "./${PKG}"
  ```
- **Fedora/RHEL/CentOS（.rpm）**：
  ```bash
  sudo dnf install "./${PKG}"
  ```
- **Alpine Linux（.apk）**：
  ```bash
  sudo apk add --allow-untrusted "./${PKG}"
  ```
</details>

---

### 2.3 从源码安装与手动安装

<details>
<summary><strong>Go（跨平台）</strong></summary>
<br>

你可以直接从源码安装最新版本：

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

需要 Go 1.26 或更高版本。`witr` 会被安装到 `$(go env GOBIN)`；若该变量未设置，则安装到 `$(go env GOPATH)/bin`。该目录必须在你的 `PATH` 中。
</details>

<details>
<summary><strong>手动安装</strong></summary>
<br>

如果你更喜欢手动安装，请按照对应平台的以下简单步骤操作：

**Unix（Linux、macOS、FreeBSD）**

```bash
# 1. 确定操作系统和架构
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

# 2. 下载二进制文件（使用 SHA256SUMS 中列出的文件名）以及 SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. 验证校验和（可选；如果没有显示 OK，请就此停止）
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# 使用 GitHub CLI，还可以检查它是否由 witr 的发布工作流构建（witr 0.4.0 及更高版本）
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. 重命名并安装
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. 安装 man 手册页（可选）：witr.1，以及每个子命令各一个，例如 witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. 清理
rm SHA256SUMS
```

**Windows（PowerShell）**

```powershell
# 1. 确定架构
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. 下载 zip 包
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. 验证校验和（可选；如果没有显示 OK，请就此停止）
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# 使用 GitHub CLI，还可以检查它是否由 witr 的发布工作流构建（witr 0.4.0 及更高版本）
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. 将 zip 包解压到单独的文件夹
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. 安装到本地 bin 目录
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. 添加到用户 Path（永久生效）
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. 清理
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 免安装运行

<details>
<summary><strong>Nix</strong></summary>
<br>

如果你使用 Nix，可以借助 nixpkgs 的预构建软件包免安装运行 **witr**：

```bash
nix run nixpkgs#witr -- --help
```

或者使用 witr 自带的 flake 从源码构建：

```bash
nix run github:pranshuparmar/witr -- --help
```

若要改为将 flake 的构建结果安装到你的 profile 中（包含 man 手册页和 shell 补全）：

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

如果你使用 [pixi](https://pixi.prefix.dev/latest/)，可以在 Linux、macOS 或 Windows 上免安装运行：

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

如果你使用 [pkgx](https://pkgx.sh/)，可以在 macOS 或 Linux 上免安装运行：

```bash
pkgx witr --help
```
</details>

---

### 2.5 其他操作

<details>
<summary><strong>验证安装</strong></summary>
<br>

```bash
witr --version
man witr    # Linux、macOS 和 FreeBSD
```
</details>

<details>
<summary><strong>Shell 补全</strong></summary>
<br>

`witr` 可以补全其子命令和标志、`--pid` 与 `--parent` 的运行中 PID、`--port` 的监听端口，以及 `witr all --source` 的取值。deb、rpm 和 apk 软件包、Homebrew 以及 Nix flake 会为 Bash、Zsh 和 Fish 安装补全脚本；否则，请为你的 shell 添加对应的那一行：

**Bash**（需要 `bash-completion` 软件包；在 macOS 上，请使用 Zsh，或者使用 Homebrew 的 `bash` 并搭配 `bash-completion@2`）
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

第一行用于启用 `compinit`；如果你的 `~/.zshrc` 已经运行了它，可以省略这一行。

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# 若要永久生效：
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# 若要永久生效，请将上面这行添加到你的 $PROFILE 中
```
</details>

<details>
<summary><strong>卸载</strong></summary>
<br>

如果你是通过包管理器（Homebrew、Conda 等）安装的，请使用相应的卸载命令（例如 `brew uninstall witr`）。

要彻底移除通过脚本或手动安装的 **witr**：

**Unix（Linux、macOS、FreeBSD）**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

如果安装时设置了 `INSTALL_PREFIX`，请用该目录替换 `/usr/local`（如果该目录归你所有，则无需 `sudo`）。

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# 从你的用户 PATH 中移除安装目录
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. 在 AI 编程智能体中使用 witr

AI 编程智能体（Claude Code、Codex、Cursor 等）经常遇到端口已被占用、开发服务器残留、容器状况不明等问题，往往要串联 `lsof`、`ps`、`netstat` 和 `docker ps` 来应对。witr 用一条命令就能回答同样的问题，并且有两点让智能体用起来很方便：

- **`--json`** 会输出完整报告（进程、其祖先链、启动它的来源以及所有警告），查找失败时则输出 `{Target, Error}`。`witr all --json` 会一次性对所有进程做同样的事，也可以只针对匹配某个名称或过滤条件的进程。所有结构见 [8.3 JSON 输出](#83-json-输出)。
- **退出码**无需解析任何文本就能说明发生了什么（见 [8.1 退出码](#81-退出码)）。退出码 `1` 表示找到了进程且存在警告，并不代表失败。

在项目的智能体指令文件（`AGENTS.md`、`CLAUDE.md` 或类似文件）中加入类似这样的简短说明：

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

### 官方智能体技能

如需更完整的指导，请安装官方技能（skill）：它会告诉智能体在什么情况下该用哪条命令、如何解读 JSON 和退出码，并要求它在停止 witr 找到的任何东西之前先征得同意。`witr` 二进制文件仍需另行安装。

- **Claude Code**：运行 `/plugin marketplace add pranshuparmar/witr`，然后运行 `/plugin install witr@witr`。
- **其他支持 Agent Skills 的智能体，或手动安装**：将 [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) 复制到该智能体的技能目录中（Claude Code 为 `~/.claude/skills/`）。

---

## 4. 在 GitHub Actions 中使用 witr&nbsp;[![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI 任务经常因为一些 witr 用一条命令就能解释的原因而失败：端口已被服务容器或之前某个步骤遗留的服务器占用、自托管 runner 上的进程不断堆积，或者构建过程启动了意料之外的东西。

[setup-witr](https://github.com/pranshuparmar/setup-witr) 会在 Linux、macOS 和 Windows runner 上安装 witr，并根据发布版本的校验和进行验证，从 0.4.0 起还会验证其构建证明。例如，在某个步骤失败时解释被占用的端口：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可以防止 witr 自身的退出码导致该步骤失败（见 [8.1 退出码](#81-退出码)）。

在自托管 runner 上，`witr all` 会列出某个任务遗留下来、仍在运行的东西，以及每个进程仍然存在的原因。它只要运行就会以 0 退出，因此不需要 `|| true`：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

setup-witr 的 README 中还有更多用法示例，例如将所有进程的快照随任务结果一起保存。

---

## 5. 交互模式（TUI）

不带参数运行 `witr`，或者使用 `-i`，会打开一个实时终端仪表盘，其中有分别显示进程、端口、容器和文件锁的标签页（Windows 上没有 Locks 标签页）。加上目标即可直接定位：`witr -i -p 1234` 会选中该 PID，`witr -i nginx` 会过滤进程列表，而 `-o 5432`、`-c web` 或 `-f /path` 会打开 Ports、Containers 或 Locks 标签页，并按该目标过滤。

### 主要功能：
- **Processes 标签页**：实时列出所有进程，支持排序和过滤，并在侧边面板中显示当前高亮进程的祖先链。
- **Ports 标签页**：列出监听中的端口（按 `a` 可显示全部端口），并在侧边面板中显示占用它们的进程。按 Enter 可打开占用端口的进程，或打开发布了该端口的容器。
- **Containers 标签页**：将 witr 找到的所有运行时（Docker、Podman、nerdctl、Kubernetes、Incus、LXC、LXD、FreeBSD jail、Apple 的 `container`）中正在运行的容器汇总到一个列表中，每个容器都有详情视图。
- **Locks 标签页**：显示整个系统的文件锁；按 `a` 可加入所有打开的文件。扫描未能覆盖的部分会有提示说明，例如没有 sudo 时其他用户持有的锁。
- **进程详情**：完整的祖先树、子进程、环境变量、工作目录、套接字、打开的文件等。
- **进程操作**：在列表或详情中按 `a`，可强制结束（kill）、终止（terminate）、暂停、恢复进程或调整其优先级（renice）；确认提示会先明确给出目标进程。witr 不会对自身执行这些操作，也不会对运行它的 shell、`sudo`、tmux 或终端执行这些操作。
- **自适应主题**：颜色会跟随终端的浅色或深色背景；`NO_COLOR` 或 `--no-color` 可关闭颜色。
- **自动刷新**：每个标签页每 3 秒自动刷新一次，负载较高时会降低刷新频率。

### 按键

| 位置 | 按键 |
|-------|------|
| 任意位置 | `1`–`4` 切换标签页（Windows 上为 `1`–`3`）；`/` 在当前标签页中搜索（按 Enter 或 Esc 离开搜索框）；`q` 或 Esc 退出，Ctrl+C 任何时候都能退出 |
| 列表 | ↑/↓ 移动；Enter 打开高亮的进程、端口的占用进程或容器；Tab、Shift+Tab、←/→ 或 `h`/`l` 在列表和侧边面板之间切换（Processes 和 Ports 标签页）；`a` 打开操作菜单（Processes）、在 LISTEN/ALL 之间切换（Ports）或显示所有打开的文件（Locks） |
| 排序（再按一次反向排序） | Processes：`p` PID、`n` 名称、`u` 用户、`c` CPU、`m` 内存、`t` 启动时间 · Ports：`p` 端口、`t` 协议、`n` 地址、`s` 状态 · Containers：`i` ID、`n` 名称、`r` 运行时、`g` 镜像、`s` 状态 · Locks：`p` PID、`n` 进程、`t` 类型、`m` 模式、`f` 路径 |
| 进程详情 | ↑/↓ 滚动；←/→、`h`/`l` 或 Tab 在详情和环境变量之间切换；`a` 打开操作菜单；Esc、`q` 或 Backspace 返回 |
| 操作（按 `a` 之后） | `k` 强制结束（kill）、`t` 终止（terminate）、`p` 暂停、`r` 恢复、`n` 调整优先级（renice）；然后按 `y` 确认，按 `n` 或 Esc 取消。调整优先级时会改为要求输入 nice 值（−20 到 19）：按 Enter 应用，按 Esc 取消 |

也可以使用鼠标：单击某一行将其选中，双击将其打开，单击列标题进行排序，用滚轮滚动。

---

## 6. 输出示例

> 💡 更喜欢边做边学？这些示例来自[交互式浏览器教程](https://pranshuparmar.github.io/witr/?lang=zh-CN)中的模拟主机，你可以在那里亲自运行它们，无需安装。

### 6.1 按名称查询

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

### 6.2 简短输出

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 树状输出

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

注意：*树状视图会包含目标的直接子进程（最多 10 个），并高亮显示目标进程。*

---

### 6.4 多个匹配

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

名称按子串匹配，因此 `ssh` 也会找到所有 `sshd`。`witr ssh -x` 只匹配完整名称（或完整参数），而 `witr all ssh` 会解释每个匹配项（见 [6.9](#69-所有进程witr-all)）。

---

### 6.5 按文件查询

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

`--file` 用于查找打开了某个文件的进程：可以是锁文件、日志、命名管道，或 Unix 套接字背后的服务器（即服务器及其接受的连接，而不是其客户端）。

---

### 6.6 按容器查询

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

在 witr 找到的所有运行时中，按名称、ID、镜像、命令或 Compose 项目/服务查找容器。如果容器运行在虚拟机中（Docker Desktop、Podman machine、Apple 的 `container`），witr 会改为显示运行时所看到的容器信息。

---

### 6.7 多个输入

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

目标标志可以重复使用、混合使用，结果按你输入的顺序显示，并且所有输出模式都支持多个目标。某个目标失败时，会在它自己的分段中显示错误。

---

### 6.8 警告、详细输出与 JSON

警告位于标准报告的末尾（见 6.6）。`--warnings` 只显示警告：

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
<summary><strong><code>--verbose</code></strong>：在标准报告中加入 CPU、内存、I/O、打开的文件和锁、文件描述符、线程以及子进程信息</summary>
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
<summary><strong><code>--json</code></strong>：以 JSON 输出同样的报告，供脚本和 AI 智能体使用（有删节）</summary>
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

所有 JSON 结构见 [8.3 JSON 输出](#83-json-输出)。
</details>

---

### 6.9 所有进程（`witr all`）

`witr all` 会在某一时刻解释所有正在运行的进程，给出的答案与 witr 针对单个进程给出的相同。名称和过滤条件可以将范围缩小到匹配的进程，所有输出模式也都适用。`--summary` 让你一眼看清整台机器，进程按“是什么让它保持运行”分组：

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

`--summary --tree` 将所有进程绘制成一棵树，并在启动来源发生变化的地方标注是什么启动了该进程：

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

不加 `--summary` 时，每个进程都会在一条分隔线下显示与主命令相同的输出，和多个输入时一样：可以是完整报告，也可以是 `--short`（每个进程一行）、`--tree`、`--warnings`（只显示有警告的进程）或 `--env`。一些用法：

```bash
witr all nginx                      # 所有 nginx 进程（而 witr nginx 会让你从中选一个）
witr all --source unknown --short   # 没有任何来源能解释的进程，每个一行
witr all --listening                # 所有正在监听的进程，以及它们运行的原因
witr all --user postgres --since 1h # 某个用户在过去一小时内启动的进程
witr all --parent 1234 --tree       # 某个进程直接或间接启动的所有进程
witr all --json | gzip > snapshot.json.gz   # 保存一份快照，供日后查看
```

witr 不保存历史记录：快照的存储和比较需要你自行处理。过滤条件见 [7.1](#71-witr-all)。

---

## 7. 标志与选项

```
  -c, --container strings   container(s) to look up (repeatable)
      --env                 show environment variables for the process
  -x, --exact               match the whole name, or a whole command-line argument (no substring search)
  -f, --file strings        file(s) held open by a process (repeatable)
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
      --warnings            show only warnings
```

位置参数是进程名，按子串匹配。witr 会先按进程自身的名称查找，只有当没有进程叫这个名字时，才会按命令行（脚本名、参数）查找。`--exact` 匹配完整名称，或者完整的参数或路径片段（例如 `/srv/app.py` 中的 `app.py`）。

`--pid`、`--port` 和 `--container` 也接受逗号分隔的列表（`--pid 1234,5678`）；`--file` 每个标志只接受一个路径，因为路径中可能包含逗号。

`--container` 匹配容器的名称、镜像、命令、Compose 项目或服务，或者其 ID（或至少 4 个字符的 ID 前缀）。如果只有已停止的容器匹配，witr 会列出它们的名称（退出码 `2`）。每个运行时有 10 秒的响应时间；如果某个运行时未及时响应且没有其他匹配项，witr 会说明无法判断（退出码 `5`），而不是报告容器不存在。

不指定目标时，witr 会打开 TUI。如果没有终端（脚本、管道、CI），或者指定了 `--json` 等输出模式却没有指定目标，witr 会以 `4` 退出并要求提供目标；`-i` 与输出模式同时使用时也会以 `4` 退出。

只有输出到终端时才会使用颜色。`--no-color`，或者设置了 `NO_COLOR` 环境变量（任意值），都会关闭颜色，TUI 中也是如此。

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

- 位置参数是进程名，匹配方式与主命令相同。
- 重复使用同一个过滤条件时，匹配其中任意一个值即可（`--user root --user www-data`）；不同的过滤条件必须全部匹配。空值（例如 `PID` 未设置时的 `--pid "$PID"`）会报错（退出码 `4`），绝不会变成一个悄悄匹配所有进程的过滤条件。
- 名称、`--pid`、`--port`、`--file` 和 `--container` 会预先选出进程，因此 `witr all nginx` 的开销与 `witr nginx` 大致相当。
- `--container` 会选取容器中的所有进程。这要求这些进程运行在本机上（Linux、FreeBSD jail）；对于运行在虚拟机中的容器（Docker Desktop、macOS、Windows），请使用 `witr --container <name>`。
- `--port` 的查找结果与 `witr --port` 相同，包括已发布端口背后的容器。
- 无论使用哪种视图，`--warnings` 都只保留有警告的进程；`--summary --tree` 会绘制一棵树。
- witr 自身和内核线程不会被列出。无法读取的进程会列在最后（`Not read`）；当过滤条件可能因权限不足而遗漏进程，或者 `--user` 指定的用户不存在、`--parent` 指定的进程未在运行时，会有一条 `Note` 加以说明。

---

## 8. 输出行为

### 8.1 退出码

witr 会返回含义明确的退出码，便于在脚本、CI 流水线和监控中使用：

| 退出码 | 含义 |
|------|---------|
| 0 | 正常：找到进程，没有警告 |
| 1 | 警告：找到进程，但有一条或多条警告 |
| 2 | 未找到：没有匹配的进程、服务或容器 |
| 3 | 权限被拒绝：权限不足（请用 sudo 重试；见 [9.2](#92-权限说明)） |
| 4 | 输入无效：参数错误或匹配有歧义 |
| 5 | 内部错误：发生了意外故障，或容器运行时未及时响应 |
| 6 | 原因未知：找到了进程，但无法追溯是什么启动了它（其警告会说明原因）。Windows 上不使用此退出码，因为这种情况在 Windows 上很常见 |

有多个目标时，以最严重的结果为准。“原因未知”的严重程度高于警告，但低于所有失败情况（2 到 5）。

`witr all` 只要运行了就以 `0` 退出，因为几乎每台机器上都有带警告的进程。当其名称、`--pid`、`--port`、`--file` 或 `--container` 没有匹配到任何进程时，它以 `2` 退出（如果进程可能对你不可见，则为 `3`）；输入错误时以 `4` 退出；无法读取进程列表时以 `5`（或 `3`）退出。使用 `--json` 时，stdout 始终是快照文档，原因写在 `Errors` 中。

#### 用法示例：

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

### 8.2 标准报告的各个部分

#### 目标（Target）

用户查询的对象。

#### 进程（Process）

可执行文件、PID、用户、命令、启动时间和重启次数（来自 systemd 或容器运行时，并附带容器的重启策略）；对于容器中的进程，还包括其所在的容器、镜像、已发布端口和 Compose 项目。在 Windows 上，如果完整性级别不是常规的 Medium，用户字段会显示该级别（管理员显示为 `(elevated)`）；在 Linux 上，受限进程会多出一行 `Security`，显示其 AppArmor 配置文件或 SELinux 上下文。

时间使用本地时区；可通过 `TZ` 指定其他时区（如 `Europe/Berlin`，或 `UTC+3` 这样的 POSIX 规则），Windows 除外。

#### 存在原因（Why It Exists）

一条因果祖先链，展示该进程是如何产生的。
这正是 witr 的核心价值所在。

如果启动它的进程已经退出，链条会用 `? (original parent exited)` 标出断点，而不是将其归于收养它的进程。

#### 来源（Source）

负责启动或监管该进程的主要系统（尽力而为）。

示例：

- systemd 单元，由定时器触发的服务还会附带调度信息（Linux）
- launchd 服务，附带调度/触发详情（macOS）
- SSH 会话（含远程 IP 和终端）
- docker 容器
- 进程管理器（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron 任务
- 交互式 shell（可检测 tmux/screen 会话）
- Snap/Flatpak 沙盒（Linux）

cron 任务，或由进程管理器保持运行的程序，会归于 cron 或该进程管理器；描述中会说明是什么在运行这个管理器（例如 `which systemd runs as cron.service`）。

**Logs** 行会说明在哪里查看该来源的日志：systemd 为 `journalctl`，容器为运行时的 `logs` 命令，launchd 任务为其输出文件或统一日志，Windows 服务为事件查看器，rc.d 为 `/var/log/messages`，此外还有 cron 的日志、`pm2 logs <app>` 或 `supervisorctl tail <program>`。

只会选出**一个主要来源**。如果原始父进程已经退出，而进程自身的信息（其容器、服务单元、会话或 launchd 任务）也无法解释它，来源会是 `unknown`，而不是凭猜测给出；如果来源是 init，则保持为 `init`，并注明 init 只是收养了它。

#### 上下文（尽力而为）

- 工作目录
- Git 仓库名称和分支
- 套接字：先列出监听套接字，每个都附带它已接受的连接数，然后是其他套接字；连接显示为 `local → remote`
- 公网绑定与私有绑定

#### 警告（Warnings）

非阻断性的观察结果：

- 进程是僵尸进程（defunct）或已停止（T 状态；在 Windows 上为已挂起）
- 进程 CPU 占用高（累计 CPU 时间超过 2 小时）或内存占用高（RSS 超过 1GB）
- 进程在公网接口上监听（0.0.0.0 或 ::）
- 进程以 root 身份运行
- 非 root 进程拥有危险的 Linux capability（CAP_SYS_ADMIN、CAP_SYS_PTRACE 等）
- 服务或容器已重启超过 5 次
- 未检测到已知的进程管理器或服务管理器
- 原始父进程已退出，因此无法追溯是什么启动了该进程（显示此条，取代上一条）
- 进程已运行超过 90 天
- 进程在可疑的工作目录中运行（`/tmp` 或 `/var/tmp`；对于不是由服务管理器启动的进程，还包括 `/`）
- 进程运行的可执行文件位于临时目录（`/tmp`、`/var/tmp` 或 `/dev/shm`）
- 容器未配置健康检查
- 服务名与进程名不一致（不适用于 Windows 服务，因为其名称并非程序名）
- 进程运行的是已被删除的二进制文件
- 库注入迹象（Linux 和 FreeBSD 上的 `LD_PRELOAD`，macOS 上的 `DYLD_*`）

---

### 8.3 JSON 输出

`--json` 面向脚本和工具，其输出是一份契约：

- **稳定的部分**：字段名、字段含义及其类型。新版本可能会增加字段，因此请忽略你不认识的字段。
- **不属于契约的部分**：字段顺序、空白，以及人类可读文本的措辞（`Error`、`Note`、`Description` 和警告消息）。请依据字段和退出码进行匹配，而不是依据句子。
- **空值**可能是 `null`、空列表，或者直接省略。
- **破坏性变更**（重命名、删除字段或更改字段类型）只会出现在发布说明中明确指出这些变更的版本里。有测试固定了每种结构的每个字段，因此意外的重命名会导致构建失败。

| 命令 | 输出 |
|---------|--------|
| `witr <target> --json` | 完整报告：`Target`、`Process`、`Ancestry`、`Source`、`Warnings` 等。不包含环境变量：如需环境变量，请使用 `--env --json` |
| `--short --json` | 从链条顶端到该进程的 `{PID, Command}` 列表；当启动它的进程已退出时，会带有 `PPID` 和 `ParentExited`；该进程自身的条目还会注明它所对应的 `Target` |
| `--tree --json` | `{Target, Ancestry, Children}`，其中每一项都是同样条目的列表 |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| 进程不可见的容器 | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`；此时 `Target` 是文本标签（`container <name>` 或 `port <n>`），而不是 `{Type, Value}` |
| 查找失败 | `{Target, Error}`，目标有歧义时还会附带 `Matches` |
| 多个目标 | 由上述结果组成的列表，每个目标一项，按给定顺序排列 |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`。`Processes` 中每个进程一项，按 PID 排序，结构与所用模式一致（`--short`、`--tree`、`--warnings` 和 `--env` 的结构不含 `Target`；完整报告的 `Target` 为 PID）。`Total` 统计过滤前的全部进程数；`Errors` 列出无法读取的进程（`{PID, Command, Error}`）、没有找到任何结果的目标（`{Target, Error}`），或者运行无法开始的原因；`Notes` 说明结果可能因权限不足而遗漏的内容 |
| `witr all --summary --json` | 同上，但用 `Sources` 代替 `Processes`：每个来源一个 `{Type, Name, Count, PIDs, WarningPIDs, Commands}` |
| `witr all --summary --tree --json` | 同上，但用 `Tree` 代替 `Processes`：嵌套的 `{PID, Command, Source, Warnings, Children}`；父进程已退出时带有 `PPID` 和 `ParentExited`；仅为连接匹配进程而显示的祖先进程上带有 `Context` |

---

## 9. 平台支持

- **Linux**（x86_64、arm64、loong64）：完整功能支持（`/proc`）。
- **macOS**（x86_64、arm64）：使用 `ps`、`lsof`、`netstat`、`sysctl`、`launchctl`。
- **Windows**（x86_64、arm64）：原生 Win32 API（ToolHelp32、PSAPI、Service Control Manager）。不依赖 PowerShell 或 WMI。
- **FreeBSD**（x86_64、arm64）：读取内核的进程表（`kern.proc.*`、`kern.lockf`），并使用 `ps`、`sockstat`、`netstat`、`jls`、`service`。

---

### 9.1 功能兼容性矩阵

| 功能 | Linux | macOS | Windows | FreeBSD | 说明 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **进程选择** |
| 按名称 | ✅ | ✅ | ✅ | ✅ | |
| 按 PID | ✅ | ✅ | ✅ | ✅ | |
| 按端口 | ✅ | ✅ | ✅ | ✅ | |
| 按文件 | ✅ | ✅ | ✅ | ✅ | |
| 按容器 | ✅ | ✅ | ✅ | ✅ | 需要运行时的 CLI 位于 PATH 中。 |
| 多个/混合输入 | ✅ | ✅ | ✅ | ✅ | |
| 精确匹配 | ✅ | ✅ | ✅ | ✅ | |
| 完整命令行 | ✅ | ✅ | ✅ | ✅ | |
| 进程启动时间 | ✅ | ✅ | ✅ | ✅ | |
| 工作目录 | ✅ | ✅ | ✅ | ✅ | |
| 环境变量 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 会对其自带程序（`/bin/zsh`）的环境变量保密；Windows 即使对管理员也会隐藏受保护进程的环境变量。 |
| **网络** |
| 监听端口 | ✅ | ✅ | ✅ | ✅ | |
| 连接（远端） | ✅ | ✅ | ✅ | ✅ | |
| 绑定地址 | ✅ | ✅ | ✅ | ✅ | |
| 端口 → PID 解析 | ✅ | ✅ | ✅ | ✅ | |
| 端口 → 容器回退 | ✅ | ✅ | ✅ | ✅ | 对于被 PID 1 占用（套接字激活）、被容器端口转发程序（`docker-proxy`、Docker Desktop、Podman、RootlessKit）占用或没有进程占用的端口，会追溯到其背后的服务或容器。 |
| **服务检测** |
| 服务管理器 | ✅ | ✅ | ✅ | ✅ | Linux：systemd，macOS：launchd，Windows：Services，FreeBSD：rc.d |
| 服务描述 | ✅ | ✅ | ✅ | ✅ | Linux：`Description`，macOS：`Comment`，Windows：`Display Name`，FreeBSD：`rc` 头部 |
| 配置来源 | ✅ | ✅ | ✅ | ✅ | Linux：Unit 文件，macOS：Plist，Windows：注册表项，FreeBSD：rc 脚本 |
| 日志位置 | ✅ | ✅ | ✅ | ✅ | Linux：journalctl，macOS：launchd 输出文件或统一日志，Windows：事件查看器，FreeBSD：`/var/log/messages`；容器和 PM2 在所有平台上均支持。 |
| 进程管理器 | ✅ | ✅ | ✅ | ✅ | |
| 容器 | ✅ | ✅ | ✅ | ✅ | Docker（含 Compose）、Podman、nerdctl、Kubernetes（crictl）、containerd；macOS 和 Linux 上的 Colima；Linux 上的 Incus、LXC 和 LXD；FreeBSD 上的 jail；macOS 上 Apple 的 `container`。 |
| SSH 会话检测 | ✅ | ✅ | ✅ | ✅ | 检测远程 IP 和终端。 |
| tmux/screen 检测 | ✅ | ✅ | ❌ | ✅ | 在来源中显示会话名称。 |
| 调度检测 | ✅ | ✅ | ❌ | ❌ | Linux：systemd 定时器，macOS：launchd 间隔/日历。 |
| 重启次数 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux 上的 systemd 服务；以及任何运行 Docker、Podman、nerdctl 或 Kubernetes 的平台上的容器。在 FreeBSD 上，仅限通过 `--container` 查询的 root 用户的 Podman 容器。 |
| 已退出父进程检测 | ✅ | ✅ | ⚠️ | ✅ | Windows 会标出断点但不发出警告，因为其启动程序通常都会退出。 |
| Snap/Flatpak 检测 | ✅ | ❌ | ❌ | ❌ | |
| **健康与诊断** |
| CPU 使用率检测 | ✅ | ✅ | ✅ | ✅ | |
| 内存使用检测 | ✅ | ✅ | ✅ | ✅ | |
| 健康状态检测 | ✅ | ✅ | ✅ | ✅ | |
| 打开的文件/句柄 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 和 Windows：仅计数。 |
| 文件锁 | ✅ | ✅ | ❌ | ✅ | macOS：没有“完全磁盘访问权限”时，不会检查隐私保护文件夹（桌面、文稿、下载、iCloud）中、其他卷上或网络文件系统上的文件，并会有提示说明其数量。FreeBSD：13.2 及更高版本。 |
| 已删除二进制文件检测 | ✅ | ✅ | ✅ | ✅ | 可执行文件缺失时发出警告。 |
| Capability 警告 | ✅ | ❌ | ❌ | ❌ | 对非 root 进程拥有的危险 capability 发出警告。 |
| 安全上下文 | ✅ | ❌ | ✅ | ❌ | Linux：AppArmor 配置文件或 SELinux 上下文；Windows：完整性级别（elevated、system、low）。 |
| **上下文** |
| Git 仓库/分支检测 | ✅ | ✅ | ✅ | ✅ | |
| **交互模式（TUI）** |
| Processes 标签页 | ✅ | ✅ | ✅ | ✅ | |
| Ports 标签页 | ✅ | ✅ | ✅ | ✅ | |
| Containers 标签页 | ✅ | ✅ | ✅ | ✅ | |
| Locks 标签页 | ✅ | ✅ | ❌ | ✅ | 切换键（`a`）可显示所有打开的文件。 |
| 进程详情 | ✅ | ✅ | ✅ | ✅ | |
| 进程操作 | ✅ | ✅ | ✅ | ✅ | Windows：Terminate 与 Kill 效果相同；Renice 设置的是优先级类别。 |

**图例**：✅ 完全支持 | ⚠️ 部分支持/有限支持 | ❌ 不可用

---

### 9.2 权限说明

#### Linux/FreeBSD

witr 会检查系统目录，这可能需要更高的权限。

如果没有看到预期的信息，请尝试使用 sudo 运行 witr：

```bash
sudo witr [your arguments]
```

在 Linux 上不以 root 运行时，对于被其他用户进程占用的端口，witr 会显示它属于哪个用户，但不显示具体进程；对于不属于你的文件，如果你能看到的进程都没有打开它，witr 会提示它可能被其他用户的进程占用（退出码 `3`）。FreeBSD 无需 root 即可显示所有用户的套接字，除非 `security.bsd.see_other_uids` 或 `see_other_gids` 为 0，或者有 jail 运行时 `see_jail_proc` 为 0：此时 witr 会说明它看不到哪些套接字，并以 `2` 退出（可用 sudo 确认）。以 root 运行时，没有任何进程占用的端口会报告为未找到（退出码 `2`）：在 WSL 上，这通常是另一个发行版中的进程，因为所有发行版共享同一个网络。Rootless 模式的 Podman 和 nerdctl 容器属于运行它们的用户：在 `sudo` 下，witr 除了查询 root 的运行时，还会查询该用户的运行时；以 root 身份直接运行（不通过 `sudo`）时，则会查询所有正在运行 rootless 容器的用户的运行时。在 FreeBSD 上，由于 Podman 没有 rootless 模式，witr 只以 root 身份运行 Podman。

在容器中，root 通常不具备 `CAP_SYS_PTRACE`，因此 Linux 会像对待其他任何用户一样，对它隐藏其他用户进程的详细信息；此时 witr 会提示缺少该 capability，而不是建议使用 sudo（退出码 `3`）。使用 `--cap-add SYS_PTRACE` 启动容器，即可让 witr 看到所有进程。

#### macOS

某些操作可能需要更高的权限：

```bash
sudo witr [your arguments]
```

注意：由于 macOS 的系统完整性保护（SIP），即使使用 sudo，也可能无法访问某些系统进程的详细信息。

不以 root 运行时，witr 会自行读取 macOS 的套接字表，因此能看到所有用户的监听套接字。但在以下情况下，macOS 27 会对 witr 隐藏这些信息：witr 仅经过 ad-hoc 签名或自签名（通过 `go install` 或 `go build` 得到的副本，或经过重新签名的副本）；witr 在 ad-hoc 签名的程序（例如由 Homebrew 构建的 tmux）下运行；或者在 Rosetta 下运行 Intel 版本（请改用 arm64 版本）。此时 witr 会提示其他用户的套接字已被隐藏（退出码 `3`）。macOS 还会对其自带程序（例如 `/bin/zsh`）的环境变量保密，`--env` 会对此加以说明。

#### 以 root 身份运行 witr（Linux、macOS、FreeBSD）

以 root 身份运行时，witr 只会以 root 身份运行位于仅 root 可修改的目录中的辅助程序（例如 `docker`、`crictl` 或 `tmux`），而跳过 Homebrew 目录或你的主目录中的副本。如果没有这样的副本，它会以执行 `sudo` 的用户身份运行这些程序（如果没有通过 `sudo`，则完全不运行）。在 Mac 上，这意味着在 `sudo` 下，Docker Desktop 的 `docker` 会以你的身份运行，而你的容器正是在你的用户下运行的。

除非你愿意把 root 权限托付给对方，否则不要允许任何人免密码通过 `sudo` 运行 witr：它的交互模式可以停止或暂停任意进程。

#### Windows

要查看其他用户进程和系统服务的详细信息，请以**管理员**身份运行终端。

```powershell
# 在管理员 PowerShell 中运行
.\witr.exe [your arguments]
```

Windows 不会报告 UDP 套接字是否已连接，因此端口号为 49152 及以上（Windows 分配给客户端的端口范围）的 UDP 套接字不会被视为在监听（不会产生公网接口警告，也不会被 `witr all --listening` 匹配）。

---

## 10. 赞助者

特别感谢所有支持 **witr** 的朋友 ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
