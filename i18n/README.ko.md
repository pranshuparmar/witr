<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · **한국어** · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>이 문서는 [영어 README](../README.md)의 번역본입니다. 영어 README가 기준 문서이며 이 번역보다 더 최신일 수 있습니다.</sub>

# witr

### 이건 왜 실행 중일까요?
어떤 프로세스, 포트, 컨테이너, 파일이든 그것을 시작한 정확한 체인까지 거슬러 올라가 추적합니다.<br>
명령 하나로, 기계가 읽을 수 있는 JSON으로, 또는 [대화형 TUI](#5-대화형-모드-tui)로 확인할 수 있습니다.

[![최신 릴리스](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr 액션](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![지원 플랫폼](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-플랫폼-지원) <br> [![패키지 관리자](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift의 pranshuparmar/witr" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift 이달의 Go 저장소 1위" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News 2025년 12월 이달의 Show HN 1위" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - 이건 왜 실행 중일까요? 프로세스, 포트, 컨테이너, 파일을 추적합니다. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-모든-프로세스-witr-all)로 모든 프로세스를 한 번에 &nbsp;·&nbsp; 🤖 [**AI 에이전트**](#3-ai-코딩-에이전트에서-witr-사용하기)용 JSON과 스킬 &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-github-actions에서-witr-사용하기)에서 setup-witr

### 🎮 [**브라우저에서 witr 체험하기 →**](https://pranshuparmar.github.io/witr/?lang=ko)
*가이드 튜토리얼이나 자유롭게 다뤄 보는 샌드박스에서 시뮬레이션된 Linux 머신을 조사해 볼 수 있습니다. 설치는 필요 없습니다.*<br>
*또는 [**브라우저 탭 안에서 돌아가는 실제 Linux 머신**](https://pranshuparmar.github.io/tabserver/?machine=witr)에서 진짜 witr를 실행해 보세요.*

<a href="https://pranshuparmar.github.io/witr/?lang=ko"><img width="1232" alt="witr의 대화형 TUI, 리스닝 중인 각 프로세스를 무엇이 시작했는지 보여 주는 witr all --listening --summary --tree, 포트를 PM2를 거쳐 node까지 추적하는 witr --port 5000 --short, setup-witr를 사용하는 GitHub Actions 워크플로" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**목적**](#1-목적) • [**설치**](#2-설치) • [**AI 에이전트**](#3-ai-코딩-에이전트에서-witr-사용하기) • [**GitHub Actions**](#4-github-actions에서-witr-사용하기) • [**TUI**](#5-대화형-모드-tui)
<br>
[**예시**](#6-출력-예시) • [**플래그**](#7-플래그-및-옵션) • [**출력 동작**](#8-출력-동작) • [**플랫폼**](#9-플랫폼-지원) • [**후원자**](#10-후원자)

</div>

---

## 1. 목적

**witr**는 단 하나의 질문에 답하기 위해 만들어졌습니다.

> **이건 왜 실행 중일까요?**

시스템에서 무언가가 실행 중이라면 언제나 원인이 있습니다. 그 원인은 간접적이거나 슈퍼바이저, 컨테이너, 서비스, 셸에 걸쳐 흩어져 있는 경우가 많습니다.

기존 도구(`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`)는 *무엇이* 실행 중인지는 보여 주지만, *왜* 실행 중인지는 사용자가 여러 출력을 맞춰 보며 직접 알아내야 합니다.

**witr**는 그 원인을 명확하게 드러냅니다. 포트, 서비스, 컨테이너, 파일은 모두 **PID**로 연결되며, witr는 다음 질문에 답합니다.

1. 무엇이 실행 중인가?
2. 무엇이 시작했는가?
3. 무엇이 관리하는가?
4. 어떤 컨텍스트에 속해 있는가?
5. 이 시스템에서 그 밖에 무엇이 실행 중이며, 그 이유는 무엇인가?

답은 사람이 읽기 쉬운 하나의 보고서, 스크립트와 AI 에이전트를 위한 JSON, 또는 **대화형 TUI 대시보드**로 제공됩니다.

```bash
witr node                 # 이 node 프로세스가 실행 중인 이유
witr --port 8080          # 8080 포트를 점유한 주체와 그 이유
witr --pid 1234 --tree    # 조상과 자식 프로세스를 트리로 표시
witr --container redis    # Docker, Podman, Kubernetes 등에 걸쳐 컨테이너 조회
witr all --summary --tree # 머신의 모든 프로세스와 각각이 실행되는 이유
witr --port 8080 --json   # 같은 답을 스크립트와 AI 에이전트용으로
witr                      # 대화형 TUI에서 전체 둘러보기
```

witr는 정보를 읽기만 하며, 텔레메트리도 없습니다. 프로세스를 중지하거나 변경하는 것은 대화형 모드에서 사용자가 직접 지시할 때뿐입니다.

> 📖 witr가 어떻게 탄생했는지 궁금하신가요? [이야기를 읽어 보세요](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. 설치

witr는 Linux, macOS, FreeBSD, Windows용 단일 정적 바이너리로 배포됩니다. 0.4.0부터는 릴리스의 `SHA256SUMS`에 나열된 모든 파일에 [빌드 증명](https://github.com/pranshuparmar/witr/attestations)도 함께 제공됩니다. 이는 witr 자체 릴리스 워크플로가 해당 파일을 빌드했다는 서명된 기록입니다. 확인 방법은 [수동 설치](#23-소스-빌드-및-수동-설치)에서 볼 수 있습니다.

여러 배포판과 패키지 관리자에서도 패키지로 제공됩니다(현황은 [Repology](https://repology.org/project/witr/versions)에서 확인할 수 있습니다). 커뮤니티 패키지는 GitHub 릴리스보다 늦게 업데이트될 수 있습니다.

> [!TIP]
> 패키지 관리자(Homebrew, Conda, Winget 등)를 사용한다면 업데이트가 쉬우므로 해당 패키지 관리자로 설치하는 것을 권장합니다. 그렇지 않다면 설치 스크립트가 가장 빠르게 시작하는 방법입니다.

---

### 2.1 빠른 설치

#### Unix (Linux, macOS 및 FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>스크립트 세부 정보</summary>

스크립트는 다음 작업을 수행합니다.
- 운영 체제 감지 (`linux`, `darwin` 또는 `freebsd`)
- CPU 아키텍처 감지 (`amd64` 또는 `arm64`, Linux에서는 `loong64`, 32비트 x86용 `386`, ARMv7을 포함한 32비트 ARM용 `armv6`도 지원)
- 최신 릴리스 바이너리와 man 페이지 다운로드
- 릴리스의 `SHA256SUMS`로 검증하고, 일치하지 않으면 중단
- `/usr/local/bin/witr`에 설치
- man 페이지(`witr.1`과 `witr-all.1` 같은 하위 명령별 페이지)를 `/usr/local/share/man/man1/`에 설치

FreeBSD에서는 스크립트에 `bash`와 `curl`이 필요하지만 기본 시스템에는 들어 있지 않습니다. 먼저 `pkg install bash curl`을 실행하거나, `pkg install witr`로 witr를 설치하세요(아래 참고).

`~/.local`처럼 다른 위치에 설치하려면(sudo 불필요) `bash`에 `INSTALL_PREFIX`를 지정하세요.

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>스크립트 세부 정보</summary>

스크립트는 다음 작업을 수행합니다.
- CPU 아키텍처 감지 (`amd64` 또는 `arm64`)
- 최신 릴리스의 zip 다운로드
- 릴리스의 `SHA256SUMS`로 검증하고, 일치하지 않으면 중단
- `witr.exe`를 `%LocalAppData%\witr\bin`에 압축 해제
- 해당 폴더를 사용자 `PATH`에 추가

</details>

---

### 2.2 패키지 관리자

<details>
<summary><strong>APT (Debian, Ubuntu 및 파생 배포판)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


새 릴리스가 바로 올라오는 witr 자체 apt 저장소에서 **witr**를 설치합니다(Debian 11 이상, Ubuntu 20.04 이상 및 파생 배포판; amd64, arm64, loong64, i386, armhf).

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

이후에는 `sudo apt upgrade`로 최신 상태를 유지할 수 있습니다. 이 저장소는 witr의 GitHub 릴리스에 포함되어 있으며 최신 버전만 제공합니다. apt는 다운로드한 각 파일을 릴리스의 서명된 패키지 목록과 대조해 검증합니다.

Debian과 Ubuntu도 자체적으로 **witr**를 패키징하며(Ubuntu 26.04 이상, Debian testing 및 sid), Kali Linux, Devuan, Raspbian 같은 파생 배포판도 마찬가지입니다. 배포판 릴리스는 출시 당시의 버전을 그대로 유지하므로, 이쪽은 여러 버전 뒤처져 있을 수 있습니다.

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS 및 Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


macOS나 Linux에서 [Homebrew](https://brew.sh/)로 **witr**를 설치할 수 있습니다.

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


macOS에서 [MacPorts](https://www.macports.org/)로 **witr**를 설치할 수 있습니다.

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux 및 Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


macOS, Linux, Windows에서 [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/), [pixi](https://pixi.prefix.dev/latest/)로 **witr**를 설치할 수 있습니다.

```bash
conda install -c conda-forge witr
# 또는 mamba 사용
mamba install -c conda-forge witr
# 또는 pixi 사용
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Arch Linux와 파생 배포판에서는 [AUR 패키지](https://aur.archlinux.org/packages/witr-bin)로 설치합니다.

```bash
yay -S witr-bin
# 또는 paru 사용
paru -S witr-bin
# 또는 원하는 AUR 헬퍼 사용
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


[winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/)으로 **witr**를 설치할 수 있습니다.

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (크로스 플랫폼)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

[npm](https://www.npmjs.com/package/@pranshuparmar/witr)으로 **witr**를 설치할 수 있습니다.

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


FreeBSD에서는 [FreshPorts의 포트](https://www.freshports.org/sysutils/witr/)로 **witr**를 설치할 수 있습니다.

```bash
pkg install witr
# 또는
pkg install sysutils/witr
```

또는 Ports에서 직접 빌드합니다.

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


[Chocolatey](https://community.chocolatey.org)로 **witr**를 설치할 수 있습니다.

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


[Scoop](https://scoop.sh)으로 **witr**를 설치할 수 있습니다.

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


[AOSC OS 저장소](https://packages.aosc.io/packages/witr)에서 **witr**를 설치할 수 있습니다.

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


[GNU Guix 저장소](https://packages.guix.gnu.org/packages/witr/)에서 **witr**를 설치할 수 있습니다.

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS 및 Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

[nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr)에서 **witr**를 설치할 수 있습니다.

```bash
# 임시 셸에서 사용해 보기
nix-shell -p witr

# 또는 프로필에 설치
nix profile install nixpkgs#witr
```

NixOS에서는 시스템 설정에 추가하세요.

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (gentoo-zh 오버레이)</strong></summary>
<br>


Gentoo에서는 **witr**가 [gentoo-zh](https://github.com/microcai/gentoo-zh) 커뮤니티 오버레이([패키지](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr))에 있으며, 소스에서 빌드됩니다.

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

테스트용 키워드가 지정되어 있으므로, 안정 버전 시스템에서는 먼저 허용하세요.

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

[uniget](https://uniget.dev/)으로 **witr**를 설치할 수 있습니다.

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux 및 Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

[aqua](https://aquaproj.github.io/)로 **witr**를 설치할 수 있습니다.

```bash
# 패키지 추가
aqua g -i pranshuparmar/witr

# aqua.yaml에 나열된 패키지 설치
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

[brioche](https://brioche.dev/)로 **witr**를 설치할 수 있습니다.

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux 및 Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

[mise](https://mise.jdx.dev/)로 **witr**를 설치할 수 있습니다.

```bash
mise use -g witr
# 2026.7.18보다 오래된 mise의 경우
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS 및 Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

[pkgx](https://pkgx.sh/)의 `pkgm`으로 **witr**를 설치할 수 있습니다.

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>사전 빌드 패키지 (deb, rpm, apk)</strong></summary>
<br>

**witr**는 주요 Linux 배포판용 네이티브 패키지를 제공합니다. [GitHub 릴리스 페이지](https://github.com/pranshuparmar/witr/releases/latest)에 amd64, arm64, loong64, 32비트 x86(`386`), 32비트 ARM(`armv6`, ARMv7에서도 실행됨)용 `.deb`, `.rpm`, `.apk` 파일이 있습니다. 파일 이름에 버전이 들어 있으므로, 아래 명령은 릴리스의 `SHA256SUMS`에서 최신 파일 이름을 찾은 다음 다운로드한 파일을 그것으로 검증합니다.

```bash
FORMAT=deb   # deb, rpm 또는 apk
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

그런 다음 설치합니다.

- **Debian/Ubuntu (.deb):**
  ```bash
  sudo apt install "./${PKG}"
  ```
- **Fedora/RHEL/CentOS (.rpm):**
  ```bash
  sudo dnf install "./${PKG}"
  ```
- **Alpine Linux (.apk):**
  ```bash
  sudo apk add --allow-untrusted "./${PKG}"
  ```

32비트 ARM 및 x86의 경우:

- 최신 모델에서 실행되는 32비트 Raspberry Pi OS처럼, 32비트 시스템이 64비트 커널에서 실행될 수 있습니다. 이때 `uname -m`은 커널의 아키텍처를 알려 주므로 `ARCH="armv6"` 또는 `ARCH="386"`을 직접 설정하세요.
- Alpine은 자신의 아키텍처와 정확히 일치하는 패키지만 받아들이므로, ARMv7용 Alpine은 `armv6` 패키지를 거부합니다. 이 경우에는 설치 스크립트를 사용하세요.
</details>

---

### 2.3 소스 빌드 및 수동 설치

<details>
<summary><strong>Go (크로스 플랫폼)</strong></summary>
<br>

소스에서 최신 버전을 직접 설치할 수 있습니다.

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Go 1.26 이상이 필요합니다. `witr`는 `$(go env GOBIN)`에, 이 값이 설정되어 있지 않으면 `$(go env GOPATH)/bin`에 설치되며, 이 디렉터리는 `PATH`에 포함되어 있어야 합니다.
</details>

<details>
<summary><strong>수동 설치</strong></summary>
<br>

직접 설치하고 싶다면 사용하는 플랫폼에 맞는 다음의 간단한 단계를 따르세요.

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. OS와 아키텍처 확인
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. 바이너리(SHA256SUMS에 나열된 이름 그대로)와 SHA256SUMS 다운로드
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. 체크섬 검증 (선택 사항, OK가 표시되지 않으면 여기서 중단)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# GitHub CLI로 witr 릴리스 워크플로가 빌드했는지도 확인 (witr 0.4.0 이상)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. 이름 변경 및 설치
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. man 페이지 설치 (선택 사항): witr.1과 witr-all.1 같은 하위 명령별 페이지
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. 정리
rm SHA256SUMS
```

witr를 직접 만든 제품 등에 포함해 배포한다면 같은 릴리스의 `witr-licenses.txt`도 함께 배포하세요. 이 파일에는 witr와 witr에 포함된 모든 구성 요소의 라이선스 전문이 들어 있습니다. 패키지와 Windows zip에는 이미 포함되어 있습니다.

**Windows (PowerShell)**

```powershell
# 1. 아키텍처 확인
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. zip 다운로드
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. 체크섬 검증 (선택 사항, OK가 표시되지 않으면 여기서 중단)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# GitHub CLI로 witr 릴리스 워크플로가 빌드했는지도 확인 (witr 0.4.0 이상)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. zip을 전용 폴더에 압축 해제
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. 로컬 bin 디렉터리에 설치
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. 사용자 Path에 추가 (영구 적용)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. 정리
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 설치 없이 실행하기

<details>
<summary><strong>Nix</strong></summary>
<br>

Nix를 사용한다면 nixpkgs의 사전 빌드 패키지로 **witr**를 설치 없이 실행할 수 있습니다.

```bash
nix run nixpkgs#witr -- --help
```

또는 witr 자체 flake로 소스에서 빌드합니다.

```bash
nix run github:pranshuparmar/witr -- --help
```

대신 man 페이지와 셸 자동 완성까지 포함해 flake 빌드를 프로필에 설치하려면 다음을 실행합니다.

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

[pixi](https://pixi.prefix.dev/latest/)를 사용한다면 Linux, macOS, Windows에서 설치 없이 실행할 수 있습니다.

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

[pkgx](https://pkgx.sh/)를 사용한다면 macOS, Linux에서 설치 없이 실행할 수 있습니다.

```bash
pkgx witr --help
```
</details>

---

### 2.5 기타 작업

<details>
<summary><strong>설치 확인</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS 및 FreeBSD
```
</details>

<details>
<summary><strong>셸 자동 완성</strong></summary>
<br>

`witr`는 하위 명령과 플래그, `--pid`와 `--parent`에 쓸 실행 중인 PID, `--port`에 쓸 리스닝 중인 포트, `witr all --source` 값을 자동 완성합니다. deb, rpm, apk 패키지, Homebrew, Nix flake는 Bash, Zsh, Fish용 스크립트를 함께 설치합니다. 그 밖의 경우에는 사용하는 셸에 맞는 줄을 추가하세요.

**Bash** (`bash-completion` 패키지가 필요합니다. macOS에서는 Zsh를 쓰거나, Homebrew의 `bash`를 `bash-completion@2`와 함께 사용하세요)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

첫 번째 줄은 `compinit`을 활성화합니다. `~/.zshrc`에서 이미 실행하고 있다면 생략하세요.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# 영구적으로 적용하려면:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# 영구적으로 적용하려면:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

그 후 새 창에서 스크립트를 실행할 수 없다는 메시지가 나오면 `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`로 자신의 프로필이 실행되도록 허용하세요.
</details>

<details>
<summary><strong>제거</strong></summary>
<br>

패키지 관리자(Homebrew, Conda 등)로 설치했다면 해당 패키지 관리자의 제거 명령을 사용하세요(예: `brew uninstall witr`). witr의 apt 저장소를 사용했다면 저장소 파일 두 개도 함께 제거합니다.

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

스크립트나 수동으로 설치한 **witr**를 완전히 제거하려면 다음을 실행합니다.

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

`INSTALL_PREFIX`로 설치했다면 `/usr/local` 대신 그 폴더를 사용하세요(본인 소유의 폴더라면 `sudo` 없이 실행합니다).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# 사용자 PATH에서 설치 디렉터리 제거
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. AI 코딩 에이전트에서 witr 사용하기

AI 코딩 에이전트(Claude Code, Codex, Cursor 등)는 이미 사용 중인 포트, 남아 있는 개발 서버, 정체를 알기 어려운 컨테이너에 자주 부딪히며, 원인을 알아내려고 `lsof`, `ps`, `netstat`, `docker ps`를 줄줄이 실행하곤 합니다. witr는 명령 하나로 답합니다.

- **`--json`** 옵션은 전체 보고서를 출력하고, 조회에 실패하면 `{Target, Error}`를 출력합니다. `witr all --json`은 모든 프로세스, 또는 이름이나 필터에 일치하는 모든 프로세스에 대해 같은 작업을 수행합니다. [8.3 JSON 출력](#83-json-출력)을 참고하세요.
- **종료 코드**는 텍스트를 파싱하지 않아도 무슨 일이 일어났는지 알려 줍니다. 종료 코드 `1`은 프로세스를 찾았고 경고가 있다는 뜻이며, witr가 실패했다는 뜻이 아닙니다. [8.1 종료 코드](#81-종료-코드)를 참고하세요.
- **에이전트용 문서:** [llms.txt](../llms.txt)에는 모든 페이지가 일반 Markdown 형식으로 나열되어 있고, [witr 상세 설명](../docs/reference.md)에는 정확한 규칙, 모든 JSON 형식, 각 시스템이 숨기는 정보가 정리되어 있습니다.

프로젝트의 에이전트 지침(`AGENTS.md`, `CLAUDE.md` 등)에 다음과 같은 짧은 메모를 추가하세요.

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

### 공식 에이전트 스킬

더 자세한 안내가 필요하다면 공식 스킬을 설치하세요. 이 스킬은 상황에 맞는 명령이 무엇인지, JSON과 종료 코드를 어떻게 읽는지 에이전트에게 알려 주고, witr가 찾아낸 대상을 중지하기 전에 먼저 사용자에게 묻도록 합니다. 스킬과 별개로 `witr` 바이너리는 설치되어 있어야 합니다.

- **Claude Code:** `/plugin marketplace add pranshuparmar/witr`를 실행한 다음 `/plugin install witr@witr`를 실행합니다.
- **Agent Skills를 읽는 그 밖의 에이전트 또는 수동 설치:** [`plugins/witr/skills/witr`](../plugins/witr/skills/witr)를 에이전트의 스킬 폴더(Claude Code의 경우 `~/.claude/skills/`)에 복사합니다.

---

## 4. GitHub Actions에서 witr 사용하기&nbsp;[![setup-witr 액션](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI 작업은 witr가 명령 하나로 설명할 수 있는 이유로 실패하는 경우가 많습니다. 이전 단계의 서버가 아직 포트를 점유하고 있거나, 셀프 호스티드 러너에 프로세스가 쌓이는 경우입니다.

[setup-witr](https://github.com/pranshuparmar/setup-witr)는 Linux, macOS, Windows 러너에 witr를 설치하고 검증합니다. 예를 들어 단계가 실패했을 때 사용 중인 포트를 설명하려면 다음과 같이 합니다.

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true`는 witr 자체의 종료 코드 때문에 단계가 실패하지 않도록 합니다([8.1 종료 코드](#81-종료-코드) 참고).

셀프 호스티드 러너에서는 `witr all`로 작업이 실행 상태로 남겨 둔 프로세스와 각 프로세스를 무엇이 시작했는지 확인할 수 있습니다. 이 명령은 실행되기만 하면 항상 0으로 종료하므로 `|| true`가 필요 없습니다.

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[setup-witr의 README](https://github.com/pranshuparmar/setup-witr#recipes)에는 작업 결과와 함께 모든 프로세스의 스냅샷을 보관하는 방법 등 더 많은 활용 예가 있습니다.

---

## 5. 대화형 모드 (TUI)

`witr`를 인수 없이 실행하거나 `-i`와 함께 실행하면 실시간 터미널 대시보드가 열립니다. 대상을 함께 지정하면 그 대상이 바로 열립니다: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web`, `witr -i --file <path>`.

- **Processes:** 모든 프로세스를 정렬하고 검색할 수 있는 목록이며, 강조 표시된 프로세스의 소스와 조상을 옆에 보여 줍니다.
- **Ports:** 리스닝 중인 포트와 그 포트를 소유한 프로세스를 보여 줍니다. `a`를 누르면 모든 소켓이 표시됩니다.
- **Containers:** witr가 찾은 모든 런타임에서 실행 중인 컨테이너를 하나의 목록으로 보여 줍니다.
- **Locks:** 시스템 전체의 파일 잠금을 보여 줍니다. `a`를 누르면 열려 있는 모든 파일이 추가됩니다. Windows에서는 제공되지 않습니다.
- **상세 정보:** Enter를 누르면 자식 프로세스, 열린 파일, 환경 변수가 포함된 전체 보고서가 열립니다.
- **작업:** 프로세스를 강제 종료(kill), 종료(terminate), 행업(hang up), 인터럽트(interrupt), 일시 중지, 재개하거나 우선순위를 변경(renice)할 수 있습니다. 실행하기 전에 대상 프로세스를 표시하는 확인 창이 나타납니다. witr는 자기 자신이나 자신을 실행한 셸과 터미널에는 작업을 수행하지 않습니다. Windows에는 행업과 인터럽트가 없습니다.

모든 탭은 3초마다 자동으로 새로 고쳐지며, 머신의 부하가 높아 따라가지 못하면 간격이 늘어납니다. 색상은 터미널 배경이 밝은지 어두운지에 따라 바뀝니다.

### 단축키

| 위치 | 키 |
|-------|------|
| 어디서나 | `1`–`4`로 탭 전환(Windows에서는 `1`–`3`); `/`로 현재 탭에서 검색, 입력한 단어가 순서와 관계없이 모두 들어 있는 행을 찾음(`python 8000`); `q` 또는 Esc로 뒤로 가거나 종료; Ctrl+C는 언제나 종료 |
| 목록 | ↑/↓ 또는 `j`/`k`로 이동; Enter로 행 열기; Tab, ←/→ 또는 `h`/`l`로 목록과 사이드 패널 사이 이동; `a`로 작업 메뉴 열기(Processes), 모든 소켓 표시(Ports) 또는 열린 파일 표시(Locks) |
| 정렬 (한 번 더 누르면 역순) | Processes: `p` PID, `n` 이름, `u` 사용자, `c` CPU, `m` 메모리, `t` 시작 시간 · Ports: `p` 포트, `t` 프로토콜, `n` 주소, `s` 상태 · Containers: `i` ID, `n` 이름, `r` 런타임, `g` 이미지, `s` 상태 · Locks: `p` PID, `n` 프로세스, `t` 유형, `m` 모드, `f` 경로 |
| 프로세스 상세 정보 | ↑/↓로 스크롤; Tab, ←/→ 또는 `h`/`l`로 보고서와 환경 변수 사이 전환; `a`로 작업 메뉴 열기 |
| 작업 (`a`를 누른 뒤) | `k` 강제 종료(kill), `t` 종료(terminate), `h` 행업(SIGHUP), `i` 인터럽트(SIGINT, Ctrl+C와 동일), `p` 일시 중지, `r` 재개, `n` 우선순위 변경(renice); 그다음 `y`로 확인, `n` 또는 Esc로 취소. 우선순위 변경은 대신 nice 값(−20~19)을 입력받음 |

마우스도 사용할 수 있습니다. 클릭하면 선택하고, 더블클릭하면 열고, 열 머리글을 클릭하면 정렬합니다.

---

## 6. 출력 예시

> 💡 직접 해 보면서 배우고 싶으신가요? 이 예시들은 [대화형 브라우저 튜토리얼](https://pranshuparmar.github.io/witr/?lang=ko)의 시뮬레이션 머신에서 가져온 것으로, 그곳에서 직접 실행해 볼 수 있습니다. 진짜 witr를 써 보려면 [브라우저 탭 안에서 돌아가는 실제 Linux 머신](https://pranshuparmar.github.io/tabserver/?machine=witr)을 이용하세요.

### 6.1 이름으로 조회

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

### 6.2 짧은 출력

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 트리 출력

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

트리에는 대상의 직계 자식 프로세스(최대 10개)가 포함됩니다.

---

### 6.4 여러 프로세스가 일치하는 경우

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

witr는 일치하는 항목이 서로 다른 프로그램일 때만 하나를 고르라고 합니다. 서버가 워커를 시작하는 경우처럼 그중 하나가 나머지를 시작했다면, 그 프로세스를 설명하고 나머지는 함께 나열합니다.

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port`와 `--file`도 마찬가지입니다. `witr all nginx`는 각각을 모두 설명합니다.

이름은 부분 문자열로 일치하므로 `ssh`로 검색하면 모든 `sshd`도 함께 찾습니다. `witr ssh -x`는 전체 이름이 일치하는 경우만 찾습니다. 정확한 규칙은 [프로세스 찾기](../docs/reference.md#finding-a-process)에 있습니다.

---

### 6.5 파일로 조회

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

`--file` 옵션은 파일을 열어 둔 프로세스를 찾습니다. 잠금 파일, 로그, 실행 중인 프로그램("Text file busy" 오류의 원인), 또는 Unix 소켓 뒤의 서버를 찾을 수 있습니다.

---

### 6.6 컨테이너로 조회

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

witr가 찾은 모든 런타임에서 이름, ID, 이미지, 명령, Compose 프로젝트/서비스로 컨테이너를 조회합니다. 컨테이너가 VM 안에서 실행되는 경우(Docker Desktop, Podman 머신, Apple의 `container`) witr는 런타임이 보는 컨테이너 정보를 대신 보여 줍니다.

---

### 6.7 여러 대상 입력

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

대상 플래그는 반복하거나 섞어 쓸 수 있고, 모든 출력 모드를 여러 대상과 함께 사용할 수 있습니다. 실패한 대상은 자신의 섹션에 오류를 표시합니다.

---

### 6.8 경고, 상세 출력, JSON

기본 보고서의 마지막에는 참고 사항(Notes)과 경고(Warnings)가 있으면 표시됩니다. 참고 사항은 root로 실행 중이라는 것처럼(6.6 참고) 알아 둘 만하지만 많은 프로세스에서 정상적으로 나타나는 사실입니다. 경고는 무언가 잘못되었다는 신호이며, 경고가 있으면 witr는 `1`로 종료합니다. `--warnings` 옵션은 이 두 가지만 보여 줍니다.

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

이 예시에서는 PM2가 실행되는 동안 Node.js가 업데이트되었기 때문에, PM2는 아직 이전 실행 파일로 돌아가고 있습니다.

<details>
<summary><strong><code>--verbose</code></strong>: 기본 보고서에 CPU, 메모리, I/O, 열린 파일과 잠금, 파일 디스크립터, 스레드, 자식 프로세스 정보를 추가합니다</summary>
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
<summary><strong><code>--json</code></strong>: 같은 보고서를 스크립트와 AI 에이전트용으로 출력합니다(일부 생략)</summary>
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

스크립트에서 무엇에 의존해도 되는지는 [8.3 JSON 출력](#83-json-출력)에 정리되어 있습니다.
</details>

---

### 6.9 모든 프로세스 (`witr all`)

`witr all`은 특정 시점에 실행 중인 모든 프로세스, 또는 이름이나 필터에 일치하는 모든 프로세스를 설명합니다. `--summary`는 각 프로세스를 무엇이 시작했는지에 따라 묶어 머신 전체를 한눈에 보여 줍니다.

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
<summary><strong><code>--summary --tree</code></strong>: 모든 프로세스를 하나의 트리로 그리고, 무엇이 시작했는지 레이블로 표시합니다</summary>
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

`--summary` 없이 실행하면 프로세스마다 개별 보고서가 표시되며, `--short`, `--tree`, `--warnings`(경고가 있는 프로세스만), `--env` 출력도 사용할 수 있습니다. 몇 가지 활용 예는 다음과 같습니다.

```bash
witr all nginx                      # 나머지를 시작한 프로세스만이 아니라 모든 nginx 프로세스
witr all --source unknown --short   # 어떤 소스로도 설명되지 않는 프로세스를 한 줄씩
witr all --listening                # 리스닝 중인 모든 프로세스와 실행 이유
witr all --user postgres --since 1h # 특정 사용자의 프로세스 중 최근 1시간 안에 시작된 것
witr all --parent 1234 --tree       # 한 프로세스가 직접 또는 다른 프로세스를 거쳐 시작한 모든 프로세스
witr all --json | gzip > snapshot.json.gz   # 보관해 두었다가 나중에 검토할 스냅샷
```

witr는 기록을 남기지 않으므로 스냅샷을 저장하고 비교하는 일은 사용자의 몫입니다. 필터는 [7.1](#71-witr-all)에 있습니다.

---

## 7. 플래그 및 옵션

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

- **이름**은 부분 문자열로 일치합니다. 먼저 프로세스 이름에서 찾고, 그 이름을 가진 프로세스가 없을 때만 명령줄에서 찾습니다.
- **목록:** `--pid`, `--port`, `--container`는 쉼표로 구분한 값(`--pid 1234,5678`)도 받습니다. 경로에는 쉼표가 들어갈 수 있으므로 `--file`은 플래그 하나에 경로 하나만 받습니다.
- **대상 없이** 실행하면 TUI가 열립니다. 스크립트, 파이프, CI에서 실행하거나 `--json` 같은 출력 모드를 지정한 경우에는 TUI 대신 오류가 발생합니다(종료 코드 `4`).
- **색상**은 터미널에서만 사용됩니다. `--no-color` 또는 `NO_COLOR` 환경 변수로 끌 수 있습니다. `--force-color`는 파이프에서도 색상을 유지하므로 페이저(`witr nginx --force-color | less -R`)나 [fzf 또는 skim](../docs/reference.md#fzf-and-skim)의 미리 보기에서 사용할 수 있습니다.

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

- 같은 필터를 반복하면 값 중 하나만 일치해도 되고(`--user root --user www-data`), 서로 다른 필터는 모두 일치해야 합니다.
- 빈 값(`PID`가 설정되지 않은 상태의 `--pid "$PID"`)은 오류이며, 모든 프로세스와 조용히 일치하는 필터로 처리되지 않습니다.
- `--container`를 사용하려면 컨테이너의 프로세스가 이 호스트에서 실행되어야 합니다(Linux, FreeBSD). VM 안의 컨테이너(Docker Desktop, macOS, Windows)에는 `witr --container <name>`을 사용하세요.
- witr 자신과 커널 스레드는 제외됩니다. 읽을 수 없는 프로세스는 마지막에 나열됩니다.

---

## 8. 출력 동작

### 8.1 종료 코드

| 코드 | 의미 |
|------|---------|
| 0 | 정상: 프로세스를 찾았고 경고가 없음(참고 사항은 있을 수 있음) |
| 1 | 경고: 프로세스를 찾았지만 경고가 하나 이상 있음 |
| 2 | 찾을 수 없음: 일치하는 프로세스, 서비스, 컨테이너가 없거나, 볼 수 있는 범위 안에는 없음(이 경우 메시지에 표시됨) |
| 3 | 권한 거부: 권한 부족, 또는 컨테이너 런타임이 접근을 거부함(sudo로 다시 시도, [9.2](#92-권한-참고-사항) 참고) |
| 4 | 잘못된 입력: 잘못된 인수, 또는 서로 다른 여러 프로그램이 일치함 |
| 5 | 내부 오류: 예기치 않은 오류가 발생했거나 컨테이너 런타임이 제때 응답하지 않음 |
| 6 | 원인 불명: 프로세스를 찾았지만 무엇이 시작했는지 추적할 수 없음(이유는 경고에 표시됨) |

대상이 여러 개면 가장 심각한 결과를 반환합니다. 원인 불명은 경고보다 높고 모든 실패(2~5)보다는 낮은 순위입니다.

`witr all`은 경고가 있든 없든 실행되기만 하면 `0`으로 종료합니다. 이름, `--pid`, `--port`, `--file`, `--container`에 일치하는 것이 없으면 `2`(요청한 대상이 사용자에게 보이지 않는 것일 수 있으면 `3`), 입력이 잘못되면 `4`, 프로세스 목록을 읽을 수 없으면 `5` 또는 `3`으로 종료합니다.

---

### 8.2 기본 출력 섹션

| 섹션 | 표시 내용 |
|---------|---------------|
| **프로세스 (Process)** | 이름, PID, 사용자, 명령, 시작 시간, 헬스 상태(`zombie`, `stopped`, `high-cpu`, `high-mem`). 해당하는 경우 재시작 횟수와 재시작 정책, 컨테이너와 그 이미지, 포트, Compose 프로젝트, 프로세스에 적용된 제한(AppArmor, SELinux, App Sandbox, elevated 등)도 표시 |
| **실행 이유 (Why It Exists)** | 이 프로세스로 이어진 프로세스들의 체인. 연결이 끊긴 지점은 그 프로세스를 입양한 대상을 원인으로 표시하지 않고 `? (original parent exited)`로 표시 |
| **소스 (Source)** | 프로세스를 시작했거나 관리하는 주체. 유닛 파일, 스케줄, 재시작 설정이 있으면 함께 표시 |
| **로그 (Logs)** | 로그를 확인할 수 있는 곳. 출력이 기록되는 파일, 또는 `journalctl -u nginx.service`처럼 로그를 보여 주는 명령 |
| **컨텍스트 (Context)** | 작업 디렉터리, Git 저장소와 브랜치, 소켓. 소켓은 리스너가 먼저 나오고 그다음 연결이 `local → remote` 형식으로 표시됨 |
| **참고 사항 (Notes)** | 많은 프로세스에서 정상적으로 나타나는 사실 |
| **경고 (Warnings)** | 무언가 잘못되었다는 신호 |

#### 소스 (Source)

witr는 주요 소스를 하나만 표시합니다.

- systemd 유닛, launchd 작업, Windows 서비스 또는 FreeBSD rc.d 서비스
- 컨테이너 (Docker, Podman, Kubernetes 등) 또는 Snap/Flatpak 샌드박스 (Linux)
- 프로세스 관리자 (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron 작업
- SSH 세션 (원격 IP 및 터미널 포함)
- 대화형 셸 (tmux 또는 screen 세션 포함)
- `unknown`: 프로세스를 시작한 프로세스가 종료되었고 달리 설명할 수 있는 것이 없는 경우

재시작 설정(systemd의 `Restart=`, launchd의 KeepAlive, Windows 서비스의 복구 동작, 컨테이너의 재시작 정책)은 저장된 그대로 표시됩니다. 강제 종료된 프로세스가 다시 시작된다고 보장하는 것은 아닙니다.

#### 경고 (Warnings)

다음 중 하나라도 있으면 witr는 `1`로 종료합니다(무엇이 프로세스를 시작했는지 추적할 수 없으면 `6`).

- 프로세스가 좀비(defunct) 상태이거나 중지됨
- 서비스나 컨테이너가 5회 넘게 재시작됨
- 알려진 슈퍼바이저나 서비스 관리자가 없음
- 원래 부모 프로세스가 종료됨
- 실행 파일이 임시 디렉터리에 있거나, 시작된 뒤 삭제됨
- 라이브러리를 주입할 수 있는 `LD_PRELOAD`(Linux, FreeBSD) 또는 `DYLD_*`(macOS)가 설정됨

#### 참고 사항 (Notes)

다음 항목은 종료 코드에 영향을 주지 않습니다.

- root로 실행 중이거나 상승된 capability를 가지고 실행 중 (Linux)
- 모든 인터페이스에서 리스닝 중
- 일반적이지 않은 작업 디렉터리 (`/tmp`, `/var/tmp`, 또는 서비스 관리자가 없는 경우의 `/`)
- 총 CPU 시간 2시간 초과, 메모리 사용량 1GB 초과, 또는 90일 넘게 실행 중
- 프로세스의 컨테이너에 헬스체크가 구성되어 있지 않음
- 일시 중단됨 (Windows)

각 부분에 대한 자세한 설명은 [보고서 읽는 법](../docs/reference.md#reading-the-report)에 있습니다.

---

### 8.3 JSON 출력

`--json`은 스크립트와 도구를 위한 것이며, 그 출력은 일종의 계약입니다.

- **안정적으로 유지되는 부분:** 필드 이름, 필드의 의미, 타입. 릴리스에서 필드가 추가될 수 있으므로 알 수 없는 필드는 무시하세요.
- **계약에 포함되지 않는 부분:** 필드 순서, 공백, 메시지의 문구(`Error`, `Note`, `Notes`, `Description`, 경고). 문장이 아니라 필드와 종료 코드로 판단하세요.
- **빈 값**은 `null`이나 빈 리스트일 수도 있고, 아예 생략될 수도 있습니다. 생략된 숫자는 witr가 읽을 수 없었거나 시스템이 제공하지 않는 값이며, 0은 실제로 0이라는 뜻입니다.
- **호환성을 깨는 변경**은 릴리스 노트에서 명시한 릴리스에서만 이루어집니다.

| 명령 | 출력 |
|---------|--------|
| `witr <target> --json` | 전체 보고서: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` 등. 환경 변수는 포함되지 않으므로 `--env --json`을 사용하세요 |
| `--short`, `--tree`, `--warnings`, `--env` 중 하나와 `--json` | 보고서에서 해당 부분만 |
| 조회 실패 | `{Target, Error}`, 여러 프로그램이 일치했다면 `Matches`도 포함 |
| 여러 대상 | 목록으로, 대상마다 하나씩 지정한 순서대로 |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`. `--summary`를 사용하면 `Processes` 대신 `Sources`, `--summary --tree`를 사용하면 `Tree`가 들어감 |

모든 형식의 전체 내용은 [JSON 형식](../docs/reference.md#json-shapes)에 정리되어 있습니다.

---

## 9. 플랫폼 지원

- **Linux:** x86_64, arm64, loong64, 32비트 x86, 32비트 ARM(ARMv6 이상)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 기능 호환성 표

#### 모든 시스템에서 지원

| 기능 | Linux | macOS | Windows | FreeBSD | 비고 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| 이름, PID, 포트, 파일, 컨테이너로 조회 | ✅ | ✅ | ✅ | ✅ | 여러 개를 자유롭게 섞어 한 번에 조회 가능 |
| 모든 프로세스를 한 번에 설명 (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| 조상, 종료된 부모 | ✅ | ✅ | ✅ | ✅ | |
| 명령줄, 시작 시간, 작업 디렉터리 | ✅ | ✅ | ✅ | ✅ | |
| Git 저장소와 브랜치 | ✅ | ✅ | ✅ | ✅ | |
| 리스닝 포트, 연결 | ✅ | ✅ | ✅ | ✅ | |
| 게시된 컨테이너 포트 | ✅ | ✅ | ✅ | ✅ | 그 뒤에 있는 컨테이너까지 추적 |
| 서비스 관리자 | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows 서비스, rc.d. 유닛 파일, plist, 레지스트리 키 또는 rc 스크립트도 표시 |
| 프로세스 관리자 | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM 등 |
| 컨테이너 | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl, Kubernetes(crictl)는 각자의 명령을 통해 조회; Linux와 macOS의 Colima; Linux의 Incus, LXC, LXD; FreeBSD의 jail; macOS의 Apple `container` |
| SSH 세션 | ✅ | ✅ | ✅ | ✅ | |
| CPU, 메모리, 헬스 상태 | ✅ | ✅ | ✅ | ✅ | |
| 프로세스에 적용된 제한 | ✅ | ✅ | ✅ | ✅ | AppArmor 또는 SELinux; App Sandbox, Hardened Runtime; 무결성 수준; Capsicum, MAC 레이블 |
| 경고와 참고 사항, JSON 출력 | ✅ | ✅ | ✅ | ✅ | |
| Processes, Ports, Containers 탭 (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### 시스템에 따라 다름

| 기능 | Linux | macOS | Windows | FreeBSD | 비고 |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| cron 작업 | ✅ | ✅ | ❌ | ✅ | |
| 스케줄 | ✅ | ✅ | ❌ | ❌ | systemd 타이머, launchd 실행 간격 및 캘린더 |
| 재시작 설정 | ✅ | ✅ | ✅ | ❌ | systemd의 `Restart=`, launchd의 KeepAlive, Windows의 복구 동작. 컨테이너의 재시작 정책은 모든 시스템에서 지원 |
| 재시작 횟수 | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux의 systemd 서비스, 모든 시스템의 컨테이너. FreeBSD에서는 `--container`로 조회한 root의 Podman 컨테이너만 지원 |
| 로그 위치 | ✅ | ✅ | ⚠️ | ✅ | Windows: 서비스는 이벤트 뷰어를 표시하지만, 프로세스가 기록하는 파일은 표시하지 않음 |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| tmux/screen 세션 이름 | ✅ | ✅ | ❌ | ✅ | |
| 환경 변수 | ✅ | ⚠️ | ⚠️ | ✅ | macOS는 자체 프로그램의 환경 변수를, Windows는 보호된 프로세스의 환경 변수를 비공개로 유지함 |
| 상승된 capability | ✅ | ❌ | ❌ | ❌ | |
| 열린 파일 (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: 개수와 처음 10개. Windows와 FreeBSD: 개수만 표시 |
| 파일 잠금, Locks 탭 | ✅ | ✅ | ❌ | ✅ | macOS: 일부 폴더에는 전체 디스크 접근 권한 필요. FreeBSD: 13.2 이상 |
| 프로세스 작업 (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: 종료(terminate)는 강제 종료(kill)와 같으며, 행업과 인터럽트는 없음 |

✅ 완전 지원 | ⚠️ 부분 지원 | ❌ 지원하지 않음

### 9.2 권한 참고 사항

witr는 root 없이도 동작하지만, 시스템이 다른 사용자의 프로세스를 witr에게 숨길 수 있습니다. 그것이 결과에 영향을 주면 witr가 그 사실을 알려 주며(대개 종료 코드 `3`), `sudo`로 실행하거나 Windows에서 **관리자 권한** 터미널로 실행하면 나머지도 표시됩니다.

```bash
sudo witr [your arguments]
```

- **sudo에서 `witr: command not found`가 나오는 경우:** sudo는 witr가 있는 폴더(대개 `~/go/bin`)를 검색하지 않습니다. 전체 경로를 지정하세요: `sudo "$(command -v witr)" [your arguments]`.
- **컨테이너 안에서는** root도 대개 다른 사용자의 프로세스를 볼 수 없습니다. 컨테이너를 `--cap-add SYS_PTRACE`로 시작하세요.
- **macOS에서는** sudo를 사용해도 일부 시스템 프로세스가 비공개로 유지됩니다. 또한 macOS 27은 다시 서명된 witr 사본이나 Homebrew로 빌드된 tmux 안에서 실행한 witr에게 다른 사용자의 소켓을 숨깁니다. 이 경우 witr가 이를 알려 주며, sudo를 사용하면 볼 수 있습니다.
- **sudo 사용 시 컨테이너:** witr는 root의 Podman이나 nerdctl뿐 아니라 사용자 본인의 rootless Podman이나 nerdctl도 조회합니다.

> [!WARNING]
> root 권한을 맡길 만큼 신뢰하는 사람이 아니라면 비밀번호 없이 `sudo`로 witr를 실행하도록 허용하지 마세요. witr의 대화형 모드는 어떤 프로세스든 중지하거나 일시 중지할 수 있습니다.

각 시스템이 무엇을 숨기는지, 그리고 witr가 root로 실행될 때 보조 프로그램을 어떻게 실행하는지는 [witr가 볼 수 있는 것](../docs/reference.md#what-witr-can-see)에 정리되어 있습니다.

---

## 10. 후원자

**witr**를 후원해 주신 분들께 특별히 감사드립니다 ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
