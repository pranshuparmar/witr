<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · **日本語** · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>これは[英語版 README](../README.md) の翻訳です。英語版が基準となる文書で、こちらより新しい場合があります。</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### これはなぜ動いているのか？ あれはなぜ動いていないのか？

ポート、プロセス、コンテナ、ファイルについて聞いてみてください。<br>
witr は、何がそれを起動したのか、何が管理しているのか、ログはどこにあるのかを答えます。<br>
[`witr all`](#マシン全体を一度に) なら、動いているものすべてについて、同じことを一度に調べられます。<br>
そして、動いていないものについては、[`witr down`](#動いていないとき) が、どのように終わり、何が妨げになっているのかを示します。

[![最新リリース](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr アクション](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![対応プラットフォーム](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#対応プラットフォーム)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift の pranshuparmar/witr" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift の月間 Go リポジトリ第 1 位" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News の 2025 年 12 月の月間 Show HN 第 1 位" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - これはなぜ動いているのか？プロセス、ポート、コンテナ、ファイルを追跡 | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[インストール](#インストール) &nbsp;·&nbsp; [答えられる質問](#witr-に質問する) &nbsp;·&nbsp; [ダッシュボード](#ダッシュボード) &nbsp;·&nbsp; [AI エージェント](#ai-エージェント向け) &nbsp;·&nbsp; [GitHub Actions](#github-actions-で使う) &nbsp;·&nbsp; [リファレンス](#リファレンス)

<a href="https://pranshuparmar.github.io/witr/?lang=ja"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 のレポート。プロセスは node（pid 14233）で、2 日前に systemd、PM2、node というチェーンで起動されました。起動元（Source）は pm2 で、その pm2 は systemd が pm2-pranshu.service として実行しています。レポートには、ログ、作業ディレクトリ、Git リポジトリ、接続も載っています。">
</picture></a>

**ブラウザーで試す**：[ガイド付きチュートリアル](https://pranshuparmar.github.io/witr/?lang=ja)または[本物の Linux マシン](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## 5 つの質問を 1 つに

ポート 5000 が使用中で、何が使っているのかを知りたいとします。たいていは、こんな流れになります。

```bash
sudo lsof -i :5000         # node、PID 14233。どの node？
ps aux | grep 14233        # node /srv/expense-manager/index.js。誰が起動した？
docker ps                  # コンテナではない
systemctl status node      # その名前のサービスでもない
sudo kill 14233            # 少しすると、新しい PID でまた動いている
```

`witr --port 5000` なら、上の図のように一度で答えが出ます。起動したのは PM2 で、その PM2 は systemd が `pm2-pranshu.service` として実行しています。ですから、終わらせるには `kill` ではなく `pm2 stop` を使います。Linux、macOS、Windows、FreeBSD のどれでも、同じコマンドです。

<details>
<summary>画像のレポート（テキスト版）</summary>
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

witr は、systemd、launchd、Windows サービス、rc.d のほか、Docker、Podman、Kubernetes などのコンテナ、cron、PM2 や supervisord などのプロセスマネージャー、SSH ログイン、tmux、普通のシェルを認識します。

- **読み取るだけです**。[ダッシュボード](#ダッシュボード)でユーザーが指示しない限り、何かを停止したり変更したりすることはありません。
- **どこにも何も送信しません**。テレメトリも、独自の記録もありません。答えはすべて、システムがすでに把握している情報から得ています。
- **ファイルは 1 つだけです**。依存関係のない静的バイナリで、root でなくても動作します。
- **憶測で答えません**。チェーンの途中が失われている場合は、そう伝えます。

witr が生まれた経緯に興味がある方は、[こちらのストーリーをお読みください](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)。

<a id="2-installation"></a><a id="21-quick-install"></a>

## インストール

**Linux、macOS、FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

FreeBSD では、先に `pkg install bash curl` が必要です。または、`pkg install witr` で witr を直接インストールできます。

**Windows**（PowerShell で実行）

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**（macOS、Linux）

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian と Ubuntu**：witr 独自の apt リポジトリから

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>apt リポジトリの詳細</b>：Dockerfile での使い方、対応バージョン、更新</summary>
<br>

Dockerfile では、先に `apt-get install -y curl ca-certificates` を実行してから、上のコマンドを `sudo` なしで実行し、最後を `apt-get install -y witr` にしてください。

このリポジトリは Debian 11 以降、Ubuntu 20.04 以降と、それらの派生ディストリビューションに対応し、witr のビルドがあるすべてのプロセッサーで使えます。`sudo apt upgrade` で witr を最新の状態に保てます。

Debian testing と Ubuntu 26.04 では、ディストリビューション自体も witr を提供しています（`sudo apt install witr`）。ただし、たいていは古いバージョンです。
</details>

<details>
<summary><b>すべてのパッケージマネージャー</b>：Homebrew、AUR、Nix、Winget、Scoop、Chocolatey、Conda、npm、mise など</summary>
<br>

| | コマンド | バージョン |
|---|---------|---------|
| **Homebrew** · macOS、Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb、rpm、apk** · すべての Linux | [ファイルをダウンロード](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS、Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS、Linux、Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS、Linux、Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS、Linux、Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · すべての OS | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh オーバーレイ](https://github.com/gentoo-zh/overlay) | [3 つのコマンド](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS、Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS、Linux、Windows | `aqua g -i pranshuparmar/witr`、続いて `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

ほとんどはボランティアが管理しているため、リリースが 1 つか 2 つ遅れているものもあります。各ディストリビューションの witr のバージョンは [Repology](https://repology.org/project/witr/versions) で確認できます。
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>インストールせずに実行</b>：Nix、Pixi、pkgx で、またはダウンロードした 1 つのファイルで</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

どれも使っていない場合は、[プログラム本体](../docs/install.md#without-installing)をダウンロードして、その場所からそのまま実行してください。ファイルは 1 つだけです。使い終わったら、そのファイルを削除してください。witr はほかに何も残しません。
</details>

<a id="with-an-ai-coding-agent"></a>

**AI コーディングエージェントを使う場合**（Claude Code、Codex、Cursor など）：次の文を貼り付けると、エージェントが witr をインストールし、使い方を覚えます。

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

手動でのインストール手順、ダウンロードしたファイルの署名の確認、シェル補完、witr の削除については、[witr のインストール](../docs/install.md)を参照してください。

<a id="6-example-outputs"></a>

## witr に質問する

| 知りたいこと | 入力するコマンド |
|------------|----------|
| ポート 8080 を使っているのは何？ | `witr --port 8080` |
| nginx はなぜ動いている？ | `witr nginx` |
| プロセス 14233 は何？ | `witr --pid 14233` |
| このファイル、ログ、ロックをつかんでいるのはどのプロセス？ | `witr --file /var/lib/dpkg/lock` |
| このコンテナは何で、Compose ファイルはどこにある？ | `witr --container api` |
| 自分のサービスはなぜ止まった？ | `witr certbot` |
| `certbot` は 1 つ動いているけれど、失敗したほうはどうなった？ | `witr down certbot` |
| 席を外している間に何が失敗した？ | `witr down` |
| このマシンで待ち受けているのは何？ | `witr all --listening --summary --tree` |
| 誰かが SSH 経由で起動したものは何？ | `witr all --source ssh` |
| 直近 1 時間に `deploy` が起動したものは何？ | `witr all --since 1h --user deploy` |
| 起動元を追跡できないプロセスはどれ？ | `witr all --source unknown` |
| ただ見て回るだけでもいい？ | `witr` |

組み合わせれば、一度に複数のことを聞けます：`witr nginx --port 5432 --pid 8123`。あとは、どれだけ詳しく読みたいかを選びます。

| 付けるオプション | 表示される内容 |
|-----|---------|
| `--short` | チェーンだけを 1 行で：`systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | チェーンをツリーで。対象のプロセスが起動したプロセスも表示 |
| `--verbose` | レポートに加えて、CPU、メモリ、I/O、スレッド、開いているファイル、ロック、子プロセス |
| `--warnings` | 警告と注記だけ |
| `--env` | 環境変数（パスワードやトークンが含まれていることがある） |
| `--json` | JSON 形式のレポート（[スクリプト](#json)や AI エージェント向け）。メモリと I/O は `--verbose` で加わる |

<a id="610-what-isnt-running-witr-down"></a>

### 動いていないとき

「これはなぜ動いているのか？」の答えが、「動いていない」であることもあります。その場合、witr はどのように終わったのかを調べます。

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

その下に、プログラム自身の最後の出力が続きます。動いていないものはすべてそうですが、[終了コード](#終了コード)は 2 です。

同じ名前のものがほかに動いていれば、そちらの説明が表示され、失敗したものについての 1 行が添えられます。`witr down certbot` は、動いていないものだけを調べ、一致したものを 10 件まで（`--verbose` を付けるとすべて）詳しく説明します。

名前を付けずに `witr down` を実行すると、システムの起動後に失敗、クラッシュ、または強制終了したまま復帰していないものがすべて一覧表示されます。

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

このために witr が記録を残すことはありません。システムにすでにあるもの、つまりサービスマネージャー、そのログ、カーネルのメッセージ、クラッシュレポート、コンテナランタイムの情報を読み取ります。そのどれを見ても分からない場合は、[witr にも分かりません](../docs/reference.md#when-it-isnt-running)。

<a id="69-every-process-witr-all"></a>

### マシン全体を一度に

`witr all` は、すべてのプロセス、または名前やフィルターに一致するプロセスを説明します。次の例は、小さな Web サーバーで待ち受けているすべてのものと、それぞれを何が起動したかを示しています。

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

ここには注意したい点が 2 つあります。Docker の API がすべてのネットワークインターフェースで待ち受けていること（`:2375`）と、誰かの SSH セッションが今もポート 8000 でフォルダーを公開していることです。この表示は、まさにこうしたものを見つけるためにあります。JSON が必要なら、`witr all --listening --summary --json` で同じ内容が起動元ごとの `Ports` とともに得られます。スナップショットを残して後で比較するには、`witr all --json` の出力を保存してください。

### 答えがはっきりしないとき

**その名前のプログラムが複数ある場合**：witr は、それぞれを何が起動したかを示し、どれか 1 つを選べるようにします。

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

サーバーと、そのサーバーが起動したワーカーは、まとめて 1 つと数えます。表示されるのはサーバーで、ワーカーの PID も示されます。

**その名前のものがない場合**：入力したかったと思われるコマンドが表示されます。

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**起動したものがすでに終了している場合**：チェーンには `? (original parent exited)` と表示され、witr は残っている手がかりを探します。手がかりになるのは、ログインセッション、サービス、そして、どこで起動されたか（npm スクリプト、AI エージェント、CI ジョブなど）を示すプロセス自身の環境変数です。

名前がどのように照合されるかも、そのほかのルールも、すべて [witr の詳細](../docs/reference.md)にあります。

<a id="5-interactive-mode-tui"></a>

## ダッシュボード

`witr` だけを実行すると開きます。`-i` を付けると、特定の対象を表示した状態で開きます：`witr -i nginx` または `witr -i --port 5432`。

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="ダッシュボード。タブには、プロセス、ポート、コンテナ、ロック、ダウンしているものがあります。CPU とメモリの使用量を示すプロセスの一覧の横に、選択中のプロセスの起動元、祖先、コマンドが表示されています。">
</picture></p>

- **5 つのタブ**：プロセス、ポート、コンテナ、ファイルロック（Windows にはありません）、ダウンしているもの。自動で更新されます。
- **Enter** で完全なレポートが開きます。**/** で検索、**Tab** でペインの間を移動し、**?** で表示中の画面のすべてのキーを確認できます。マウスも使えます。
- **a** で、プロセスの停止、一時停止、再開、優先度の変更（renice）ができます。その前に、対象のプロセスを示す確認が表示されます。witr は、自分自身や、自分が動いているシェルには操作を行いません。

キー操作と各タブの動作は、[インタラクティブモード](../docs/reference.md#interactive-mode)で説明しています。

<a id="3-using-witr-with-ai-coding-agents"></a>

## AI エージェント向け

コーディングエージェントは、使用中のポートや残ったままの開発サーバーに一日中ぶつかり、`lsof`、`ps`、`docker ps` の出力をつなぎ合わせて答えを探しています。witr は 1 回の呼び出しで答えます。結果は[フィールドごとに説明のある](#json) JSON で、何が起きたかは終了コードで分かります。

まだ witr がない場合は、[1 つの文](#with-an-ai-coding-agent)で、エージェントに witr をインストールさせ、ガイドを読ませることができます。すでにある場合は、次の中から合うものを選んでください。

<a id="official-agent-skill"></a>

### スキル

どのコマンドが合うか、答えをどう読むか、そして何かを停止する前にユーザーに確認することを、エージェントに教えます。

- Claude Code：`/plugin marketplace add pranshuparmar/witr`、続いて `/plugin install witr@witr`
- その他のエージェント：[`plugins/witr/skills/witr`](../plugins/witr/skills/witr) をエージェントのスキルフォルダーにコピー
- どこでも：`witr skill` は、お使いの witr に合ったガイドを、ネットワークなしで表示します。保存するには `witr skill > SKILL.md`、Windows PowerShell 5.1 では `cmd /c "witr skill > SKILL.md"` を実行します。

### MCP サーバー

[Model Context Protocol](https://modelcontextprotocol.io) に対応したアプリ向けです。「ポート 3000 で何が動いている？」「web1 の nginx はなぜ止まった？」のように、普段の言葉で聞けます。Claude Code では次のようにします。

```bash
claude mcp add witr -- witr mcp
```

ほかのほとんどのアプリでは、設定に追加します。2 つ目の項目は、普段使っている SSH ログインを通じて、別のマシンに問い合わせるものです（パスワードを入力できないため、鍵が必要です）。

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

提供するツールは `explain`、`list`、`down` の 3 つで、どれも読み取るだけです。ポートを開くことも、環境変数を表示することもなく、アプリを実行しているユーザーの権限で動作します。ただし、コマンドラインはアプリから見え、そこにパスワードやトークンが含まれていることがあります。[詳細はこちら](../docs/reference.md#mcp-server)。

### プロジェクト用のメモ

<details>
<summary>エージェントが witr を思い出すように、<code>AGENTS.md</code> や <code>CLAUDE.md</code> に書いておく内容</summary>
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

[llms.txt](../llms.txt) には、witr のドキュメントがプレーンな Markdown として一覧になっています。

<a id="4-using-witr-in-github-actions"></a>

## GitHub Actions で使う

[setup-witr](https://github.com/marketplace/actions/setup-witr) は、Linux、macOS、Windows のランナーに witr をインストールします。次のようにしておけば、必要なポートがすでに使われていてテストが失敗したときに、何が使っているのかがログに示されます。

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` は、witr 自身の[終了コード](#終了コード)でステップが失敗するのを防ぎます。setup-witr には、ジョブがセルフホストランナーで動かしたまま残したものを一覧表示する方法など、[ほかのレシピ](https://github.com/pranshuparmar/setup-witr#recipes)もあります。

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## リファレンス

### オプション

```text
witr <name>                  最も近い一致。-x, --exact を付けると名前全体の一致のみ
  -o, --port <number>        このポートを使っているもの
  -p, --pid <number>         このプロセス
  -f, --file <path>          このファイルをつかんでいるもの
  -c, --container <name>     このコンテナ
      --short, --tree, --verbose, --warnings, --env, --json     どこまで表示するか
  -i, --interactive          ダッシュボードを開く

witr all                     すべてのプロセス、または指定したフィルターをすべて満たすもの：
                             名前, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              何が起動したかでグループ分け。--tree を付けると 1 つのツリー
      --short, --tree, --verbose, --env, --json     どこまで表示するか

witr down                    異常終了して、まだダウンしているもの
witr down <name>             その名前のもののうち、動いていないものすべて
      --since 1d             その期間内に終わったものだけ
      --short, --verbose, --json     どこまで表示するか

witr skill, witr mcp         AI エージェント向け
witr completion <shell>      bash、zsh、fish、powershell 用
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- 対象は繰り返したり、組み合わせたりできます。`--file` 以外は、リストも受け付けます：`--port 80,443`。
- 色が付くのはターミナルだけです。`--no-color` または `NO_COLOR` でオフになり、`--force-color` を付けるとパイプでも色が残るので、`less -R` や [fzf](../docs/reference.md#fzf-and-skim) で使えます。
- プロセスの名前が witr 自身のコマンド（`all`、`down`、`skill`、`mcp`、`completion`、`help`）と同じ場合は、名前の前に `--` が必要です：`witr -- down`。

すべてのオプションは、[CLI リファレンス](../docs/cli/witr.md)と `man witr` にあります。

<a id="81-exit-codes"></a>

### 終了コード

| コード | 意味 |
|:----:|---------|
| 0 | 見つかった。問題は見当たらない |
| 1 | 見つかったが、警告がある |
| 2 | 見つからない、または動いていない（どのように終わったかを witr が説明できる場合も含む）。見えないだけの可能性がある場合は、メッセージに示される |
| 3 | 存在するか、その可能性があるが、システムまたはコンテナランタイムが見ることを許可していない（他のユーザーのプロセスが使っているポートなど）。`sudo` を付けて再試行 |
| 4 | 無効な入力、または複数のプログラムが同じ程度に一致 |
| 5 | 何かが失敗した、またはコンテナランタイム、ネットワークディスク、macOS の `lsof` が時間内に応答しなかった |
| 6 | 見つかったが、何が起動したかを追跡できない |

対象が複数ある場合は、最も深刻なものが採用されます。6 は 1 より上、残りより下に位置付けられます。`witr all` は実行できれば 0 で終了しますが、指定した対象が何にも一致しない場合は 2（見えていないだけの可能性がある場合は 3）になります。`witr down` は、異常終了してまだダウンしているものがあれば 1、なければ 0、指定した名前のものが何もなければ 2 で終了します。

<a id="82-standard-output-sections"></a>

### 警告と注記

**警告**は、何か問題があることを示す兆候です。警告があると終了コードは 1 になり、何がプロセスを起動したかを追跡できない場合は 6 になります。

- ゾンビプロセス、または停止状態のプロセス
- 5 回を超える自動再起動
- 背後にサービスマネージャーもスーパーバイザーもない
- プロセスを起動したプロセスが終了している
- 起動後に削除されたプログラム、または一時フォルダーから実行されているプログラム
- `LD_PRELOAD` または `DYLD_*` が設定されている（ライブラリの注入に使われることがある）

**注記**は、知っておく価値はあるものの、普通のことです。たとえば、root としての実行、すべてのインターフェースでの待ち受け、ヘルスチェックのないコンテナ、90 日を超える稼働、そして[ほかにもいくつか](../docs/reference.md#warnings-and-notes)あります。

[レポートの読み方](../docs/reference.md#reading-the-report)で、すべての行を順に説明しています。

<a id="83-json-output"></a>

### JSON

`--json` は、どの表示でも使えます。次の例は `witr --port 5000 --json` の出力で、たいていの疑問に答えられるフィールドだけを残したものです。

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

`Source` はプロセスを管理しているもの、`Ancestry` はプロセスを起動したチェーンで、最初のプロセスからこのプロセスまでが並びます。

答えが 1 つに決まらなかった検索の結果も JSON です。`{Target, Error}` に加えて、選択肢が複数ある場合は `Matches`、意図していたと思われるものは `Suggestions`、どのように終わったかは `NotRunning` に入ります。その各項目には、`State`（`failed`、`crashed`、`killed`、`stopped`、`exited`、`not started`、`disabled`、`restarting`、`ended` のいずれか）、そこに至るまでの `Chain`、そして `LastOutput` があります。[すべての形式](../docs/reference.md#json-shapes)を、フィールドとともに一覧にしています。

この出力は、利用者との契約です。

- **フィールドの名前、型、意味は変わりません**。リリースで行うのはフィールドの追加だけなので、知らないフィールドは無視してください。それ以外の変更は、リリースノートで明記します。
- **文言は変わることがあります**。エラー、注記、警告、説明の文章ではなく、フィールドと終了コードで判定してください。
- **どの文書も、自身のスキーマを示します**。最初のフィールドである `$schema` は、各フィールドの意味を記した [JSON Schema](https://json-schema.org) のアドレスです。
- **欠けている値は 0 ではありません**。witr が読み取れなかった数値は省略されます。0 は本当に 0 ですが、[例外](../docs/reference.md#json-shapes)が 1 つあります。空のリストは `[]` になるか省略され、`null` になることはありません。

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## 対応プラットフォーム

**Linux**：x86_64、arm64、loong64、32 ビット x86、32 ビット ARM（ARMv6 以降）。**macOS、Windows、FreeBSD**：x86_64、arm64。

どの種類の検索も、4 つのシステムすべてで使えます。チェーン、サービスマネージャーとプロセスマネージャー、コンテナ、SSH ログイン、ソケット、Git、警告、JSON、ダッシュボードも同様です。それ以外は、システムが何を提供しているかによって異なります。

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| 動いていない理由、`witr down` | ✅ | ✅ | ◐ | ◐ | Windows：最後の出力なし。FreeBSD：自ら終了したサービスや、root が `sudo` を使わずに停止したサービスは、記録が残らない |
| 前回の実行の終わり方 | ✅ | ✅ | ✅ | ◐ | FreeBSD：コンテナのみ |
| cron ジョブ | ✅ | ✅ | – | ✅ | Windows：タスク スケジューラのジョブは、そのようなものとして認識されない |
| スケジュール | ✅ | ✅ | – | – | systemd タイマー、launchd の間隔とカレンダー |
| 再起動の設定 | ✅ | ✅ | ✅ | – | `Restart=`、KeepAlive、回復操作。コンテナの設定はすべてのシステムで対応 |
| 再起動回数 | ✅ | ◐ | ◐ | ◐ | Linux：サービスとコンテナ。その他：コンテナ |
| ログの場所 | ✅ | ✅ | ◐ | ✅ | Windows：イベントビューアー。プロセスが書き込むファイルは示さない |
| 環境変数 | ✅ | ◐ | ◐ | ✅ | macOS と Windows は、保護されたプログラムの環境変数を非公開にする |
| ファイルロック | ✅ | ✅ | – | ✅ | FreeBSD：13.2 以降 |
| 開いているファイル（`--verbose`） | ✅ | ◐ | ◐ | ◐ | macOS：数と最初の 10 個。その他：数 |
| 誰のログインから起動されたか（`sudo` を使った場合など） | ✅ | – | – | ✅ | |
| SSH ログインに使われた鍵 | ✅ | ◐ | – | ✅ | `sudo` 使用時。macOS では `--verbose` も必要 |
| tmux または screen のセッション | ✅ | ✅ | – | ✅ | |
| Snap、Flatpak、昇格したケーパビリティ | ✅ | – | – | – | |
| 一時停止、優先度の変更（renice）、シグナル | ✅ | ✅ | ◐ | ✅ | Windows：ハングアップと割り込みはなく、Terminate は Kill と同じ |

✅ 対応 &nbsp; ◐ 一部対応 &nbsp; – 非対応

コンテナ：すべてのシステムで Docker、Podman、nerdctl、Kubernetes。Linux と macOS で Colima。Linux で Incus、LXC、LXD。FreeBSD で jail。macOS で Apple の `container`。

<a id="92-permissions-note"></a>

### 権限

witr は root でなくても動作しますが、システムが他のユーザーのプロセスを witr から隠すことがあります。それが答えに影響する場合、witr はその旨を示します。`sudo` を使うか、管理者として開いたターミナルで実行すれば、たいていは残りも表示されます。

- **`sudo: witr: command not found` と表示される場合**：sudo は、witr のあるフォルダーを検索しません。代わりに `sudo "$(command -v witr)"` を使ってください。
- **コンテナ内では**、root でも他のユーザーのプロセスが見えないことがあります。コンテナを `--cap-add SYS_PTRACE` 付きで起動してください。
- **Linux で動いていない理由を調べるとき**は、システムのジャーナルを読むために、`sudo` か、`adm` または `systemd-journal` グループへの所属が必要です。

各システムが何を隠すかは、[witr に見えるもの](../docs/reference.md#what-witr-can-see)にあります。

---

<div align="center">

**これで、なぜ動いているのかがわかりました。あれがなぜ動いていないのかも。**

witr の答えが間違っていた、または答えられなかった場合は、[issue を作成](https://github.com/pranshuparmar/witr/issues/new/choose)してください。<br>
質問やアイデアは [Discussions](https://github.com/pranshuparmar/witr/discussions) で、コードは[プルリクエスト](../CONTRIBUTING.md)でお待ちしています。

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [セキュリティ](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [プレイグラウンド](https://pranshuparmar.github.io/witr/?lang=ja) &nbsp;·&nbsp; [本物の Linux マシン](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
