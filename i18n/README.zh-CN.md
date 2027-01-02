<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · **简体中文** · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>本文是[英文 README](../README.md) 的翻译版本。请以英文版为准，其内容可能比本译文更新。</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### 它为什么在运行？那个又为什么没在运行？

问它一个端口、进程、容器或文件。<br>
witr 会告诉你是什么启动了它、什么在管理它，以及它的日志在哪里。<br>
[`witr all`](#一次看清整台机器) 一次性为所有正在运行的东西回答同样的问题。<br>
如果某个东西没在运行，[`witr down`](#如果它没在运行) 会说明它是怎么结束的，又被什么挡住了。

[![最新版本](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![平台](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#平台)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift 上的 pranshuparmar/witr" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift Go 仓库月榜第一" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025 年 12 月 Show HN 月榜第一" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 它为什么在运行？追溯进程、端口、容器或文件。| Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[安装](#安装) &nbsp;·&nbsp; [能回答哪些问题](#向它提问) &nbsp;·&nbsp; [仪表盘](#仪表盘) &nbsp;·&nbsp; [AI 智能体](#供-ai-智能体使用) &nbsp;·&nbsp; [GitHub Actions](#在-github-actions-中使用) &nbsp;·&nbsp; [速查](#速查)

<a href="https://pranshuparmar.github.io/witr/?lang=zh-CN"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 的报告：进程 node（pid 14233）于 2 天前启动，启动它的因果链是 systemd、PM2、node。它的来源是 pm2，而 pm2 由 systemd 以 pm2-pranshu.service 服务的形式运行。报告还给出了它的日志、工作目录、Git 仓库和连接。">
</picture></a>

**在浏览器中试用**：[引导式教程](https://pranshuparmar.github.io/witr/?lang=zh-CN)，或[一台真实的 Linux 机器](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## 问一次，不必问五次

5000 端口被占用了，你想知道是被什么占用的。通常的过程是这样：

```bash
sudo lsof -i :5000         # node，PID 14233。是哪个 node？
ps aux | grep 14233        # node /srv/expense-manager/index.js。谁启动的？
docker ps                  # 不是容器
systemctl status node      # 也没有叫这个名字的服务
sudo kill 14233            # 没过一会儿它又回来了，PID 也换了
```

`witr --port 5000` 一次就能回答，如上图所示：PM2 启动了它，而 systemd 以 `pm2-pranshu.service` 服务的形式运行 PM2。所以要结束它，该用 `pm2 stop`，而不是 `kill`。在 Linux、macOS、Windows 和 FreeBSD 上，都是同一条命令。

<details>
<summary>图中的报告（文字版）</summary>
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

witr 认识 systemd、launchd、Windows 服务和 rc.d；Docker、Podman、Kubernetes 和其他容器；cron；PM2、supervisord 等进程管理器；SSH 登录、tmux 和普通的 shell。

- **它只做读取**。除非你在[仪表盘](#仪表盘)中要求，否则不会停止或更改任何东西。
- **它不向任何地方发送数据**。没有遥测，自己也不留任何记录：所有答案都来自系统已经掌握的信息。
- **它只有一个文件**。一个没有任何依赖的静态二进制文件，无需 root 即可工作。
- **它不会编造答案**。因果链上缺了一环时，它会如实说明。

想知道它是怎么诞生的？[阅读背后的故事](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

<a id="2-installation"></a><a id="21-quick-install"></a>

## 安装

**Linux、macOS 和 FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

在 FreeBSD 上需要先运行 `pkg install bash curl`，也可以直接用 `pkg install witr` 安装 witr。

**Windows**，在 PowerShell 中

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**，适用于 macOS 和 Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian 和 Ubuntu**：来自 witr 自己的 apt 仓库

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>关于 apt 仓库的更多信息</b>：在 Dockerfile 中使用、支持的版本、更新</summary>
<br>

在 Dockerfile 中，请先运行 `apt-get install -y curl ca-certificates`，再不带 `sudo` 运行上面的命令，最后一条改为 `apt-get install -y witr`。

该仓库支持 Debian 11 和 Ubuntu 20.04 及更高版本，以及它们的衍生发行版，涵盖 witr 所支持的每一种处理器。`sudo apt upgrade` 会让 witr 保持最新。

Debian testing 和 Ubuntu 26.04 自己也收录了 witr（`sudo apt install witr`），但通常是较旧的版本。
</details>

<details>
<summary><b>所有包管理器</b>：Homebrew、AUR、Nix、Winget、Scoop、Chocolatey、Conda、npm、mise 等</summary>
<br>

| | 命令 | 版本 |
|---|---------|---------|
| **Homebrew** · macOS、Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb、rpm、apk** · 任意 Linux | [下载文件](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS、Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS、Linux、Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS、Linux、Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS、Linux、Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · 任意系统 | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay](https://github.com/gentoo-zh/overlay) | [三条命令](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS、Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS、Linux、Windows | 先运行 `aqua g -i pranshuparmar/witr`，再运行 `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

其中大多数由志愿者维护，所以有些会落后一两个版本。[Repology](https://repology.org/project/witr/versions) 会显示各个发行版中的 witr 版本。
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>免安装运行</b>：使用 Nix、Pixi 或 pkgx，或者只下载一个文件</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

如果这些都没有，可以[下载程序本身](../docs/install.md#without-installing)，它只有一个文件，放在哪里就能在哪里运行。用完后删除这个文件即可：witr 不会留下别的东西。
</details>

<a id="with-an-ai-coding-agent"></a>

**使用 AI 编程智能体**（Claude Code、Codex、Cursor 等）：把下面这句话粘贴给它，它就会安装 witr 并学会如何使用。

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

手动安装的步骤、如何检查下载文件的签名、shell 补全以及如何卸载 witr，见[安装 witr](../docs/install.md)。

<a id="6-example-outputs"></a>

## 向它提问

| 你想知道 | 你输入 |
|------------|----------|
| 是什么在使用 8080 端口？ | `witr --port 8080` |
| nginx 为什么在运行？ | `witr nginx` |
| 进程 14233 是什么？ | `witr --pid 14233` |
| 哪个进程占用着这个文件、日志或锁？ | `witr --file /var/lib/dpkg/lock` |
| 这是什么容器，它的 Compose 文件在哪里？ | `witr --container api` |
| 我的服务为什么停了？ | `witr certbot` |
| 有一个 `certbot` 在运行，那失败的那个呢？ | `witr down certbot` |
| 我不在的时候，有什么失败了？ | `witr down` |
| 这台机器上有什么在监听？ | `witr all --listening --summary --tree` |
| 有哪些东西是通过 SSH 启动的？ | `witr all --source ssh` |
| 过去一小时内，`deploy` 启动了什么？ | `witr all --since 1h --user deploy` |
| 哪些进程无法追溯来源？ | `witr all --source unknown` |
| 可以随便看看吗？ | `witr` |

把不同的目标混在一起，就能一次问好几个：`witr nginx --port 5432 --pid 8123`。然后选择你想看多少内容：

| 加上 | 你会得到 |
|-----|---------|
| `--short` | 只有因果链，显示成一行：`systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | 以树状显示的因果链，以及该进程启动的进程 |
| `--verbose` | 完整报告，外加 CPU、内存、I/O、线程、打开的文件、锁和子进程 |
| `--warnings` | 只有它的警告和备注 |
| `--env` | 它的环境变量，其中可能含有密码或令牌 |
| `--json` | JSON 格式的报告，供[脚本](#json)和 AI 智能体使用。加上 `--verbose` 还会包含内存和 I/O |

<a id="610-what-isnt-running-witr-down"></a>

### 如果它没在运行

“它为什么在运行？”的答案，有时是它根本没在运行。这时 witr 会去查它是怎么结束的：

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

再往下是程序自己最后的输出。[退出码](#退出码)为 2，与其他没在运行的情况一样。

如果另有同名的东西在运行，你看到的就是正在运行的那个，外加一行说明失败的那个。`witr down certbot` 只看没在运行的，并完整解释最多十个匹配项，加上 `--verbose` 则解释全部。

不带名称的 `witr down` 会列出自系统启动以来失败、崩溃或被强制终止，并且没有恢复的所有程序：

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr 不会为此保存任何记录。它读取的都是系统里已有的信息：服务管理器及其日志、内核消息、崩溃报告和容器运行时。如果它们都不知道，[witr 也无从知道](../docs/reference.md#when-it-isnt-running)。

<a id="69-every-process-witr-all"></a>

### 一次看清整台机器

`witr all` 会解释每一个进程，或者只解释与某个名称或过滤条件匹配的进程。下面是一台小型 Web 服务器上所有正在监听的进程，以及是什么启动了它们：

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

这里有两处值得留意：Docker 的 API 在所有网络接口上监听（`:2375`），还有人的 SSH 会话仍在 8000 端口上提供某个文件夹的内容。这个视图就是用来发现这些的。如果需要 JSON，`witr all --listening --summary --json` 会给出同样的内容，并附上每个来源的 `Ports`。想保存一份快照供日后比较，就把 `witr all --json` 的输出存下来。

### 如果 witr 不确定

**有多个程序叫这个名字**。witr 会显示每个程序是由什么启动的，让你来选：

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

服务器和它启动的工作进程算作一个：你会看到服务器，以及各个工作进程的 PID。

**没有任何东西叫这个名字**。你会看到自己可能想输入的命令：

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**启动它的进程已经退出**。因果链会显示 `? (original parent exited)`，witr 则会查找仍然留下的线索：登录会话、服务，以及进程自己的环境变量对它从何处启动的说明，例如某个 npm 脚本、AI 智能体或 CI 任务。

名称如何匹配，以及其他所有规则，见 [witr 详解](../docs/reference.md)。

<a id="5-interactive-mode-tui"></a>

## 仪表盘

单独运行 `witr` 就会打开它。加上 `-i` 可以直接定位到某个目标：`witr -i nginx`，或 `witr -i --port 5432`。

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="仪表盘：标签页分别显示进程、端口、容器、锁，以及异常结束后没有恢复的程序；进程列表带有各自的 CPU 和内存用量，旁边是所选进程的来源、祖先链和命令。">
</picture></p>

- **五个标签页**：进程、端口、容器、文件锁（Windows 上没有），以及异常结束后没有恢复的程序。它们会自动刷新。
- 按 **Enter** 打开完整报告，按 **/** 搜索，按 **Tab** 在窗格之间切换，按 **?** 显示当前界面的所有按键。鼠标也能用。
- 按 **a** 可以停止、暂停、恢复进程或调整其优先级（renice），执行前会要求确认，并指明是哪个进程。witr 不会对自己或运行它的 shell 执行操作。

所有按键以及每个标签页的行为，见[交互模式](../docs/reference.md#interactive-mode)。

<a id="3-using-witr-with-ai-coding-agents"></a>

## 供 AI 智能体使用

编程智能体整天都会碰到被占用的端口和残留的开发服务器，只能靠 `lsof`、`ps` 和 `docker ps` 一点点拼出答案。witr 一次调用就能回答，输出的 JSON [每个字段都有说明](#json)，退出码则说明发生了什么。

如果还没有安装 witr，[一句话](#with-an-ai-coding-agent)就能让智能体安装它并阅读它的指南。否则，请从下面选择合适的方式。

<a id="official-agent-skill"></a>

### 技能（Skill）

它会教智能体该用哪条命令、如何解读答案，以及在停止任何东西之前先征得同意：

- Claude Code：先运行 `/plugin marketplace add pranshuparmar/witr`，再运行 `/plugin install witr@witr`
- 其他智能体：将 [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) 复制到该智能体的技能目录
- 任何环境：`witr skill` 会输出与你所装的 witr 相符的指南，无需联网。如需保存：`witr skill > SKILL.md`，在 Windows PowerShell 5.1 中则用 `cmd /c "witr skill > SKILL.md"`

### MCP 服务器

适用于支持 [Model Context Protocol](https://modelcontextprotocol.io) 的应用。用平常的话提问就行：“3000 端口上是什么？”“web1 上的 nginx 为什么停了？”在 Claude Code 中：

```bash
claude mcp add witr -- witr mcp
```

其他应用大多在设置中添加它。下面的第二项会询问另一台机器，走的是你已经在用的 SSH 登录（要用密钥，因为它无法输入密码）：

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

它提供三个工具：`explain`、`list` 和 `down`，都只做读取。它不打开任何端口，绝不显示环境变量，权限与运行该应用的用户相同。不过应用能看到命令行，其中有时含有密码或令牌。[了解更多](../docs/reference.md#mcp-server)。

### 给你的项目加一段说明

<details>
<summary>在 <code>AGENTS.md</code> 或 <code>CLAUDE.md</code> 中写些什么，才能让智能体想到用 witr</summary>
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

[llms.txt](../llms.txt) 列出了 witr 的文档，均为纯 Markdown。

<a id="4-using-witr-in-github-actions"></a>

## 在 GitHub Actions 中使用

[setup-witr](https://github.com/marketplace/actions/setup-witr) 会在 Linux、macOS 和 Windows runner 上安装 witr。当测试因端口已被占用而失败时，日志里就会写明是什么占用了它：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可以防止 witr 自身的[退出码](#退出码)导致该步骤失败。setup-witr 还有[更多用法示例](https://github.com/pranshuparmar/setup-witr#recipes)，例如列出某个任务在自托管 runner 上遗留下来、仍在运行的东西。

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## 速查

### 选项

```text
witr <name>                  最接近的匹配；加 -x, --exact 则只匹配完整名称
  -o, --port <number>        谁在使用这个端口
  -p, --pid <number>         这个进程
  -f, --file <path>          谁占用着这个文件
  -c, --container <name>     这个容器
      --short, --tree, --verbose, --warnings, --env, --json     输出多少内容
  -i, --interactive          打开仪表盘

witr all                     所有进程，或符合你给出的全部过滤条件的进程：
                             名称、--port、--pid、--file、--container、--user、--source、
                             --since 30m（2h、1d）、--listening、--parent <pid>、--warnings
      --summary              按启动它们的来源分组；加 --tree 则显示为一棵树
      --short, --tree, --verbose, --env, --json     输出多少内容

witr down                    异常结束后仍未恢复的程序
witr down <name>             所有叫这个名字但没在运行的
      --since 1d             只包括在这段时间内结束的
      --short, --verbose, --json     输出多少内容

witr skill, witr mcp         供 AI 智能体使用
witr completion <shell>      适用于 bash、zsh、fish 和 powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- 目标可以重复，也可以混用。除 `--file` 外，其他目标还接受列表：`--port 80,443`。
- 只有在终端中才会显示颜色。`--no-color` 或 `NO_COLOR` 会关闭颜色，`--force-color` 则让颜色在管道中也保留，供 `less -R` 或 [fzf](../docs/reference.md#fzf-and-skim) 使用。
- 如果进程与 witr 自己的某个命令同名（`all`、`down`、`skill`、`mcp`、`completion`、`help`），需要在名称前加上 `--`：`witr -- down`。

所有选项见 [CLI 参考](../docs/cli/witr.md)和 `man witr`。

<a id="81-exit-codes"></a>

### 退出码

| 退出码 | 含义 |
|:----:|---------|
| 0 | 找到了，看起来没有问题 |
| 1 | 找到了，但有警告 |
| 2 | 没有找到，或没在运行，即使 witr 能说明它是怎么结束的。如果它可能只是对你隐藏，消息会说明这一点 |
| 3 | 它存在或可能存在，但系统或容器运行时不让你查看，例如被其他用户的进程占用的端口：请用 `sudo` 重试 |
| 4 | 输入无效，或者有多个程序匹配程度相同 |
| 5 | 出现故障，或者容器运行时、网络磁盘或 macOS 的 `lsof` 没有及时响应 |
| 6 | 找到了，但无法追溯是什么启动了它 |

有多个目标时，以最严重的结果为准；6 的严重程度高于 1，但低于 2 到 5。`witr all` 只要运行了就以 0 退出，除非给定的目标没有匹配到任何东西（2；如果它们可能是被隐藏了，则为 3）。只要有异常结束且仍未恢复的程序，`witr down` 就以 1 退出，没有则为 0；如果给定的名称没有任何东西与之对应，则为 2。

<a id="82-standard-output-sections"></a>

### 警告和备注

**警告**是出现问题的迹象。它们会使退出码变为 1；如果无法追溯是什么启动了进程，则为 6：

- 僵尸进程或已停止的进程
- 自动重启超过 5 次
- 背后没有服务管理器或进程管理器
- 启动它的进程已经退出
- 程序在启动后已被删除，或者从临时文件夹运行
- 设置了 `LD_PRELOAD` 或 `DYLD_*`，它们可以注入库

**备注**是值得了解但属于正常的情况：以 root 身份运行、在所有网络接口上监听、容器没有健康检查、已运行超过 90 天，以及[其他几项](../docs/reference.md#warnings-and-notes)。

[阅读报告](../docs/reference.md#reading-the-report)逐行讲解报告的内容。

<a id="83-json-output"></a>

### JSON

`--json` 适用于每种视图。下面是 `witr --port 5000 --json` 的输出，只保留了能回答大多数问题的字段：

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

`Source` 表示是什么在管理该进程，`Ancestry` 则是启动它的因果链，从第一个进程一直到这个进程。

查询没有唯一明确的结果时，输出同样是 JSON：`{Target, Error}`；有多个可选时附上 `Matches`，`Suggestions` 是你可能想找的内容，`NotRunning` 则说明它是怎么结束的，其中每一项都有 `State`（`failed`、`crashed`、`killed`、`stopped`、`exited`、`not started`、`disabled`、`restarting` 或 `ended`）、说明起因的因果链 `Chain`，以及最后的输出 `LastOutput`。[每一种 JSON 结构](../docs/reference.md#json-shapes)都列出了各自的字段。

输出是一份契约：

- **字段的名称、类型和含义不会改变**。新版本只会增加字段，所以请忽略你不认识的字段。除此之外的任何改变都会在发布说明中明确指出。
- **措辞可能会变**。请依据字段和退出码进行匹配，不要依据错误、备注、警告或描述的文字。
- **每份 JSON 文档都会注明自己的 schema**。第一个字段 `$schema` 是一份 [JSON Schema](https://json-schema.org) 的地址，其中说明了每个字段的含义。
- **缺失不等于零**。witr 无法读取的数字会被省略；0 就是真正的 0，只有一个[例外](../docs/reference.md#json-shapes)。空列表写作 `[]` 或被省略，绝不会是 `null`。

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## 平台

**Linux**：x86_64、arm64、loong64、32 位 x86 和 32 位 ARM（ARMv6 及更高版本）。**macOS、Windows 和 FreeBSD**：x86_64 和 arm64。

每种查询方式在四个系统上都可用，因果链、服务管理器和进程管理器、容器、SSH 登录、套接字、Git、警告、JSON 和仪表盘也是如此。其余功能取决于系统提供什么：

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| 为什么没在运行，`witr down` | ✅ | ✅ | ◐ | ◐ | Windows：没有最后的输出。FreeBSD：服务自行退出，或者 root 不通过 `sudo` 停止服务时，不会留下记录 |
| 上一次运行是怎么结束的 | ✅ | ✅ | ✅ | ◐ | FreeBSD：仅限容器 |
| cron 任务 | ✅ | ✅ | – | ✅ | Windows：任务计划程序的任务不会被识别为计划任务 |
| 调度 | ✅ | ✅ | – | – | systemd 定时器、launchd 的间隔和日历 |
| 重启设置 | ✅ | ✅ | ✅ | – | `Restart=`、KeepAlive、恢复操作。容器的重启设置在所有系统上都会显示 |
| 重启次数 | ✅ | ◐ | ◐ | ◐ | Linux：服务和容器。其他系统：容器 |
| 日志位置 | ✅ | ✅ | ◐ | ✅ | Windows：事件查看器，不包括进程写入的文件 |
| 环境变量 | ✅ | ◐ | ◐ | ✅ | macOS 和 Windows 不公开受保护程序的环境变量 |
| 文件锁 | ✅ | ✅ | – | ✅ | FreeBSD：13.2 及更高版本 |
| 打开的文件（`--verbose`） | ✅ | ◐ | ◐ | ◐ | macOS：数量和前十个文件。Windows 和 FreeBSD：数量 |
| 它是由谁的登录启动的，例如使用 `sudo` 时 | ✅ | – | – | ✅ | |
| SSH 登录用的是哪个密钥 | ✅ | ◐ | – | ✅ | 需要 `sudo`；在 macOS 上还需要 `--verbose` |
| tmux 或 screen 会话 | ✅ | ✅ | – | ✅ | |
| Snap、Flatpak、高权限 capability | ✅ | – | – | – | |
| 暂停、调整优先级（renice）和信号 | ✅ | ✅ | ◐ | ✅ | Windows：没有挂断（hang up）和中断（interrupt），Terminate 与 Kill 相同 |

✅ 支持 &nbsp; ◐ 部分支持 &nbsp; – 不支持

容器：所有系统上的 Docker、Podman、nerdctl 和 Kubernetes；Linux 和 macOS 上的 Colima；Linux 上的 Incus、LXC 和 LXD；FreeBSD 上的 jail；macOS 上 Apple 的 `container`。

<a id="92-permissions-note"></a>

### 权限

witr 无需 root 即可工作，但系统可能会对它隐藏其他用户的进程。如果这影响到答案，witr 会加以说明，这时使用 `sudo`（或以管理员身份运行的终端）通常就能看到其余内容。

- **`sudo: witr: command not found`**：sudo 不会在 witr 所在的文件夹中查找。请改用 `sudo "$(command -v witr)"`。
- **在容器内**，即使是 root 也可能看不到其他用户的进程。请使用 `--cap-add SYS_PTRACE` 启动容器。
- **要在 Linux 上查明某个东西为什么没在运行**，需要读取系统的 journal 日志，这需要 `sudo`，或者属于 `adm` 或 `systemd-journal` 组。

每个系统会隐藏什么，见 [witr 能看到什么](../docs/reference.md#what-witr-can-see)。

---

<div align="center">

**现在你知道它为什么在运行了，也知道那个为什么没在运行。**

witr 说错了，或者没能给出答案？请[提交 issue](https://github.com/pranshuparmar/witr/issues/new/choose)。<br>
欢迎在 [Discussions](https://github.com/pranshuparmar/witr/discussions) 中提问和分享想法，也欢迎通过 [pull request](../CONTRIBUTING.md) 贡献代码。

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [安全](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [演练场](https://pranshuparmar.github.io/witr/?lang=zh-CN) &nbsp;·&nbsp; [真实的 Linux 机器](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
