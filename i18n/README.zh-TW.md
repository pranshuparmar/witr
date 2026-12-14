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
*在模擬的 Linux 主機上進行調查，可選擇引導式教學或自由探索的沙盒，無須安裝。*

<a href="https://pranshuparmar.github.io/witr/?lang=zh-TW"><img width="1232" alt="witr 的互動式 TUI；witr all --listening --summary --tree 說明每個正在監聽的行程，以及讓它持續執行的原因；witr --port 5000 --short 將一個連接埠經由 PM2 追溯到 node" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

系統上有東西在執行時，無論是行程、服務，還是綁定在某個連接埠上的程式，背後總有原因。這個原因往往是間接的、不明顯的，或分散在多個層次之中，例如監管程式、容器、服務或 shell。

現有工具（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）能呈現狀態與中繼資料。它們會顯示*什麼*正在執行，卻得讓使用者手動比對各工具的輸出，自行推斷*為什麼*。

**witr** 讓這層因果關係一目了然。連接埠、服務、容器與檔案最終都對應到一個 **PID**，而 witr 會回答：

1. 正在執行的是什麼？
2. 它是怎麼啟動的？
3. 是什麼讓它持續執行？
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
- 偵測你的 CPU 架構（`amd64`、`arm64`，Linux 上還有 `loong64`）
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


你可以從 Debian 與 Ubuntu 的官方套件庫（Ubuntu 26.04 以上、Debian sid 及之後的版本），以及 Kali Linux、Devuan、Raspbian 等衍生發行版安裝 **witr**：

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

