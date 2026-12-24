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
*シミュレートされた Linux マシンを、ガイド付きチュートリアルまたは自由に操作できるサンドボックスで調査できます。インストールは不要です。*<br>
*または、[**ブラウザーのタブの中で動く本物の Linux マシン**](https://pranshuparmar.github.io/tabserver/?machine=witr)で、本物の witr を実行できます。*

<a href="https://pranshuparmar.github.io/witr/?lang=ja"><img width="1232" alt="witr のインタラクティブな TUI、待ち受け中の各プロセスについて何が起動したかを示す witr all --listening --summary --tree、PM2 を経由して node までポートを追跡する witr --port 5000 --short、setup-witr を使った GitHub Actions ワークフロー" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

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

システム上で何かが動いているとき、必ず原因があります。その原因は間接的だったり、スーパーバイザー、コンテナ、サービス、シェルにまたがっていたりすることがよくあります。

既存のツール（`ps`、`top`、`lsof`、`ss`、`systemctl`、`docker ps`）は、*何が*動いているかは表示しますが、*なぜ*動いているかは、ユーザーがそれらの出力を組み合わせて突き止めるしかありません。

**witr** はその原因を明確にします。ポート、サービス、コンテナ、ファイルはすべて **PID** にたどり着きます。そのうえで witr は次の問いに答えます。

1. 何が動いているのか？
2. 何がそれを起動したのか？
3. 何がそれを管理しているのか？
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

witr は情報を読み取るだけで、テレメトリもありません。プロセスを停止したり変更したりするのは、インタラクティブモードでユーザーが指示したときだけです。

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
- CPU アーキテクチャ（`amd64`、`arm64`。Linux ではさらに `loong64`、32 ビット x86 向けの `386`、32 ビット ARM（ARMv7 を含む）向けの `armv6`）を検出します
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


**witr** を、witr 専用の apt リポジトリからインストールします。新しいリリースは、すべて公開後すぐにここから入手できます（Debian 11 以降、Ubuntu 20.04 以降とその派生ディストリビューション。amd64、arm64、loong64、i386、armhf）。

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

以後は `sudo apt upgrade` で最新の状態に保てます。このリポジトリは witr の GitHub リリースの一部で、最新バージョンだけを提供します。apt は、ダウンロードした各ファイルを、リリースの署名付きパッケージ一覧と照合して検証します。

Debian と Ubuntu も独自に **witr** をパッケージ化しています（Ubuntu 26.04 以降、Debian testing と sid）。Kali Linux、Devuan、Raspbian などの派生ディストリビューションも同様です。ディストリビューションの各リリースでは公開時のバージョンのまま変わらないため、こちらは数バージョン古い場合があります。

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

**witr** は、主要な Linux ディストリビューション向けのネイティブパッケージを提供しています。[GitHub のリリースページ](https://github.com/pranshuparmar/witr/releases/latest)に、amd64、arm64、loong64、32 ビット x86（`386`）、32 ビット ARM（`armv6`。ARMv7 でも動作します）向けの `.deb`、`.rpm`、`.apk` ファイルがあります。ファイル名にはバージョンが含まれるため、次のコマンドはリリースの `SHA256SUMS` から最新のファイル名を調べ、ダウンロードしたファイルをそれと照合して検証します。

```bash
FORMAT=deb   # deb、rpm、apk のいずれか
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

32 ビットの ARM と x86 の場合：

- 32 ビットのシステムが 64 ビットのカーネル上で動いていることがあります（新しいモデルで動く 32 ビット版 Raspberry Pi OS など）。その場合、`uname -m` が示すのはカーネルのアーキテクチャなので、`ARCH="armv6"` または `ARCH="386"` を自分で設定してください。
- Alpine は、自身とまったく同じアーキテクチャ向けに作られたパッケージしか受け付けないため、ARMv7 版では `armv6` のパッケージが拒否されます。その場合はインストールスクリプトを使ってください。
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
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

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

witr を自分の製品などに同梱して配布する場合は、同じリリースの `witr-licenses.txt` も一緒に配布してください。このファイルには、witr と、witr に組み込まれているすべてのもののライセンス文が収められています。パッケージと Windows 用の zip には、すでに含まれています。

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
# 永続化するには：
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

その後、新しいウィンドウで「スクリプトの実行が無効になっている」と表示される場合は、`Set-ExecutionPolicy RemoteSigned -Scope CurrentUser` を実行して、自分のプロファイルの読み込みを許可してください。
</details>

<details>
<summary><strong>アンインストール</strong></summary>
<br>

パッケージマネージャー（Homebrew、Conda など）でインストールした場合は、それぞれのアンインストールコマンド（例：`brew uninstall witr`）を使ってください。witr の apt リポジトリを使った場合は、リポジトリの 2 つのファイルも削除します。

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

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

AI コーディングエージェント（Claude Code、Codex、Cursor など）は、使用中のポート、残ったままの開発サーバー、正体の分かりにくいコンテナに頻繁に遭遇し、`lsof`、`ps`、`netstat`、`docker ps` を次々に組み合わせて原因を調べています。witr ならコマンド 1 つで答えが出ます。

- **`--json`** は完全なレポートを出力し、検索に失敗した場合は `{Target, Error}` を出力します。`witr all --json` は、すべてのプロセス、または名前やフィルターに一致するすべてのプロセスについて、同じことを行います。[8.3 JSON 出力](#83-json-出力)を参照してください。
- **終了コード**で、テキストを解析しなくても何が起きたかが分かります。終了コード `1` は、プロセスが見つかり、警告があることを意味します。witr の失敗ではありません。[8.1 終了コード](#81-終了コード)を参照してください。
- **エージェント向けのドキュメント**：[llms.txt](../llms.txt) には、すべてのページがプレーンな Markdown として一覧になっています。[witr の詳細](../docs/reference.md)には、正確なルール、JSON のすべての形式、各システムが隠す情報が載っています。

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

CI ジョブは、witr ならコマンド 1 つで説明できる理由で失敗することがよくあります。たとえば、前のステップのサーバーがポートを使ったままになっている、セルフホストランナー上にプロセスがたまっていく、といったケースです。

[setup-witr](https://github.com/pranshuparmar/setup-witr) は、Linux、macOS、Windows のランナーに witr をインストールし、検証します。たとえば、ステップが失敗したときに使用中のポートの理由を表示するには、次のようにします。

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` により、witr 自身の終了コードでステップが失敗しないようにしています（[8.1 終了コード](#81-終了コード)を参照）。

セルフホストランナーでは、`witr all` を使うと、ジョブが実行したまま残したものと、各プロセスを何が起動したかを一覧表示できます。このコマンドは実行できれば常に 0 で終了するため、`|| true` は不要です。

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[setup-witr の README](https://github.com/pranshuparmar/setup-witr#recipes) には、ジョブの結果と一緒にすべてのプロセスのスナップショットを保存する方法など、さらに多くのレシピがあります。

---

## 5. インタラクティブモード（TUI）

`witr` を引数なし、または `-i` 付きで実行すると、ライブのターミナルダッシュボードが開きます。対象を追加すると、その対象を表示した状態で開きます。例：`witr -i nginx`、`witr -i --port 5432`、`witr -i --container web`、`witr -i --file <path>`。

- **Processes**：すべてのプロセスを一覧表示します。並べ替えや検索ができ、選択中のプロセスの起動元と祖先が横に表示されます。
- **Ports**：待ち受けポートと、それを所有するプロセスを表示します。`a` を押すと、すべてのソケットが表示されます。
- **Containers**：witr が検出したすべてのランタイムの実行中コンテナを、1 つの一覧にまとめて表示します。
- **Locks**：システム全体のファイルロックを表示します。`a` を押すと、開いているすべてのファイルも加わります。Windows にはありません。
- **詳細**：Enter を押すと、子プロセス、開いているファイル、環境変数を含む完全なレポートが開きます。
- **操作**：プロセスの強制終了（kill）、終了（terminate）、ハングアップ（hang up）、割り込み（interrupt）、一時停止、再開、優先度の変更（renice）を、対象のプロセスを示す確認のあとに実行します。witr は、自分自身や、自分が動いているシェルとターミナルには操作を行いません。Windows では、ハングアップと割り込みは使えません。

どのタブも 3 秒ごとに自動で更新されます。マシンの負荷が高くて追いつかないときは、更新の間隔が長くなります。配色は、ターミナルの背景の明暗に合わせて変わります。

### キー操作

| 場所 | キー |
|-------|------|
| どこでも | `1`–`4` でタブを切り替え（Windows では `1`–`3`）。`/` で現在のタブを検索し、入力したすべての語を含む行を、語順を問わず表示（`python 8000`）。`q` または Esc で戻る、または終了。Ctrl+C では常に終了 |
| 一覧 | ↑/↓ または `j`/`k` で移動。Enter で行を開く。Tab、←/→ または `h`/`l` で一覧とサイドパネルの間を移動。`a` で操作メニューを開く（Processes）、すべてのソケットを表示する（Ports）、または開いているファイルを表示する（Locks） |
| 並べ替え（もう一度押すと逆順） | Processes：`p` PID、`n` 名前、`u` ユーザー、`c` CPU、`m` メモリ、`t` 開始時刻 · Ports：`p` ポート、`t` プロトコル、`n` アドレス、`s` 状態 · Containers：`i` ID、`n` 名前、`r` ランタイム、`g` イメージ、`s` ステータス · Locks：`p` PID、`n` プロセス、`t` 種類、`m` モード、`f` パス |
| プロセスの詳細 | ↑/↓ でスクロール。Tab、←/→ または `h`/`l` でレポートと環境変数を切り替え。`a` で操作メニューを開く |
| 操作（`a` の後） | `k` で強制終了（kill）、`t` で終了（terminate）、`h` でハングアップ（SIGHUP）、`i` で割り込み（SIGINT、Ctrl+C と同じ）、`p` で一時停止、`r` で再開、`n` で renice。続いて `y` で確定、`n` または Esc でキャンセル。renice の場合は代わりに nice 値（−20〜19）の入力を求められる |

マウスも使えます。クリックすると選択、ダブルクリックすると開き、列見出しをクリックすると並べ替えられます。

---

## 6. 出力例

> 💡 実際に手を動かして学びたい方へ：以下の例は[インタラクティブなブラウザーチュートリアル](https://pranshuparmar.github.io/witr/?lang=ja)のシミュレートされたマシンから取ったもので、そこで自分で実行できます。本物の witr を試すなら、[ブラウザーのタブの中で動く本物の Linux マシン](https://pranshuparmar.github.io/tabserver/?machine=witr)があります。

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
Description : Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

ツリーには、対象プロセスの直接の子プロセス（最大 10 個）が含まれます。

---

### 6.4 複数の一致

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

witr が選択を求めるのは、一致したものが別々のプログラムである場合だけです。サーバーがワーカーを起動するときのように、そのうちの 1 つがほかを起動した場合は、その 1 つを説明し、残りを列挙します。

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` と `--file` でも同じです。`witr all nginx` は、それぞれのプロセスを説明します。

名前は部分一致で照合されるため、`ssh` ではすべての `sshd` も見つかります。`witr ssh -x` は名前全体にのみ一致します。正確なルールは[プロセスの見つけ方](../docs/reference.md#finding-a-process)を参照してください。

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

Notes       : running as root
```

`--file` は、ファイルを開いているプロセスを見つけます。対象は、ロックファイル、ログ、実行中のプログラム（「Text file busy」エラーの原因）、または Unix ソケットの背後にあるサーバーです。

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

Notes       : running as root, no container healthcheck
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

対象を指定するフラグは繰り返したり組み合わせたりでき、どの出力モードも複数の対象に対応しています。失敗した対象は、それぞれのセクション内にエラーを表示します。

---

### 6.8 警告、詳細表示、JSON

標準レポートの最後には、該当するものがあれば注記（Notes）と警告（Warnings）が表示されます。注記は、知っておく価値はあるものの、多くのプロセスで普通に見られる事実です。たとえば、root として実行されていることなどです（6.6 を参照）。警告は何か問題があることを示す兆候で、警告があると witr は `1` で終了します。`--warnings` を指定すると、この 2 つだけを表示します。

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

この例では、PM2 の実行中に Node.js が更新されたため、PM2 は今も古いほうのコピーで動いています。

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
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

スクリプトが何を前提にできるかは、[8.3 JSON 出力](#83-json-出力)を参照してください。
</details>

---

### 6.9 すべてのプロセス（`witr all`）

`witr all` は、ある時点で実行中のすべてのプロセス、または名前やフィルターに一致するすべてのプロセスを説明します。`--summary` は、各プロセスを何が起動したかでグループ分けし、マシン全体をひと目で把握できるように表示します。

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
<summary><strong><code>--summary --tree</code></strong>：すべてのプロセスを 1 つのツリーで表示し、何が起動したかをラベルで示します</summary>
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

`--summary` を付けない場合は、プロセスごとに個別のレポートが表示されます。`--short`、`--tree`、`--warnings`（警告のあるプロセスのみ）、`--env` も使えます。使用例：

```bash
witr all nginx                      # ほかを起動した 1 つだけでなく、すべての nginx プロセス
witr all --source unknown --short   # 何によっても説明できないプロセスを 1 行ずつ
witr all --listening                # 待ち受け中のすべてのプロセスと、その実行理由
witr all --user postgres --since 1h # あるユーザーのプロセスのうち、直近 1 時間以内に起動したもの
witr all --parent 1234 --tree       # あるプロセスが直接または間接的に起動したすべてのプロセス
witr all --json | gzip > snapshot.json.gz   # 保存して後で確認するためのスナップショット
```

witr は履歴を保持しません。スナップショットの保存や比較はユーザー自身で行ってください。フィルターは [7.1](#71-witr-all) にあります。

---

## 7. フラグとオプション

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

- **名前**は部分一致で照合されます。まずプロセス名を調べ、その名前のプロセスがない場合にだけコマンドラインを調べます。
- **リスト**：`--pid`、`--port`、`--container` は、カンマ区切りの値（`--pid 1234,5678`）も受け付けます。`--file` は、パスにカンマが含まれることがあるため、1 つのフラグに 1 つのパスを指定します。
- **対象なし**で実行すると TUI が開きます。スクリプト、パイプ、CI の中や、`--json` などの出力モードを指定した場合は、代わりにエラーになります（終了コード `4`）。
- **色**が使われるのはターミナルだけです。`--no-color` または `NO_COLOR` 環境変数を使うとオフになります。`--force-color` を付けるとパイプでも色が保たれるため、ページャー（`witr nginx --force-color | less -R`）や [fzf または skim](../docs/reference.md#fzf-and-skim) のプレビューで使えます。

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

- 同じフィルターを繰り返すと、いずれかの値に一致するプロセスが対象になります（`--user root --user www-data`）。異なるフィルター同士は、すべてに一致する必要があります。
- 空の値（`PID` が未設定のときの `--pid "$PID"`）はエラーになり、黙ってすべてに一致するフィルターとして扱われることはありません。
- `--container` を使うには、コンテナのプロセスがこのホスト上で動いている必要があります（Linux、FreeBSD）。VM 内のコンテナ（Docker Desktop、macOS、Windows）には `witr --container <name>` を使ってください。
- witr 自身とカーネルスレッドは除外されます。読み取れなかったプロセスは最後に一覧表示されます。

---

## 8. 出力の仕様

### 8.1 終了コード

| コード | 意味 |
|------|---------|
| 0 | 正常：プロセスが見つかり、警告なし（注記がある場合もある） |
| 1 | 警告：プロセスが見つかったが、1 つ以上の警告がある |
| 2 | 見つからない：一致するプロセス、サービス、コンテナがない、または見える範囲にはない（その場合はメッセージに示される） |
| 3 | 権限拒否：権限が不足している、またはコンテナランタイムにアクセスを拒否された（sudo で再試行。[9.2](#92-権限に関する注意) を参照） |
| 4 | 無効な入力：引数が不正、または複数の別々のプログラムが一致 |
| 5 | 内部エラー：予期しない障害が発生した、またはコンテナランタイムが時間内に応答しなかった |
| 6 | 原因不明：プロセスは見つかったが、何が起動したかを追跡できない（理由は警告に示される） |

対象が複数ある場合は、最も深刻な結果が採用されます。「原因不明」は警告より上位、すべての失敗（2〜5）より下位に位置付けられます。

`witr all` は、警告の有無にかかわらず、実行できれば常に `0` で終了します。名前、`--pid`、`--port`、`--file`、`--container` が何にも一致しない場合は `2`（指定したものが見えていない可能性がある場合は `3`）、入力が不正な場合は `4`、プロセス一覧を読み取れない場合は `5` または `3` で終了します。

---

### 8.2 標準レポートの各セクション

| セクション | 表示内容 |
|---------|---------------|
| **Process** | 名前、PID、ユーザー、コマンド、開始時刻、ヘルスステータス（`zombie`、`stopped`、`high-cpu`、`high-mem`）。該当する場合は、再起動回数と再起動ポリシー、コンテナとそのイメージ、ポート、Compose プロジェクト、プロセスに課されている制限（AppArmor、SELinux、App Sandbox、elevated など） |
| **Why It Exists** | そのプロセスに至るまでのプロセスのチェーン。途切れた箇所は、プロセスを引き取った側を起動元とみなさず、`? (original parent exited)` で示される |
| **Source** | プロセスを起動した、または管理しているもの。ユニットファイル、スケジュール、再起動の設定があれば、それも表示 |
| **Logs** | ログを読める場所。出力の書き込み先のファイル、または `journalctl -u nginx.service` のようなログを表示するコマンド |
| **Context** | 作業ディレクトリ、Git リポジトリとブランチ、ソケット。ソケットは待ち受けソケットが先で、その後に接続が `local → remote` の形式で続く |
| **Notes** | 多くのプロセスで普通に見られる事実 |
| **Warnings** | 何か問題があることを示す兆候 |

#### Source

witr は主要な起動元を 1 つだけ示します。

- systemd ユニット、launchd ジョブ、Windows サービス、または FreeBSD の rc.d サービス
- コンテナ（Docker、Podman、Kubernetes など）、または Snap/Flatpak サンドボックス（Linux）
- プロセスマネージャー（pm2、supervisord、runit、s6、circus、monit、god、nssm）
- cron ジョブ
- SSH セッション（リモート IP と端末を含む）
- 対話型シェル（tmux または screen のセッションを含む）
- `unknown`：プロセスを起動したプロセスがすでに終了しており、ほかに説明できるものがない場合

再起動の設定（systemd の `Restart=`、launchd の KeepAlive、Windows サービスの回復操作、コンテナの再起動ポリシー）は、保存されている内容のまま表示されます。強制終了したプロセスが再び起動することを保証するものではありません。

#### Warnings

次のいずれかに該当すると、witr は `1` で終了します（何がプロセスを起動したかを追跡できない場合は `6`）。

- プロセスがゾンビ（defunct）または停止状態である
- サービスまたはコンテナが 5 回を超えて再起動している
- 既知のスーパーバイザーやサービスマネージャーがない
- 元の親プロセスが終了している
- 実行ファイルが一時ディレクトリにある、または起動後に削除されている
- `LD_PRELOAD`（Linux、FreeBSD）または `DYLD_*`（macOS）が設定されている（ライブラリの注入に使われることがある）

#### Notes

次の項目は終了コードに影響しません。

- root として、または昇格したケーパビリティを持って（Linux）実行されている
- すべてのインターフェースで待ち受けている
- 作業ディレクトリが通常とは異なる（`/tmp`、`/var/tmp`、またはサービスマネージャーなしの場合の `/`）
- CPU 時間の合計が 2 時間超、メモリ使用量が 1 GB 超、または実行期間が 90 日超
- プロセスのコンテナにヘルスチェックが設定されていない
- 中断状態である（Windows）

[レポートの読み方](../docs/reference.md#reading-the-report)で、各部分を詳しく説明しています。

---

### 8.3 JSON 出力

`--json` はスクリプトやツールでの利用を想定しており、その出力は利用者との契約として扱われます。

- **安定しているもの**：フィールド名、その意味、型。リリースでフィールドが追加されることがあるため、知らないフィールドは無視してください。
- **契約に含まれないもの**：フィールドの順序、空白、メッセージの文言（`Error`、`Note`、`Notes`、`Description`、警告）。文章ではなく、フィールドと終了コードで判定してください。
- **空の値**は、`null`、空のリスト、または省略のいずれかになります。省略された数値は、witr が読み取れなかったか、システムが提供していないものです。0 は実際に 0 であることを示します。
- **破壊的変更**は、リリースノートで明記されたリリースでのみ行われます。

| コマンド | 出力 |
|---------|--------|
| `witr <target> --json` | 完全なレポート：`Target`、`Process`、`Ancestry`、`Source`、`Warnings`、`Notes` など。環境変数は含まれないため、必要なら `--env --json` を使います |
| `--short`、`--tree`、`--warnings`、`--env` のいずれかと `--json` | レポートのその部分のみ |
| 検索の失敗 | `{Target, Error}`。複数のプログラムが一致した場合は `Matches` も含まれます |
| 複数の対象 | リスト。対象ごとに 1 エントリで、指定した順に並びます |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`。`--summary` を付けると `Processes` の代わりに `Sources`、`--summary --tree` を付けると `Tree` が入ります |

[JSON の形式](../docs/reference.md#json-shapes)に、すべての形式の完全な一覧があります。

---

## 9. 対応プラットフォーム

- **Linux**：x86_64、arm64、loong64、32 ビット x86、32 ビット ARM（ARMv6 以降）
- **macOS、Windows、FreeBSD**：x86_64、arm64

### 9.1 機能対応表

#### すべてのシステムで共通

| 機能 | Linux | macOS | Windows | FreeBSD | 備考 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| 名前、PID、ポート、ファイル、コンテナで検索 | ✅ | ✅ | ✅ | ✅ | 複数を自由に組み合わせて一度に指定できます |
| すべてのプロセスを一度に説明（`witr all`） | ✅ | ✅ | ✅ | ✅ | |
| 祖先、終了した親 | ✅ | ✅ | ✅ | ✅ | |
| コマンドライン、開始時刻、作業ディレクトリ | ✅ | ✅ | ✅ | ✅ | |
| Git リポジトリとブランチ | ✅ | ✅ | ✅ | ✅ | |
| 待ち受けポート、接続 | ✅ | ✅ | ✅ | ✅ | |
| コンテナの公開ポート | ✅ | ✅ | ✅ | ✅ | 背後にあるコンテナまで追跡します |
| サービスマネージャー | ✅ | ✅ | ✅ | ✅ | systemd、launchd、Windows サービス、rc.d。ユニットファイル、plist、レジストリキー、rc スクリプトも表示します |
| プロセスマネージャー | ✅ | ✅ | ✅ | ✅ | PM2、supervisord、runit、s6、NSSM など |
| コンテナ | ✅ | ✅ | ✅ | ✅ | Docker、Podman、nerdctl、Kubernetes（crictl）はそれぞれのコマンドを使用。Linux と macOS では Colima、Linux では Incus、LXC、LXD、FreeBSD では jail、macOS では Apple の `container` |
| SSH セッション | ✅ | ✅ | ✅ | ✅ | |
| CPU、メモリ、ヘルスステータス | ✅ | ✅ | ✅ | ✅ | |
| プロセスに課されている制限 | ✅ | ✅ | ✅ | ✅ | AppArmor または SELinux、App Sandbox と Hardened Runtime、整合性レベル、Capsicum と MAC ラベル |
| 警告と注記、JSON 出力 | ✅ | ✅ | ✅ | ✅ | |
| Processes、Ports、Containers タブ（TUI） | ✅ | ✅ | ✅ | ✅ | |

#### システムによって異なるもの

| 機能 | Linux | macOS | Windows | FreeBSD | 備考 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| cron ジョブ | ✅ | ✅ | ❌ | ✅ | |
| スケジュール | ✅ | ✅ | ❌ | ❌ | systemd タイマー、launchd の間隔とカレンダー |
| 再起動の設定 | ✅ | ✅ | ✅ | ❌ | systemd の `Restart=`、launchd の KeepAlive、Windows の回復操作。コンテナの再起動ポリシーはすべてのシステムで対応 |
| 再起動回数 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux では systemd サービス、コンテナはすべてのシステムで対応。FreeBSD では、`--container` で検索した root の Podman コンテナのみ |
| ログの場所 | ✅ | ✅ | ⚠️ | ✅ | Windows：サービスはイベントビューアーを表示。プロセスが書き込むファイルは表示しません |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| tmux/screen のセッション名 | ✅ | ✅ | ❌ | ✅ | |
| 環境変数 | ✅ | ⚠️ | ⚠️ | ✅ | macOS は自身のプログラムの環境変数を、Windows は保護されたプロセスの環境変数を非公開にします |
| 昇格したケーパビリティ | ✅ | ❌ | ❌ | ❌ | |
| 開いているファイル（`--verbose`） | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS：数と最初の 10 個。Windows と FreeBSD：数のみ |
| ファイルロック、Locks タブ | ✅ | ✅ | ❌ | ✅ | macOS：一部のフォルダーにはフルディスクアクセスが必要。FreeBSD：13.2 以降 |
| プロセス操作（TUI） | ✅ | ✅ | ⚠️ | ✅ | Windows：Terminate は Kill と同じで、ハングアップと割り込みはありません |

✅ 完全対応 | ⚠️ 一部対応 | ❌ 非対応

### 9.2 権限に関する注意

witr は root でなくても動作しますが、システムが他のユーザーのプロセスを witr から隠すことがあります。それが結果に影響する場合は、witr がその旨を示します（多くの場合は終了コード `3`）。`sudo` を付けて実行するか、Windows では**管理者**として開いたターミナルから実行すると、残りも表示されます。

```bash
sudo witr [your arguments]
```

- **sudo で `witr: command not found` と表示される場合**：sudo は、witr のあるフォルダー（多くの場合 `~/go/bin`）を検索しません。フルパスを指定してください：`sudo "$(command -v witr)" [your arguments]`。
- **コンテナ内**では、root でも通常は他のユーザーのプロセスを見られません。`--cap-add SYS_PTRACE` を付けてコンテナを起動してください。
- **macOS** では、sudo を使っても一部のシステムプロセスの情報は非公開のままです。また macOS 27 は、署名し直した witr や、Homebrew でビルドされた tmux の中で実行した witr に対して、他のユーザーのソケットを隠します。その場合は witr がそのことを表示し、sudo を使えば見えます。
- **sudo 使用時のコンテナ**：witr は、root の Podman や nerdctl だけでなく、ユーザー自身の rootless の Podman や nerdctl にも問い合わせます。

> [!WARNING]
> root 権限を任せられる相手でない限り、パスワードなしの `sudo` で witr を実行できるようにしないでください。インタラクティブモードでは、どのプロセスでも停止や一時停止ができるためです。

各システムが何を隠すか、また witr が root としてヘルパープログラムをどのように実行するかは、[witr に見えるもの](../docs/reference.md#what-witr-can-see)を参照してください。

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
