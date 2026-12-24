<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · **繁體中文** · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>本文為[英文版 README](../README.md) 的翻譯；請以英文版為準，英文版的內容也可能較新。</sub>

# witr

### 它為什麼在執行？
將任何行程、連接埠、容器或檔案，追溯到啟動它的確切鏈條。<br>
只需一個指令，也可輸出機器可讀的 JSON，或使用[互動式 TUI](#5-互動模式tui)。

[![最新版本](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![支援平台](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-平台支援) <br> [![套件管理器](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift 上的 pranshuparmar/witr" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift Go 儲存庫月度第一名" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025 年 12 月 Show HN 月度第一名" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 它為什麼在執行？追蹤行程、連接埠、容器或檔案。 | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-所有行程witr-all) 一次檢視所有行程 &nbsp;·&nbsp; 🤖 [**AI 代理**](#3-搭配-ai-程式設計代理使用-witr)可用 JSON 與技能 &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-在-github-actions-中使用-witr)可用 setup-witr

### 🎮 [**在瀏覽器中試用 witr →**](https://pranshuparmar.github.io/witr/?lang=zh-TW)
*在模擬的 Linux 主機上進行調查，可選擇引導式教學或自由探索的沙盒，無須安裝。*<br>
*或在[**瀏覽器分頁中的真正 Linux 機器**](https://pranshuparmar.github.io/tabserver/?machine=witr)上執行真正的 witr。*

<a href="https://pranshuparmar.github.io/witr/?lang=zh-TW"><img width="1232" alt="witr 的互動式 TUI；witr all --listening --summary --tree 顯示是什麼啟動了每個正在監聽的行程；witr --port 5000 --short 將一個連接埠經由 PM2 追溯到 node；以及使用 setup-witr 的 GitHub Actions 工作流程" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**目的**](#1-目的) • [**安裝**](#2-安裝) • [**AI 代理**](#3-搭配-ai-程式設計代理使用-witr) • [**GitHub Actions**](#4-在-github-actions-中使用-witr) • [**TUI**](#5-互動模式tui)
<br>
[**範例**](#6-輸出範例) • [**旗標**](#7-旗標與選項) • [**輸出行為**](#8-輸出行為) • [**平台**](#9-平台支援) • [**贊助者**](#10-贊助者)

</div>

---

## 1. 目的

**witr** 的存在，只為了回答一個問題：

> **它為什麼在執行？**

系統上有東西在執行時，背後總有原因。這個原因往往是間接的，或分散在監管程式、容器、服務與 shell 之中。

現有工具（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）會顯示*什麼*正在執行，卻得由你綜合它們的輸出，自行釐清*為什麼*。

**witr** 讓這個原因一目了然。連接埠、服務、容器與檔案最終都對應到一個 **PID**，而 witr 會回答：

1. 正在執行的是什麼？
2. 是什麼啟動了它？
3. 是什麼在管理它？
4. 它屬於什麼情境？
5. 這個系統上還有什麼在執行？又是為什麼？

答案可以是一份人類易讀的報告、供腳本與 AI 代理使用的 JSON，或是一個**互動式 TUI 儀表板**。

```bash
witr node                 # 這個 node 行程為什麼在執行？
witr --port 8080          # 是什麼佔用了 8080 連接埠？為什麼？
witr --pid 1234 --tree    # 以樹狀圖顯示它的祖先與子行程
witr --container redis    # 查詢容器，涵蓋 Docker、Podman、Kubernetes 等
witr all --summary --tree # 機器上的所有行程，以及各自執行的原因
witr --port 8080 --json   # 同樣的答案，供腳本與 AI 代理使用
witr                      # 在互動式 TUI 中瀏覽所有內容
```

witr 只會讀取，也沒有任何遙測。只有當你在互動檢視中要求時，它才會停止或變更行程。

> 📖 好奇 witr 是怎麼誕生的嗎？[閱讀背後的故事](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

---

## 2. 安裝

witr 以單一靜態執行檔的形式發布，支援 Linux、macOS、FreeBSD 與 Windows。 自 0.4.0 起，每個版本在其 `SHA256SUMS` 中列出的每個檔案都附有[建置證明](https://github.com/pranshuparmar/witr/attestations)：一份簽署的紀錄，證明它由 witr 自己的發布工作流程建置。[手動安裝](#23-從原始碼安裝與手動安裝)說明如何檢查。

許多發行版與套件管理器也提供 witr 套件（狀態請見 [Repology](https://repology.org/project/witr/versions)）；社群維護的套件可能比 GitHub 上發布的版本晚更新。

> [!TIP]
> 如果你使用套件管理器（Homebrew、Conda、Winget 等），建議透過它安裝，日後更新較方便。否則，安裝腳本是最快上手的方式。

---

### 2.1 快速安裝

#### Unix（Linux、macOS 與 FreeBSD）

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>腳本細節</summary>

此腳本會：
- 偵測你的作業系統（`linux`、`darwin` 或 `freebsd`）
- 偵測你的 CPU 架構（`amd64` 或 `arm64`；Linux 上還有 `loong64`、對應 32 位元 x86 的 `386`，以及對應 32 位元 ARM（含 ARMv7）的 `armv6`）
- 下載最新發行的執行檔與 man 手冊頁
- 以該版本的 `SHA256SUMS` 驗證檔案，若不相符就停止
- 安裝到 `/usr/local/bin/witr`
- 將 man 手冊頁（`witr.1`，以及每個子指令各一份，例如 `witr-all.1`）安裝到 `/usr/local/share/man/man1/`

在 FreeBSD 上，此腳本需要 `bash` 與 `curl`，但基本系統並未內建：請先執行 `pkg install bash curl`，或改用 `pkg install witr` 安裝 witr（見下文）。

若要安裝到其他位置，例如 `~/.local`（不需要 sudo），請為 `bash` 設定 `INSTALL_PREFIX`：

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows（PowerShell）

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>腳本細節</summary>

此腳本會：
- 偵測你的 CPU 架構（`amd64` 或 `arm64`）
- 下載最新版本的 zip 檔
- 以該版本的 `SHA256SUMS` 驗證檔案，若不相符就停止
- 將 `witr.exe` 解壓縮到 `%LocalAppData%\witr\bin`
- 將該資料夾加入你的使用者 `PATH`

</details>

---

### 2.2 套件管理器

<details>
<summary><strong>APT（Debian、Ubuntu 及衍生發行版）</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


從 witr 自己的 apt 套件庫安裝 **witr**，每個新版本一推出就能取得（Debian 11、Ubuntu 20.04 及之後的版本，以及衍生發行版；支援 amd64、arm64、loong64、i386 與 armhf）：

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

之後執行 `sudo apt upgrade` 就能讓它保持在最新版本。這個套件庫是 witr 的 GitHub Releases 的一部分，只提供最新版本。apt 會以該版本經過簽署的套件清單，驗證每一次下載。

Debian 與 Ubuntu 也自行收錄了 **witr** 套件（Ubuntu 26.04 以上、Debian testing 與 sid），Kali Linux、Devuan、Raspbian 等衍生發行版也是如此。發行版的每個版本都會停留在推出當時所附的 witr 版本，因此這個套件可能會落後好幾個版本：

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew（macOS 與 Linux）</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


你可以在 macOS 或 Linux 上使用 [Homebrew](https://brew.sh/) 安裝 **witr**：

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts（macOS）</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


你可以在 macOS 上使用 [MacPorts](https://www.macports.org/) 安裝 **witr**：

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda（macOS、Linux 與 Windows）</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


你可以在 macOS、Linux 與 Windows 上使用 [conda](https://docs.conda.io/en/latest/)、[mamba](https://mamba.readthedocs.io/en/latest/) 或 [pixi](https://pixi.prefix.dev/latest/) 安裝 **witr**：

```bash
conda install -c conda-forge witr
# 或改用 mamba
mamba install -c conda-forge witr
# 或改用 pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux（AUR）</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


在 Arch Linux 及其衍生發行版上，請從 [AUR 套件](https://aur.archlinux.org/packages/witr-bin)安裝：

```bash
yay -S witr-bin
# 或改用 paru
paru -S witr-bin
# 或使用你慣用的 AUR 輔助工具
```
</details>

<details>
<summary><strong>Winget（Windows）</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


你可以透過 [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) 安裝 **witr**：

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM（跨平台）</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

你可以使用 [npm](https://www.npmjs.com/package/@pranshuparmar/witr) 安裝 **witr**：

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


你可以透過 [FreshPorts 上的 port](https://www.freshports.org/sysutils/witr/)，在 FreeBSD 上安裝 **witr**：

```bash
pkg install witr
# 或
pkg install sysutils/witr
```

或從 Ports 建置：

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey（Windows）</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


你可以使用 [Chocolatey](https://community.chocolatey.org) 安裝 **witr**：

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop（Windows）</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


你可以使用 [Scoop](https://scoop.sh) 安裝 **witr**：

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


你可以從 [AOSC OS 套件庫](https://packages.aosc.io/packages/witr)安裝 **witr**：

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


你可以從 [GNU Guix 套件庫](https://packages.guix.gnu.org/packages/witr/)安裝 **witr**：

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs（NixOS 與 Nix）</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

你可以從 [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) 安裝 **witr**：

```bash
# 在暫時的 shell 中試用
nix-shell -p witr

# 或者安裝到你的 profile
nix profile install nixpkgs#witr
```

在 NixOS 上，請將它加入你的系統設定：

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo（gentoo-zh overlay）</strong></summary>
<br>


在 Gentoo 上，**witr** 收錄於 [gentoo-zh](https://github.com/microcai/gentoo-zh) 社群 overlay（[套件](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)），從原始碼建置：

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

它目前標記為測試關鍵字；在穩定系統上，請先接受它：

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget（Linux）</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

你可以使用 [uniget](https://uniget.dev/) 安裝 **witr**：

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua（macOS、Linux 與 Windows）</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

你可以使用 [aqua](https://aquaproj.github.io/) 安裝 **witr**：

```bash
# 新增套件
aqua g -i pranshuparmar/witr

# 安裝 aqua.yaml 中列出的套件
aqua i
```
</details>

<details>
<summary><strong>Brioche（Linux）</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

你可以使用 [brioche](https://brioche.dev/) 安裝 **witr**：

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise（macOS、Linux 與 Windows）</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

你可以使用 [mise](https://mise.jdx.dev/) 安裝 **witr**：

```bash
mise use -g witr
# mise 版本早於 2026.7.18 時
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx（macOS 與 Linux）</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

你可以使用 [pkgx](https://pkgx.sh/) 的 `pkgm` 安裝 **witr**：

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>預先建置的套件（deb、rpm、apk）</strong></summary>
<br>

**witr** 為主要的 Linux 發行版提供原生套件：[GitHub Releases 頁面](https://github.com/pranshuparmar/witr/releases/latest)上有適用於 amd64、arm64、loong64、32 位元 x86（`386`）與 32 位元 ARM（`armv6`，也能在 ARMv7 上執行）的 `.deb`、`.rpm` 與 `.apk` 檔案。檔名中帶有版本號，因此以下指令會先在該版本的 `SHA256SUMS` 中查出最新的檔名，再以它驗證下載的檔案：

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

接著安裝它：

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

在 32 位元 ARM 與 x86 上：

- 32 位元系統可以搭配 64 位元核心執行，較新機型上的 32 位元 Raspberry Pi OS 就是如此。這時 `uname -m` 顯示的是核心的架構，因此請自行設定 `ARCH="armv6"` 或 `ARCH="386"`。
- Alpine 只接受專為其確切架構製作的套件，因此它的 ARMv7 版會拒絕 `armv6` 套件。請在該系統上使用安裝腳本。
</details>

---

### 2.3 從原始碼安裝與手動安裝

<details>
<summary><strong>Go（跨平台）</strong></summary>
<br>

你可以直接從原始碼安裝最新版本：

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

需要 Go 1.26 或更新版本。`witr` 會安裝到 `$(go env GOBIN)`，若該值未設定則安裝到 `$(go env GOPATH)/bin`；該目錄必須位於你的 `PATH` 中。
</details>

<details>
<summary><strong>手動安裝</strong></summary>
<br>

如果你偏好手動安裝，請依照下列適用於你平台的簡單步驟操作：

**Unix（Linux、macOS、FreeBSD）**

```bash
# 1. 判斷作業系統與架構
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. 下載執行檔（使用 SHA256SUMS 中列出的檔名）與 SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. 驗證校驗碼（選用；若未顯示 OK，請就此停止）
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# 使用 GitHub CLI，還可以檢查它是否由 witr 的發布工作流程建置（witr 0.4.0 及更新版本）
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. 重新命名並安裝
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. 安裝 man 手冊頁（選用）：witr.1，以及每個子指令各一份，例如 witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. 清理
rm SHA256SUMS
```

若你在自己的產品中附帶 witr，請一併附上同一版本的 `witr-licenses.txt`：其中包含 witr 及其所有內建元件的授權條款全文。套件與 Windows zip 檔中已包含這個檔案。

**Windows（PowerShell）**

```powershell
# 1. 判斷架構
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. 下載 zip 檔
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. 驗證校驗碼（選用；若未顯示 OK，請就此停止）
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# 使用 GitHub CLI，還可以檢查它是否由 witr 的發布工作流程建置（witr 0.4.0 及更新版本）
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. 將 zip 解壓縮到專屬的資料夾
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. 安裝到本機的 bin 目錄
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. 加入使用者 Path（永久生效）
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

### 2.4 免安裝執行

<details>
<summary><strong>Nix</strong></summary>
<br>

如果你使用 Nix，可以透過 nixpkgs 預先建置的套件直接執行 **witr**，無須安裝：

```bash
nix run nixpkgs#witr -- --help
```

或者使用 witr 自己的 flake 從原始碼建置：

```bash
nix run github:pranshuparmar/witr -- --help
```

若想改為將 flake 的建置結果安裝到你的 profile，並一併安裝 man 手冊頁與 shell 自動補齊：

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

如果你使用 [pixi](https://pixi.prefix.dev/latest/)，可以在 Linux、macOS 或 Windows 上免安裝直接執行：

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

如果你使用 [pkgx](https://pkgx.sh/)，可以在 macOS 或 Linux 上免安裝直接執行：

```bash
pkgx witr --help
```
</details>

---

### 2.5 其他操作

<details>
<summary><strong>驗證安裝</strong></summary>
<br>

```bash
witr --version
man witr    # Linux、macOS 與 FreeBSD
```
</details>

<details>
<summary><strong>Shell 自動補齊</strong></summary>
<br>

`witr` 能自動補齊它的子指令與旗標、`--pid` 與 `--parent` 的執行中 PID、`--port` 的監聽中連接埠，以及 `witr all --source` 的值。deb、rpm、apk 套件、Homebrew 與 Nix flake 會安裝 Bash、Zsh 與 Fish 的補齊腳本；若非以上方式安裝，請為你的 shell 加入對應的那一行：

**Bash**（需要 `bash-completion` 套件；在 macOS 上，請使用 Zsh，或 Homebrew 的 `bash` 搭配 `bash-completion@2`）
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

第一行會啟用 `compinit`；如果你的 `~/.zshrc` 已經執行了它，可以省略這一行。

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

若之後新開的視窗顯示系統已停用指令碼執行，請用 `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser` 允許執行你自己的設定檔。
</details>

<details>
<summary><strong>解除安裝</strong></summary>
<br>

如果你是透過套件管理器（Homebrew、Conda 等）安裝，請使用對應的解除安裝指令（例如 `brew uninstall witr`）。若使用的是 witr 的 apt 套件庫，也請移除它的兩個檔案：

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

若要完整移除以腳本或手動方式安裝的 **witr**：

**Unix（Linux、macOS、FreeBSD）**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

如果你安裝時設定了 `INSTALL_PREFIX`，請將 `/usr/local` 換成該資料夾（若該資料夾屬於你，則不需要 `sudo`）。

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# 從使用者 PATH 中移除安裝目錄
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. 搭配 AI 程式設計代理使用 witr

AI 程式設計代理（Claude Code、Codex、Cursor 等）經常遇到連接埠被佔用、殘留的開發伺服器，以及令人摸不著頭緒的容器，得串接 `lsof`、`ps`、`netstat` 與 `docker ps` 才能弄清楚。witr 只用一個指令就能回答：

- **`--json`** 會輸出完整報告，查詢失敗時則輸出 `{Target, Error}`。`witr all --json` 會對所有行程，或所有符合某個名稱或篩選條件的行程，做同樣的事。請見 [8.3 JSON 輸出](#83-json-輸出)。
- **結束代碼**無須解析任何文字，就能說明發生了什麼事。結束代碼 `1` 表示找到了行程且有警告；這並不代表 witr 執行失敗。請見 [8.1 結束代碼](#81-結束代碼)。
- **給代理的文件**：[llms.txt](../llms.txt) 列出每個頁面的純 Markdown 版本，[witr 詳解](../docs/reference.md)則有確切的規則、每種 JSON 結構，以及各系統會隱藏什麼。

在你專案的代理指示檔（`AGENTS.md`、`CLAUDE.md` 或類似檔案）中，加入一段像這樣的簡短說明：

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

### 官方代理技能

若需要更完整的指引，請安裝官方技能：它會告訴代理在什麼情況該用哪個指令、如何解讀 JSON 與結束代碼，以及在停止 witr 找到的任何東西之前要先詢問。仍須另外安裝 `witr` 執行檔。

- **Claude Code**：執行 `/plugin marketplace add pranshuparmar/witr`，接著執行 `/plugin install witr@witr`。
- **其他支援 Agent Skills 的代理，或手動安裝**：將 [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) 複製到代理的 skills 資料夾（Claude Code 為 `~/.claude/skills/`）。

---

## 4. 在 GitHub Actions 中使用 witr&nbsp;[![setup-witr Action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI 工作常常因為一些 witr 用一個指令就能解釋的原因而失敗，例如連接埠仍被先前步驟的伺服器佔用，或是行程在自架 runner 上越積越多。

[setup-witr](https://github.com/pranshuparmar/setup-witr) 會在 Linux、macOS 與 Windows runner 上安裝並驗證 witr。例如，在某個步驟失敗時解釋被佔用的連接埠：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可避免 witr 本身的結束代碼讓該步驟失敗（見 [8.1 結束代碼](#81-結束代碼)）。

在自架 runner 上，`witr all` 會列出工作留下、仍在執行的東西，以及是什麼啟動了每個行程。只要有執行，它就會以 0 結束，所以不需要 `|| true`：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[setup-witr 的 README](https://github.com/pranshuparmar/setup-witr#recipes) 中還有更多做法，例如將所有行程的快照連同工作結果一起保存。

---

## 5. 互動模式（TUI）

不帶任何引數執行 `witr`，或加上 `-i`，會開啟一個即時的終端機儀表板。加上目標即可直接聚焦開啟：`witr -i nginx`、`witr -i --port 5432`、`witr -i --container web` 或 `witr -i --file <path>`。

- **Processes**：所有行程，可排序、可搜尋，旁邊會顯示目前反白行程的來源與祖先鏈。
- **Ports**：監聽中的連接埠，以及擁有它們的行程；按 `a` 會顯示所有 socket。
- **Containers**：將 witr 找到的所有執行環境中正在執行的容器集中在同一個清單。
- **Locks**：整個系統的檔案鎖；按 `a` 會加入所有開啟中的檔案。Windows 上不提供。
- **詳細資訊**：按 Enter 會開啟完整報告，包含子行程、開啟的檔案與環境變數。
- **操作**：強制終止（kill）、終止（terminate）、掛斷（hang up）、中斷（interrupt）、暫停、繼續行程或調整其優先權（renice），執行前會先出現標明該行程的確認畫面。witr 不會對自己，或對它所在的 shell 與終端機執行操作。Windows 上沒有掛斷與中斷。

每個分頁每 3 秒自動重新整理一次，機器太忙而跟不上時會放慢頻率。色彩會配合終端機的淺色或深色背景。

### 按鍵

| 位置 | 按鍵 |
|-------|------|
| 任何地方 | `1`–`4` 切換分頁（Windows 上為 `1`–`3`）；`/` 搜尋目前的分頁，找出包含你輸入的每個字詞的列，順序不拘（`python 8000`）；`q` 或 Esc 返回或結束程式；Ctrl+C 則一律可以結束 |
| 清單 | ↑/↓ 或 `j`/`k` 移動；Enter 開啟所選的列；Tab、←/→ 或 `h`/`l` 在清單與其側邊面板之間移動；`a` 開啟操作選單（Processes）、顯示所有 socket（Ports）或所有開啟的檔案（Locks） |
| 排序（再按一次可反向） | Processes：`p` PID、`n` 名稱、`u` 使用者、`c` CPU、`m` 記憶體、`t` 啟動時間 · Ports：`p` 連接埠、`t` 協定、`n` 位址、`s` 狀態 · Containers：`i` ID、`n` 名稱、`r` 執行環境、`g` 映像檔、`s` 狀態 · Locks：`p` PID、`n` 行程、`t` 類型、`m` 模式、`f` 路徑 |
| 行程詳細資訊 | ↑/↓ 捲動；Tab、←/→ 或 `h`/`l` 在報告與環境變數之間切換；`a` 開啟操作選單 |
| 操作（按 `a` 之後） | `k` 強制終止（kill）、`t` 終止（terminate）、`h` 掛斷（SIGHUP）、`i` 中斷（SIGINT，與 Ctrl+C 相同）、`p` 暫停、`r` 繼續、`n` 調整優先權（renice）；接著按 `y` 確認，按 `n` 或 Esc 取消。Renice 會改為要求輸入 nice 值（−20 到 19） |

也可以使用滑鼠：按一下即可選取，按兩下即可開啟，按一下欄標題可排序。

---

## 6. 輸出範例

> 💡 喜歡邊做邊學嗎？這些範例來自[互動式瀏覽器教學](https://pranshuparmar.github.io/witr/?lang=zh-TW)中的模擬主機，你可以在那裡親自執行。想用真正的 witr，可以試試[瀏覽器分頁中的真正 Linux 機器](https://pranshuparmar.github.io/tabserver/?machine=witr)。

### 6.1 依名稱查詢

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

### 6.2 簡短輸出

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 樹狀輸出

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

樹狀圖會包含目標的直接子行程（最多 10 個）。

---

### 6.4 多個符合項目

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

只有在符合的是各自獨立的程式時，witr 才會請你選擇。若是其中一個啟動了其他幾個，就像伺服器啟動它的工作行程那樣，witr 會說明那一個，並列出其餘的：

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` 與 `--file` 也是如此。`witr all nginx` 會逐一說明每個行程。

名稱以子字串方式比對，所以 `ssh` 也會找到每個 `sshd`；`witr ssh -x` 只比對完整名稱。確切的規則請見[尋找行程](../docs/reference.md#finding-a-process)。

---

### 6.5 依檔案查詢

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

`--file` 會找出開啟著某個檔案的行程：可以是鎖定檔、日誌、執行中的程式（「Text file busy」說的就是這種情況），或 Unix socket 背後的伺服器。

---

### 6.6 依容器查詢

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

在 witr 找到的所有執行環境中，依名稱、ID、映像檔、指令，或 Compose 專案／服務查詢容器。若容器在虛擬機器內執行（Docker Desktop、Podman machine、Apple 的 `container`），witr 會改為顯示執行環境所看到的資訊。

---

### 6.7 多個輸入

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

目標旗標可以重複使用與混合搭配，而且每種輸出模式都支援多個目標。失敗的目標會在自己的區段中顯示錯誤。

---

### 6.8 警告、詳細輸出與 JSON

若有附註（Notes）與警告（Warnings），會出現在標準報告的最後。附註是值得知道、但對許多行程來說很正常的事實，例如以 root 身分執行（見 6.6）。警告則是出現問題的跡象，會讓 witr 以 `1` 結束。`--warnings` 只顯示這兩部分：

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

這裡的 Node.js 在 PM2 持續執行期間更新過，因此 PM2 執行的仍是舊的那一份。

<details>
<summary><strong><code>--verbose</code></strong>：在標準報告中加入 CPU、記憶體、I/O、開啟的檔案與鎖、檔案描述子、執行緒及子行程等資訊</summary>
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
<summary><strong><code>--json</code></strong>：同一份報告，供腳本與 AI 代理使用（已節錄）</summary>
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

腳本可以仰賴哪些內容，請見 [8.3 JSON 輸出](#83-json-輸出)。
</details>

---

### 6.9 所有行程（`witr all`）

`witr all` 會在同一時間點說明所有執行中的行程，或所有符合某個名稱或篩選條件的行程。`--summary` 能讓你一眼看清整台機器的狀況，並依啟動各行程的來源分組：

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
<summary><strong><code>--summary --tree</code></strong>：把所有行程畫成一棵樹，並標示是什麼啟動了它們</summary>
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

不加 `--summary` 時，每個行程都會有自己的報告，也可以改用 `--short`、`--tree`、`--warnings`（僅限有警告的行程）或 `--env`。幾個用法：

```bash
witr all nginx                      # 所有 nginx 行程，而不只是啟動其餘行程的那一個
witr all --source unknown --short   # 沒有任何來源能解釋的行程，每個一行
witr all --listening                # 所有正在監聽的行程，以及它們執行的原因
witr all --user postgres --since 1h # 某個使用者在過去一小時內啟動的行程
witr all --parent 1234 --tree       # 某個行程直接或間接啟動的所有行程
witr all --json | gzip > snapshot.json.gz   # 保存一份快照，供日後檢視
```

witr 不保留任何歷史紀錄：快照的儲存與比較由你自行處理。篩選條件請見 [7.1](#71-witr-all)。

---

## 7. 旗標與選項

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

- **名稱**以子字串方式比對，會先比對行程名稱，只有在沒有任何行程叫這個名稱時，才會比對命令列。
- **清單**：`--pid`、`--port` 與 `--container` 也接受以逗號分隔的多個值（`--pid 1234,5678`）。`--file` 則每個旗標只接受一個路徑，因為路徑中可能含有逗號。
- **未指定目標**時會開啟 TUI。但在腳本、管線或 CI 中，或搭配 `--json` 等輸出模式時，則會視為錯誤（結束代碼 `4`）。
- **色彩**只會在終端機中使用。`--no-color` 或 `NO_COLOR` 環境變數可將其關閉。`--force-color` 會在管線中保留色彩，供 pager（`witr nginx --force-color | less -R`）或 [fzf、skim](../docs/reference.md#fzf-and-skim) 的預覽使用。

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

- 重複使用同一個篩選條件時，符合其中任一值即可（`--user root --user www-data`）；不同的篩選條件則必須全部符合。
- 空值（在 `PID` 未設定時使用 `--pid "$PID"`）會被視為錯誤，絕不會變成悄悄符合所有行程的篩選條件。
- `--container` 需要容器的行程在這台主機上執行（Linux、FreeBSD）。若容器位於虛擬機器中（Docker Desktop、macOS、Windows），請使用 `witr --container <name>`。
- witr 本身與核心執行緒會被排除。無法讀取的行程會列在最後。

---

## 8. 輸出行為

### 8.1 結束代碼

| 代碼 | 意義 |
|------|---------|
| 0 | 正常：找到行程，沒有警告（可能有附註） |
| 1 | 警告：找到行程，但有一則或多則警告 |
| 2 | 找不到：沒有符合的行程、服務或容器，或沒有你可以查看的（這時訊息會說明這一點） |
| 3 | 權限遭拒：權限不足，或容器執行環境拒絕你的存取（請以 sudo 重試；見 [9.2](#92-權限說明)） |
| 4 | 輸入無效：引數錯誤，或符合的是多個各自獨立的程式 |
| 5 | 內部錯誤：發生非預期的失敗，或容器執行環境未及時回應 |
| 6 | 原因不明：找到行程，但無法追查是什麼啟動了它（其警告會說明原因） |

有多個目標時，以最嚴重的結果為準。「原因不明」的嚴重程度高於警告，但低於所有失敗（2 到 5）。

只要有執行，`witr all` 就會以 `0` 結束，無論有沒有警告。當它的名稱、`--pid`、`--port`、`--file` 或 `--container` 沒有符合任何項目時，會以 `2` 結束（若你查詢的對象可能對你隱藏，則為 `3`）；輸入錯誤時為 `4`；無法讀取行程清單時則為 `5` 或 `3`。

---

### 8.2 標準輸出的各區段

| 區段 | 顯示內容 |
|---------|---------------|
| **行程（Process）** | 名稱、PID、使用者、指令、啟動時間與健康狀態（`zombie`、`stopped`、`high-cpu`、`high-mem`）。適用時還包括：重新啟動次數及重新啟動原則，容器及其映像檔、連接埠與 Compose 專案，以及行程受到哪些限制（AppArmor、SELinux、App Sandbox、elevated 等） |
| **存在原因（Why It Exists）** | 一步步啟動該行程的行程鏈。`? (original parent exited)` 會標示鏈條中缺少的一環，而不會把它歸功於收養該行程的行程 |
| **來源（Source）** | 是什麼啟動或管理該行程，以及其單元檔、排程與重新啟動設定（如果有的話） |
| **日誌（Logs）** | 該到哪裡讀取它的日誌：其輸出寫入的檔案，或用來顯示日誌的指令，例如 `journalctl -u nginx.service` |
| **情境資訊** | 工作目錄、Git 儲存庫與分支，以及 socket：先列出監聽中的 socket，再列出連線，以 `local → remote` 顯示 |
| **附註（Notes）** | 對許多行程來說都很正常的事實 |
| **警告（Warnings）** | 出現問題的跡象 |

#### 來源（Source）

witr 會指出一個主要來源：

- systemd 單元、launchd 工作、Windows 服務或 FreeBSD rc.d 服務
- 容器（Docker、Podman、Kubernetes 等），或 Snap/Flatpak 沙盒（Linux）
- 行程管理器（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron 工作
- SSH 工作階段，附上遠端 IP 與終端機
- 互動式 shell，附上其 tmux 或 screen 工作階段
- `unknown`，也就是啟動它的行程已結束，而且沒有其他資訊能解釋它

重新啟動設定（systemd 的 `Restart=`、launchd 的 KeepAlive、Windows 服務的復原動作、容器的重新啟動原則）會依儲存的內容原樣顯示，並不保證被強制終止的行程會重新啟動。

#### 警告（Warnings）

只要出現其中任何一項，witr 就會以 `1` 結束（若無法追查是什麼啟動了該行程，則為 `6`）：

- 殭屍行程（defunct）或已停止的行程
- 服務或容器已重新啟動超過 5 次
- 沒有已知的監管程式或服務管理器
- 原本的父行程已結束
- 執行檔位於暫存目錄，或在行程啟動後已被刪除
- 設定了 `LD_PRELOAD`（Linux、FreeBSD）或 `DYLD_*`（macOS），它們可以注入函式庫

#### 附註（Notes）

它們不會改變結束代碼：

- 以 root 身分執行，或具有高權限 capability（Linux）
- 在所有網路介面上監聽
- 不尋常的工作目錄（`/tmp`、`/var/tmp`，或沒有服務管理器時的 `/`）
- 累計使用的 CPU 時間超過 2 小時、使用的記憶體超過 1 GB，或已執行超過 90 天
- 所在容器未設定健康檢查
- 已暫停（Windows）

[閱讀報告](../docs/reference.md#reading-the-report)詳細說明了每個部分。

---

### 8.3 JSON 輸出

`--json` 是為腳本與工具設計的，其輸出是一份契約：

- **穩定不變**：欄位名稱、其意義與型別。新版本可能會新增欄位，因此請忽略任何你不認得的欄位。
- **不屬於契約範圍**：欄位順序、空白字元，以及訊息的措辭（`Error`、`Note`、`Notes`、`Description` 與警告）。請依據欄位與結束代碼進行比對，而不是依據句子。
- **空值**可能是 `null`、空清單，或直接省略。被省略的數字代表 witr 無法讀取，或系統沒有提供；0 就是真正的 0。
- **破壞性變更**只會在版本說明中明確指出的版本中推出。

| 指令 | 輸出 |
|---------|--------|
| `witr <target> --json` | 完整報告：`Target`、`Process`、`Ancestry`、`Source`、`Warnings`、`Notes` 等。不包含環境變數：請使用 `--env --json` |
| `--short`、`--tree`、`--warnings` 或 `--env` 搭配 `--json` | 只包含報告中的該部分 |
| 查詢失敗 | `{Target, Error}`，若符合多個程式則另含 `Matches` |
| 多個目標 | 一份清單，每個目標一項，依指定順序排列 |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`；使用 `--summary` 時以 `Sources` 取代 `Processes`，使用 `--summary --tree` 時則以 `Tree` 取代 |

[JSON 結構](../docs/reference.md#json-shapes)完整列出了每一種結構。

---

## 9. 平台支援

- **Linux**：x86_64、arm64、loong64、32 位元 x86、32 位元 ARM（ARMv6 及之後的版本）
- **macOS、Windows、FreeBSD**：x86_64、arm64

### 9.1 功能相容性對照表

#### 所有系統皆支援

| 功能 | Linux | macOS | Windows | FreeBSD | 附註 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| 依名稱、PID、連接埠、檔案或容器查詢 | ✅ | ✅ | ✅ | ✅ | 可一次查詢多個，任意混合 |
| 一次查看所有行程（`witr all`） | ✅ | ✅ | ✅ | ✅ | |
| 祖先鏈、已結束的父行程 | ✅ | ✅ | ✅ | ✅ | |
| 命令列、啟動時間、工作目錄 | ✅ | ✅ | ✅ | ✅ | |
| Git 儲存庫與分支 | ✅ | ✅ | ✅ | ✅ | |
| 監聽中的連接埠、連線 | ✅ | ✅ | ✅ | ✅ | |
| 發布的容器連接埠 | ✅ | ✅ | ✅ | ✅ | 追溯到連接埠背後的容器 |
| 服務管理器 | ✅ | ✅ | ✅ | ✅ | systemd、launchd、Windows 服務、rc.d；附上單元檔、plist、登錄機碼或 rc 腳本 |
| 行程管理器 | ✅ | ✅ | ✅ | ✅ | PM2、supervisord、runit、s6、NSSM 等 |
| 容器 | ✅ | ✅ | ✅ | ✅ | Docker、Podman、nerdctl 與 Kubernetes（crictl），透過它們各自的指令；Linux 與 macOS 上的 Colima；Linux 上的 Incus、LXC 與 LXD；FreeBSD 上的 jails；macOS 上 Apple 的 `container` |
| SSH 工作階段 | ✅ | ✅ | ✅ | ✅ | |
| CPU、記憶體、健康狀態 | ✅ | ✅ | ✅ | ✅ | |
| 行程受到哪些限制 | ✅ | ✅ | ✅ | ✅ | AppArmor 或 SELinux；App Sandbox、hardened runtime；完整性層級；Capsicum、MAC 標籤 |
| 警告與附註、JSON 輸出 | ✅ | ✅ | ✅ | ✅ | |
| Processes、Ports 與 Containers 分頁（TUI） | ✅ | ✅ | ✅ | ✅ | |

#### 因系統而異

| 功能 | Linux | macOS | Windows | FreeBSD | 附註 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| cron 工作 | ✅ | ✅ | ❌ | ✅ | |
| 排程 | ✅ | ✅ | ❌ | ❌ | systemd 計時器、launchd 的間隔與行事曆排程 |
| 重新啟動設定 | ✅ | ✅ | ✅ | ❌ | systemd 的 `Restart=`、launchd 的 KeepAlive、Windows 的復原動作。容器的重新啟動原則在所有系統上都會顯示 |
| 重新啟動次數 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux 上的 systemd 服務，以及所有系統上的容器。在 FreeBSD 上，僅限以 `--container` 查詢的 root 所屬 Podman 容器 |
| 日誌位置 | ✅ | ✅ | ⚠️ | ✅ | Windows：服務會指向事件檢視器，但不包含行程寫入的檔案 |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| tmux/screen 工作階段名稱 | ✅ | ✅ | ❌ | ✅ | |
| 環境變數 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 不公開其自身程式的環境變數，Windows 則不公開受保護行程的環境變數 |
| 高權限 capability | ✅ | ❌ | ❌ | ❌ | |
| 開啟的檔案（`--verbose`） | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS：數量與前十個檔案。Windows 與 FreeBSD：僅提供數量 |
| 檔案鎖、Locks 分頁 | ✅ | ✅ | ❌ | ✅ | macOS：某些資料夾需要「完整磁碟取用權限」。FreeBSD：13.2 及更新版本 |
| 行程操作（TUI） | ✅ | ✅ | ⚠️ | ✅ | Windows：終止（terminate）與強制終止（kill）相同，而且沒有掛斷與中斷 |

✅ 完整支援 | ⚠️ 部分支援 | ❌ 不支援

### 9.2 權限說明

witr 不需要 root 也能運作，但系統可能會對它隱藏其他使用者的行程。若這影響到答案，witr 會加以說明（通常以 `3` 結束）；以 `sudo` 執行，或在 Windows 上從**系統管理員**終端機執行，就能看到其餘的部分：

```bash
sudo witr [your arguments]
```

- **在 sudo 下出現 `witr: command not found`**：sudo 不會搜尋 witr 所在的資料夾（通常是 `~/go/bin`）。請指定完整路徑：`sudo "$(command -v witr)" [your arguments]`。
- **在容器中**，root 通常也看不到其他使用者的行程。請以 `--cap-add SYS_PTRACE` 啟動容器。
- **在 macOS 上**，即使使用 sudo，某些系統行程的資訊仍不公開。macOS 27 也會對重新簽署過的 witr 副本，以及在 Homebrew 建置的 tmux 中執行的 witr，隱藏其他使用者的 socket。這時 witr 會說明這一點，使用 sudo 就看得到。
- **sudo 下的容器**：除了 root 的 Podman 或 nerdctl，witr 也會查詢你自己的 rootless Podman 或 nerdctl。

> [!WARNING]
> 除非你願意把 root 權限交給對方，否則不要讓任何人免密碼以 `sudo` 執行 witr：它的互動模式可以停止或暫停任何行程。

各系統會隱藏什麼，以及 witr 以 root 身分執行時如何執行輔助程式，請見 [witr 能看到什麼](../docs/reference.md#what-witr-can-see)。

---

## 10. 贊助者

特別感謝支持 **witr** 的各位 ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
