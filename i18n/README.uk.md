<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · **Українська** · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Це переклад [англомовного README](../README.md), який є еталонним і може бути новішим.</sub>

# witr

### Чому це запущено?
Простежте будь-який процес, порт, контейнер чи файл до точного ланцюжка, що його запустив.<br>
Одна команда, машинозчитуваний JSON або [інтерактивний TUI](#5-інтерактивний-режим-tui).

[![Останній реліз](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Платформи](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-підтримка-платформ) <br> [![Менеджери пакетів](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr на Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-репозиторій місяця на Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN місяця на Hacker News, грудень 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr — Чому це запущено? Простежте процес, порт, контейнер чи файл. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-усі-процеси-witr-all) для всіх процесів одразу &nbsp;·&nbsp; 🤖 [**ШІ-агенти**](#3-використання-witr-із-ші-агентами-для-програмування) з JSON і навичкою &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-використання-witr-у-github-actions) з setup-witr

### 🎮 [**Спробуйте witr у браузері →**](https://pranshuparmar.github.io/witr/?lang=uk)
*Дослідіть змодельовану Linux-машину в покроковому посібнику або в пісочниці для вільних експериментів, без жодного встановлення.*<br>
*Або запустіть справжній witr на [**справжній машині з Linux просто у вкладці браузера**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=uk"><img width="1232" alt="Інтерактивний TUI witr; witr all --listening --summary --tree показує, що запустило кожен процес, який прослуховує порт; witr --port 5000 --short простежує порт до node через PM2; workflow GitHub Actions, у якому використано setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Призначення**](#1-призначення) • [**Встановлення**](#2-встановлення) • [**ШІ-агенти**](#3-використання-witr-із-ші-агентами-для-програмування) • [**GitHub Actions**](#4-використання-witr-у-github-actions) • [**TUI**](#5-інтерактивний-режим-tui)
<br>
[**Приклади**](#6-приклади-виводу) • [**Прапорці**](#7-прапорці-та-параметри) • [**Особливості виводу**](#8-особливості-виводу) • [**Платформи**](#9-підтримка-платформ) • [**Спонсори**](#10-спонсори)

</div>

---

## 1. Призначення

**witr** існує, щоб відповісти на одне питання:

> **Чому це запущено?**

Коли в системі щось працює, на це завжди є причина. Часто вона непряма або розподілена між супервізорами, контейнерами, службами й оболонками.

Наявні інструменти (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) показують, _що_ працює, а _чому_ — доводиться з'ясовувати вам, зіставляючи їхній вивід.

**witr** робить цю причину явною. Порти, служби, контейнери й файли зводяться до **PID**, а witr відповідає на питання:

1. Що запущено?
2. Що його запустило?
3. Що ним керує?
4. До якого контексту воно належить?
5. Що ще працює в цій системі і чому?

Відповідь можна отримати як єдиний зручний для читання звіт, як JSON для скриптів і ШІ-агентів або в **інтерактивній TUI-панелі**.

```bash
witr node                 # чому запущено цей процес node?
witr --port 8080          # що займає порт 8080 і чому?
witr --pid 1234 --tree    # його предки й дочірні процеси у вигляді дерева
witr --container redis    # контейнер у Docker, Podman, Kubernetes та інших середовищах
witr all --summary --tree # усі процеси на машині й причина роботи кожного з них
witr --port 8080 --json   # та сама відповідь для скриптів і ШІ-агентів
witr                      # переглянути все в інтерактивному TUI
```

witr лише читає дані, і телеметрії в ньому немає. Він зупиняє або змінює процес, тільки коли ви самі дасте таку команду в інтерактивному режимі.

> 📖 Цікаво, як з'явився witr? [Прочитайте історію](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Встановлення

witr поширюється як єдиний статично скомпонований бінарний файл для Linux, macOS, FreeBSD і Windows. Починаючи з 0.4.0, кожен файл, указаний у `SHA256SUMS` релізу, також має [атестацію збірки](https://github.com/pranshuparmar/witr/attestations): підписаний запис про те, що його зібрав власний релізний workflow witr. Як її перевірити, показано в розділі [Встановлення вручну](#23-встановлення-з-вихідного-коду-та-вручну).

Його також пакують численні дистрибутиви й менеджери пакетів (стан — на [Repology](https://repology.org/project/witr/versions)); пакети від спільноти можуть відставати від релізів на GitHub.

> [!TIP]
> Якщо ви користуєтеся менеджером пакетів (Homebrew, Conda, Winget тощо), радимо встановлювати witr через нього — так простіше оновлюватися. В іншому разі найшвидше почати зі скрипта встановлення.

---

### 2.1 Швидке встановлення

#### Unix (Linux, macOS і FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Подробиці про скрипт</summary>

Скрипт виконує такі кроки:
- Визначає вашу операційну систему (`linux`, `darwin` або `freebsd`)
- Визначає архітектуру процесора (`amd64` або `arm64`; на Linux також `loong64`, `386` для 32-бітних x86 і `armv6` для 32-бітних ARM, зокрема ARMv7)
- Завантажує останній випущений бінарний файл і man-сторінки
- Перевіряє їх за файлом `SHA256SUMS` із релізу та зупиняється, якщо контрольні суми не збігаються
- Встановлює бінарний файл у `/usr/local/bin/witr`
- Встановлює man-сторінки (`witr.1` і по одній на кожну підкоманду, наприклад `witr-all.1`) у `/usr/local/share/man/man1/`

На FreeBSD скрипту потрібні `bash` і `curl`, яких немає в базовій системі: спершу виконайте `pkg install bash curl` або встановіть witr командою `pkg install witr` (див. нижче).

Щоб установити witr в інше місце, наприклад у `~/.local` (sudo не потрібен), задайте `INSTALL_PREFIX` для `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Подробиці про скрипт</summary>

Скрипт виконує такі кроки:
- Визначає архітектуру процесора (`amd64` або `arm64`)
- Завантажує zip-архів останнього релізу
- Перевіряє його за файлом `SHA256SUMS` із релізу та зупиняється, якщо контрольні суми не збігаються
- Розпаковує `witr.exe` у `%LocalAppData%\witr\bin`
- Додає цей каталог до змінної `PATH` вашого користувача

</details>

---

### 2.2 Менеджери пакетів

<details>
<summary><strong>APT (Debian, Ubuntu та похідні)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Установіть **witr** із його власного apt-репозиторію, де кожен новий реліз з'являється одразу (Debian 11, Ubuntu 20.04 і новіші, а також похідні дистрибутиви; amd64, arm64, loong64, i386 і armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

Надалі witr оновлюється командою `sudo apt upgrade`. Репозиторій — частина релізів witr на GitHub, і в ньому є лише остання версія. apt звіряє кожен завантажений файл із підписаним списком пакетів із релізу.

Debian і Ubuntu мають і власний пакет **witr** (Ubuntu 26.04+, Debian testing і sid), як і похідні дистрибутиви на кшталт Kali Linux, Devuan і Raspbian. Випуск дистрибутива лишається на тій версії, з якою вийшов, тож цей пакет може відставати на кілька версій:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS і Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


**witr** можна встановити за допомогою [Homebrew](https://brew.sh/) на macOS або Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


**witr** можна встановити за допомогою [MacPorts](https://www.macports.org/) на macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux і Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


**witr** можна встановити за допомогою [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) або [pixi](https://pixi.prefix.dev/latest/) на macOS, Linux і Windows:

```bash
conda install -c conda-forge witr
# або через mamba
mamba install -c conda-forge witr
# або через pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


В Arch Linux і похідних дистрибутивах установіть [пакет з AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# або через paru
paru -S witr-bin
# або скористайтеся улюбленим AUR-помічником
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


**witr** можна встановити через [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (кросплатформно)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

**witr** можна встановити за допомогою [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="Порт FreeBSD"></a></summary>
<br>


**witr** можна встановити на FreeBSD з [порту на FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# або
pkg install sysutils/witr
```

Або зберіть його з колекції Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


**witr** можна встановити за допомогою [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


**witr** можна встановити за допомогою [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


**witr** можна встановити з [репозиторію AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


**witr** можна встановити з [репозиторію GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS і Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

**witr** можна встановити з [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Спробувати в тимчасовій оболонці
nix-shell -p witr

# Або встановити у свій профіль
nix profile install nixpkgs#witr
```

У NixOS додайте його до конфігурації системи:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (оверлей gentoo-zh)</strong></summary>
<br>


У Gentoo **witr** є в оверлеї спільноти [gentoo-zh](https://github.com/microcai/gentoo-zh) ([пакет](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), він збирається з вихідного коду:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Пакет позначено як тестовий; у стабільній системі спершу дозвольте його:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

**witr** можна встановити за допомогою [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux і Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

**witr** можна встановити за допомогою [aqua](https://aquaproj.github.io/):

```bash
# Додати пакет
aqua g -i pranshuparmar/witr

# Встановити пакети, перелічені в aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

**witr** можна встановити за допомогою [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux і Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

**witr** можна встановити за допомогою [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# у mise до версії 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS і Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

**witr** можна встановити за допомогою `pkgm` з [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Готові пакети (deb, rpm, apk)</strong></summary>
<br>

**witr** надає нативні пакети для основних дистрибутивів Linux: файли `.deb`, `.rpm` і `.apk` для amd64, arm64, loong64, 32-бітних x86 (`386`) і 32-бітних ARM (`armv6`, працює і на ARMv7) на [сторінці релізів на GitHub](https://github.com/pranshuparmar/witr/releases/latest). Їхні назви містять версію, тому команди нижче знаходять останній пакет у файлі `SHA256SUMS` із релізу й перевіряють за ним завантажений файл:

```bash
FORMAT=deb   # deb, rpm або apk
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

Потім встановіть його:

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

На 32-бітних ARM і x86:

- 32-бітна система може працювати на 64-бітному ядрі, як-от 32-бітна Raspberry Pi OS на новіших моделях. Тоді `uname -m` показує архітектуру ядра, тому задайте `ARCH="armv6"` або `ARCH="386"` самостійно.
- Alpine приймає лише пакети, зібрані саме для її архітектури, тому її версія для ARMv7 відхиляє пакет `armv6`. Скористайтеся там скриптом встановлення.
</details>

---

### 2.3 Встановлення з вихідного коду та вручну

<details>
<summary><strong>Go (кросплатформно)</strong></summary>
<br>

Останню версію можна встановити безпосередньо з вихідного коду:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Потрібен Go 1.26 або новіший. Команда встановлює `witr` у `$(go env GOBIN)` або, якщо цю змінну не задано, у `$(go env GOPATH)/bin`; цей каталог має бути у вашому `PATH`.
</details>

<details>
<summary><strong>Встановлення вручну</strong></summary>
<br>

Якщо ви віддаєте перевагу встановленню вручну, виконайте ці прості кроки для своєї платформи:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Визначте ОС і архітектуру
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Завантажте бінарний файл (під тим іменем, під яким він указаний у SHA256SUMS) і сам SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Перевірте контрольну суму (необов'язково; якщо не виведено OK, зупиніться)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# З GitHub CLI також перевірте, що його зібрав релізний workflow witr (witr 0.4.0 і новіші)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Перейменуйте та встановіть
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Встановіть man-сторінки (необов'язково): witr.1 і по одній на кожну підкоманду, наприклад witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Приберіть тимчасові файли
rm SHA256SUMS
```

Якщо ви постачаєте witr у складі власного продукту, додавайте до нього `witr-licenses.txt` із того самого релізу: у ньому тексти ліцензій witr і всього, що до нього вбудовано. Пакети й zip-архіви для Windows уже містять цей файл.

**Windows (PowerShell)**

```powershell
# 1. Визначте архітектуру
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Завантажте zip-архів
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Перевірте контрольну суму (необов'язково; якщо не виведено OK, зупиніться)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# З GitHub CLI також перевірте, що його зібрав релізний workflow witr (witr 0.4.0 і новіші)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Розпакуйте архів в окрему теку
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Встановіть у локальний каталог bin
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Додайте каталог до змінної Path користувача (назавжди)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Приберіть тимчасові файли
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Запуск без встановлення

<details>
<summary><strong>Nix</strong></summary>
<br>

Якщо ви користуєтеся Nix, можна запустити **witr** без встановлення з готового пакета nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

Або зберіть його з вихідного коду за допомогою власного flake witr:

```bash
nix run github:pranshuparmar/witr -- --help
```

Щоб натомість установити збірку з flake у свій профіль разом із man-сторінками та автодоповненням для оболонок:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Якщо ви користуєтеся [pixi](https://pixi.prefix.dev/latest/), witr можна запускати без встановлення на Linux, macOS або Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Якщо ви користуєтеся [pkgx](https://pkgx.sh/), witr можна запускати без встановлення на macOS або Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Інші операції

<details>
<summary><strong>Перевірка встановлення</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS і FreeBSD
```
</details>

<details>
<summary><strong>Автодоповнення в оболонці</strong></summary>
<br>

`witr` доповнює свої підкоманди й прапорці, PID запущених процесів для `--pid` і `--parent`, порти, що прослуховуються, для `--port`, а також значення `witr all --source`. Пакети deb, rpm і apk, Homebrew та Nix flake встановлюють скрипти для Bash, Zsh і Fish; в інших випадках додайте рядок для своєї оболонки:

**Bash** (потрібен пакет `bash-completion`; на macOS використовуйте Zsh або `bash` з Homebrew разом із `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

Перший рядок вмикає `compinit`; пропустіть його, якщо ваш `~/.zshrc` уже його запускає.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Щоб це діяло постійно:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Щоб це діяло постійно:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Якщо після цього в нових вікнах з'являється повідомлення, що виконання скриптів вимкнено, дозвольте власний профіль командою `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Видалення</strong></summary>
<br>

Якщо ви встановили witr через менеджер пакетів (Homebrew, Conda тощо), скористайтеся відповідною командою видалення (наприклад, `brew uninstall witr`). Якщо ви користувалися apt-репозиторієм witr, видаліть також два його файли:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Щоб повністю видалити **witr**, установлений скриптом або вручну:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Якщо ви встановлювали witr з `INSTALL_PREFIX`, підставте цю теку замість `/usr/local` (і обійдіться без `sudo`, якщо тека належить вам).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Вилучіть каталог встановлення зі змінної PATH користувача
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Використання witr із ШІ-агентами для програмування

ШІ-агенти для програмування (Claude Code, Codex, Cursor та інші) раз у раз натрапляють на зайняті порти, забуті dev-сервери й незрозумілі контейнери і, щоб розібратися, вибудовують ланцюжки з `lsof`, `ps`, `netstat` і `docker ps`. witr відповідає однією командою:

- **`--json`** виводить повний звіт, а невдалий пошук — як `{Target, Error}`. `witr all --json` робить те саме для всіх процесів або для всіх, що відповідають імені чи фільтру. Див. [8.3 Вивід JSON](#83-вивід-json).
- **Коди завершення** повідомляють, що сталося, без розбору тексту. Код `1` означає, що процес знайдено і для нього є попередження; це не помилка witr. Див. [8.1 Коди завершення](#81-коди-завершення).
- **Документація для агентів:** у [llms.txt](../llms.txt) перелічено всі сторінки у вигляді звичайного Markdown, а в [докладному описі witr](../docs/reference.md) — точні правила, усі структури JSON і те, що приховує кожна система.

Додайте коротку примітку на зразок цієї до інструкцій для агентів у своєму проєкті (`AGENTS.md`, `CLAUDE.md` тощо):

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

### Офіційна навичка для агентів

Для докладніших інструкцій установіть офіційну навичку (skill): вона підказує агентові, яка команда підходить до ситуації, як читати JSON і коди завершення, а також що треба спитати дозволу, перш ніж зупиняти щось із того, що знайшов witr. Бінарний файл `witr` однаково потрібно встановити.

- **Claude Code:** виконайте `/plugin marketplace add pranshuparmar/witr`, а потім `/plugin install witr@witr`.
- **Інші агенти, які підтримують Agent Skills, або встановлення вручну:** скопіюйте [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) у теку навичок агента (для Claude Code це `~/.claude/skills/`).

---

## 4. Використання witr у GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI-завдання часто падають із причин, які witr пояснює однією командою: наприклад, порт досі зайнятий сервером із попереднього кроку або на власному (self-hosted) ранері накопичуються процеси.

[setup-witr](https://github.com/pranshuparmar/setup-witr) встановлює witr на ранери Linux, macOS і Windows та перевіряє його справжність. Наприклад, щоб пояснити, чим зайнятий порт, коли крок завершився з помилкою:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не дає власному коду завершення witr позначити крок як невдалий (див. [8.1 Коди завершення](#81-коди-завершення)).

На власному ранері `witr all` показує, що лишилося працювати після завдання і що запустило кожен процес. Ця команда завжди завершується з кодом 0, якщо відпрацювала, тож `|| true` їй не потрібен:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

У [README setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) є більше рецептів, наприклад як зберегти знімок усіх процесів разом із результатами завдання.

---

## 5. Інтерактивний режим (TUI)

Запуск `witr` без аргументів або з `-i` відкриває в терміналі панель, що оновлюється наживо. Додайте ціль, щоб одразу перейти до неї: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` або `witr -i --file <path>`.

- **Processes:** усі процеси, із сортуванням і пошуком; поруч показано джерело й ланцюжок предків виділеного процесу.
- **Ports:** порти, що прослуховуються, і процеси, яким вони належать; `a` показує всі сокети.
- **Containers:** запущені контейнери з усіх середовищ виконання, які знаходить witr, в одному списку.
- **Locks:** блокування файлів у всій системі; `a` додає всі відкриті файли. На Windows цієї вкладки немає.
- **Подробиці:** Enter відкриває повний звіт із дочірніми процесами, відкритими файлами та змінними середовища.
- **Дії:** примусове завершення (kill), завершення (terminate), розрив зв'язку (hang up), переривання (interrupt), призупинення (pause), відновлення (resume) або зміна пріоритету (renice) процесу після підтвердження, у якому цей процес названо. witr не виконує дій ні над собою, ні над оболонкою й терміналом, у яких він працює. На Windows немає hang up та interrupt.

Кожна вкладка оновлюється сама кожні 3 секунди, а коли машина надто завантажена й не встигає — рідше. Кольори підлаштовуються під світлий або темний термінал.

### Клавіші

| Де | Клавіші |
|-------|------|
| Скрізь | `1`–`4` перемикають вкладки (`1`–`3` на Windows); `/` шукає в поточній вкладці рядки, де є всі введені слова в будь-якому порядку (`python 8000`); `q` або Esc — назад або вихід; Ctrl+C виходить завжди |
| Списки | ↑/↓ або `j`/`k` — переміщення; Enter відкриває рядок; Tab, ←/→ або `h`/`l` перемикають між списком і бічною панеллю; `a` відкриває дії (Processes) або показує всі сокети (Ports) чи відкриті файли (Locks) |
| Сортування (повторне натискання змінює порядок) | Processes: `p` PID, `n` ім'я, `u` користувач, `c` CPU, `m` пам'ять, `t` час запуску · Ports: `p` порт, `t` протокол, `n` адреса, `s` стан · Containers: `i` ID, `n` ім'я, `r` середовище виконання, `g` образ, `s` статус · Locks: `p` PID, `n` процес, `t` тип, `m` режим, `f` шлях |
| Подробиці процесу | ↑/↓ — прокручування; Tab, ←/→ або `h`/`l` перемикають між звітом і змінними середовища; `a` відкриває дії |
| Дії (після `a`) | `k` kill, `t` terminate, `h` hang up (SIGHUP), `i` interrupt (SIGINT, як Ctrl+C), `p` pause, `r` resume, `n` renice; потім `y` підтверджує, а `n` або Esc скасовує. Для renice натомість треба ввести значення nice (від −20 до 19) |

Працює й миша: клацніть, щоб виділити, двічі клацніть, щоб відкрити, клацніть заголовок стовпця, щоб відсортувати.

---

## 6. Приклади виводу

> 💡 Любите вчитися на практиці? Ці приклади взято зі змодельованої машини в [інтерактивному посібнику в браузері](https://pranshuparmar.github.io/witr/?lang=uk), де їх можна запустити самостійно. А для справжнього witr є [справжня машина з Linux у вкладці браузера](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Пошук за ім'ям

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

### 6.2 Короткий вивід

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Вивід у вигляді дерева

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

Дерево містить і безпосередні дочірні процеси цілі (до 10).

---

### 6.4 Кілька збігів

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

witr просить вибрати, лише коли збіги — це окремі програми. Якщо один із процесів запустив решту, як сервер запускає свої робочі процеси, witr пояснює саме його й перелічує решту:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` і `--file` працюють так само. `witr all nginx` пояснює кожен процес.

Імена зіставляються як підрядки, тож `ssh` знаходить і всі `sshd`; `witr ssh -x` шукає лише за повним іменем. Точні правила — у розділі [Пошук процесу](../docs/reference.md#finding-a-process).

---

### 6.5 Пошук за файлом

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

`--file` знаходить процеси, які тримають файл відкритим: файл блокування, журнал, файл запущеної програми (саме про це помилка «Text file busy») або сервер за Unix-сокетом.

---

### 6.6 Пошук за контейнером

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

Шукає контейнер за іменем, ID, образом, командою або проєктом/сервісом Compose в усіх середовищах виконання, які знаходить witr. Якщо контейнер працює у віртуальній машині (Docker Desktop, Podman machine, `container` від Apple), witr натомість показує його таким, яким його бачить середовище виконання.

---

### 6.7 Кілька цілей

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

Прапорці цілей можна повторювати й поєднувати, і всі режими виводу працюють із кількома цілями. Якщо ціль не вдалося обробити, помилку показано в її власному розділі.

---

### 6.8 Попередження, докладний вивід і JSON

Стандартний звіт завершують примітки й попередження, якщо вони є. Примітки — це корисні факти, звичайні для багатьох процесів, наприклад робота від імені root (див. 6.6). Попередження — це ознаки того, що щось не так, і з ними witr завершується з кодом `1`. `--warnings` показує лише примітки й попередження:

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

Тут Node.js оновили, не зупинивши PM2, тож PM2 досі працює на старій копії.

<details>
<summary><strong><code>--verbose</code></strong>: додає до стандартного звіту CPU, пам'ять, введення/виведення, відкриті файли й блокування, файлові дескриптори, потоки та дочірні процеси</summary>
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
<summary><strong><code>--json</code></strong>: той самий звіт для скриптів і ШІ-агентів (скорочено)</summary>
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

У розділі [8.3 Вивід JSON](#83-вивід-json) сказано, на що можуть покладатися скрипти.
</details>

---

### 6.9 Усі процеси (`witr all`)

`witr all` пояснює всі запущені процеси станом на один момент або лише ті, що відповідають імені чи фільтру. `--summary` показує всю машину одним поглядом, згрупувавши процеси за тим, що їх запустило:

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
<summary><strong><code>--summary --tree</code></strong>: усі процеси одним деревом, із зазначенням того, що їх запустило</summary>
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

Без `--summary` для кожного процесу виводиться власний звіт або `--short`, `--tree`, `--warnings` (лише процеси з попередженнями) чи `--env`. Кілька прикладів:

```bash
witr all nginx                      # усі процеси nginx, а не лише той, що запустив решту
witr all --source unknown --short   # те, що нічим не пояснюється, по рядку на процес
witr all --listening                # усе, що прослуховує порти, і чому воно працює
witr all --user postgres --since 1h # процеси користувача, запущені за останню годину
witr all --parent 1234 --tree       # усе, що запустив процес, безпосередньо чи через інші
witr all --json | gzip > snapshot.json.gz   # знімок, щоб зберегти й переглянути пізніше
```

witr не зберігає історії: зберігати й порівнювати знімки — ваша справа. Фільтри описано в розділі [7.1](#71-witr-all).

---

## 7. Прапорці та параметри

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

- **Імена** зіставляються як підрядки: спершу з іменами процесів, а з командними рядками — лише якщо жоден процес не має такого імені.
- **Списки:** `--pid`, `--port` і `--container` також приймають значення через кому (`--pid 1234,5678`). `--file` приймає один шлях на прапорець, бо шлях може містити кому.
- **Без цілі** відкривається TUI. У скрипті, конвеєрі чи CI або з режимом виводу на кшталт `--json` натомість буде помилка (код `4`).
- **Кольори** використовуються лише в терміналі. `--no-color` або змінна середовища `NO_COLOR` вимикає їх. `--force-color` зберігає їх у конвеєрі: для пейджера (`witr nginx --force-color | less -R`) або попереднього перегляду в [fzf чи skim](../docs/reference.md#fzf-and-skim).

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

- Повторений фільтр збігається з будь-яким зі своїх значень (`--user root --user www-data`); різні фільтри мають збігатися всі одночасно.
- Порожнє значення (`--pid "$PID"`, коли `PID` не задано) — це помилка, а не фільтр, що непомітно збігається з усім.
- Для `--container` процеси контейнера мають працювати на цьому хості (Linux, FreeBSD). Для контейнера у віртуальній машині (Docker Desktop, macOS, Windows) використовуйте `witr --container <name>`.
- Сам witr і потоки ядра не враховуються. Процеси, які не вдалося прочитати, перелічено наприкінці.

---

## 8. Особливості виводу

### 8.1 Коди завершення

| Код | Значення |
|------|---------|
| 0 | Чисто: процес знайдено, попереджень немає (примітки можливі) |
| 1 | Попередження: процес знайдено, але є одне чи кілька попереджень |
| 2 | Не знайдено: немає відповідного процесу, служби чи контейнера або немає таких, які вам дозволено бачити (тоді про це сказано в повідомленні) |
| 3 | Доступ заборонено: недостатньо привілеїв або середовище виконання контейнерів вам відмовляє (повторіть із sudo; див. [9.2](#92-примітка-щодо-прав-доступу)) |
| 4 | Некоректні вхідні дані: неправильні аргументи або збіг із кількома окремими програмами |
| 5 | Внутрішня помилка: стався неочікуваний збій або середовище виконання контейнерів не відповіло вчасно |
| 6 | Причина невідома: процес знайдено, але неможливо простежити, що його запустило (чому — пояснюють його попередження) |

Якщо цілей кілька, перемагає найсерйозніший результат. «Причина невідома» важить більше за попередження, але менше за будь-яку помилку (від 2 до 5).

`witr all` завершується з кодом `0` щоразу, коли відпрацював, із попередженнями чи без них. Код `2` означає, що іменам, `--pid`, `--port`, `--file` або `--container` нічого не відповідає (`3` — якщо те, що ви запитали, може бути приховане від вас), `4` — некоректні вхідні дані, а `5` або `3` — не вдалося прочитати список процесів.

---

### 8.2 Розділи стандартного виводу

| Розділ | Що показує |
|---------|---------------|
| **Process** (процес) | Ім'я, PID, користувач, команда, час запуску та стан (`zombie`, `stopped`, `high-cpu`, `high-mem`). Коли це доречно: кількість перезапусків і політика перезапуску, контейнер із його образом, портами та проєктом Compose, а також те, як обмежено процес (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** (чому він існує) | Ланцюжок процесів, що привів до появи цього процесу. `? (original parent exited)` позначає місце, де ланка зникла, а не приписує запуск процесу, який його всиновив |
| **Source** (джерело) | Що запустило процес або керує ним, разом з unit-файлом, розкладом і налаштуванням перезапуску, якщо вони є |
| **Logs** (журнали) | Де читати журнали процесу: файли, у які йде його вивід, або команда, яка їх показує, наприклад `journalctl -u nginx.service` |
| **Контекст** | Робочий каталог, Git-репозиторій і гілка, а також сокети: спершу ті, що прослуховують, потім з'єднання у вигляді `local → remote` |
| **Notes** (примітки) | Факти, звичайні для багатьох процесів |
| **Warnings** (попередження) | Ознаки того, що щось не так |

#### Джерело

witr називає одне основне джерело:

- юніт systemd, завдання launchd, служба Windows або служба rc.d у FreeBSD
- контейнер (Docker, Podman, Kubernetes та інші) або пісочниця Snap/Flatpak (Linux)
- менеджер процесів (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- завдання cron
- SSH-сеанс (з віддаленою IP-адресою та терміналом)
- інтерактивна оболонка (з її сеансом tmux або screen)
- `unknown`, якщо початковий батьківський процес завершився і більше ніщо не пояснює, звідки взявся цей процес

Налаштування перезапуску (`Restart=` у systemd, KeepAlive у launchd, дії відновлення служби Windows, політика контейнера) показано так, як їх збережено. Вони не обіцяють, що вбитий процес запуститься знову.

#### Попередження

За будь-якого з них witr завершується з кодом `1` (або `6`, якщо неможливо простежити, що запустило процес):

- Процес є зомбі (defunct) або зупинений
- Служба або контейнер перезапускалися понад 5 разів
- Немає відомого супервізора чи менеджера служб
- Початковий батьківський процес завершився
- Виконуваний файл міститься в тимчасовому каталозі або його видалено після запуску
- Задано змінну `LD_PRELOAD` (Linux, FreeBSD) або `DYLD_*` (macOS), через яку можна впровадити бібліотеку

#### Примітки

Вони не змінюють коду завершення:

- Процес працює від імені root або з підвищеними привілеями (capabilities, Linux)
- Процес прослуховує всі інтерфейси
- Незвичний робочий каталог (`/tmp`, `/var/tmp` або ж `/` без менеджера служб)
- Використано понад 2 години процесорного часу, зайнято понад 1 ГБ пам'яті або процес працює понад 90 днів
- Для його контейнера не налаштовано healthcheck
- Процес призупинено (Windows)

Кожну частину докладно описано в розділі [Як читати звіт](../docs/reference.md#reading-the-report).

---

### 8.3 Вивід JSON

`--json` призначено для скриптів та інструментів, і його вивід — це контракт:

- **Стабільні:** імена полів, їхнє значення та типи. Нові релізи можуть додавати поля, тож ігноруйте ті, яких не знаєте.
- **Не входять до контракту:** порядок полів, пробіли та формулювання повідомлень (`Error`, `Note`, `Notes`, `Description`, попередження). Орієнтуйтеся на поля й коди завершення, а не на речення.
- **Порожні значення** можуть бути `null`, порожнім списком або взагалі відсутні. Якщо числа немає, то witr не зміг його прочитати або система його не надає; 0 — це справжній 0.
- **Несумісні зміни** з'являються лише в релізі, у примітках до якого їх явно зазначено.

| Команда | Вивід |
|---------|--------|
| `witr <target> --json` | Повний звіт: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` та інше. Змінні середовища не включено: використовуйте `--env --json` |
| `--short`, `--tree`, `--warnings` або `--env` разом із `--json` | Лише ця частина звіту |
| Невдалий пошук | `{Target, Error}`, а також `Matches`, якщо збіглося кілька програм |
| Кілька цілей | Список, по одному запису на ціль, у заданому порядку |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; із `--summary` замість `Processes` буде `Sources`, а з `--summary --tree` — `Tree` |

Повний опис кожної структури — у розділі [Структури JSON](../docs/reference.md#json-shapes).

---

## 9. Підтримка платформ

- **Linux:** x86_64, arm64, loong64, 32-бітні x86, 32-бітні ARM (ARMv6 і новіші)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Матриця сумісності функцій

#### На всіх системах

| Функція | Linux | macOS | Windows | FreeBSD | Примітки |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Пошук за іменем, PID, портом, файлом або контейнером | ✅ | ✅ | ✅ | ✅ | Кілька одразу, у будь-якому поєднанні |
| Усі процеси одразу (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Предки, батьківські процеси, що завершилися | ✅ | ✅ | ✅ | ✅ | |
| Командний рядок, час запуску, робочий каталог | ✅ | ✅ | ✅ | ✅ | |
| Git-репозиторій і гілка | ✅ | ✅ | ✅ | ✅ | |
| Порти, що прослуховуються, з'єднання | ✅ | ✅ | ✅ | ✅ | |
| Опубліковані порти контейнерів | ✅ | ✅ | ✅ | ✅ | Простежуються до контейнера, що за ними стоїть |
| Менеджер служб | ✅ | ✅ | ✅ | ✅ | systemd, launchd, служби Windows, rc.d; з unit-файлом, plist, ключем реєстру або rc-скриптом |
| Менеджери процесів | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM та інші |
| Контейнери | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl і Kubernetes (crictl) — через їхні власні команди; Colima на Linux і macOS; Incus, LXC і LXD на Linux; jails на FreeBSD; `container` від Apple на macOS |
| SSH-сеанси | ✅ | ✅ | ✅ | ✅ | |
| CPU, пам'ять, стан | ✅ | ✅ | ✅ | ✅ | |
| Як обмежено процес | ✅ | ✅ | ✅ | ✅ | AppArmor або SELinux; App Sandbox, hardened runtime; рівень цілісності; Capsicum, мітка MAC |
| Попередження й примітки, вивід JSON | ✅ | ✅ | ✅ | ✅ | |
| Вкладки Processes, Ports і Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Залежить від системи

| Функція | Linux | macOS | Windows | FreeBSD | Примітки |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Завдання cron | ✅ | ✅ | ❌ | ✅ | |
| Розклади | ✅ | ✅ | ❌ | ❌ | Таймери systemd, інтервали й календар launchd |
| Налаштування перезапуску | ✅ | ✅ | ✅ | ❌ | `Restart=` у systemd, KeepAlive у launchd, дії відновлення у Windows. Політика перезапуску контейнера — скрізь |
| Кількість перезапусків | ✅ | ⚠️ | ⚠️ | ⚠️ | Служби systemd на Linux, контейнери — скрізь. На FreeBSD — лише контейнери Podman користувача root, знайдені через `--container` |
| Розташування журналів | ✅ | ✅ | ⚠️ | ✅ | Windows: Event Viewer для служб, але не файли, у які пише процес |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Ім'я сеансу tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Змінні середовища | ✅ | ⚠️ | ⚠️ | ✅ | macOS приховує змінні власних програм, Windows — змінні захищених процесів |
| Підвищені привілеї (capabilities) | ✅ | ❌ | ❌ | ❌ | |
| Відкриті файли (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: кількість і перші десять. Windows і FreeBSD: лише кількість |
| Блокування файлів, вкладка Locks | ✅ | ✅ | ❌ | ✅ | macOS: для деяких тек потрібен повний доступ до диска (Full Disk Access). FreeBSD: 13.2 і новіші |
| Дії з процесами (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate діє так само, як Kill, а hang up та interrupt немає |

✅ Повна підтримка | ⚠️ Часткова підтримка | ❌ Недоступно

### 9.2 Примітка щодо прав доступу

witr працює і без root, але система може приховувати від нього процеси інших користувачів. Коли це впливає на відповідь, witr повідомляє про це (часто з кодом `3`), а запуск через `sudo` або, на Windows, із термінала, відкритого **від імені адміністратора**, показує решту:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` під час запуску через sudo:** sudo не шукає в теці, де лежить witr (часто це `~/go/bin`). Укажіть повний шлях: `sudo "$(command -v witr)" [your arguments]`.
- **У контейнері** root зазвичай теж не бачить процесів інших користувачів. Запустіть контейнер із `--cap-add SYS_PTRACE`.
- **На macOS** деякі системні процеси лишаються закритими навіть із sudo. Крім того, macOS 27 приховує сокети інших користувачів від копії witr, яку підписали заново, і від witr, запущеного всередині tmux із Homebrew. Тоді witr повідомляє про це, а із sudo їх видно.
- **Контейнери під час запуску через sudo:** witr опитує і ваш власний rootless Podman чи nerdctl, і той, що належить root.

> [!WARNING]
> Не дозволяйте нікому запускати witr через `sudo` без пароля, якщо не довірили б цій людині root: в інтерактивному режимі witr може зупинити або призупинити будь-який процес.

Що приховує кожна система і як witr від імені root запускає допоміжні програми, описано в розділі [Що бачить witr](../docs/reference.md#what-witr-can-see).

---

## 10. Спонсори

Особлива подяка людям, які підтримали **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
