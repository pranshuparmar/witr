<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · **한국어** · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>이 문서는 [영어 README](../README.md)의 번역본입니다. 영어 README가 기준 문서이며 이 번역보다 더 최신일 수 있습니다.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### 이건 왜 실행 중일까요? 저건 왜 실행 중이 아닐까요?

포트, 프로세스, 컨테이너, 파일에 대해 물어보세요.<br>
witr는 무엇이 그것을 시작했고, 무엇이 관리하며, 로그가 어디에 있는지 알려 줍니다.<br>
[`witr all`](#머신-전체를-한-번에)은 실행 중인 모든 것을 한 번에 같은 방식으로 설명합니다.<br>
그리고 실행 중이 아닌 것에 대해서는 [`witr down`](#실행-중이-아닐-때)이 어떻게 끝났고 무엇이 가로막고 있는지 알려 줍니다.

[![최신 릴리스](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr 액션](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![지원 플랫폼](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#지원-플랫폼)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift의 pranshuparmar/witr" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift 이달의 Go 저장소 1위" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025년 12월 이달의 Show HN 1위" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 이건 왜 실행 중일까요? 프로세스, 포트, 컨테이너, 파일을 추적합니다. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[설치](#설치) &nbsp;·&nbsp; [답할 수 있는 질문](#witr에게-물어보기) &nbsp;·&nbsp; [대시보드](#대시보드) &nbsp;·&nbsp; [AI 에이전트](#ai-에이전트용) &nbsp;·&nbsp; [GitHub Actions](#github-actions에서-사용하기) &nbsp;·&nbsp; [레퍼런스](#레퍼런스)

<a href="https://pranshuparmar.github.io/witr/?lang=ko"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000의 보고서. 프로세스는 node(pid 14233)이며, 2일 전에 systemd, PM2, node로 이어지는 체인을 통해 시작되었습니다. 소스(Source)는 pm2이고, systemd가 이 pm2를 pm2-pranshu.service로 실행합니다. 보고서에는 로그, 작업 디렉터리, Git 저장소, 연결도 나와 있습니다.">
</picture></a>

**브라우저에서 체험하기:** [가이드 튜토리얼](https://pranshuparmar.github.io/witr/?lang=ko) 또는 [실제 Linux 머신](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## 질문 다섯 개 대신 하나

5000번 포트가 이미 사용 중이고, 무엇이 쓰고 있는지 알고 싶다고 해 봅시다. 보통은 이런 식입니다.

```bash
sudo lsof -i :5000         # node, PID 14233. 어떤 node일까?
ps aux | grep 14233        # node /srv/expense-manager/index.js. 누가 시작했을까?
docker ps                  # 컨테이너는 아님
systemctl status node      # 그런 이름의 서비스도 아님
sudo kill 14233            # 잠시 뒤 새 PID로 다시 나타남
```

`witr --port 5000`은 위 그림처럼 한 번에 답합니다. PM2가 시작했고, systemd가 그 PM2를 `pm2-pranshu.service`로 실행합니다. 그러니 이것을 끝내는 명령은 `kill`이 아니라 `pm2 stop`입니다. Linux, macOS, Windows, FreeBSD에서 모두 같은 명령을 씁니다.

<details>
<summary>그림 속 보고서(텍스트)</summary>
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

witr는 systemd, launchd, Windows 서비스, rc.d를 비롯해 Docker, Podman, Kubernetes 등의 컨테이너, cron, PM2와 supervisord 같은 프로세스 관리자, SSH 로그인, tmux, 일반 셸을 인식합니다.

- **읽기만 합니다.** [대시보드](#대시보드)에서 직접 요청하지 않는 한 아무것도 중지하거나 변경하지 않습니다.
- **어디에도 아무것도 보내지 않습니다.** 텔레메트리도, 자체 기록도 없습니다. 모든 답은 시스템이 이미 알고 있는 것에서 나옵니다.
- **파일 하나가 전부입니다.** 의존성이 없는 정적 바이너리이며, root 없이도 동작합니다.
- **지어내지 않습니다.** 체인에서 끊긴 곳이 있으면 그렇다고 알려 줍니다.

witr가 어떻게 탄생했는지 궁금하신가요? [이야기를 읽어 보세요](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## 설치

**Linux, macOS, FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

FreeBSD에서는 먼저 `pkg install bash curl`이 필요합니다. 또는 `pkg install witr`로 witr를 바로 설치하세요.

**Windows** (PowerShell에서 실행)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew** (macOS, Linux)

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian과 Ubuntu**: witr 자체 apt 저장소에서 설치

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>apt 저장소에 대해 더 알아보기</b>: Dockerfile에서 사용, 지원 버전, 업데이트</summary>
<br>

Dockerfile에서는 먼저 `apt-get install -y curl ca-certificates`를 실행한 다음, 위의 명령들을 `sudo` 없이 실행하고, 마지막은 `apt-get install -y witr`로 끝내세요.

이 저장소는 Debian 11 이상, Ubuntu 20.04 이상과 그 파생 배포판을 지원하며, witr가 빌드되는 모든 프로세서에서 쓸 수 있습니다. `sudo apt upgrade`로 witr를 최신 상태로 유지할 수 있습니다.

Debian testing과 Ubuntu 26.04는 자체적으로도 witr를 제공합니다(`sudo apt install witr`). 다만 대개 더 오래된 버전입니다.
</details>

<details>
<summary><b>모든 패키지 관리자</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise 등</summary>
<br>

| | 명령 | 버전 |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · 모든 Linux | [파일 다운로드](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · 모든 OS | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh 오버레이](https://github.com/gentoo-zh/overlay) | [명령 세 개](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, 그다음 `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

대부분 자원봉사자가 관리하므로, 일부는 한두 릴리스 뒤처져 있습니다. 배포판별 witr 버전은 [Repology](https://repology.org/project/witr/versions)에서 볼 수 있습니다.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>설치 없이 실행하기</b>: Nix, Pixi, pkgx로, 또는 다운로드한 파일 하나로</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

이 중에 쓰는 것이 없다면 [프로그램 자체](../docs/install.md#without-installing)를 다운로드해 그 자리에서 바로 실행하세요. 파일은 하나뿐입니다. 다 쓴 뒤에는 그 파일을 삭제하세요. witr는 그 밖에 아무것도 남기지 않습니다.
</details>

<a id="with-an-ai-coding-agent"></a>

**AI 코딩 에이전트를 쓴다면** (Claude Code, Codex, Cursor 등): 다음 문장을 붙여 넣으세요. 에이전트가 witr를 설치하고 사용법을 익힙니다.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

직접 설치하는 단계, 다운로드한 파일의 서명 확인, 셸 자동 완성, witr 제거는 [witr 설치하기](../docs/install.md)에 설명되어 있습니다.

<a id="6-example-outputs"></a>

## witr에게 물어보기

| 궁금한 것 | 입력할 명령 |
|------------|----------|
| 8080 포트를 쓰고 있는 것은 무엇일까? | `witr --port 8080` |
| nginx는 왜 실행 중일까? | `witr nginx` |
| 프로세스 14233은 무엇일까? | `witr --pid 14233` |
| 이 파일, 로그, 잠금을 어떤 프로세스가 붙잡고 있을까? | `witr --file /var/lib/dpkg/lock` |
| 이 컨테이너는 무엇이고, Compose 파일은 어디에 있을까? | `witr --container api` |
| 내 서비스는 왜 멈췄을까? | `witr certbot` |
| `certbot` 하나는 실행 중인데, 실패한 쪽은 어떻게 된 걸까? | `witr down certbot` |
| 자리를 비운 사이에 무엇이 실패했을까? | `witr down` |
| 이 머신에서 무엇이 리스닝 중일까? | `witr all --listening --summary --tree` |
| 사람들이 SSH로 접속해서 시작한 것은 무엇일까? | `witr all --source ssh` |
| 최근 1시간 안에 `deploy`가 시작한 것은 무엇일까? | `witr all --since 1h --user deploy` |
| 출처를 추적할 수 없는 프로세스는 무엇일까? | `witr all --source unknown` |
| 그냥 둘러보기만 해도 될까? | `witr` |

섞어 쓰면 여러 개를 한 번에 물어볼 수 있습니다: `witr nginx --port 5432 --pid 8123`. 그런 다음 얼마나 자세히 볼지 고르세요.

| 추가할 옵션 | 표시되는 내용 |
|-----|---------|
| `--short` | 체인만 한 줄로: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | 체인을 트리로. 대상 프로세스가 시작한 프로세스도 표시 |
| `--verbose` | 보고서에 더해 CPU, 메모리, I/O, 스레드, 열린 파일, 잠금, 자식 프로세스 |
| `--warnings` | 경고와 참고 사항만 |
| `--env` | 환경 변수(비밀번호나 토큰이 들어 있을 수 있음) |
| `--json` | JSON 형식의 보고서([스크립트](#json)와 AI 에이전트용). 메모리와 I/O는 `--verbose`로 추가됨 |

<a id="610-what-isnt-running-witr-down"></a>

### 실행 중이 아닐 때

"이건 왜 실행 중일까요?"라는 질문의 답이 "실행 중이 아니다"일 때도 있습니다. 그러면 witr는 그것이 어떻게 끝났는지 찾아봅니다.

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

그 아래에는 프로그램 자체의 마지막 출력이 나옵니다. 실행 중이 아닌 모든 것과 마찬가지로 [종료 코드](#종료-코드)는 2입니다.

같은 이름의 다른 것이 실행 중이라면 그것이 표시되고, 실패한 것에 대한 설명이 한 줄 덧붙습니다. `witr down certbot`은 실행 중이 아닌 것만 살펴보고, 일치하는 것을 최대 10개까지, `--verbose`를 붙이면 모두 자세히 설명합니다.

이름 없이 `witr down`을 실행하면, 시스템이 시작된 이후 실패했거나 비정상 종료되었거나 강제 종료된 뒤 다시 돌아오지 않은 것을 모두 나열합니다.

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

이를 위해 witr가 따로 남기는 기록은 없습니다. 시스템에 이미 있는 것, 즉 서비스 관리자, 그 로그, 커널 메시지, 크래시 보고서, 컨테이너 런타임의 정보를 읽습니다. 그중 어디에서도 알 수 없는 것은 [witr도 알지 못합니다](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### 머신 전체를 한 번에

`witr all`은 모든 프로세스, 또는 이름이나 필터에 일치하는 프로세스를 설명합니다. 다음은 작은 웹 서버에서 리스닝 중인 모든 것과, 각각을 무엇이 시작했는지 보여 줍니다.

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

여기서 눈여겨볼 것이 두 가지 있습니다. Docker의 API가 모든 네트워크 인터페이스에서 리스닝하고 있고(`:2375`), 누군가의 SSH 세션이 아직도 8000번 포트에서 폴더를 공유하고 있습니다. 이 보기는 바로 이런 것을 찾아내기 위한 것입니다. JSON이 필요하면 `witr all --listening --summary --json`이 같은 내용을 소스별 `Ports`와 함께 보여 줍니다. 스냅샷을 보관했다가 나중에 비교하려면 `witr all --json`의 출력을 저장하세요.

### 답이 확실하지 않을 때

**그 이름의 프로그램이 여러 개일 때:** witr는 각각을 무엇이 시작했는지 보여 주고, 하나를 고를 수 있게 합니다.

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

서버와 그 서버가 시작한 워커는 하나로 셉니다. 서버가 표시되고, 워커의 PID도 함께 나옵니다.

**그 이름을 가진 것이 없을 때:** 입력하려던 것으로 보이는 명령을 알려 줍니다.

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**시작한 것이 이미 종료되었을 때:** 체인에 `? (original parent exited)`가 표시되고, witr는 남아 있는 단서를 찾습니다. 단서는 로그인 세션, 서비스, 그리고 어디에서 시작되었는지(npm 스크립트, AI 에이전트, CI 작업 등)를 알려 주는 프로세스 자체의 환경 변수입니다.

이름이 어떻게 일치하는지와 그 밖의 모든 규칙은 [witr 상세 설명](../docs/reference.md)에 있습니다.

<a id="5-interactive-mode-tui"></a>

## 대시보드

`witr`만 실행하면 열립니다. `-i`를 붙이면 특정 대상이 열린 상태로 시작합니다: `witr -i nginx` 또는 `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="대시보드. 프로세스, 포트, 컨테이너, 잠금, 다운된 항목 탭이 있고, CPU와 메모리 사용량이 표시된 프로세스 목록 옆에 선택한 프로세스의 소스, 조상, 명령이 나와 있습니다.">
</picture></p>

- **탭 다섯 개:** 프로세스, 포트, 컨테이너, 파일 잠금(Windows에는 없음), 다운된 항목. 자동으로 새로 고쳐집니다.
- **Enter**를 누르면 전체 보고서가 열립니다. **/** 키로 검색하고, **Tab** 키로 패널 사이를 이동하며, **?** 키를 누르면 지금 있는 화면의 모든 키가 표시됩니다. 마우스도 사용할 수 있습니다.
- **a**를 누르면 프로세스를 중지, 일시 중지, 재개하거나 우선순위를 변경(renice)할 수 있습니다. 실행하기 전에 대상 프로세스의 이름을 보여 주고 확인을 받습니다. witr는 자기 자신이나 자신이 실행되고 있는 셸에는 작업을 수행하지 않습니다.

키와 각 탭의 동작은 [대화형 모드](../docs/reference.md#interactive-mode)에 설명되어 있습니다.

<a id="3-using-witr-with-ai-coding-agents"></a>

## AI 에이전트용

코딩 에이전트는 온종일 사용 중인 포트와 남아 있는 개발 서버에 부딪히며, `lsof`, `ps`, `docker ps`의 출력을 짜 맞춰 답을 찾습니다. witr는 한 번의 호출로 답합니다. 결과는 [필드마다 설명이 있는](#json) JSON이고, 무슨 일이 일어났는지는 종료 코드가 알려 줍니다.

아직 witr가 없다면 [문장 하나](#with-an-ai-coding-agent)로 에이전트가 witr를 설치하고 가이드를 읽게 할 수 있습니다. 이미 있다면 다음 중에서 알맞은 것을 고르세요.

<a id="official-agent-skill"></a>

### 스킬

어떤 명령이 맞는지, 답을 어떻게 읽는지, 그리고 무언가를 중지하기 전에 먼저 사용자에게 물어봐야 한다는 것을 에이전트에게 가르칩니다.

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, 그다음 `/plugin install witr@witr`
- 다른 에이전트: [`plugins/witr/skills/witr`](../plugins/witr/skills/witr)를 에이전트의 스킬 폴더에 복사
- 어디서나: `witr skill`은 사용 중인 witr에 맞는 가이드를 네트워크 없이 출력합니다. 보관하려면 `witr skill > SKILL.md`, Windows PowerShell 5.1에서는 `cmd /c "witr skill > SKILL.md"`를 실행하세요.

### MCP 서버

[Model Context Protocol](https://modelcontextprotocol.io)을 지원하는 앱을 위한 것입니다. "3000번 포트에 뭐가 있어?", "web1에서 nginx가 왜 멈췄어?"처럼 평소 쓰는 말로 물어보면 됩니다. Claude Code에서는 다음과 같이 합니다.

```bash
claude mcp add witr -- witr mcp
```

다른 앱은 대부분 설정에 추가합니다. 두 번째 항목은 이미 쓰고 있는 SSH 로그인을 통해 다른 머신에 물어봅니다(비밀번호를 입력할 수 없으므로 키가 필요합니다).

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

도구는 `explain`, `list`, `down` 세 가지이며, 모두 읽기만 합니다. 포트를 열지 않고, 환경 변수를 절대 보여 주지 않으며, 앱을 실행하는 사용자의 권한으로 동작합니다. 다만 명령줄은 앱에 보이며, 여기에 비밀번호나 토큰이 들어 있는 경우도 있습니다. [더 알아보기](../docs/reference.md#mcp-server).

### 프로젝트에 넣을 메모

<details>
<summary>에이전트가 witr를 떠올리도록 <code>AGENTS.md</code>나 <code>CLAUDE.md</code>에 넣을 내용</summary>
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

[llms.txt](../llms.txt)에는 witr의 문서가 일반 Markdown 형식으로 나열되어 있습니다.

<a id="4-using-witr-in-github-actions"></a>

## GitHub Actions에서 사용하기

[setup-witr](https://github.com/marketplace/actions/setup-witr)는 Linux, macOS, Windows 러너에 witr를 설치합니다. 다음과 같이 해 두면, 필요한 포트를 이미 무언가가 쓰고 있어서 테스트가 실패했을 때 그것이 무엇인지 로그에 나옵니다.

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true`는 witr 자체의 [종료 코드](#종료-코드) 때문에 단계가 실패하지 않도록 합니다. setup-witr에는 셀프 호스티드 러너에 작업이 실행 상태로 남겨 둔 것을 나열하는 방법 등 [더 많은 활용 예](https://github.com/pranshuparmar/setup-witr#recipes)가 있습니다.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## 레퍼런스

### 옵션

```text
witr <name>                  가장 가까운 일치. -x, --exact를 쓰면 이름 전체가 같은 것만
  -o, --port <number>        이 포트를 쓰는 것
  -p, --pid <number>         이 프로세스
  -f, --file <path>          이 파일을 붙잡고 있는 것
  -c, --container <name>     이 컨테이너
      --short, --tree, --verbose, --warnings, --env, --json     얼마나 자세히 표시할지
  -i, --interactive          대시보드 열기

witr all                     모든 프로세스, 또는 지정한 필터를 모두 통과하는 프로세스:
                             이름, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              무엇이 시작했는지에 따라 묶음. --tree와 함께 쓰면 하나의 트리로
      --short, --tree, --verbose, --env, --json     얼마나 자세히 표시할지

witr down                    비정상적으로 끝난 뒤 아직 다운된 것
witr down <name>             그 이름을 가진 것 중 실행 중이 아닌 모든 것
      --since 1d             그 시간 안에 끝난 것만
      --short, --verbose, --json     얼마나 자세히 표시할지

witr skill, witr mcp         AI 에이전트용
witr completion <shell>      bash, zsh, fish, powershell용
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- 대상은 반복하거나 섞어 쓸 수 있습니다. `--file`을 제외하면 모두 목록도 받습니다: `--port 80,443`.
- 색상은 터미널에서만 사용됩니다. `--no-color`나 `NO_COLOR`로 끌 수 있으며, `--force-color`는 파이프에서도 색상을 유지하므로 `less -R`이나 [fzf](../docs/reference.md#fzf-and-skim)와 함께 쓸 수 있습니다.
- 프로세스 이름이 witr 자체 명령(`all`, `down`, `skill`, `mcp`, `completion`, `help`)과 같으면 이름 앞에 `--`가 필요합니다: `witr -- down`.

모든 옵션은 [CLI 레퍼런스](../docs/cli/witr.md)와 `man witr`에 있습니다.

<a id="81-exit-codes"></a>

### 종료 코드

| 코드 | 의미 |
|:----:|---------|
| 0 | 찾았고, 문제가 없어 보임 |
| 1 | 찾았고, 경고가 있음 |
| 2 | 찾을 수 없거나 실행 중이 아님(어떻게 끝났는지 witr가 말할 수 있는 경우도 포함). 숨겨져 있을 수도 있으면 메시지에 그렇게 표시됨 |
| 3 | 존재하거나 존재할 수 있지만 시스템이나 컨테이너 런타임이 볼 수 없게 함(예: 다른 사용자의 프로세스가 점유한 포트). `sudo`로 다시 시도 |
| 4 | 잘못된 입력, 또는 여러 프로그램이 똑같은 정도로 일치함 |
| 5 | 무언가 실패했거나, 컨테이너 런타임, 네트워크 디스크, macOS의 `lsof`가 제때 응답하지 않음 |
| 6 | 찾았지만, 무엇이 시작했는지 추적할 수 없음 |

대상이 여러 개면 가장 심각한 것을 따릅니다. 6은 1보다 높고 나머지보다 낮은 순위입니다. `witr all`은 실행되기만 하면 0으로 종료하지만, 지정한 대상에 일치하는 것이 없으면 2(숨겨져 있을 수도 있으면 3)로 종료합니다. `witr down`은 비정상적으로 끝난 뒤 아직 다운된 것이 있으면 1, 없으면 0, 지정한 이름을 가진 것이 아무것도 없으면 2로 종료합니다.

<a id="82-standard-output-sections"></a>

### 경고와 참고 사항

**경고**는 무언가 잘못되었다는 신호입니다. 경고가 있으면 종료 코드가 1이 되고, 무엇이 프로세스를 시작했는지 추적할 수 없으면 6이 됩니다.

- 좀비 프로세스 또는 중지된 프로세스
- 5회를 넘는 자동 재시작
- 관리하는 서비스 관리자나 슈퍼바이저가 없음
- 프로세스를 시작한 프로세스가 종료됨
- 시작된 뒤 삭제된 프로그램, 또는 임시 폴더에서 실행되는 프로그램
- 라이브러리를 주입할 수 있는 `LD_PRELOAD` 또는 `DYLD_*`가 설정됨

**참고 사항**은 알아 둘 만하지만 정상적인 것입니다. 예를 들면 root로 실행, 모든 인터페이스에서 리스닝, 헬스체크가 없는 컨테이너, 90일을 넘긴 실행 시간이 있고, 그 밖에 [몇 가지가 더](../docs/reference.md#warnings-and-notes) 있습니다.

[보고서 읽는 법](../docs/reference.md#reading-the-report)에서 모든 줄을 차례로 설명합니다.

<a id="83-json-output"></a>

### JSON

`--json`은 모든 보기에서 쓸 수 있습니다. 다음은 `witr --port 5000 --json`의 출력에서 대부분의 질문에 답하는 필드만 남긴 것입니다.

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

`Source`는 프로세스를 관리하는 주체이고, `Ancestry`는 프로세스를 시작한 체인으로 첫 번째 프로세스부터 이 프로세스까지 이어집니다.

답이 하나로 정해지지 않은 조회의 결과도 JSON입니다. `{Target, Error}`에 더해, 고를 것이 여러 개면 `Matches`, 의도했을 만한 것은 `Suggestions`, 어떻게 끝났는지는 `NotRunning`에 들어갑니다. 그 안의 각 항목에는 `State`(`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting`, `ended` 중 하나), 그렇게 되기까지의 `Chain`, 그리고 `LastOutput`이 있습니다. [모든 형식](../docs/reference.md#json-shapes)이 필드와 함께 정리되어 있습니다.

이 출력은 사용자와의 계약입니다.

- **필드의 이름, 타입, 의미는 바뀌지 않습니다.** 릴리스에서는 필드가 추가되기만 하므로, 모르는 필드는 무시하세요. 그 밖의 변경은 릴리스 노트에 명시합니다.
- **문구는 바뀔 수 있습니다.** 오류, 참고 사항, 경고, 설명의 문구가 아니라 필드와 종료 코드로 판단하세요.
- **모든 문서는 자신의 스키마를 밝힙니다.** 첫 번째 필드인 `$schema`는 각 필드의 의미를 설명하는 [JSON Schema](https://json-schema.org)의 주소입니다.
- **빠진 값은 0이 아닙니다.** witr가 읽지 못한 숫자는 생략됩니다. 0은 실제로 0이며, [예외](../docs/reference.md#json-shapes)가 하나 있습니다. 빈 목록은 `[]`이거나 생략되며, `null`이 되는 일은 없습니다.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## 지원 플랫폼

**Linux**: x86_64, arm64, loong64, 32비트 x86, 32비트 ARM(ARMv6 이상). **macOS, Windows, FreeBSD**: x86_64, arm64.

모든 종류의 조회가 네 시스템 모두에서 동작합니다. 체인, 서비스 관리자와 프로세스 관리자, 컨테이너, SSH 로그인, 소켓, Git, 경고, JSON, 대시보드도 마찬가지입니다. 나머지는 시스템이 무엇을 제공하는지에 따라 다릅니다.

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| 실행 중이 아닌 이유, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: 마지막 출력 없음. FreeBSD: 스스로 종료한 서비스나 root가 `sudo` 없이 중지한 서비스는 기록이 남지 않음 |
| 이전 실행이 어떻게 끝났는지 | ✅ | ✅ | ✅ | ◐ | FreeBSD: 컨테이너만 |
| cron 작업 | ✅ | ✅ | – | ✅ | Windows: 작업 스케줄러의 작업은 예약된 작업으로 인식되지 않음 |
| 스케줄 | ✅ | ✅ | – | – | systemd 타이머, launchd 실행 간격 및 캘린더 |
| 재시작 설정 | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, 복구 동작. 컨테이너의 설정은 모든 시스템에서 지원 |
| 재시작 횟수 | ✅ | ◐ | ◐ | ◐ | Linux: 서비스와 컨테이너. 나머지: 컨테이너 |
| 로그 위치 | ✅ | ✅ | ◐ | ✅ | Windows: 이벤트 뷰어. 프로세스가 기록하는 파일은 표시하지 않음 |
| 환경 변수 | ✅ | ◐ | ◐ | ✅ | macOS와 Windows는 보호된 프로그램의 환경 변수를 비공개로 유지함 |
| 파일 잠금 | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 이상 |
| 열린 파일(`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: 개수와 처음 10개. 나머지: 개수 |
| 누구의 로그인에서 시작되었는지(`sudo`를 쓴 경우 등) | ✅ | – | – | ✅ | |
| SSH 로그인에 사용된 키 | ✅ | ◐ | – | ✅ | `sudo` 사용 시. macOS에서는 `--verbose`도 필요 |
| tmux 또는 screen 세션 | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, 상승된 capability | ✅ | – | – | – | |
| 일시 중지, 우선순위 변경(renice), 시그널 | ✅ | ✅ | ◐ | ✅ | Windows: 행업과 인터럽트는 없으며, Terminate는 Kill과 같음 |

✅ 지원 &nbsp; ◐ 일부 지원 &nbsp; – 지원하지 않음

컨테이너: 모든 시스템에서 Docker, Podman, nerdctl, Kubernetes; Linux와 macOS에서 Colima; Linux에서 Incus, LXC, LXD; FreeBSD에서 jail; macOS에서 Apple의 `container`.

<a id="92-permissions-note"></a>

### 권한

witr는 root 없이도 동작하지만, 시스템이 다른 사용자의 프로세스를 witr에게 숨길 수 있습니다. 그것이 답에 영향을 주면 witr가 알려 주며, `sudo`를 쓰거나 관리자 권한으로 연 터미널에서 실행하면 대개 나머지도 표시됩니다.

- **`sudo: witr: command not found`가 나올 때:** sudo는 witr가 있는 폴더를 검색하지 않습니다. 대신 `sudo "$(command -v witr)"`를 사용하세요.
- **컨테이너 안에서는** root도 다른 사용자의 프로세스를 보지 못할 수 있습니다. 컨테이너를 `--cap-add SYS_PTRACE`로 시작하세요.
- **Linux에서 실행 중이 아닌 이유를 알아볼 때** 시스템 저널을 읽으려면 `sudo`를 쓰거나 `adm` 또는 `systemd-journal` 그룹에 속해 있어야 합니다.

각 시스템이 무엇을 숨기는지는 [witr가 볼 수 있는 것](../docs/reference.md#what-witr-can-see)에 있습니다.

---

<div align="center">

**이제 이것이 왜 실행 중인지 알게 되었습니다. 저것이 왜 실행 중이 아닌지도요.**

witr가 틀렸거나 답하지 못했나요? [이슈를 열어 주세요](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
질문과 아이디어는 [Discussions](https://github.com/pranshuparmar/witr/discussions)에서, 코드는 [풀 리퀘스트](../CONTRIBUTING.md)로 환영합니다.

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [보안](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [플레이그라운드](https://pranshuparmar.github.io/witr/?lang=ko) &nbsp;·&nbsp; [실제 Linux 머신](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
