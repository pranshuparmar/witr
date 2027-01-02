<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · **繁體中文** · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>本文為[英文版 README](../README.md) 的翻譯；請以英文版為準，英文版的內容也可能較新。</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### 它為什麼在執行？那個又為什麼沒有在執行？

問它一個連接埠、行程、容器或檔案。<br>
witr 會告訴你是什麼啟動了它、什麼在管理它，以及它的日誌在哪裡。<br>
[`witr all`](#一次看清整台機器) 一次就能為所有執行中的東西回答同樣的問題。<br>
如果某個東西沒有在執行，[`witr down`](#如果它沒有在執行) 會說明它是怎麼結束的，又被什麼擋住了。

[![最新版本](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![平台](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#平台)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift 上的 pranshuparmar/witr" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift Go 儲存庫月度第一名" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025 年 12 月 Show HN 月度第一名" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 它為什麼在執行？追溯行程、連接埠、容器或檔案。| Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[安裝](#安裝) &nbsp;·&nbsp; [能回答哪些問題](#向它提問) &nbsp;·&nbsp; [儀表板](#儀表板) &nbsp;·&nbsp; [AI 代理](#供-ai-代理使用) &nbsp;·&nbsp; [GitHub Actions](#在-github-actions-中使用) &nbsp;·&nbsp; [速查](#速查)

<a href="https://pranshuparmar.github.io/witr/?lang=zh-TW"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 的報告：行程 node（pid 14233）在 2 天前啟動，啟動它的因果鏈是 systemd、PM2、node。它的來源是 pm2，而 pm2 由 systemd 以 pm2-pranshu.service 服務的形式執行。報告也列出了它的日誌、工作目錄、Git 儲存庫與連線。">
</picture></a>

**在瀏覽器中試用**：[引導式教學](https://pranshuparmar.github.io/witr/?lang=zh-TW)，或[一台真正的 Linux 機器](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## 問一次，不必問五次

連接埠 5000 被佔用了，你想知道是被什麼佔用的。過程通常是這樣：

```bash
sudo lsof -i :5000         # node，PID 14233。是哪個 node？
ps aux | grep 14233        # node /srv/expense-manager/index.js。誰啟動的？
docker ps                  # 不是容器
systemctl status node      # 也沒有叫這個名稱的服務
sudo kill 14233            # 過沒多久它又回來了，PID 也換了
```

`witr --port 5000` 一次就能回答，如上圖所示：PM2 啟動了它，而 systemd 以 `pm2-pranshu.service` 服務的形式執行 PM2。所以要結束它，該用的是 `pm2 stop`，而不是 `kill`。在 Linux、macOS、Windows 與 FreeBSD 上，都是同一個指令。

<details>
<summary>圖中的報告（文字版）</summary>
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

witr 認得 systemd、launchd、Windows 服務與 rc.d；Docker、Podman、Kubernetes 及其他容器；cron；PM2、supervisord 等行程管理器；SSH 登入、tmux 與一般的 shell。

- **它只會讀取**。除非你在[儀表板](#儀表板)中要求，否則不會停止或變更任何東西。
- **它不會把資料傳到任何地方**。沒有遙測，自己也不留任何紀錄：所有答案都來自系統已經知道的資訊。
- **它只有一個檔案**。一個沒有任何相依套件的靜態執行檔，不需要 root 也能運作。
- **它不會編造答案**。因果鏈少了一環時，它會如實說明。

好奇它是怎麼誕生的嗎？[閱讀背後的故事](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

<a id="2-installation"></a><a id="21-quick-install"></a>

## 安裝

**Linux、macOS 與 FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

在 FreeBSD 上需要先執行 `pkg install bash curl`，也可以直接用 `pkg install witr` 安裝 witr。

**Windows**，在 PowerShell 中

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**，適用於 macOS 與 Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian 與 Ubuntu**：來自 witr 自己的 apt 套件庫

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>關於 apt 套件庫的更多資訊</b>：在 Dockerfile 中使用、支援的版本、更新</summary>
<br>

在 Dockerfile 中，請先執行 `apt-get install -y curl ca-certificates`，再執行上面的指令（不加 `sudo`），最後一個改為 `apt-get install -y witr`。

這個套件庫支援 Debian 11 與 Ubuntu 20.04 及之後的版本，以及它們的衍生發行版，涵蓋 witr 支援的每一種處理器。`sudo apt upgrade` 會讓 witr 保持在最新版本。

Debian testing 與 Ubuntu 26.04 本身也收錄了 witr（`sudo apt install witr`），但通常是較舊的版本。
</details>

<details>
<summary><b>所有套件管理器</b>：Homebrew、AUR、Nix、Winget、Scoop、Chocolatey、Conda、npm、mise 等</summary>
<br>

| | 指令 | 版本 |
|---|---------|---------|
| **Homebrew** · macOS、Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb、rpm、apk** · 任何 Linux | [下載檔案](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS、Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS、Linux、Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS、Linux、Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS、Linux、Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · 任何系統 | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay](https://github.com/gentoo-zh/overlay) | [三個指令](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS、Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS、Linux、Windows | 先執行 `aqua g -i pranshuparmar/witr`，再執行 `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

這些大多由志工維護，所以有些會落後一兩個版本。[Repology](https://repology.org/project/witr/versions) 會顯示各個發行版中的 witr 版本。
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>免安裝執行</b>：使用 Nix、Pixi 或 pkgx，或只下載一個檔案</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

如果這些都沒有，可以[下載程式本身](../docs/install.md#without-installing)，它只有一個檔案，放在哪裡就能在哪裡執行。用完後刪除這個檔案即可：witr 不會留下其他東西。
</details>

<a id="with-an-ai-coding-agent"></a>

**使用 AI 程式設計代理**（Claude Code、Codex、Cursor 等）：把下面這句話貼給它，它就會安裝 witr 並學會如何使用。

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

手動安裝的步驟、如何檢查下載檔案的簽章、shell 自動補齊，以及如何移除 witr，請見[安裝 witr](../docs/install.md)。

<a id="6-example-outputs"></a>

## 向它提問

| 你想知道 | 你輸入 |
|------------|----------|
| 是什麼在使用連接埠 8080？ | `witr --port 8080` |
| nginx 為什麼在執行？ | `witr nginx` |
| 行程 14233 是什麼？ | `witr --pid 14233` |
| 哪個行程佔用著這個檔案、日誌或鎖？ | `witr --file /var/lib/dpkg/lock` |
| 這是什麼容器？它的 Compose 檔案在哪裡？ | `witr --container api` |
| 我的服務為什麼停了？ | `witr certbot` |
| 有一個 `certbot` 在執行，那失敗的那個呢？ | `witr down certbot` |
| 我不在的時候，有什麼失敗了？ | `witr down` |
| 這台機器上有什麼在監聽？ | `witr all --listening --summary --tree` |
| 有哪些東西是透過 SSH 啟動的？ | `witr all --source ssh` |
| 過去一小時內，`deploy` 啟動了什麼？ | `witr all --since 1h --user deploy` |
| 哪些行程無法追查來源？ | `witr all --source unknown` |
| 可以隨便看看嗎？ | `witr` |

把不同的目標混在一起，就能一次問好幾個：`witr nginx --port 5432 --pid 8123`。接著選擇你想看多少內容：

| 加上 | 你會得到 |
|-----|---------|
| `--short` | 只有因果鏈，顯示成一行：`systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | 以樹狀圖顯示的因果鏈，以及該行程啟動的行程 |
| `--verbose` | 完整報告，再加上 CPU、記憶體、I/O、執行緒、開啟的檔案、鎖與子行程 |
| `--warnings` | 只有它的警告與附註 |
| `--env` | 它的環境變數，其中可能含有密碼或 token |
| `--json` | JSON 格式的報告，供[腳本](#json)與 AI 代理使用。加上 `--verbose` 還會包含記憶體與 I/O |

<a id="610-what-isnt-running-witr-down"></a>

### 如果它沒有在執行

「它為什麼在執行？」的答案，有時是它根本沒有在執行。這時 witr 會去查它是怎麼結束的：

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

再往下是程式自己最後的輸出。[結束代碼](#結束代碼)為 2，與其他沒有在執行的情況一樣。

如果另有同名的東西在執行，你看到的就是執行中的那個，外加一行說明失敗的那個。`witr down certbot` 只看沒有在執行的，並完整說明最多十個符合的項目，加上 `--verbose` 則說明全部。

不帶名稱的 `witr down` 會列出自系統啟動以來失敗、當機或被強制終止，而且沒有恢復的所有程式：

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr 不會為此保存任何紀錄。它讀取的都是系統裡已有的資訊：服務管理器及其日誌、核心訊息、當機報告與容器執行環境。如果它們都不知道，[witr 也無從得知](../docs/reference.md#when-it-isnt-running)。

<a id="69-every-process-witr-all"></a>

### 一次看清整台機器

`witr all` 會說明每一個行程，或只說明符合某個名稱或篩選條件的行程。以下是一台小型網頁伺服器上所有正在監聽的行程，以及是什麼啟動了它們：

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

這裡有兩處值得留意：Docker 的 API 在所有網路介面上監聽（`:2375`），還有人的 SSH 工作階段仍在連接埠 8000 上提供某個資料夾的內容。這個檢視就是用來發現這些的。如果需要 JSON，`witr all --listening --summary --json` 會提供同樣的內容，並附上每個來源的 `Ports`。想保存一份快照供日後比較，就把 `witr all --json` 的輸出存下來。

### 如果 witr 不確定

**有多個程式叫這個名稱**。witr 會顯示每個程式是由什麼啟動的，讓你來選：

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

伺服器和它啟動的工作行程算作一個：你會看到伺服器，以及各個工作行程的 PID。

**沒有任何東西叫這個名稱**。你會看到自己可能想輸入的指令：

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**啟動它的行程已經結束**。因果鏈會顯示 `? (original parent exited)`，witr 則會尋找還留下的線索：登入工作階段、服務，以及行程自己的環境變數對它從何處啟動的說明，例如某個 npm 腳本、AI 代理或 CI 工作。

名稱如何比對，以及其他所有規則，請見 [witr 詳解](../docs/reference.md)。

<a id="5-interactive-mode-tui"></a>

## 儀表板

單獨執行 `witr` 就會開啟它。加上 `-i` 可以直接聚焦到某個目標：`witr -i nginx`，或 `witr -i --port 5432`。

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="儀表板：各分頁分別顯示行程、連接埠、容器、鎖，以及異常結束後沒有恢復的程式；行程清單附有各自的 CPU 與記憶體用量，旁邊是所選行程的來源、祖先鏈與命令列。">
</picture></p>

- **五個分頁**：行程、連接埠、容器、檔案鎖（Windows 上沒有），以及異常結束後沒有恢復的程式。它們會自動重新整理。
- 按 **Enter** 開啟完整報告，按 **/** 搜尋，按 **Tab** 在窗格之間切換，按 **?** 顯示目前畫面的所有按鍵。滑鼠也能用。
- 按 **a** 可以停止、暫停、繼續行程或調整其優先權（renice），執行前會要求確認，並標明是哪個行程。witr 不會對自己或它所在的 shell 執行操作。

所有按鍵，以及每個分頁的行為，請見[互動模式](../docs/reference.md#interactive-mode)。

<a id="3-using-witr-with-ai-coding-agents"></a>

## 供 AI 代理使用

程式設計代理整天都會碰到被佔用的連接埠和殘留的開發伺服器，只能靠 `lsof`、`ps` 與 `docker ps` 一點一點拼湊出答案。witr 只要呼叫一次就能回答，輸出的 JSON [每個欄位都有說明](#json)，結束代碼則說明發生了什麼事。

如果還沒有安裝 witr，[一句話](#with-an-ai-coding-agent)就能讓代理安裝它並閱讀它的指南。否則，請從下面選擇合適的方式。

<a id="official-agent-skill"></a>

### 技能（Skill）

它會教代理該用哪個指令、如何解讀答案，以及在停止任何東西之前要先詢問：

- Claude Code：先執行 `/plugin marketplace add pranshuparmar/witr`，再執行 `/plugin install witr@witr`
- 其他代理：將 [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) 複製到該代理的技能資料夾
- 任何環境：`witr skill` 會輸出與你所安裝的 witr 相符的指南，不需要網路。若要保存：`witr skill > SKILL.md`，在 Windows PowerShell 5.1 中則用 `cmd /c "witr skill > SKILL.md"`

### MCP 伺服器

適用於支援 [Model Context Protocol](https://modelcontextprotocol.io) 的應用程式。用平常的話提問就行：「連接埠 3000 上是什麼？」「web1 上的 nginx 為什麼停了？」在 Claude Code 中：

```bash
claude mcp add witr -- witr mcp
```

其他應用程式大多在設定中加入它。下面的第二項會詢問另一台機器，走的是你已經在用的 SSH 登入（要使用金鑰，因為它無法輸入密碼）：

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

它提供三個工具：`explain`、`list` 與 `down`，都只會讀取。它不會開啟任何連接埠，絕不顯示環境變數，權限與執行該應用程式的使用者相同。不過應用程式看得到命令列，其中有時含有密碼或 token。[進一步了解](../docs/reference.md#mcp-server)。

### 為你的專案加上一段說明

<details>
<summary>該在 <code>AGENTS.md</code> 或 <code>CLAUDE.md</code> 中寫些什麼，才能讓代理想到要用 witr</summary>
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

[llms.txt](../llms.txt) 列出了 witr 的文件，全都是純 Markdown。

<a id="4-using-witr-in-github-actions"></a>

## 在 GitHub Actions 中使用

[setup-witr](https://github.com/marketplace/actions/setup-witr) 會在 Linux、macOS 與 Windows runner 上安裝 witr。當測試因為連接埠已被佔用而失敗時，日誌就會寫明是什麼佔用了它：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可避免 witr 本身的[結束代碼](#結束代碼)讓該步驟失敗。setup-witr 還有[更多做法](https://github.com/pranshuparmar/setup-witr#recipes)，例如列出某個工作在自架 runner 上留下、仍在執行的東西。

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## 速查

### 選項

```text
witr <name>                  最接近的符合項目；加 -x, --exact 則只比對完整名稱
  -o, --port <number>        誰在使用這個連接埠
  -p, --pid <number>         這個行程
  -f, --file <path>          誰佔用著這個檔案
  -c, --container <name>     這個容器
      --short, --tree, --verbose, --warnings, --env, --json     輸出多少內容
  -i, --interactive          開啟儀表板

witr all                     所有行程，或符合你指定的全部篩選條件的行程：
                             名稱、--port、--pid、--file、--container、--user、--source、
                             --since 30m（2h、1d）、--listening、--parent <pid>、--warnings
      --summary              依啟動它們的來源分組；加 --tree 則顯示為一棵樹
      --short, --tree, --verbose, --env, --json     輸出多少內容

witr down                    異常結束後仍未恢復的程式
witr down <name>             所有叫這個名稱但沒有在執行的
      --since 1d             只包含在這段時間內結束的
      --short, --verbose, --json     輸出多少內容

witr skill, witr mcp         供 AI 代理使用
witr completion <shell>      適用於 bash、zsh、fish 與 powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- 目標可以重複，也可以混用。除了 `--file`，其他目標也接受清單：`--port 80,443`。
- 只有在終端機中才會顯示色彩。`--no-color` 或 `NO_COLOR` 會關閉色彩，`--force-color` 則讓色彩在管線中也保留，供 `less -R` 或 [fzf](../docs/reference.md#fzf-and-skim) 使用。
- 如果行程與 witr 自己的某個指令同名（`all`、`down`、`skill`、`mcp`、`completion`、`help`），名稱前面需要加上 `--`：`witr -- down`。

所有選項請見 [CLI 參考](../docs/cli/witr.md)與 `man witr`。

<a id="81-exit-codes"></a>

### 結束代碼

| 代碼 | 意義 |
|:----:|---------|
| 0 | 找到了，看起來沒有問題 |
| 1 | 找到了，但有警告 |
| 2 | 找不到，或沒有在執行，即使 witr 能說明它是怎麼結束的。如果它可能只是對你隱藏，訊息會說明這一點 |
| 3 | 它存在或可能存在，但系統或容器執行環境不讓你查看，例如被其他使用者的行程佔用的連接埠：請以 `sudo` 重試 |
| 4 | 輸入無效，或有多個程式的符合程度相同 |
| 5 | 發生錯誤，或者容器執行環境、網路磁碟或 macOS 的 `lsof` 沒有及時回應 |
| 6 | 找到了，但無法追查是什麼啟動了它 |

有多個目標時，以最嚴重的結果為準；6 的嚴重程度高於 1，但低於 2 到 5。`witr all` 只要有執行就會以 0 結束，除非指定的目標沒有符合任何東西（2；若它們可能是被隱藏了，則為 3）。只要有異常結束且仍未恢復的程式，`witr down` 就會以 1 結束，沒有則為 0；若指定的名稱沒有任何東西與之對應，則為 2。

<a id="82-standard-output-sections"></a>

### 警告與附註

**警告**是出現問題的跡象。它們會讓結束代碼變為 1；如果無法追查是什麼啟動了行程，則為 6：

- 殭屍行程或已停止的行程
- 自動重新啟動超過 5 次
- 背後沒有服務管理器或監管程式
- 啟動它的行程已經結束
- 程式在啟動後已被刪除，或從暫存資料夾執行
- 設定了 `LD_PRELOAD` 或 `DYLD_*`，它們可以注入函式庫

**附註**是值得知道但屬於正常的情況：以 root 身分執行、在所有網路介面上監聽、容器沒有健康檢查、已執行超過 90 天，以及[其他幾項](../docs/reference.md#warnings-and-notes)。

[閱讀報告](../docs/reference.md#reading-the-report)逐行說明報告的內容。

<a id="83-json-output"></a>

### JSON

`--json` 適用於每種檢視。以下是 `witr --port 5000 --json` 的輸出，只保留了能回答大多數問題的欄位：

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

`Source` 表示是什麼在管理該行程，`Ancestry` 則是啟動它的因果鏈，從第一個行程一直到這個行程。

查詢沒有唯一明確的結果時，輸出同樣是 JSON：`{Target, Error}`；有多個可選時會附上 `Matches`，`Suggestions` 是你可能想找的內容，`NotRunning` 則說明它是怎麼結束的，其中每一項都有 `State`（`failed`、`crashed`、`killed`、`stopped`、`exited`、`not started`、`disabled`、`restarting` 或 `ended`）、說明起因的因果鏈 `Chain`，以及最後的輸出 `LastOutput`。[每一種 JSON 結構](../docs/reference.md#json-shapes)都列出了各自的欄位。

輸出是一份契約：

- **欄位的名稱、型別與意義不會改變**。新版本只會新增欄位，所以請忽略你不認得的欄位。除此之外的任何改變，都會在版本說明中明確指出。
- **措辭可能會改變**。請依據欄位與結束代碼進行比對，不要依據錯誤、附註、警告或描述的文字。
- **每份 JSON 文件都會註明自己的 schema**。第一個欄位 `$schema` 是一份 [JSON Schema](https://json-schema.org) 的網址，其中說明了每個欄位的意義。
- **缺少不等於零**。witr 無法讀取的數字會被省略；0 就是真正的 0，只有一個[例外](../docs/reference.md#json-shapes)。空清單會寫成 `[]` 或被省略，絕不會是 `null`。

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## 平台

**Linux**：x86_64、arm64、loong64、32 位元 x86 與 32 位元 ARM（ARMv6 及更新版本）。**macOS、Windows 與 FreeBSD**：x86_64 與 arm64。

每種查詢方式在四個系統上都能使用，因果鏈、服務管理器與行程管理器、容器、SSH 登入、socket、Git、警告、JSON 與儀表板也是如此。其餘功能取決於系統提供什麼：

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| 為什麼沒有在執行，`witr down` | ✅ | ✅ | ◐ | ◐ | Windows：沒有最後的輸出。FreeBSD：服務自行結束，或 root 不透過 `sudo` 停止服務時，不會留下紀錄 |
| 上一次執行是怎麼結束的 | ✅ | ✅ | ✅ | ◐ | FreeBSD：僅限容器 |
| cron 工作 | ✅ | ✅ | – | ✅ | Windows：工作排程器的工作不會被辨識為排程工作 |
| 排程 | ✅ | ✅ | – | – | systemd 計時器、launchd 的間隔與行事曆排程 |
| 重新啟動設定 | ✅ | ✅ | ✅ | – | `Restart=`、KeepAlive、復原動作。容器的重新啟動設定在所有系統上都會顯示 |
| 重新啟動次數 | ✅ | ◐ | ◐ | ◐ | Linux：服務與容器。其他系統：容器 |
| 日誌位置 | ✅ | ✅ | ◐ | ✅ | Windows：事件檢視器，不包含行程寫入的檔案 |
| 環境變數 | ✅ | ◐ | ◐ | ✅ | macOS 與 Windows 不公開受保護程式的環境變數 |
| 檔案鎖 | ✅ | ✅ | – | ✅ | FreeBSD：13.2 及更新版本 |
| 開啟的檔案（`--verbose`） | ✅ | ◐ | ◐ | ◐ | macOS：數量與前十個檔案。Windows 與 FreeBSD：數量 |
| 它是由誰的登入啟動的，例如使用 `sudo` 時 | ✅ | – | – | ✅ | |
| SSH 登入用的是哪一把金鑰 | ✅ | ◐ | – | ✅ | 需要 `sudo`；在 macOS 上還需要 `--verbose` |
| tmux 或 screen 工作階段 | ✅ | ✅ | – | ✅ | |
| Snap、Flatpak、高權限 capability | ✅ | – | – | – | |
| 暫停、調整優先權（renice）與訊號 | ✅ | ✅ | ◐ | ✅ | Windows：沒有掛斷（hang up）與中斷（interrupt），Terminate 與 Kill 相同 |

✅ 支援 &nbsp; ◐ 部分支援 &nbsp; – 不支援

容器：所有系統上的 Docker、Podman、nerdctl 與 Kubernetes；Linux 與 macOS 上的 Colima；Linux 上的 Incus、LXC 與 LXD；FreeBSD 上的 jail；macOS 上 Apple 的 `container`。

<a id="92-permissions-note"></a>

### 權限

witr 不需要 root 也能運作，但系統可能會對它隱藏其他使用者的行程。如果這影響到答案，witr 會加以說明，這時使用 `sudo`（或以系統管理員身分執行的終端機）通常就能看到其餘的部分。

- **`sudo: witr: command not found`**：sudo 不會在 witr 所在的資料夾中尋找。請改用 `sudo "$(command -v witr)"`。
- **在容器內**，即使是 root 也可能看不到其他使用者的行程。請以 `--cap-add SYS_PTRACE` 啟動容器。
- **要在 Linux 上查明某個東西為什麼沒有在執行**，需要讀取系統的 journal 日誌，這需要 `sudo`，或屬於 `adm` 或 `systemd-journal` 群組。

各系統會隱藏什麼，請見 [witr 能看到什麼](../docs/reference.md#what-witr-can-see)。

---

<div align="center">

**現在你知道它為什麼在執行了，也知道那個為什麼沒有在執行。**

witr 說錯了，或者沒能給出答案？請[提出 issue](https://github.com/pranshuparmar/witr/issues/new/choose)。<br>
歡迎在 [Discussions](https://github.com/pranshuparmar/witr/discussions) 提問與分享想法，也歡迎透過 [pull request](../CONTRIBUTING.md) 貢獻程式碼。

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [安全性](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [遊樂場](https://pranshuparmar.github.io/witr/?lang=zh-TW) &nbsp;·&nbsp; [真正的 Linux 機器](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
