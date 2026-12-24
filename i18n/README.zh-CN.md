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
*在引导式教程或自由模式沙盒中排查一台模拟的 Linux 主机，无需安装。*<br>
*或者在[**浏览器标签页中的真实 Linux 机器**](https://pranshuparmar.github.io/tabserver/?machine=witr)上运行真实的 witr。*

<a href="https://pranshuparmar.github.io/witr/?lang=zh-CN"><img width="1232" alt="witr 的交互式 TUI；witr all --listening --summary --tree 显示是什么启动了每个正在监听的进程；witr --port 5000 --short 将一个端口经由 PM2 追溯到 node；以及一个使用 setup-witr 的 GitHub Actions 工作流" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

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

系统上运行的任何东西，背后总有原因。这个原因往往是间接的，或者分散在进程管理器、容器、服务和 shell 之中。

现有工具（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）告诉你*什么*在运行，却要你综合它们的输出，自己弄清*为什么*。

**witr** 让这个原因一目了然。端口、服务、容器和文件最终都对应到一个 **PID**，而 witr 会回答：

1. 什么在运行？
2. 是什么启动了它？
3. 是什么在管理它？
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

witr 只做读取，也没有任何遥测。只有当你在交互视图中要求时，它才会停止或更改进程。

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
- 检测你的 CPU 架构（`amd64` 或 `arm64`；Linux 上还有 `loong64`、对应 32 位 x86 的 `386`，以及对应 32 位 ARM（包括 ARMv7）的 `armv6`）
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


从 witr 自己的 apt 仓库安装 **witr**，每个新版本一发布即可获取（Debian 11、Ubuntu 20.04 及更高版本，以及衍生发行版；支持 amd64、arm64、loong64、i386 和 armhf）：

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

之后运行 `sudo apt upgrade` 就能让它保持最新。该仓库是 witr 的 GitHub Releases 的一部分，只包含最新版本。apt 会根据该版本经过签名的软件包列表校验每次下载。

Debian 和 Ubuntu 也自行打包了 **witr**（Ubuntu 26.04+、Debian testing 和 sid），Kali Linux、Devuan、Raspbian 等衍生发行版也是如此。发行版的每个版本都会停留在其发布时所带的 witr 版本，因此这个软件包可能会落后好几个版本：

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

**witr** 为主流 Linux 发行版提供原生软件包：[GitHub Releases 页面](https://github.com/pranshuparmar/witr/releases/latest)上提供适用于 amd64、arm64、loong64、32 位 x86（`386`）和 32 位 ARM（`armv6`，也可在 ARMv7 上运行）的 `.deb`、`.rpm` 和 `.apk` 文件。文件名中带有版本号，因此下面的命令会先在该版本的 `SHA256SUMS` 中查找最新的文件名，再据此校验下载的文件：

```bash
FORMAT=deb   # deb、rpm 或 apk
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

在 32 位 ARM 和 x86 上：

- 32 位系统可以运行在 64 位内核上，较新型号上的 32 位 Raspberry Pi OS 就是如此。此时 `uname -m` 给出的是内核的架构，因此请自行设置 `ARCH="armv6"` 或 `ARCH="386"`。
- Alpine 只接受为其确切架构制作的软件包，因此它的 ARMv7 版会拒绝 `armv6` 软件包。在该系统上请使用安装脚本。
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
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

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

如果你在自己的产品中附带 witr，请一并附带同一版本的 `witr-licenses.txt`：其中包含 witr 及其所有内置组件的许可证文本。软件包和 Windows zip 文件中已包含该文件。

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
# 若要永久生效：
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

如果之后新打开的窗口提示禁止运行脚本，请用 `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser` 允许运行你自己的配置文件。
</details>

<details>
<summary><strong>卸载</strong></summary>
<br>

如果你是通过包管理器（Homebrew、Conda 等）安装的，请使用相应的卸载命令（例如 `brew uninstall witr`）。如果使用的是 witr 的 apt 仓库，还要删除它的两个文件：

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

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

AI 编程智能体（Claude Code、Codex、Cursor 等）经常遇到端口被占用、开发服务器残留、容器状况不明等问题，往往要串联 `lsof`、`ps`、`netstat` 和 `docker ps` 才能弄清楚。witr 用一条命令就能给出答案：

- **`--json`** 会输出完整报告，查找失败时则输出 `{Target, Error}`。`witr all --json` 会对所有进程做同样的事，也可以只针对匹配某个名称或过滤条件的进程。见 [8.3 JSON 输出](#83-json-输出)。
- **退出码**无需解析任何文本就能说明发生了什么。退出码 `1` 表示找到了进程且存在警告，并不代表 witr 运行失败。见 [8.1 退出码](#81-退出码)。
- **面向智能体的文档**：[llms.txt](../llms.txt) 列出了每个页面的纯 Markdown 版本，[witr 详解](../docs/reference.md)则包含确切的规则、每种 JSON 结构，以及每个系统会隐藏什么。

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

CI 任务经常因为一些 witr 用一条命令就能解释的原因而失败，例如某个端口仍被之前步骤的服务器占用，或者自托管 runner 上的进程不断堆积。

[setup-witr](https://github.com/pranshuparmar/setup-witr) 会在 Linux、macOS 和 Windows runner 上安装并验证 witr。例如，在某个步骤失败时解释被占用的端口：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可以防止 witr 自身的退出码导致该步骤失败（见 [8.1 退出码](#81-退出码)）。

在自托管 runner 上，`witr all` 会列出某个任务遗留下来、仍在运行的东西，以及是什么启动了每个进程。它只要运行就会以 0 退出，因此不需要 `|| true`：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[setup-witr 的 README](https://github.com/pranshuparmar/setup-witr#recipes) 中还有更多用法示例，例如将所有进程的快照随任务结果一起保存。

---

## 5. 交互模式（TUI）

不带参数运行 `witr`，或者使用 `-i`，会打开一个实时终端仪表盘。加上目标即可直接定位到它：`witr -i nginx`、`witr -i --port 5432`、`witr -i --container web` 或 `witr -i --file <path>`。

- **Processes**：所有进程，可排序、可搜索，旁边显示当前高亮进程的来源和祖先链。
- **Ports**：监听中的端口以及占用它们的进程；按 `a` 可显示所有套接字。
- **Containers**：将 witr 找到的所有运行时中正在运行的容器汇总到一个列表中。
- **Locks**：整个系统的文件锁；按 `a` 可加入所有打开的文件。Windows 上不提供。
- **详情**：按 Enter 打开完整报告，其中包括子进程、打开的文件和环境变量。
- **操作**：强制结束（kill）、终止（terminate）、挂断（hang up）、中断（interrupt）、暂停、恢复进程或调整其优先级（renice），执行前会有确认提示，并指明目标进程。witr 不会对自身执行操作，也不会对运行它的 shell 和终端执行操作。Windows 上没有挂断和中断。

每个标签页每 3 秒自动刷新一次，机器太忙而跟不上时会降低刷新频率。颜色会跟随终端的浅色或深色背景。

### 按键

| 位置 | 按键 |
|-------|------|
| 任意位置 | `1`–`4` 切换标签页（Windows 上为 `1`–`3`）；`/` 在当前标签页中搜索，找出包含所输入的每个词的行，顺序不限（`python 8000`）；`q` 或 Esc 返回或退出；Ctrl+C 任何时候都能退出 |
| 列表 | ↑/↓ 或 `j`/`k` 移动；Enter 打开所选行；Tab、←/→ 或 `h`/`l` 在列表和侧边面板之间切换；`a` 打开操作菜单（Processes）、显示所有套接字（Ports）或所有打开的文件（Locks） |
| 排序（再按一次反向排序） | Processes：`p` PID、`n` 名称、`u` 用户、`c` CPU、`m` 内存、`t` 启动时间 · Ports：`p` 端口、`t` 协议、`n` 地址、`s` 状态 · Containers：`i` ID、`n` 名称、`r` 运行时、`g` 镜像、`s` 状态 · Locks：`p` PID、`n` 进程、`t` 类型、`m` 模式、`f` 路径 |
| 进程详情 | ↑/↓ 滚动；Tab、←/→ 或 `h`/`l` 在报告和环境变量之间切换；`a` 打开操作菜单 |
| 操作（按 `a` 之后） | `k` 强制结束（kill）、`t` 终止（terminate）、`h` 挂断（SIGHUP）、`i` 中断（SIGINT，与 Ctrl+C 相同）、`p` 暂停、`r` 恢复、`n` 调整优先级（renice）；然后按 `y` 确认，按 `n` 或 Esc 取消。调整优先级时会改为要求输入 nice 值（−20 到 19） |

也可以使用鼠标：单击选中，双击打开，单击列标题进行排序。

---

## 6. 输出示例

> 💡 更喜欢边做边学？这些示例来自[交互式浏览器教程](https://pranshuparmar.github.io/witr/?lang=zh-CN)中的模拟主机，你可以在那里亲自运行它们。想用真实的 witr，可以试试[浏览器标签页中的真实 Linux 机器](https://pranshuparmar.github.io/tabserver/?machine=witr)。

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
Description : Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

树中包含目标的直接子进程（最多 10 个）。

---

### 6.4 多个匹配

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

只有当匹配到的是各自独立的程序时，witr 才会让你选择。如果是其中一个启动了其他几个，就像服务器启动它的工作进程那样，witr 会解释这一个，并列出其余的：

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` 和 `--file` 也是如此。`witr all nginx` 会逐一解释每个进程。

名称按子串匹配，因此 `ssh` 也会找到所有 `sshd`；`witr ssh -x` 只匹配完整名称。确切的规则见[查找进程](../docs/reference.md#finding-a-process)。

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

Notes       : running as root
```

`--file` 用于查找打开了某个文件的进程：可以是锁文件、日志、正在运行的程序（“Text file busy”说的就是这种情况），或 Unix 套接字背后的服务器。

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

Notes       : running as root, no container healthcheck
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

目标标志可以重复使用、混合使用，并且所有输出模式都支持多个目标。某个目标失败时，会在它自己的分段中显示错误。

---

### 6.8 警告、详细输出与 JSON

如果有备注（Notes）和警告（Warnings），它们会出现在标准报告的末尾。备注是值得了解、但对许多进程来说很正常的事实，例如以 root 身份运行（见 6.6）。警告则是出现问题的迹象，会使 witr 以 `1` 退出。`--warnings` 只显示这两部分：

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

这里 Node.js 在 PM2 持续运行期间更新了，因此 PM2 运行的仍是旧的副本。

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
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

脚本可以依赖哪些内容，见 [8.3 JSON 输出](#83-json-输出)。
</details>

---

### 6.9 所有进程（`witr all`）

`witr all` 会在某一时刻解释所有正在运行的进程，也可以只解释匹配某个名称或过滤条件的进程。`--summary` 让你一眼看清整台机器，进程按“是什么启动了它”分组：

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
<summary><strong><code>--summary --tree</code></strong>：将所有进程绘制成一棵树，并标注是什么启动了它们</summary>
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

不加 `--summary` 时，每个进程都有自己的报告，也可以使用 `--short`、`--tree`、`--warnings`（只显示有警告的进程）或 `--env`。一些用法：

```bash
witr all nginx                      # 所有 nginx 进程，而不只是启动其余进程的那一个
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

- **名称**按子串匹配，先匹配进程名，只有当没有进程叫这个名字时才匹配命令行。
- **列表**：`--pid`、`--port` 和 `--container` 也接受逗号分隔的多个值（`--pid 1234,5678`）。`--file` 每个标志只接受一个路径，因为路径中可能包含逗号。
- **不指定目标**时会打开 TUI。但在脚本、管道或 CI 中，或者使用 `--json` 等输出模式时，则会报错（退出码 `4`）。
- **颜色**只在终端中使用。`--no-color` 或 `NO_COLOR` 环境变量可将其关闭。`--force-color` 会在管道中保留颜色，供分页器（`witr nginx --force-color | less -R`）或 [fzf、skim](../docs/reference.md#fzf-and-skim) 的预览使用。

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

- 重复使用同一个过滤条件时，匹配其中任意一个值即可（`--user root --user www-data`）；不同的过滤条件必须全部匹配。
- 空值（例如 `PID` 未设置时的 `--pid "$PID"`）会报错，绝不会变成一个悄悄匹配所有进程的过滤条件。
- `--container` 要求容器的进程运行在本机上（Linux、FreeBSD）。对于运行在虚拟机中的容器（Docker Desktop、macOS、Windows），请使用 `witr --container <name>`。
- witr 自身和内核线程不会被列出。无法读取的进程会列在最后。

---

## 8. 输出行为

### 8.1 退出码

| 退出码 | 含义 |
|------|---------|
| 0 | 正常：找到进程，没有警告（可能有备注） |
| 1 | 警告：找到进程，但有一条或多条警告 |
| 2 | 未找到：没有匹配的进程、服务或容器，或者没有你可以查看的（此时消息会说明这一点） |
| 3 | 权限被拒绝：权限不足，或容器运行时拒绝了你的访问（请用 sudo 重试；见 [9.2](#92-权限说明)） |
| 4 | 输入无效：参数错误，或匹配到多个各自独立的程序 |
| 5 | 内部错误：发生了意外故障，或容器运行时未及时响应 |
| 6 | 原因未知：找到了进程，但无法追溯是什么启动了它（其警告会说明原因） |

有多个目标时，以最严重的结果为准。“原因未知”的严重程度高于警告，但低于所有失败情况（2 到 5）。

`witr all` 只要运行了就以 `0` 退出，无论是否有警告。当其名称、`--pid`、`--port`、`--file` 或 `--container` 没有匹配到任何结果时，它以 `2` 退出（如果你查询的对象可能对你不可见，则为 `3`）；输入错误时以 `4` 退出；无法读取进程列表时以 `5` 或 `3` 退出。

---

### 8.2 标准报告的各个部分

| 部分 | 显示内容 |
|---------|---------------|
| **进程（Process）** | 名称、PID、用户、命令、启动时间和健康状态（`zombie`、`stopped`、`high-cpu`、`high-mem`）。适用时还包括：重启次数及重启策略，容器及其镜像、端口和 Compose 项目，以及进程受到怎样的限制（AppArmor、SELinux、App Sandbox、elevated 等） |
| **存在原因（Why It Exists）** | 一步步启动该进程的进程链。`? (original parent exited)` 标出链条缺失的一环，而不是将其归于收养该进程的进程 |
| **来源（Source）** | 是什么启动或管理该进程，以及其单元文件、调度和重启设置（如果有） |
| **日志（Logs）** | 在哪里查看它的日志：其输出写入的文件，或用来显示日志的命令，例如 `journalctl -u nginx.service` |
| **上下文** | 工作目录、Git 仓库和分支，以及套接字：先列出监听套接字，然后是连接，显示为 `local → remote` |
| **备注（Notes）** | 对许多进程来说都很正常的事实 |
| **警告（Warnings）** | 出现问题的迹象 |

#### 来源（Source）

witr 会给出一个主要来源：

- systemd 单元、launchd 任务、Windows 服务或 FreeBSD rc.d 服务
- 容器（Docker、Podman、Kubernetes 等），或 Snap/Flatpak 沙盒（Linux）
- 进程管理器（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron 任务
- SSH 会话，附带远程 IP 和终端
- 交互式 shell，附带其 tmux 或 screen 会话
- `unknown`，即启动它的进程已退出，且没有其他信息能够解释它

重启设置（systemd 的 `Restart=`、launchd 的 KeepAlive、Windows 服务的恢复操作、容器的重启策略）按存储的原样显示，并不保证被杀掉的进程会重新启动。

#### 警告（Warnings）

出现其中任何一项，witr 都会以 `1` 退出（如果无法追溯是什么启动了该进程，则为 `6`）：

- 僵尸进程（defunct）或已停止的进程
- 服务或容器已重启超过 5 次
- 没有已知的进程管理器或服务管理器
- 原始父进程已退出
- 可执行文件位于临时目录，或在进程启动后已被删除
- 设置了 `LD_PRELOAD`（Linux、FreeBSD）或 `DYLD_*`（macOS），它们可以注入库

#### 备注（Notes）

它们不会改变退出码：

- 以 root 身份运行，或拥有高权限 capability（Linux）
- 在所有网络接口上监听
- 不寻常的工作目录（`/tmp`、`/var/tmp`，或没有服务管理器时的 `/`）
- 累计使用的 CPU 时间超过 2 小时、占用的内存超过 1 GB，或已运行超过 90 天
- 所在容器未配置健康检查
- 已挂起（Windows）

[阅读报告](../docs/reference.md#reading-the-report)详细解释了每个部分。

---

### 8.3 JSON 输出

`--json` 面向脚本和工具，其输出是一份契约：

- **稳定的部分**：字段名、字段含义及其类型。新版本可能会增加字段，因此请忽略你不认识的字段。
- **不属于契约的部分**：字段顺序、空白，以及消息的措辞（`Error`、`Note`、`Notes`、`Description` 和警告）。请依据字段和退出码进行匹配，而不是依据句子。
- **空值**可能是 `null`、空列表，或者直接省略。被省略的数字表示 witr 无法读取它，或者系统没有提供；0 就是真正的 0。
- **破坏性变更**只会出现在发布说明中明确指出这些变更的版本里。

| 命令 | 输出 |
|---------|--------|
| `witr <target> --json` | 完整报告：`Target`、`Process`、`Ancestry`、`Source`、`Warnings`、`Notes` 等。不包含环境变量：如需环境变量，请使用 `--env --json` |
| `--short`、`--tree`、`--warnings` 或 `--env` 加上 `--json` | 只包含报告中的相应部分 |
| 查找失败 | `{Target, Error}`，匹配到多个程序时还会附带 `Matches` |
| 多个目标 | 一个列表，每个目标一项，按给定顺序排列 |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`；使用 `--summary` 时用 `Sources` 代替 `Processes`，使用 `--summary --tree` 时则用 `Tree` 代替 |

[JSON 结构](../docs/reference.md#json-shapes)完整列出了每一种结构。

---

## 9. 平台支持

- **Linux**：x86_64、arm64、loong64、32 位 x86、32 位 ARM（ARMv6 及更高版本）
- **macOS、Windows、FreeBSD**：x86_64、arm64

### 9.1 功能兼容性矩阵

#### 所有系统均支持

| 功能 | Linux | macOS | Windows | FreeBSD | 说明 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| 按名称、PID、端口、文件或容器查找 | ✅ | ✅ | ✅ | ✅ | 可一次查找多个，任意混合 |
| 一次查看所有进程（`witr all`） | ✅ | ✅ | ✅ | ✅ | |
| 祖先链、已退出的父进程 | ✅ | ✅ | ✅ | ✅ | |
| 命令行、启动时间、工作目录 | ✅ | ✅ | ✅ | ✅ | |
| Git 仓库和分支 | ✅ | ✅ | ✅ | ✅ | |
| 监听端口、连接 | ✅ | ✅ | ✅ | ✅ | |
| 已发布的容器端口 | ✅ | ✅ | ✅ | ✅ | 追溯到端口背后的容器 |
| 服务管理器 | ✅ | ✅ | ✅ | ✅ | systemd、launchd、Windows 服务、rc.d；附带单元文件、plist、注册表项或 rc 脚本 |
| 进程管理器 | ✅ | ✅ | ✅ | ✅ | PM2、supervisord、runit、s6、NSSM 等 |
| 容器 | ✅ | ✅ | ✅ | ✅ | Docker、Podman、nerdctl 和 Kubernetes（crictl），通过它们各自的命令；Linux 和 macOS 上的 Colima；Linux 上的 Incus、LXC 和 LXD；FreeBSD 上的 jail；macOS 上 Apple 的 `container` |
| SSH 会话 | ✅ | ✅ | ✅ | ✅ | |
| CPU、内存、健康状态 | ✅ | ✅ | ✅ | ✅ | |
| 进程受到怎样的限制 | ✅ | ✅ | ✅ | ✅ | AppArmor 或 SELinux；App Sandbox、hardened runtime；完整性级别；Capsicum、MAC 标签 |
| 警告和备注、JSON 输出 | ✅ | ✅ | ✅ | ✅ | |
| Processes、Ports 和 Containers 标签页（TUI） | ✅ | ✅ | ✅ | ✅ | |

#### 因系统而异

| 功能 | Linux | macOS | Windows | FreeBSD | 说明 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| cron 任务 | ✅ | ✅ | ❌ | ✅ | |
| 调度 | ✅ | ✅ | ❌ | ❌ | systemd 定时器、launchd 间隔和日历 |
| 重启设置 | ✅ | ✅ | ✅ | ❌ | systemd 的 `Restart=`、launchd 的 KeepAlive、Windows 的恢复操作。容器的重启策略在所有系统上都会显示 |
| 重启次数 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux 上的 systemd 服务，以及所有系统上的容器。在 FreeBSD 上，仅限通过 `--container` 查询的 root 用户的 Podman 容器 |
| 日志位置 | ✅ | ✅ | ⚠️ | ✅ | Windows：对于服务会指向事件查看器，但不包括进程写入的文件 |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| tmux/screen 会话名称 | ✅ | ✅ | ❌ | ✅ | |
| 环境变量 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 会对其自带程序的环境变量保密，Windows 则对受保护进程的环境变量保密 |
| 高权限 capability | ✅ | ❌ | ❌ | ❌ | |
| 打开的文件（`--verbose`） | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS：数量和前十个文件。Windows 和 FreeBSD：仅数量 |
| 文件锁、Locks 标签页 | ✅ | ✅ | ❌ | ✅ | macOS：某些文件夹需要“完全磁盘访问权限”。FreeBSD：13.2 及更高版本 |
| 进程操作（TUI） | ✅ | ✅ | ⚠️ | ✅ | Windows：终止（terminate）与强制结束（kill）相同，并且没有挂断和中断 |

✅ 完全支持 | ⚠️ 部分支持 | ❌ 不可用

### 9.2 权限说明

witr 无需 root 即可工作，但系统可能会对它隐藏其他用户的进程。如果这影响到答案，witr 会加以说明（通常以 `3` 退出）；用 `sudo` 运行它，或在 Windows 上从**管理员**终端运行，即可看到其余内容：

```bash
sudo witr [your arguments]
```

- **sudo 下出现 `witr: command not found`**：sudo 不会搜索 witr 所在的目录（通常是 `~/go/bin`）。请给出完整路径：`sudo "$(command -v witr)" [your arguments]`。
- **在容器中**，root 通常也看不到其他用户的进程。请使用 `--cap-add SYS_PTRACE` 启动容器。
- **在 macOS 上**，即使使用 sudo，某些系统进程的信息仍然不公开。macOS 27 还会对经过重新签名的 witr 副本，以及在 Homebrew 构建的 tmux 中运行的 witr，隐藏其他用户的套接字。这时 witr 会说明这一点，使用 sudo 即可看到它们。
- **sudo 下的容器**：除了 root 的 Podman 或 nerdctl，witr 也会查询你自己的 rootless Podman 或 nerdctl。

> [!WARNING]
> 除非你愿意把 root 权限托付给对方，否则不要允许任何人免密码通过 `sudo` 运行 witr：它的交互模式可以停止或暂停任意进程。

每个系统会隐藏什么，以及 witr 以 root 身份运行时如何运行辅助程序，见 [witr 能看到什么](../docs/reference.md#what-witr-can-see)。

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
