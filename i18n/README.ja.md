<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · **日本語** · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>これは[英語版 README](../README.md) の翻訳です。英語版が基準となる文書で、こちらより新しい場合があります。</sub>

# witr

### これはなぜ動いているのか？
あらゆるプロセス、ポート、コンテナ、ファイルを、それを起動した正確な連鎖までさかのぼって追跡します。<br>
コマンド 1 つで、機械可読な JSON で、または[インタラクティブな TUI](#5-インタラクティブモードtui) で使えます。

[![最新リリース](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr アクション](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![対応プラットフォーム](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-対応プラットフォーム) <br> [![パッケージマネージャー](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift の pranshuparmar/witr" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift の月間 Go リポジトリ第 1 位" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News の 2025 年 12 月の月間 Show HN 第 1 位" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - これはなぜ動いているのか？プロセス、ポート、コンテナ、ファイルを追跡 | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-すべてのプロセスwitr-all) で全プロセスを一度に &nbsp;·&nbsp; 🤖 [**AI エージェント**](#3-ai-コーディングエージェントで-witr-を使う)に JSON とスキル &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-github-actions-で-witr-を使う) で setup-witr

### 🎮 [**ブラウザで witr を試す →**](https://pranshuparmar.github.io/witr/?lang=ja)
*シミュレートされた Linux マシンを、ガイド付きチュートリアルまたは自由に操作できるサンドボックスで調査できます。インストールは不要です。*

<a href="https://pranshuparmar.github.io/witr/?lang=ja"><img width="1232" alt="witr のインタラクティブな TUI、待ち受け中のすべてのプロセスとそれを動かし続けているものを説明する witr all --listening --summary --tree、PM2 を経由して node までポートを追跡する witr --port 5000 --short" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**目的**](#1-目的) • [**インストール**](#2-インストール) • [**AI エージェント**](#3-ai-コーディングエージェントで-witr-を使う) • [**GitHub Actions**](#4-github-actions-で-witr-を使う) • [**TUI**](#5-インタラクティブモードtui)
<br>
[**出力例**](#6-出力例) • [**フラグ**](#7-フラグとオプション) • [**出力の仕様**](#8-出力の仕様) • [**プラットフォーム**](#9-対応プラットフォーム) • [**スポンサー**](#10-スポンサー)

</div>

---

## 1. 目的

**witr** は、ただ 1 つの問いに答えるために存在します。

> **これはなぜ動いているのか？**

システム上で何かが動いているとき、それがプロセスであれ、サービスであれ、ポートにバインドされた何かであれ、必ず原因があります。その原因は間接的だったり、分かりにくかったり、スーパーバイザー、コンテナ、サービス、シェルといった複数の層にまたがっていたりすることがよくあります。

既存のツール（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）は、状態やメタデータを表示します。*何が*動いているかは分かりますが、*なぜ*動いているかは、ユーザーが複数のツールの出力を手作業で突き合わせて推測するしかありません。

**witr** はその因果関係を明確にします。ポート、サービス、コンテナ、ファイルはすべて **PID** にたどり着きます。そのうえで witr は次の問いに答えます。

1. 何が動いているのか？
2. どのように起動したのか？
3. 何がそれを動かし続けているのか？
4. どのようなコンテキストに属しているのか？
5. このシステムでほかに何が動いていて、それはなぜか？

答えは、人が読みやすい 1 つのレポート、スクリプトや AI エージェント向けの JSON、または**インタラクティブな TUI ダッシュボード**として得られます。

```bash
witr node                 # この node プロセスはなぜ動いているのか？
witr --port 8080          # ポート 8080 を使っているのは何で、なぜなのか？
witr --pid 1234 --tree    # 祖先と子プロセスをツリーで表示
witr --container redis    # コンテナを Docker、Podman、Kubernetes などから横断的に検索
witr all --summary --tree # マシン上のすべてのプロセスと、それぞれが動いている理由
witr --port 8080 --json   # 同じ答えをスクリプトや AI エージェント向けに出力
witr                      # インタラクティブな TUI ですべてを閲覧
```

> 📖 witr が生まれた経緯に興味がある方は、[こちらのストーリーをお読みください](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

---

## 2. インストール

witr は、Linux、macOS、FreeBSD、Windows 向けの単一の静的バイナリとして配布されています。 0.4.0 以降、各リリースの `SHA256SUMS` に記載されたすべてのファイルには[ビルドの構成証明](https://github.com/pranshuparmar/witr/attestations)も付いています。これは、witr 自身のリリースワークフローがそのファイルをビルドしたことを示す署名付きの記録です。確認方法は[手動インストール](#23-ソースからのインストールと手動インストール)を参照してください。

多くのディストリビューションやパッケージマネージャーでもパッケージ化されています（状況は [Repology](https://repology.org/project/witr/versions) を参照）。コミュニティによるパッケージは、GitHub のリリースより遅れる場合があります。

> [!TIP]
> パッケージマネージャー（Homebrew、Conda、Winget など）を使っている場合は、更新が簡単になるため、そちらからのインストールをおすすめします。それ以外の場合は、インストールスクリプトを使うのが最も手早い方法です。

---

### 2.1 クイックインストール

#### Unix（Linux、macOS、FreeBSD）

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>スクリプトの詳細</summary>

このスクリプトは次の処理を行います。
- オペレーティングシステム（`linux`、`darwin`、`freebsd`）を検出します
- CPU アーキテクチャ（`amd64`、`arm64`、Linux の場合は `loong64` も）を検出します
- 最新リリースのバイナリと man ページをダウンロードします
- リリースの `SHA256SUMS` と照合して検証し、一致しなければ中止します
- `/usr/local/bin/witr` にインストールします
- man ページ（`witr.1` と、`witr-all.1` のようなサブコマンドごとのページ）を `/usr/local/share/man/man1/` にインストールします

FreeBSD では、このスクリプトに `bash` と `curl` が必要ですが、ベースシステムには含まれていません。先に `pkg install bash curl` を実行するか、`pkg install witr`（後述）で witr をインストールしてください。

`~/.local` など別の場所にインストールするには（sudo は不要です）、`bash` の実行時に `INSTALL_PREFIX` を設定します。

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows（PowerShell）

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>スクリプトの詳細</summary>

このスクリプトは次の処理を行います。
- CPU アーキテクチャ（`amd64`、`arm64`）を検出します
- 最新リリースの zip をダウンロードします
- リリースの `SHA256SUMS` と照合して検証し、一致しなければ中止します
- `witr.exe` を `%LocalAppData%\witr\bin` に展開します
- そのフォルダーをユーザーの `PATH` に追加します

</details>

---

### 2.2 パッケージマネージャー

<details>
<summary><strong>APT（Debian、Ubuntu と派生ディストリビューション）</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


**witr** は、Debian と Ubuntu の公式リポジトリ（Ubuntu 26.04 以降、Debian sid 以降）のほか、Kali Linux、Devuan、Raspbian などの派生ディストリビューションからインストールできます。

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew（macOS、Linux）</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


macOS または Linux では、[Homebrew](https://brew.sh/) を使って **witr** をインストールできます。

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts（macOS）</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


macOS では、[MacPorts](https://www.macports.org/) を使って **witr** をインストールできます。

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda（macOS、Linux、Windows）</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


macOS、Linux、Windows では、[conda](https://docs.conda.io/en/latest/)、[mamba](https://mamba.readthedocs.io/en/latest/)、[pixi](https://pixi.prefix.dev/latest/) を使って **witr** をインストールできます。

```bash
conda install -c conda-forge witr
# または mamba を使う場合
mamba install -c conda-forge witr
# または pixi を使う場合
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux（AUR）</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Arch Linux とその派生ディストリビューションでは、[AUR パッケージ](https://aur.archlinux.org/packages/witr-bin)からインストールします。

```bash
yay -S witr-bin
# または paru を使う場合
paru -S witr-bin
# またはお好みの AUR ヘルパーを使用
```
</details>

<details>
<summary><strong>Winget（Windows）</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


[winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) を使って **witr** をインストールできます。

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM（クロスプラットフォーム）</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

[npm](https://www.npmjs.com/package/@pranshuparmar/witr) を使って **witr** をインストールできます。

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


FreeBSD では、[FreshPorts の port](https://www.freshports.org/sysutils/witr/) から **witr** をインストールできます。

```bash
pkg install witr
# または
pkg install sysutils/witr
```

または、Ports からビルドします。

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey（Windows）</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


[Chocolatey](https://community.chocolatey.org) を使って **witr** をインストールできます。

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop（Windows）</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


[Scoop](https://scoop.sh) を使って **witr** をインストールできます。

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


[AOSC OS のリポジトリ](https://packages.aosc.io/packages/witr)から **witr** をインストールできます。

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


[GNU Guix のリポジトリ](https://packages.guix.gnu.org/packages/witr/)から **witr** をインストールできます。

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs（NixOS、Nix）</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

[nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) から **witr** をインストールできます。

```bash
# 一時的なシェルで試す
nix-shell -p witr

# または、プロファイルにインストール
nix profile install nixpkgs#witr
```

NixOS では、システム設定に追加します。

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo（gentoo-zh オーバーレイ）</strong></summary>
<br>


Gentoo では、**witr** は [gentoo-zh](https://github.com/microcai/gentoo-zh) コミュニティオーバーレイ（[パッケージ](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)）にあり、ソースからビルドされます。

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

テスト用のキーワードが付いているため、安定版のシステムでは先に受け入れてください。

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget（Linux）</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

[uniget](https://uniget.dev/) を使って **witr** をインストールできます。

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua（macOS、Linux、Windows）</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

[aqua](https://aquaproj.github.io/) を使って **witr** をインストールできます。

```bash
# パッケージを追加
aqua g -i pranshuparmar/witr

# aqua.yaml に記載されたパッケージをインストール
aqua i
```
</details>

<details>
<summary><strong>Brioche（Linux）</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

[brioche](https://brioche.dev/) を使って **witr** をインストールできます。

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise（macOS、Linux、Windows）</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

[mise](https://mise.jdx.dev/) を使って **witr** をインストールできます。

```bash
mise use -g witr
# 2026.7.18 より古い mise の場合
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx（macOS、Linux）</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

[pkgx](https://pkgx.sh/) の `pkgm` を使って **witr** をインストールできます。

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>ビルド済みパッケージ（deb、rpm、apk）</strong></summary>
<br>

**witr** は、主要な Linux ディストリビューション向けのネイティブパッケージを提供しています。[GitHub のリリースページ](https://github.com/pranshuparmar/witr/releases/latest)に、amd64、arm64、loong64 向けの `.deb`、`.rpm`、`.apk` ファイルがあります。ファイル名にはバージョンが含まれるため、次のコマンドはリリースの `SHA256SUMS` から最新のファイル名を調べ、ダウンロードしたファイルをそれと照合して検証します。

```bash
FORMAT=deb   # deb、rpm、apk のいずれか
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS
PKG=$(grep -o "witr-[^ ]*-linux-${ARCH}\.${FORMAT}\$" SHA256SUMS)
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/${PKG}" -o "${PKG}"
grep " ${PKG}\$" SHA256SUMS | sha256sum -c -
```

続いてインストールします。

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

### 2.3 ソースからのインストールと手動インストール

<details>
<summary><strong>Go（クロスプラットフォーム）</strong></summary>
<br>

最新バージョンをソースから直接インストールできます。

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Go 1.26 以降が必要です。`witr` は `$(go env GOBIN)`（未設定の場合は `$(go env GOPATH)/bin`）に配置されるため、そのディレクトリを `PATH` に含めておく必要があります。
</details>

<details>
<summary><strong>手動インストール</strong></summary>
<br>

手動でインストールする場合は、お使いのプラットフォームに応じて次の簡単な手順に従ってください。

**Unix（Linux、macOS、FreeBSD）**

```bash
# 1. OS とアーキテクチャを判定
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

# 2. バイナリを SHA256SUMS に記載された名前のままダウンロードし、SHA256SUMS もダウンロード
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. チェックサムを検証（任意。OK と表示されなければここで中止）
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# GitHub CLI があれば、witr のリリースワークフローがビルドしたことも確認（witr 0.4.0 以降）
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. 名前を変更してインストール
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. man ページをインストール（任意）：witr.1 と、witr-all.1 のようなサブコマンドごとのページ
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. 後片付け
rm SHA256SUMS
```

**Windows（PowerShell）**

```powershell
# 1. アーキテクチャを判定
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. zip をダウンロード
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. チェックサムを検証（任意。OK と表示されなければここで中止）
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# GitHub CLI があれば、witr のリリースワークフローがビルドしたことも確認（witr 0.4.0 以降）
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. zip を専用のフォルダーに展開
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. ローカルの bin ディレクトリにインストール
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. ユーザーの Path に追加（永続的）
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. 後片付け
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 インストールせずに実行する

<details>
<summary><strong>Nix</strong></summary>
<br>

Nix を使っている場合は、nixpkgs のビルド済みパッケージで **witr** をインストールせずに実行できます。

```bash
nix run nixpkgs#witr -- --help
```

または、witr 自身の flake を使ってソースからビルドします。

```bash
nix run github:pranshuparmar/witr -- --help
```

代わりに flake のビルドをプロファイルへインストールするには、次のようにします。man ページとシェル補完もインストールされます。

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

[pixi](https://pixi.prefix.dev/latest/) を使っている場合は、Linux、macOS、Windows でインストールせずに実行できます。

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

[pkgx](https://pkgx.sh/) を使っている場合は、macOS、Linux でインストールせずに実行できます。

```bash
pkgx witr --help
```
</details>

---

### 2.5 その他の操作

<details>
<summary><strong>インストールの確認</strong></summary>
<br>

```bash
witr --version
man witr    # Linux、macOS、FreeBSD
```
</details>

<details>
<summary><strong>シェル補完</strong></summary>
<br>

`witr` は、サブコマンドとフラグ、`--pid` と `--parent` には実行中の PID、`--port` には待ち受け中のポート、そして `witr all --source` の値を補完します。deb、rpm、apk の各パッケージ、Homebrew、Nix flake は Bash、Zsh、Fish 用のスクリプトをインストールします。それ以外の場合は、お使いのシェルに合わせて次の行を追加してください。

**Bash**（`bash-completion` パッケージが必要です。macOS では、Zsh を使うか、Homebrew の `bash` と `bash-completion@2` を使ってください）
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

1 行目は `compinit` を有効にします。`~/.zshrc` ですでに実行している場合は省略してください。

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# 永続化するには：
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# 永続化するには、上の行を $PROFILE に追加します
```
</details>

<details>
<summary><strong>アンインストール</strong></summary>
<br>

パッケージマネージャー（Homebrew、Conda など）でインストールした場合は、それぞれのアンインストールコマンド（例：`brew uninstall witr`）を使ってください。

スクリプトまたは手動でインストールした **witr** を完全に削除するには、次のようにします。

**Unix（Linux、macOS、FreeBSD）**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

`INSTALL_PREFIX` を指定してインストールした場合は、`/usr/local` の代わりにそのフォルダーを使ってください（自分が所有するフォルダーなら `sudo` は不要です）。

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# ユーザーの PATH からインストールディレクトリを削除
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. AI コーディングエージェントで witr を使う

AI コーディングエージェント（Claude Code、Codex、Cursor など）は、使用中のポート、残ったままの開発サーバー、正体の分かりにくいコンテナに頻繁に遭遇し、`lsof`、`ps`、`netstat`、`docker ps` を次々に組み合わせて回避しています。witr なら同じ問いにコマンド 1 つで答えられます。さらに、次の 2 点によってエージェントからも使いやすくなっています。

- **`--json`** は完全なレポート（プロセス、その祖先チェーン、起動元、警告）を出力し、検索に失敗した場合は `{Target, Error}` を出力します。`witr all --json` は、すべてのプロセス、または名前やフィルターに一致するすべてのプロセスについて、同じことを一度に行います。すべての形式は [8.3 JSON 出力](#83-json-出力)に一覧があります。
- **終了コード**で、テキストを解析しなくても何が起きたかが分かります（[8.1 終了コード](#81-終了コード)を参照）。終了コード `1` は、プロセスが見つかり、警告があることを意味します。失敗ではありません。

プロジェクトのエージェント向け指示ファイル（`AGENTS.md`、`CLAUDE.md` など）に、次のような短いメモを追加してください。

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

### 公式エージェントスキル

より詳しいガイダンスが必要なら、公式スキルをインストールしてください。このスキルは、状況に合ったコマンドの選び方、JSON と終了コードの読み方をエージェントに伝え、witr が見つけたものを停止する前にユーザーに確認するよう指示します。なお、`witr` バイナリ自体は別途インストールしておく必要があります。

- **Claude Code**：`/plugin marketplace add pranshuparmar/witr` を実行してから、`/plugin install witr@witr` を実行します。
- **Agent Skills を読み込むその他のエージェント、または手動インストール**：[`plugins/witr/skills/witr`](../plugins/witr/skills/witr) をエージェントのスキルフォルダー（Claude Code の場合は `~/.claude/skills/`）にコピーします。

---

## 4. GitHub Actions で witr を使う&nbsp;[![setup-witr アクション](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI ジョブは、witr ならコマンド 1 つで説明できる理由で失敗することがよくあります。たとえば、サービスコンテナや、前のステップが起動したままにしたサーバーがポートをすでに使っている、セルフホストランナー上にプロセスがたまっていく、ビルドが予期しないものを起動する、といったケースです。

[setup-witr](https://github.com/pranshuparmar/setup-witr) は、Linux、macOS、Windows のランナーに witr をインストールします（リリースのチェックサムで、0.4.0 以降はビルドの構成証明でも検証されます）。たとえば、ステップが失敗したときに使用中のポートの理由を表示するには、次のようにします。

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` により、witr 自身の終了コードでステップが失敗しないようにしています（[8.1 終了コード](#81-終了コード)を参照）。

セルフホストランナーでは、`witr all` を使うと、ジョブが実行したまま残したものと、各プロセスがまだ残っている理由を一覧表示できます。`witr all` は実行できれば常に 0 で終了するため、`|| true` は不要です。

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

setup-witr の README には、ジョブの結果と一緒にすべてのプロセスのスナップショットを保存する方法など、さらに多くのレシピがあります。

---

## 5. インタラクティブモード（TUI）

`witr` を引数なし、または `-i` 付きで実行すると、プロセス、ポート、コンテナ、ファイルロックのタブを備えたライブのターミナルダッシュボードが開きます（Windows には Locks タブはありません）。対象を指定すると、その対象に絞った状態で開きます。`witr -i -p 1234` はその PID を選択し、`witr -i nginx` はプロセス一覧を絞り込みます。`-o 5432`、`-c web`、`-f /path` は、それぞれ Ports、Containers、Locks タブをその対象で絞り込んだ状態で開きます。

### 主な機能
- **Processes タブ**：すべてのプロセスをリアルタイムで一覧表示します。並べ替えや絞り込みができ、選択中のプロセスの祖先はサイドパネルに表示されます。
- **Ports タブ**：待ち受け中のポート（`a` を押すとすべてのポート）を一覧表示し、所有プロセスをサイドパネルに示します。Enter で所有プロセス、またはそのポートを公開しているコンテナを開きます。
- **Containers タブ**：witr が検出したすべてのランタイム（Docker、Podman、nerdctl、Kubernetes、Incus、LXC、LXD、FreeBSD の jail、Apple の `container`）の実行中コンテナを 1 つの一覧にまとめて表示します。各コンテナには詳細ビューがあります。
- **Locks タブ**：システム全体のファイルロックを表示します。`a` を押すと、開いているすべてのファイルも加わります。スキャンで確認できなかったもの（sudo なしの場合の他のユーザーのロックなど）は注記で示されます。
- **プロセスの詳細**：祖先ツリー全体、子プロセス、環境変数、作業ディレクトリ、ソケット、開いているファイルなどを表示します。
- **プロセス操作**：一覧または詳細画面から（`a`）、強制終了（kill）、終了（terminate）、一時停止、再開、優先度の変更（renice）を実行できます。確認画面では、まず対象のプロセスが正確に示されます。witr は、自分自身や、自分が動いているシェル、`sudo`、tmux、ターミナルには操作を行いません。
- **アダプティブテーマ**：色はターミナルの背景（ライトまたはダーク）に合わせて変わります。`NO_COLOR` または `--no-color` で色をオフにできます。
- **自動更新**：すべてのタブが 3 秒ごとに自動で更新されます。負荷が高いときは更新間隔を延ばします。

### キー操作

| 場所 | キー |
|-------|------|
| どこでも | `1`–`4` でタブを切り替え（Windows では `1`–`3`）。`/` で現在のタブを検索（Enter または Esc で検索ボックスを抜ける）。`q` または Esc で終了。Ctrl+C では常に終了 |
| 一覧 | ↑/↓ で移動。Enter で選択中のプロセス、ポートの所有プロセス、またはコンテナを開く。Tab、Shift+Tab、←/→ または `h`/`l` で一覧とサイドパネルの間を移動（Processes タブと Ports タブ）。`a` で操作メニューを開く（Processes）、LISTEN/ALL を切り替える（Ports）、または開いているすべてのファイルの表示を切り替える（Locks） |
| 並べ替え（もう一度押すと逆順） | Processes：`p` PID、`n` 名前、`u` ユーザー、`c` CPU、`m` メモリ、`t` 開始時刻 · Ports：`p` ポート、`t` プロトコル、`n` アドレス、`s` 状態 · Containers：`i` ID、`n` 名前、`r` ランタイム、`g` イメージ、`s` ステータス · Locks：`p` PID、`n` プロセス、`t` 種類、`m` モード、`f` パス |
| プロセスの詳細 | ↑/↓ でスクロール。←/→、`h`/`l` または Tab で詳細と環境変数を切り替え。`a` で操作メニューを開く。Esc、`q` または Backspace で戻る |
| 操作（`a` の後） | `k` で強制終了（kill）、`t` で終了（terminate）、`p` で一時停止、`r` で再開、`n` で renice。続いて `y` で確定、`n` または Esc でキャンセル。renice の場合は代わりに nice 値（−20〜19）の入力を求められ、Enter で適用、Esc でキャンセル |

マウスも使えます。行をクリックすると選択、ダブルクリックすると開き、列見出しをクリックすると並べ替え、ホイールでスクロールできます。

---

## 6. 出力例

> 💡 実際に手を動かして学びたい方へ：以下の例は[インタラクティブなブラウザーチュートリアル](https://pranshuparmar.github.io/witr/?lang=ja)のシミュレートされたマシンから取ったもので、インストール不要で自分で実行できます。

### 6.1 名前で検索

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

### 6.2 短縮出力

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 ツリー出力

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

注：*ツリー表示には対象プロセスの直接の子プロセス（最大 10 個）が含まれ、対象プロセスは強調表示されます。*

---

### 6.4 複数の一致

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

名前は部分一致で照合されるため、`ssh` ではすべての `sshd` も見つかります。`witr ssh -x` は名前全体（または引数全体）にのみ一致し、`witr all ssh` は一致したすべてのプロセスを説明します（[6.9](#69-すべてのプロセスwitr-all) を参照）。

---

### 6.5 ファイルで検索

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

`--file` は、ファイルを開いているプロセスを見つけます。対象は、ロックファイル、ログ、名前付きパイプ、または Unix ソケットの背後にあるサーバー（サーバーと、それが受け付けた接続。クライアントは含みません）です。

---

### 6.6 コンテナで検索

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

witr が検出したすべてのランタイムで、名前、ID、イメージ、コマンド、または Compose のプロジェクト/サービスからコンテナを検索します。コンテナが VM 内で動いている場合（Docker Desktop、Podman マシン、Apple の `container`）は、代わりにランタイムから見たコンテナの情報を表示します。

---

### 6.7 複数の入力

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

対象を指定するフラグは繰り返したり組み合わせたりでき、結果は入力した順に表示されます。どの出力モードも複数の対象に対応しています。失敗した対象は、それぞれのセクション内にエラーを表示します。

---

### 6.8 警告、詳細表示、JSON

警告は標準レポートの最後に表示されます（6.6 を参照）。`--warnings` を指定すると警告だけを表示します。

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
<summary><strong><code>--verbose</code></strong>：標準レポートに CPU、メモリ、I/O、開いているファイルとロック、ファイルディスクリプタ、スレッド、子プロセスの情報を追加します</summary>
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
<summary><strong><code>--json</code></strong>：スクリプトや AI エージェント向けの同じレポート（一部省略）</summary>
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

JSON のすべての形式は [8.3 JSON 出力](#83-json-出力)に一覧があります。
</details>

---

### 6.9 すべてのプロセス（`witr all`）

`witr all` は、ある時点で実行中のすべてのプロセスを、witr が 1 つのプロセスに対して返すのと同じ内容で説明します。名前やフィルターを指定すると一致するプロセスに絞り込め、どの出力モードも使えます。`--summary` は、各プロセスを動かし続けているものごとにまとめて、マシン全体をひと目で把握できるように表示します。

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

`--summary --tree` は、すべてのプロセスを 1 つのツリーとして描画し、起動元が変わる箇所に、各プロセスを起動したもののラベルを付けます。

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

`--summary` を付けない場合は、複数の入力のときと同様に、プロセスごとに区切り線の下にメインコマンドの出力が表示されます。完全なレポートのほか、`--short`（1 プロセス 1 行）、`--tree`、`--warnings`（警告のあるプロセスのみ）、`--env` も使えます。使用例：

```bash
witr all nginx                      # すべての nginx プロセス（witr nginx では 1 つ選ぶよう求められる場合）
witr all --source unknown --short   # 何によっても説明できないプロセスを 1 行ずつ
witr all --listening                # 待ち受け中のすべてのプロセスと、その実行理由
witr all --user postgres --since 1h # あるユーザーのプロセスのうち、直近 1 時間以内に起動したもの
witr all --parent 1234 --tree       # あるプロセスが直接または間接的に起動したすべてのプロセス
witr all --json | gzip > snapshot.json.gz   # 保存して後で確認するためのスナップショット
```

witr は履歴を保持しません。スナップショットの保存や比較はユーザー自身で行ってください。フィルターについては [7.1](#71-witr-all) を参照してください。

---

## 7. フラグとオプション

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

位置引数はプロセス名で、部分一致で照合されます。プロセスはまず自身の名前で検索され、その名前のプロセスが存在しない場合に限り、コマンドライン（スクリプト名や引数）で検索されます。`--exact` は、名前全体、または引数全体やパスの 1 要素（`/srv/app.py` の `app.py`）に一致します。

`--pid`、`--port`、`--container` はカンマ区切りのリスト（`--pid 1234,5678`）も受け付けます。`--file` は、パスにカンマが含まれることがあるため、1 つのフラグに 1 つのパスを指定します。

`--container` は、コンテナの名前、イメージ、コマンド、Compose のプロジェクトまたはサービス、ID（または 4 文字以上のプレフィックス）に一致します。停止中のコンテナにしか一致しない場合、witr はそのコンテナを名前で示します（終了コード `2`）。各ランタイムの応答は 10 秒まで待ちます。応答しないランタイムがあり、ほかに一致するものがない場合、witr はコンテナが存在しないとは言わず、判断できないと報告します（終了コード `5`）。

対象を指定しないと、witr は TUI を開きます。ターミナルがない場合（スクリプト、パイプ、CI）や、`--json` などの出力モードを指定したのに対象がない場合は、TUI を開かずに終了コード `4` で終了し、対象の指定を求めます。`-i` と出力モードを併用した場合も `4` で終了します。

色が使われるのは、出力先がターミナルの場合だけです。`--no-color`、または `NO_COLOR` 環境変数（値は問いません）を設定すると、TUI も含めて色がオフになります。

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

- 位置引数はプロセス名で、メインコマンドと同じ方法で照合されます。
- 同じフィルターを繰り返すと、いずれかの値に一致するプロセスが対象になります（`--user root --user www-data`）。異なるフィルター同士は、すべてに一致する必要があります。空の値（`PID` が未設定のときの `--pid "$PID"`）はエラー（終了コード `4`）になり、黙ってすべてに一致するフィルターとして扱われることはありません。
- 名前、`--pid`、`--port`、`--file`、`--container` は最初に対象プロセスを選び出すため、`witr all nginx` のコストは `witr nginx` とほぼ同じです。
- `--container` はコンテナ内のすべてのプロセスを対象にします。そのためには、プロセスがこのホスト上で動いている必要があります（Linux、FreeBSD の jail）。VM 内のコンテナ（Docker Desktop、macOS、Windows）には `witr --container <name>` を使ってください。
- `--port` は、公開ポートの背後にあるコンテナも含め、`witr --port` と同じものを見つけます。
- `--warnings` は、どの表示形式でも常に警告のあるプロセスに絞り込みます。`--summary --tree` では 1 つのツリーを描画します。
- witr 自身とカーネルスレッドは除外されます。読み取れなかったプロセスは最後に一覧表示されます（`Not read`）。アクセス権の不足によりフィルターがプロセスを見落とす可能性がある場合や、存在しない `--user` や実行されていない `--parent` が指定された場合は、`Note` でその旨が示されます。

---

## 8. 出力の仕様

### 8.1 終了コード

witr は、スクリプト、CI パイプライン、監視で利用できる意味のある終了コードを返します。

| コード | 意味 |
|------|---------|
| 0 | 正常：プロセスが見つかり、警告なし |
| 1 | 警告：プロセスが見つかったが、1 つ以上の警告がある |
| 2 | 見つからない：一致するプロセス、サービス、コンテナがない |
| 3 | 権限拒否：権限が不足している（sudo で再試行。[9.2](#92-権限に関する注意) を参照） |
| 4 | 無効な入力：引数が不正、または一致が曖昧 |
| 5 | 内部エラー：予期しない障害が発生した、またはコンテナランタイムが時間内に応答しなかった |
| 6 | 原因不明：プロセスは見つかったが、何が起動したかを追跡できない（理由は警告に示される）。これが日常的に起こる Windows では使用しない |

対象が複数ある場合は、最も深刻な結果が採用されます。「原因不明」は警告より上位、すべての失敗（2〜5）より下位に位置付けられます。

ほぼすべてのマシンに警告のあるプロセスが存在するため、`witr all` は実行できれば常に `0` で終了します。名前、`--pid`、`--port`、`--file`、`--container` がどのプロセスにも一致しない場合は `2`（プロセスが見えていない可能性がある場合は `3`）、入力が不正な場合は `4`、プロセス一覧を読み取れない場合は `5`（または `3`）で終了します。`--json` を指定した場合、標準出力は常にスナップショットのドキュメントになり、理由は `Errors` に入ります。

#### 使用例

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

### 8.2 標準レポートの各セクション

#### Target

ユーザーが問い合わせた対象です。

#### Process

実行ファイル、PID、ユーザー、コマンド、開始時刻、再起動回数（systemd またはコンテナランタイムから取得し、コンテナの場合は再起動ポリシーも表示）を表示し、コンテナ内のプロセスであれば、そのコンテナ、イメージ、公開ポート、Compose プロジェクトも表示します。Windows では、整合性レベルが通常の Medium でない場合にユーザー欄にそれが表示されます（管理者の場合は `(elevated)`）。Linux では、制限下にあるプロセスについて、`Security` 行に AppArmor プロファイルまたは SELinux コンテキストが表示されます。

時刻はローカルのタイムゾーンで表示されます。Windows 以外では、`TZ` で別のタイムゾーン（`Europe/Berlin`、または `UTC+3` のような POSIX 形式のルール）を指定できます。

#### Why It Exists

そのプロセスがどのようにして存在するに至ったかを示す、因果関係に基づく祖先チェーンです。
これこそが witr の中核となる価値です。

そのプロセスを起動したプロセスがすでに終了している場合、チェーンはプロセスを引き取った側を起動元とみなさず、`? (original parent exited)` で途切れた箇所を示します。

#### Source

プロセスの起動または監視を担っている主なシステムです（ベストエフォート）。

例：

- systemd ユニット。タイマーで起動されるサービスではスケジュール情報も表示（Linux）
- launchd サービス。スケジュールやトリガーの詳細も表示（macOS）
- SSH セッション（リモート IP と端末を含む）
- docker コンテナ
- プロセスマネージャー（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron ジョブ
- 対話型シェル（tmux/screen セッションも検出）
- Snap/Flatpak サンドボックス（Linux）

cron ジョブや、プロセスマネージャーが動かし続けているプログラムは、cron またはそのマネージャーが起動元として扱われます。説明には、そのマネージャーを何が動かしているかが示されます（例：`which systemd runs as cron.service`）。

**Logs** 行には、起動元のログをどこで読めるかが示されます。systemd なら `journalctl`、コンテナならランタイムの `logs` コマンド、launchd ジョブなら出力ファイルまたは統合ログ、Windows サービスならイベントビューアー、rc.d なら `/var/log/messages`、そのほか cron のログ、`pm2 logs <app>`、`supervisorctl tail <program>` などです。

選ばれる起動元は**主要な 1 つだけ**です。元の親プロセスが終了しており、プロセス自体の情報（コンテナ、サービスユニット、セッション、launchd ジョブ）からも説明がつかない場合、起動元は推測ではなく `unknown` になります。init が起動元の場合は `init` のままとし、init はプロセスを引き取っただけであることを注記します。

#### Context（ベストエフォート）

- 作業ディレクトリ
- Git リポジトリ名とブランチ
- ソケット：まず待ち受けソケットを、それぞれが受け付けた接続数とともに表示し、次にその他のソケットを表示します。接続は `local → remote` の形式で表示されます
- パブリックとプライベートのどちらにバインドしているか

#### Warnings

処理を妨げない指摘事項：

- プロセスがゾンビ（defunct）または停止状態（T 状態。Windows では中断状態）である
- プロセスが CPU を大量に使用している（CPU 時間の合計が 2 時間超）、またはメモリを大量に使用している（RSS が 1GB 超）
- プロセスがパブリックインターフェース（0.0.0.0 または ::）で待ち受けている
- プロセスが root として実行されている
- root 以外のプロセスが危険な Linux ケーパビリティ（CAP_SYS_ADMIN、CAP_SYS_PTRACE など）を持っている
- サービスまたはコンテナが 5 回を超えて再起動している
- 既知のスーパーバイザーやサービスマネージャーが検出されない
- 元の親プロセスが終了しているため、何がプロセスを起動したかを追跡できない（上の警告の代わりに表示）
- プロセスが 90 日を超えて実行されている
- プロセスが疑わしい作業ディレクトリ（`/tmp` または `/var/tmp`、サービスマネージャーが起動したのではないプロセスでは `/`）で実行されている
- プロセスが一時ディレクトリ（`/tmp`、`/var/tmp`、`/dev/shm`）にある実行ファイルを実行している
- コンテナにヘルスチェックが設定されていない
- サービス名とプロセス名が一致しない（Windows サービスは名前がプログラム名ではないため対象外）
- プロセスが削除済みのバイナリから実行されている
- ライブラリインジェクションの兆候（Linux と FreeBSD では `LD_PRELOAD`、macOS では `DYLD_*`）

---

### 8.3 JSON 出力

`--json` はスクリプトやツールでの利用を想定しており、その出力は利用者との契約として扱われます。

- **安定しているもの**：フィールド名、その意味、型。リリースでフィールドが追加されることがあるため、知らないフィールドは無視してください。
- **契約に含まれないもの**：フィールドの順序、空白、人が読むためのテキストの文言（`Error`、`Note`、`Description`、警告メッセージ）。文章ではなく、フィールドと終了コードで判定してください。
- **空の値**は、`null`、空のリスト、または省略のいずれかになります。
- **破壊的変更**（フィールドの名前変更、削除、型の変更）は、リリースノートで明記されたリリースでのみ行われます。すべての形式のすべてのフィールドをテストで固定しているため、誤って名前を変更するとビルドが失敗します。

| コマンド | 出力 |
|---------|--------|
| `witr <target> --json` | 完全なレポート：`Target`、`Process`、`Ancestry`、`Source`、`Warnings` など。環境変数は含まれないため、必要なら `--env --json` を使います |
| `--short --json` | チェーンの最上位からそのプロセスまでの `{PID, Command}` のリスト。そのプロセスを起動したプロセスが終了している箇所には `PPID` と `ParentExited` が付きます。プロセス自身のエントリには、それが答えている `Target` も含まれます |
| `--tree --json` | `{Target, Ancestry, Children}`。それぞれ同じ形式のエントリのリストです |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| プロセスが見えないコンテナ | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`。この場合の `Target` は `{Type, Value}` ではなく、テキストのラベル（`container <name>` または `port <n>`）です |
| 検索の失敗 | `{Target, Error}`。対象が曖昧だった場合は `Matches` も含まれます |
| 複数の対象 | 上記のリスト。対象ごとに 1 エントリで、指定した順に並びます |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`。`Processes` にはプロセスごとに 1 エントリが PID 順に入り、使用したモードの形式になります（`--short`、`--tree`、`--warnings`、`--env` の形式では `Target` が除かれ、完全なレポートでは `Target` が PID になります）。`Total` はフィルター適用前のすべてのプロセス数です。`Errors` には、読み取れなかったプロセス（`{PID, Command, Error}`）、何も見つからなかった対象（`{Target, Error}`）、または実行を開始できなかった理由が入ります。`Notes` には、アクセス権の不足により結果から漏れている可能性があるものが示されます |
| `witr all --summary --json` | 同じ形式で、`Processes` の代わりに `Sources` が入ります。起動元ごとに 1 つの `{Type, Name, Count, PIDs, WarningPIDs, Commands}` です |
| `witr all --summary --tree --json` | 同じ形式で、`Processes` の代わりに `Tree` が入ります。入れ子になった `{PID, Command, Source, Warnings, Children}` で、親が終了している箇所には `PPID` と `ParentExited` が付き、一致したプロセス同士をつなぐためだけに表示される祖先には `Context` が付きます |

---

## 9. 対応プラットフォーム

- **Linux**（x86_64、arm64、loong64）- すべての機能に対応（`/proc`）。
- **macOS**（x86_64、arm64）- `ps`、`lsof`、`netstat`、`sysctl`、`launchctl` を使用。
- **Windows**（x86_64、arm64）- ネイティブの Win32 API（ToolHelp32、PSAPI、Service Control Manager）を使用。PowerShell や WMI には依存しません。
- **FreeBSD**（x86_64、arm64）- カーネルのプロセステーブル（`kern.proc.*`、`kern.lockf`）を読み取り、`ps`、`sockstat`、`netstat`、`jls`、`service` を使用。

---

### 9.1 機能対応表

| 機能 | Linux | macOS | Windows | FreeBSD | 備考 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **プロセスの指定** |
| 名前で指定 | ✅ | ✅ | ✅ | ✅ | |
| PID で指定 | ✅ | ✅ | ✅ | ✅ | |
| ポートで指定 | ✅ | ✅ | ✅ | ✅ | |
| ファイルで指定 | ✅ | ✅ | ✅ | ✅ | |
| コンテナで指定 | ✅ | ✅ | ✅ | ✅ | ランタイムの CLI が PATH 上にある必要があります。 |
| 複数／混在した入力 | ✅ | ✅ | ✅ | ✅ | |
| 完全一致 | ✅ | ✅ | ✅ | ✅ | |
| 完全なコマンドライン | ✅ | ✅ | ✅ | ✅ | |
| プロセスの開始時刻 | ✅ | ✅ | ✅ | ✅ | |
| 作業ディレクトリ | ✅ | ✅ | ✅ | ✅ | |
| 環境変数 | ✅ | ⚠️ | ⚠️ | ✅ | macOS は自身のプログラム（`/bin/zsh`）の環境変数を非公開にします。Windows は保護されたプロセスの環境変数を管理者からも隠します。 |
| **ネットワーク** |
| 待ち受けポート | ✅ | ✅ | ✅ | ✅ | |
| 接続（リモート側） | ✅ | ✅ | ✅ | ✅ | |
| バインドアドレス | ✅ | ✅ | ✅ | ✅ | |
| ポート → PID の解決 | ✅ | ✅ | ✅ | ✅ | |
| ポート → コンテナへのフォールバック | ✅ | ✅ | ✅ | ✅ | PID 1 が保持するポート（ソケットアクティベーション）、コンテナのポートフォワーダー（`docker-proxy`、Docker Desktop、Podman、RootlessKit）が保持するポート、またはどのプロセスも保持していないポートは、その背後にあるサービスやコンテナまで追跡します。 |
| **サービスの検出** |
| サービスマネージャー | ✅ | ✅ | ✅ | ✅ | Linux：systemd、macOS：launchd、Windows：Services、FreeBSD：rc.d |
| サービスの説明 | ✅ | ✅ | ✅ | ✅ | Linux：`Description`、macOS：`Comment`、Windows：`Display Name`、FreeBSD：`rc` ヘッダー |
| 設定の取得元 | ✅ | ✅ | ✅ | ✅ | Linux：ユニットファイル、macOS：Plist、Windows：レジストリキー、FreeBSD：rc スクリプト |
| ログの場所 | ✅ | ✅ | ✅ | ✅ | Linux：journalctl、macOS：launchd の出力ファイルまたは統合ログ、Windows：イベントビューアー、FreeBSD：`/var/log/messages`。コンテナと PM2 はすべての OS で対応。 |
| スーパーバイザー | ✅ | ✅ | ✅ | ✅ | |
| コンテナ | ✅ | ✅ | ✅ | ✅ | Docker（Compose を含む）、Podman、nerdctl、Kubernetes（crictl）、containerd。macOS と Linux では Colima、Linux では Incus、LXC、LXD、FreeBSD では jail、macOS では Apple の `container`。 |
| SSH セッションの検出 | ✅ | ✅ | ✅ | ✅ | リモート IP と端末を検出します。 |
| tmux/screen の検出 | ✅ | ✅ | ❌ | ✅ | 起動元にセッション名を表示します。 |
| スケジュールの検出 | ✅ | ✅ | ❌ | ❌ | Linux：systemd タイマー、macOS：launchd の間隔／カレンダー。 |
| 再起動回数 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux では systemd サービス。コンテナは Docker、Podman、nerdctl、Kubernetes が動くすべての環境で対応。FreeBSD では、`--container` で検索した root の Podman コンテナのみ。 |
| 終了した親の検出 | ✅ | ✅ | ⚠️ | ✅ | Windows では途切れた箇所を示しますが、ランチャーが日常的に終了するため警告は出しません。 |
| Snap/Flatpak の検出 | ✅ | ❌ | ❌ | ❌ | |
| **ヘルスと診断** |
| CPU 使用率の検出 | ✅ | ✅ | ✅ | ✅ | |
| メモリ使用量の検出 | ✅ | ✅ | ✅ | ✅ | |
| ヘルスステータスの検出 | ✅ | ✅ | ✅ | ✅ | |
| 開いているファイル／ハンドル | ✅ | ⚠️ | ⚠️ | ✅ | macOS と Windows：数のみ。 |
| ファイルロック | ✅ | ✅ | ❌ | ✅ | macOS：フルディスクアクセスがない場合、プライバシー保護されたフォルダー（デスクトップ、書類、ダウンロード、iCloud）内、他のボリューム上、またはネットワークファイルシステム上のファイルは確認されず、その件数が注記されます。FreeBSD：13.2 以降。 |
| 削除されたバイナリの検出 | ✅ | ✅ | ✅ | ✅ | 実行ファイルが存在しない場合に警告します。 |
| ケーパビリティの警告 | ✅ | ❌ | ❌ | ❌ | root 以外のプロセスが持つ危険なケーパビリティについて警告します。 |
| セキュリティコンテキスト | ✅ | ❌ | ✅ | ❌ | Linux：AppArmor プロファイルまたは SELinux コンテキスト、Windows：整合性レベル（elevated、system、low）。 |
| **コンテキスト** |
| Git リポジトリ／ブランチの検出 | ✅ | ✅ | ✅ | ✅ | |
| **インタラクティブモード（TUI）** |
| Processes タブ | ✅ | ✅ | ✅ | ✅ | |
| Ports タブ | ✅ | ✅ | ✅ | ✅ | |
| Containers タブ | ✅ | ✅ | ✅ | ✅ | |
| Locks タブ | ✅ | ✅ | ❌ | ✅ | トグル（`a`）で開いているすべてのファイルを表示します。 |
| プロセスの詳細 | ✅ | ✅ | ✅ | ✅ | |
| プロセス操作 | ✅ | ✅ | ✅ | ✅ | Windows：Terminate は Kill と同じです。Renice では優先度クラスを設定します。 |

**凡例**：✅ 完全対応 | ⚠️ 一部対応／制限あり | ❌ 非対応

---

### 9.2 権限に関する注意

#### Linux/FreeBSD

witr はシステムディレクトリを調べるため、昇格した権限が必要になる場合があります。

期待した情報が表示されない場合は、sudo を付けて witr を実行してみてください。

```bash
sudo witr [your arguments]
```

root 権限のない Linux では、他のユーザーのプロセスが保持しているポートについて、どのユーザーのものかは表示されますが、プロセスは表示されません。また、自分が所有していないファイルを、自分から見えるどのプロセスも保持していない場合、witr は他のユーザーのプロセスが保持している可能性があると報告します（終了コード `3`）。FreeBSD では root でなくてもすべてのユーザーのソケットが表示されますが、`security.bsd.see_other_uids` または `see_other_gids` が 0 の場合と、jail の実行中に `see_jail_proc` が 0 の場合は例外です。その場合、witr はどのソケットが見えないかを報告し、終了コード `2` で終了します（sudo を使えば確認できます）。root で実行した場合、どのプロセスも保持していないポートは見つからないと報告されます（終了コード `2`）。WSL では、すべてのディストリビューションが 1 つのネットワークを共有しているため、これは通常、別のディストリビューション内のプロセスです。rootless の Podman や nerdctl のコンテナは、それを実行しているユーザーに属します。`sudo` で実行すると、witr は root のランタイムに加えてそのユーザーのランタイムにも問い合わせます。`sudo` を使わずに root として実行すると、rootless コンテナを実行しているすべてのユーザーのランタイムに問い合わせます。Podman に rootless モードがない FreeBSD では、witr は Podman を root としてのみ実行します。

コンテナ内の root は通常 `CAP_SYS_PTRACE` なしで動作するため、Linux は一般ユーザーに対するのと同じく、他のユーザーのプロセスの詳細を root にも見せません。この場合、witr は sudo ではなくそのケーパビリティを案内します（終了コード `3`）。witr がすべてのプロセスを見られるようにするには、`--cap-add SYS_PTRACE` を付けてコンテナを起動してください。

#### macOS

一部の操作には、昇格した権限が必要になる場合があります。

```bash
sudo witr [your arguments]
```

注：macOS のシステム整合性保護（SIP）により、sudo を使っても一部のシステムプロセスの詳細にアクセスできない場合があります。

root でなくても、witr は macOS のソケットテーブルを自分で読み取るため、すべてのユーザーの待ち受けソケットを確認できます。ただし macOS 27 では、アドホック署名または自己署名しかされていない witr（`go install` や `go build` でビルドしたもの、または再署名したもの）、アドホック署名されたプログラム（Homebrew でビルドした tmux など）の下で実行された witr、Rosetta 上で動く Intel 版（arm64 版を使ってください）からは、それらが隠されます。その場合、witr は他のユーザーのソケットが隠されていると報告します（終了コード `3`）。また、macOS は自身のプログラム（`/bin/zsh` など）の環境変数を非公開にしており、`--env` ではその旨が表示されます。

#### root で witr を実行する場合（Linux、macOS、FreeBSD）

root として実行した場合、witr は `docker`、`crictl`、`tmux` などの補助プログラムを、root しか変更できないフォルダーにあるものに限って root として実行し、Homebrew のフォルダーやホームディレクトリにあるものは使いません。そのようなプログラムがない場合は、`sudo` を実行したユーザーとして実行します（`sudo` を使っていない場合は実行しません）。つまり Mac では、`sudo` の下でも Docker Desktop の `docker` はあなたのユーザーとして実行されます。あなたのコンテナがあるのはそちらです。

root 権限を任せられる相手でない限り、パスワードなしの `sudo` で witr を実行できるようにしないでください。インタラクティブモードでは、どのプロセスでも停止や一時停止ができるためです。

#### Windows

他のユーザーのプロセスやシステムサービスの詳細を確認するには、ターミナルを**管理者**として実行してください。

```powershell
# 管理者として開いた PowerShell で実行
.\witr.exe [your arguments]
```

Windows では UDP ソケットが接続済みかどうかが分からないため、Windows がクライアントに割り当てる範囲であるポート 49152 以上の UDP ソケットは、待ち受けとはみなされません（パブリックインターフェースの警告は出ず、`witr all --listening` にも一致しません）。

---

## 10. スポンサー

**witr** を支援してくださった皆さまに、心より感謝します ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