**witr** 為主要的 Linux 發行版提供原生套件：[GitHub Releases 頁面](https://github.com/pranshuparmar/witr/releases/latest)上有適用於 amd64、arm64 與 loong64 的 `.deb`、`.rpm` 與 `.apk` 檔案。檔名中帶有版本號，因此以下指令會先在該版本的 `SHA256SUMS` 中查出最新的檔名，再以它驗證下載的檔案：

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
# 若要永久生效，請將上面那一行加入你的 $PROFILE
```
</details>

<details>
<summary><strong>解除安裝</strong></summary>
<br>

如果你是透過套件管理器（Homebrew、Conda 等）安裝，請使用對應的解除安裝指令（例如 `brew uninstall witr`）。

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

AI 程式設計代理（Claude Code、Codex、Cursor 等）經常遇到連接埠已被佔用、殘留的開發伺服器，以及令人摸不著頭緒的容器，並透過串接 `lsof`、`ps`、`netstat` 與 `docker ps` 來繞過問題。witr 只用一個指令就能回答同樣的問題，而且有兩項特點讓代理容易使用：

- **`--json`** 會輸出完整報告（行程本身、它的祖先鏈、啟動它的來源，以及所有警告），查詢失敗時則輸出 `{Target, Error}`。`witr all --json` 會一次對所有行程，或所有符合某個名稱或篩選條件的行程，做同樣的事。所有結構都列在 [8.3 JSON 輸出](#83-json-輸出)中。
- **結束代碼**無須解析任何文字，就能說明發生了什麼事（見 [8.1 結束代碼](#81-結束代碼)）。結束代碼 `1` 表示找到了行程且有警告；這並不代表失敗。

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

CI 工作常常因為一些 witr 用一個指令就能解釋的原因而失敗：連接埠已被服務容器或先前步驟留下的伺服器佔用、行程在自架 runner 上越積越多，或是建置過程啟動了意料之外的東西。

[setup-witr](https://github.com/pranshuparmar/setup-witr) 會在 Linux、macOS 與 Windows runner 上安裝 witr，並以該版本的校驗碼進行驗證，自 0.4.0 起也會驗證其建置證明。例如，在某個步驟失敗時解釋被佔用的連接埠：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` 可避免 witr 本身的結束代碼讓該步驟失敗（見 [8.1 結束代碼](#81-結束代碼)）。

在自架 runner 上，`witr all` 會列出工作留下、仍在執行的東西，以及每個行程為什麼還在。只要有執行，它就會以 0 結束，所以不需要 `|| true`：

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

setup-witr 的 README 中還有更多做法，例如將所有行程的快照連同工作結果一起保存。

---

## 5. 互動模式（TUI）

不帶任何引數執行 `witr`，或加上 `-i`，會開啟一個即時的終端機儀表板，包含行程、連接埠、容器與檔案鎖等分頁（Windows 上沒有 Locks 分頁）。加上目標即可直接聚焦開啟：`witr -i -p 1234` 會選取該 PID，`witr -i nginx` 會篩選行程清單，而 `-o 5432`、`-c web` 或 `-f /path` 則會開啟 Ports、Containers 或 Locks 分頁，並篩選出該目標。

### 主要功能：
- **Processes 分頁**：所有行程的即時清單，可排序、可篩選，並在側邊面板顯示目前反白行程的祖先鏈。
- **Ports 分頁**：列出監聽中的連接埠（按 `a` 則列出全部），並在側邊面板顯示擁有它們的行程。按 Enter 會開啟擁有者；若該連接埠是為某個容器發布的，則開啟該容器。
- **Containers 分頁**：將 witr 找到的所有執行環境（Docker、Podman、nerdctl、Kubernetes、Incus、LXC、LXD、FreeBSD jails、Apple 的 `container`）中正在執行的容器集中在同一個清單，每個容器都有詳細資訊檢視。
- **Locks 分頁**：整個系統的檔案鎖；按 `a` 會加入所有開啟中的檔案。會有一則附註說明掃描無法涵蓋的範圍，例如未使用 sudo 時其他使用者的鎖。
- **行程詳細資訊**：完整的祖先樹、子行程、環境變數、工作目錄、socket、開啟的檔案等。
- **行程操作**：可在清單或詳細資訊中（按 `a`）強制終止（kill）、終止（terminate）、暫停、繼續或調整優先權（renice）；確認畫面會先標明確切的行程。witr 不會對自己，或對它所在的 shell、`sudo`、tmux 或終端機執行操作。
- **自適應主題**：色彩會配合終端機的淺色或深色背景；`NO_COLOR` 或 `--no-color` 可關閉色彩。
- **自動重新整理**：每個分頁每 3 秒自動重新整理一次，系統負載高時會放慢頻率。

### 按鍵

| 位置 | 按鍵 |
|-------|------|
| 任何地方 | `1`–`4` 切換分頁（Windows 上為 `1`–`3`）；`/` 搜尋目前的分頁（按 Enter 或 Esc 離開搜尋框）；`q` 或 Esc 結束程式，Ctrl+C 則一律可以結束 |
| 清單 | ↑/↓ 移動；Enter 開啟反白的行程、連接埠的擁有者或容器；Tab、Shift+Tab、←/→ 或 `h`/`l` 在清單與其側邊面板之間移動（Processes 與 Ports 分頁）；`a` 開啟操作選單（Processes）、切換 LISTEN/ALL（Ports），或切換顯示所有開啟的檔案（Locks） |
| 排序（再按一次可反向） | Processes：`p` PID、`n` 名稱、`u` 使用者、`c` CPU、`m` 記憶體、`t` 啟動時間 · Ports：`p` 連接埠、`t` 協定、`n` 位址、`s` 狀態 · Containers：`i` ID、`n` 名稱、`r` 執行環境、`g` 映像檔、`s` 狀態 · Locks：`p` PID、`n` 行程、`t` 類型、`m` 模式、`f` 路徑 |
| 行程詳細資訊 | ↑/↓ 捲動；←/→、`h`/`l` 或 Tab 在詳細資訊與環境變數之間切換；`a` 開啟操作選單；Esc、`q` 或 Backspace 返回 |
| 操作（按 `a` 之後） | `k` 強制終止（kill）、`t` 終止（terminate）、`p` 暫停、`r` 繼續、`n` 調整優先權（renice）；接著按 `y` 確認，按 `n` 或 Esc 取消。Renice 會改為要求輸入 nice 值（−20 到 19）：按 Enter 套用，按 Esc 取消 |

也可以使用滑鼠：按一下某一列即可選取，按兩下即可開啟，按一下欄標題可排序，並可用滾輪捲動。

---

## 6. 輸出範例

> 💡 喜歡邊做邊學嗎？這些範例來自[互動式瀏覽器教學](https://pranshuparmar.github.io/witr/?lang=zh-TW)中的模擬主機，你可以在那裡親自執行，無須安裝。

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

注意：_樹狀檢視會包含目標的直接子行程（最多 10 個），並醒目標示目標行程。_

---

### 6.4 多個符合項目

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

名稱以子字串方式比對，所以 `ssh` 也會找到每個 `sshd`。`witr ssh -x` 只比對完整名稱（或完整的引數），而 `witr all ssh` 會說明每一個符合的行程（見 [6.9](#69-所有行程witr-all)）。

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
```

`--file` 會找出開啟著某個檔案的行程：可以是鎖定檔、日誌、具名管道，或 Unix socket 背後的伺服器（指伺服器本身及其已接受的連線，而非它的用戶端）。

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

目標旗標可以重複使用與混合搭配，結果會依照你輸入的順序排列，而且每種輸出模式都支援多個目標。失敗的目標會在自己的區段中顯示錯誤。

---

### 6.8 警告、詳細輸出與 JSON

警告會出現在標準報告的最後（見 6.6）。`--warnings` 只顯示警告：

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

所有 JSON 結構都列在 [8.3 JSON 輸出](#83-json-輸出)中。
</details>

---

### 6.9 所有行程（`witr all`）

`witr all` 會在同一時間點說明所有執行中的行程，每個行程得到的答案都與 witr 查詢單一行程時相同。名稱與篩選條件可將範圍縮小到符合的行程，而且每種輸出模式都可搭配使用。`--summary` 能讓你一眼看清整台機器的狀況，並依各行程持續執行的原因分組：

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

`--summary --tree` 會把所有行程畫成一棵樹，並在啟動來源改變之處，標示是什麼啟動了該行程：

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

不加 `--summary` 時，每個行程都會在分隔線下方得到與主指令相同的輸出，就像多個輸入時一樣：完整報告，或是 `--short`（每個行程一行）、`--tree`、`--warnings`（僅限有警告的行程）或 `--env`。幾個用法：

```bash
witr all nginx                      # 所有 nginx 行程（witr nginx 則會要你從中挑一個）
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

位置引數是行程名稱，以子字串方式比對。witr 會先依行程本身的名稱尋找，只有在沒有任何行程叫這個名稱時，才會比對命令列（腳本名稱、引數）。`--exact` 會比對完整名稱，或完整的引數或路徑片段（例如 `/srv/app.py` 中的 `app.py`）。

`--pid`、`--port` 與 `--container` 也接受以逗號分隔的清單（`--pid 1234,5678`）；`--file` 則每個旗標只接受一個路徑，因為路徑中可能含有逗號。

`--container` 會比對容器的名稱、映像檔、指令、Compose 專案或服務，或是它的 ID（或至少 4 個字元的 ID 前綴）。若符合的只有已停止的容器，witr 會列出它們的名稱（結束代碼 `2`）。每個執行環境有 10 秒可以回應；若有執行環境未回應且沒有其他符合項目，witr 會表示無法判斷（結束代碼 `5`），而不會說容器不存在。

未指定目標時，witr 會開啟 TUI。若沒有終端機（腳本、管線、CI），或指定了 `--json` 等輸出模式卻沒有目標，它會以結束代碼 `4` 結束，並要求你指定目標；`-i` 搭配輸出模式同樣會以 `4` 結束。

只有在輸出到終端機時才會使用色彩。`--no-color`，或設定為任意值的 `NO_COLOR` 環境變數，都會關閉色彩，TUI 也一樣。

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

- 位置引數是行程名稱，比對方式與主指令相同。
- 重複使用同一個篩選條件時，符合其中任一值即可（`--user root --user www-data`）；不同的篩選條件則必須全部符合。空值（在 `PID` 未設定時使用 `--pid "$PID"`）會被視為錯誤（結束代碼 `4`），絕不會變成悄悄符合所有行程的篩選條件。
- 名稱、`--pid`、`--port`、`--file` 與 `--container` 會預先挑出行程，因此 `witr all nginx` 的成本與 `witr nginx` 差不多。
- `--container` 會選取容器中的所有行程。這需要它們在這台主機上執行（Linux、FreeBSD jails）；若容器位於虛擬機器中（Docker Desktop、macOS、Windows），請使用 `witr --container <name>`。
- `--port` 找到的結果與 `witr --port` 相同，包括發布的連接埠背後的容器。
- 無論使用哪種檢視，`--warnings` 一律只保留有警告的行程；`--summary --tree` 會畫出一棵樹。
- witr 本身與核心執行緒會被排除。無法讀取的行程會列在最後（`Not read`）；若篩選條件可能因權限不足而遺漏行程，或指定的 `--user` 不存在、`--parent` 並未執行，會有一則 `Note` 說明。

---

## 8. 輸出行為

### 8.1 結束代碼

witr 會回傳有意義的結束代碼，方便用於腳本、CI 管線與監控：

| 代碼 | 意義 |
|------|---------|
| 0 | 正常：找到行程，沒有警告 |
| 1 | 警告：找到行程，但有一則或多則警告 |
| 2 | 找不到：沒有符合的行程、服務或容器 |
| 3 | 權限遭拒：權限不足（請以 sudo 重試；見 [9.2](#92-權限說明)） |
| 4 | 輸入無效：引數錯誤或比對結果不明確 |
| 5 | 內部錯誤：發生非預期的失敗，或容器執行環境未及時回應 |
| 6 | 原因不明：找到行程，但無法追查是什麼啟動了它（其警告會說明原因）。Windows 上不使用此代碼，因為這種情況在 Windows 上很常見 |

有多個目標時，以最嚴重的結果為準。「原因不明」的嚴重程度高於警告，但低於所有失敗（2 到 5）。

只要有執行，`witr all` 就會以 `0` 結束，因為幾乎每台機器上都有帶警告的行程。當它的名稱、`--pid`、`--port`、`--file` 或 `--container` 沒有符合任何行程時，會以 `2` 結束（若行程可能對你隱藏，則為 `3`）；輸入錯誤時為 `4`；無法讀取行程清單時則為 `5`（或 `3`）。使用 `--json` 時，stdout 一律是快照文件，原因則記錄在 `Errors` 中。

#### 使用範例：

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

### 8.2 標準輸出的各區段

#### 目標（Target）

使用者查詢的對象。

#### 行程（Process）

執行檔、PID、使用者、指令、啟動時間與重新啟動次數（來自 systemd 或容器執行環境，並附上容器的重新啟動原則）；若行程位於容器中，還會顯示其容器、映像檔、發布的連接埠與 Compose 專案。在 Windows 上，若完整性層級不是一般的 Medium，使用者欄位會一併顯示該層級（系統管理員顯示為 `(elevated)`）；在 Linux 上，受限的行程會有一行 `Security`，顯示其 AppArmor 設定檔或 SELinux 情境。

時間以本地時區顯示；可用 `TZ` 指定其他時區（`Europe/Berlin`，或 `UTC+3` 這類 POSIX 規則），Windows 除外。

#### 存在原因（Why It Exists）

一條具因果關係的祖先鏈，說明該行程是如何產生的。
這正是 witr 的核心價值。

若啟動它的行程已經結束，鏈條會以 `? (original parent exited)` 標示斷點，而不會把它歸功於收養它的行程。

#### 來源（Source）

負責啟動或監管該行程的主要系統（盡力而為）。

範例：

- systemd 單元，由計時器觸發的服務會附上排程資訊（Linux）
- launchd 服務，附上排程或觸發條件的細節（macOS）
- SSH 工作階段（含遠端 IP 與終端機）
- docker 容器
- 行程管理器（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron 工作
- 互動式 shell（可偵測 tmux/screen 工作階段）
- Snap/Flatpak 沙盒（Linux）

cron 工作，或由行程管理器維持執行的程式，會歸屬於 cron 或該管理器；說明中會指出由誰執行該管理器（例如 `which systemd runs as cron.service`）。

**Logs** 這一行會說明該到哪裡讀取來源的日誌：systemd 用 `journalctl`，容器用執行環境的 `logs` 指令，launchd 工作則是其輸出檔案或統一日誌（unified log），Windows 服務用事件檢視器，rc.d 用 `/var/log/messages`，另外還有 cron 的日誌、`pm2 logs <app>` 或 `supervisorctl tail <program>`。

只會選出**一個主要來源**。若原本的父行程已經結束，而行程本身的任何資訊（其容器、服務單元、工作階段或 launchd 工作）都無法解釋它，來源會是 `unknown`，而不是用猜的；若來源是 init，則維持 `init`，並註明 init 只是收養了它。

#### 情境資訊（盡力而為）

- 工作目錄
- Git 儲存庫名稱與分支
- Socket：先列出監聽中的 socket，各自附上已接受的連線數，再列出其他 socket；連線會以 `local → remote` 顯示
- 綁定於公開或私有位址

#### 警告（Warnings）

不具阻斷性的觀察結果：

- 行程是殭屍行程（defunct）或已停止（T 狀態；在 Windows 上為已暫停）
- 行程的 CPU 使用量高（累計 CPU 時間超過 2 小時）或記憶體使用量高（RSS >1GB）
- 行程正在公開介面（0.0.0.0 或 ::）上監聽
- 行程以 root 身分執行
- 非 root 行程具有危險的 Linux capability（CAP_SYS_ADMIN、CAP_SYS_PTRACE 等）
- 服務或容器已重新啟動超過 5 次
- 未偵測到已知的監管程式或服務管理器
- 原本的父行程已結束，因此無法追查是什麼啟動了該行程（會取代上一項顯示）
- 行程已執行超過 90 天
- 行程從可疑的工作目錄執行（`/tmp` 或 `/var/tmp`；若行程並非由服務管理器啟動，則 `/` 也算）
- 行程執行的是位於暫存目錄（`/tmp`、`/var/tmp` 或 `/dev/shm`）中的執行檔
- 容器未設定健康檢查
- 服務名稱與行程名稱不符（不適用於 Windows 服務，因為其名稱並非程式名稱）
- 行程從已刪除的執行檔執行
- 函式庫注入跡象（Linux 與 FreeBSD 上的 `LD_PRELOAD`，macOS 上的 `DYLD_*`）

---

### 8.3 JSON 輸出

`--json` 是為腳本與工具設計的，其輸出是一份契約：

- **穩定不變**：欄位名稱、其意義與型別。新版本可能會新增欄位，因此請忽略任何你不認得的欄位。
- **不屬於契約範圍**：欄位順序、空白字元，以及供人閱讀之文字的措辭（`Error`、`Note`、`Description` 與警告訊息）。請依據欄位與結束代碼進行比對，而不是依據句子。
- **空值**可能是 `null`、空清單，或直接省略。
- **破壞性變更**（重新命名、移除欄位或變更欄位型別）只會在版本說明中明確指出的版本中推出。有一項測試會鎖定每種結構的每個欄位，因此不小心重新命名欄位會導致建置失敗。

| 指令 | 輸出 |
|---------|--------|
| `witr <target> --json` | 完整報告：`Target`、`Process`、`Ancestry`、`Source`、`Warnings` 等。不包含環境變數：請使用 `--env --json` |
| `--short --json` | 由鏈條頂端到該行程的 `{PID, Command}` 清單；若啟動它的行程已結束，會附上 `PPID` 與 `ParentExited`；行程本身的項目還會標明它所回應的 `Target` |
| `--tree --json` | `{Target, Ancestry, Children}`，每一項都是由相同項目組成的清單 |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| 行程不可見的容器 | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`；此處的 `Target` 是文字標籤（`container <name>` 或 `port <n>`），而不是 `{Type, Value}` |
| 查詢失敗 | `{Target, Error}`，若目標不明確則另含 `Matches` |
| 多個目標 | 由上述結構組成的清單，每個目標一項，依指定順序排列 |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`。`Processes` 中每個行程一項，依 PID 排序，結構與所用模式相同（`--short`、`--tree`、`--warnings` 與 `--env` 的結構不含 `Target`；完整報告的 `Target` 則是 PID）。`Total` 計算的是篩選前的所有行程；`Errors` 列出無法讀取的行程（`{PID, Command, Error}`）、找不到任何結果的目標（`{Target, Error}`），或執行無法開始的原因；`Notes` 說明結果可能因權限不足而遺漏哪些內容 |
| `witr all --summary --json` | 同上，但以 `Sources` 取代 `Processes`：每個來源一個 `{Type, Name, Count, PIDs, WarningPIDs, Commands}` |
| `witr all --summary --tree --json` | 同上，但以 `Tree` 取代 `Processes`：巢狀的 `{PID, Command, Source, Warnings, Children}`；父行程已結束時附上 `PPID` 與 `ParentExited`；僅為了連接符合的行程而顯示的祖先行程則帶有 `Context` |

---

## 9. 平台支援

- **Linux**（x86_64、arm64、loong64）：完整支援所有功能（`/proc`）。
- **macOS**（x86_64、arm64）：使用 `ps`、`lsof`、`netstat`、`sysctl`、`launchctl`。
- **Windows**（x86_64、arm64）：原生 Win32 API（ToolHelp32、PSAPI、Service Control Manager）。不依賴 PowerShell 或 WMI。
- **FreeBSD**（x86_64、arm64）：讀取核心的行程表（`kern.proc.*`、`kern.lockf`），並使用 `ps`、`sockstat`、`netstat`、`jls`、`service`。

---

### 9.1 功能相容性對照表

| 功能 | Linux | macOS | Windows | FreeBSD | 附註 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **行程選取** |
| 依名稱 | ✅ | ✅ | ✅ | ✅ | |
| 依 PID | ✅ | ✅ | ✅ | ✅ | |
| 依連接埠 | ✅ | ✅ | ✅ | ✅ | |
| 依檔案 | ✅ | ✅ | ✅ | ✅ | |
| 依容器 | ✅ | ✅ | ✅ | ✅ | PATH 中須有該執行環境的 CLI。 |
| 多個或混合輸入 | ✅ | ✅ | ✅ | ✅ | |
| 精確比對 | ✅ | ✅ | ✅ | ✅ | |
| 完整命令列 | ✅ | ✅ | ✅ | ✅ | |
| 行程啟動時間 | ✅ | ✅ | ✅ | ✅ | |
| 工作目錄 | ✅ | ✅ | ✅ | ✅ | |
| 環境變數 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 不公開其自身程式（`/bin/zsh`）的環境變數；Windows 對受保護的行程，連系統管理員也無法讀取其環境變數。 |
| **網路** |
| 監聽中的連接埠 | ✅ | ✅ | ✅ | ✅ | |
| 連線（遠端端點） | ✅ | ✅ | ✅ | ✅ | |
| 綁定位址 | ✅ | ✅ | ✅ | ✅ | |
| 連接埠 → PID 解析 | ✅ | ✅ | ✅ | ✅ | |
| 連接埠 → 容器（備援） | ✅ | ✅ | ✅ | ✅ | 由 PID 1（socket activation）、容器連接埠轉發程式（`docker-proxy`、Docker Desktop、Podman、RootlessKit）佔用，或沒有任何行程佔用的連接埠，會追溯到其背後的服務或容器。 |
| **服務偵測** |
| 服務管理器 | ✅ | ✅ | ✅ | ✅ | Linux：systemd，macOS：launchd，Windows：服務，FreeBSD：rc.d |
| 服務說明 | ✅ | ✅ | ✅ | ✅ | Linux：`Description`，macOS：`Comment`，Windows：`Display Name`，FreeBSD：`rc` 標頭 |
| 設定來源 | ✅ | ✅ | ✅ | ✅ | Linux：Unit 檔，macOS：Plist，Windows：登錄機碼，FreeBSD：rc 腳本 |
| 日誌位置 | ✅ | ✅ | ✅ | ✅ | Linux：journalctl，macOS：launchd 輸出檔案或統一日誌，Windows：事件檢視器，FreeBSD：`/var/log/messages`；容器與 PM2 則各平台皆支援。 |
| 監管程式 | ✅ | ✅ | ✅ | ✅ | |
| 容器 | ✅ | ✅ | ✅ | ✅ | Docker（含 Compose）、Podman、nerdctl、Kubernetes（crictl）、containerd；macOS 與 Linux 上的 Colima；Linux 上的 Incus、LXC 與 LXD；FreeBSD 上的 jails；macOS 上 Apple 的 `container`。 |
| SSH 工作階段偵測 | ✅ | ✅ | ✅ | ✅ | 偵測遠端 IP 與終端機。 |
| tmux/screen 偵測 | ✅ | ✅ | ❌ | ✅ | 在來源中顯示工作階段名稱。 |
| 排程偵測 | ✅ | ✅ | ❌ | ❌ | Linux：systemd 計時器，macOS：launchd 的間隔或行事曆排程。 |
| 重新啟動次數 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux 上的 systemd 服務；以及任何執行 Docker、Podman、nerdctl 或 Kubernetes 之處的容器。在 FreeBSD 上，僅限以 `--container` 查詢的 root 所屬 Podman 容器。 |
| 父行程結束偵測 | ✅ | ✅ | ⚠️ | ✅ | Windows 會標示斷點但不發出警告，因為其啟動程式經常會自行結束。 |
| Snap/Flatpak 偵測 | ✅ | ❌ | ❌ | ❌ | |
| **健康狀態與診斷** |
| CPU 使用量偵測 | ✅ | ✅ | ✅ | ✅ | |
| 記憶體使用量偵測 | ✅ | ✅ | ✅ | ✅ | |
| 健康狀態偵測 | ✅ | ✅ | ✅ | ✅ | |
| 開啟的檔案／控制代碼 | ✅ | ⚠️ | ⚠️ | ✅ | macOS 與 Windows：僅提供數量。 |
| 檔案鎖 | ✅ | ✅ | ❌ | ✅ | macOS：若未授予「完整磁碟取用權限」，隱私保護資料夾（桌面、文件、下載項目、iCloud）中的檔案，以及其他卷宗或網路檔案系統上的檔案都不會被檢查；會有一則附註列出其數量。FreeBSD：13.2 及更新版本。 |
| 已刪除執行檔偵測 | ✅ | ✅ | ✅ | ✅ | 執行檔不存在時發出警告。 |
| Capability 警告 | ✅ | ❌ | ❌ | ❌ | 對非 root 行程具有的危險 capability 發出警告。 |
| 安全性情境 | ✅ | ❌ | ✅ | ❌ | Linux：AppArmor 設定檔或 SELinux 情境；Windows：完整性層級（elevated、system、low）。 |
| **情境資訊** |
| Git 儲存庫／分支偵測 | ✅ | ✅ | ✅ | ✅ | |
| **互動模式（TUI）** |
| Processes 分頁 | ✅ | ✅ | ✅ | ✅ | |
| Ports 分頁 | ✅ | ✅ | ✅ | ✅ | |
| Containers 分頁 | ✅ | ✅ | ✅ | ✅ | |
| Locks 分頁 | ✅ | ✅ | ❌ | ✅ | 切換鍵（`a`）可顯示所有開啟的檔案。 |
| 行程詳細資訊 | ✅ | ✅ | ✅ | ✅ | |
| 行程操作 | ✅ | ✅ | ✅ | ✅ | Windows：Terminate 等同於 Kill；Renice 設定的是優先順序類別。 |

**圖例**：✅ 完整支援 | ⚠️ 部分或有限支援 | ❌ 不支援

---

### 9.2 權限說明

#### Linux/FreeBSD

witr 會檢查系統目錄，這可能需要較高的權限。

如果沒有看到預期的資訊，請嘗試以 sudo 執行 witr：

```bash
sudo witr [your arguments]
```

在 Linux 上若沒有 root 權限，被其他使用者的行程佔用的連接埠只會顯示它屬於哪個使用者，而不會顯示是哪個行程；而當你看得到的行程都沒有開啟某個不屬於你的檔案時，witr 會表示可能是其他使用者的行程開啟了它（結束代碼 `3`）。FreeBSD 在沒有 root 權限時也會顯示所有使用者的 socket，除非 `security.bsd.see_other_uids` 或 `see_other_gids` 設為 0，或在有 jail 執行時 `see_jail_proc` 設為 0：此時 witr 會表示它看不到哪些 socket，並以 `2` 結束（可用 sudo 確認）。有 root 權限時，沒有任何行程佔用的連接埠會回報為找不到（結束代碼 `2`）：在 WSL 上，這通常是另一個發行版中的行程，因為所有發行版共用同一個網路。Rootless 的 Podman 與 nerdctl 容器屬於執行它們的使用者：在 `sudo` 下，witr 除了詢問 root 的執行環境，也會詢問該使用者的執行環境；若以 root 身分執行而未透過 `sudo`，則會詢問每個有 rootless 容器正在執行的使用者的執行環境。在 FreeBSD 上，由於 Podman 沒有 rootless 模式，witr 只會以 root 身分執行 Podman。

在容器中，root 通常沒有 `CAP_SYS_PTRACE`，因此 Linux 會像對待其他任何人一樣，對它隱藏其他使用者行程的詳細資訊；這時 witr 會指出缺少的是這項 capability，而不是建議使用 sudo（結束代碼 `3`）。請以 `--cap-add SYS_PTRACE` 啟動容器，讓 witr 能看到所有行程。

#### macOS

某些操作可能需要較高的權限：

```bash
sudo witr [your arguments]
```

注意：由於 macOS 的系統完整性保護（SIP），即使使用 sudo，某些系統行程的詳細資訊也可能無法存取。

沒有 root 權限時，witr 會自行讀取 macOS 的 socket 表，因此能看到所有使用者的監聽 socket。但在下列情況下，macOS 27 會對 witr 隱藏這些資訊：witr 只經過 ad-hoc 簽署或自我簽署（以 `go install` 或 `go build` 產生的版本，或經過重新簽署的版本）、witr 在經 ad-hoc 簽署的程式（例如由 Homebrew 建置的 tmux）底下執行，或在 Rosetta 下執行 Intel 版本（請改用 arm64 版本）；此時 witr 會表示其他使用者的 socket 已被隱藏（結束代碼 `3`）。macOS 也不公開其自身程式（例如 `/bin/zsh`）的環境變數，`--env` 會說明這一點。

#### 以 root 執行 witr（Linux、macOS、FreeBSD）

以 root 身分執行時，witr 只會從僅有 root 能修改的資料夾中，以 root 身分執行 `docker`、`crictl` 或 `tmux` 等輔助程式，並略過 Homebrew 資料夾或你家目錄中的副本。若找不到這樣的副本，它會以執行 `sudo` 的使用者身分執行這些程式（若沒有透過 `sudo`，則完全不執行）。在 Mac 上，這表示在 `sudo` 下，Docker Desktop 的 `docker` 會以你的身分執行，而你的容器正是在那裡。

除非你願意把 root 權限交給對方，否則不要讓任何人免密碼以 `sudo` 執行 witr：它的互動模式可以停止或暫停任何行程。

#### Windows

若要查看其他使用者的行程及系統服務的詳細資訊，請以**系統管理員**身分執行終端機。

```powershell
# 在以系統管理員身分執行的 PowerShell 中執行
.\witr.exe [your arguments]
```

Windows 不會告知 UDP socket 是否已連線，因此位於 49152 以上連接埠（Windows 分配給用戶端的範圍）的 UDP socket 不會被視為監聽中（不會產生公開介面警告，也不會符合 `witr all --listening`）。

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
