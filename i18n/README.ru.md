<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · **Русский** · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Это перевод [README на английском языке](../README.md) — эталонной версии, которая может быть новее.</sub>

# witr

### Почему это запущено?
Отследите любой процесс, порт, контейнер или файл до точной цепочки, которая его запустила.<br>
Одна команда, машиночитаемый JSON или [интерактивный TUI](#5-интерактивный-режим-tui).

[![Последний релиз](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Платформы](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-поддерживаемые-платформы) <br> [![Менеджеры пакетов](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr на Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-репозиторий месяца на Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN месяца на Hacker News, декабрь 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr — Почему это запущено? Отслеживание процессов, портов, контейнеров и файлов. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-все-процессы-witr-all) для всех процессов сразу &nbsp;·&nbsp; 🤖 [**ИИ-агенты**](#3-использование-witr-с-ии-агентами-для-программирования) с JSON и навыком &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-использование-witr-в-github-actions) с setup-witr

### 🎮 [**Попробуйте witr в браузере →**](https://pranshuparmar.github.io/witr/?lang=ru)
*Исследуйте симулированную Linux-машину в пошаговом руководстве или в песочнице для свободных экспериментов — ничего не нужно устанавливать.*<br>
*Или запустите настоящий witr на [**настоящей машине с Linux прямо во вкладке браузера**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=ru"><img width="1232" alt="Интерактивный TUI witr; witr all --listening --summary --tree показывает, что запустило каждый процесс, слушающий порт; witr --port 5000 --short прослеживает порт до node через PM2; workflow GitHub Actions, в котором используется setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Назначение**](#1-назначение) • [**Установка**](#2-установка) • [**ИИ-агенты**](#3-использование-witr-с-ии-агентами-для-программирования) • [**GitHub Actions**](#4-использование-witr-в-github-actions) • [**TUI**](#5-интерактивный-режим-tui)
<br>
[**Примеры**](#6-примеры-вывода) • [**Флаги**](#7-флаги-и-параметры) • [**Вывод**](#8-особенности-вывода) • [**Платформы**](#9-поддерживаемые-платформы) • [**Спонсоры**](#10-спонсоры)

</div>

---

## 1. Назначение

**witr** существует, чтобы ответить на один вопрос:

> **Почему это запущено?**

Если в системе что-то работает, у этого всегда есть причина. Часто она косвенная или распределена между супервизорами, контейнерами, службами и оболочками.

Существующие инструменты (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) показывают, _что_ запущено, а выяснять, _почему_, приходится вам самим, сопоставляя их вывод.

**witr** делает эту причину явной. Порты, службы, контейнеры и файлы в итоге сводятся к **PID**, и witr отвечает на вопросы:

1. Что запущено?
2. Что его запустило?
3. Что им управляет?
4. К какому контексту оно относится?
5. Что ещё работает в этой системе и почему?

Ответ выдаётся в виде единого удобочитаемого отчёта, в формате JSON для скриптов и ИИ-агентов или в **интерактивной TUI-панели**.

```bash
witr node                 # почему работает этот процесс node?
witr --port 8080          # что занимает порт 8080 и почему?
witr --pid 1234 --tree    # предки и дочерние процессы в виде дерева
witr --container redis    # контейнер в Docker, Podman, Kubernetes и не только
witr all --summary --tree # все процессы на машине и почему работает каждый из них
witr --port 8080 --json   # тот же ответ для скриптов и ИИ-агентов
witr                      # просмотр всего в интерактивном TUI
```

witr только читает данные, и телеметрии в нём нет. Он останавливает или изменяет процесс, только если вы сами дадите такую команду в интерактивном режиме.

> 📖 Интересно, как появился witr? [Прочитайте историю](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Установка

witr распространяется в виде одного статического бинарного файла для Linux, macOS, FreeBSD и Windows. Начиная с 0.4.0, у каждого файла, перечисленного в `SHA256SUMS` релиза, есть [аттестация сборки](https://github.com/pranshuparmar/witr/attestations): подписанная запись о том, что его собрал собственный релизный workflow witr. Как её проверить, показано в разделе [Ручная установка](#23-сборка-из-исходного-кода-и-ручная-установка).

Кроме того, witr доступен в виде пакетов во многих дистрибутивах и менеджерах пакетов (статус — на [Repology](https://repology.org/project/witr/versions)); пакеты сообщества могут отставать от релизов на GitHub.

> [!TIP]
> Если вы пользуетесь менеджером пакетов (Homebrew, Conda, Winget и т. д.), рекомендуем устанавливать witr через него — так проще обновляться. В остальных случаях быстрее всего начать с установочного скрипта.

---

### 2.1 Быстрая установка

#### Unix (Linux, macOS и FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Подробнее о скрипте</summary>

Скрипт:
- Определяет вашу операционную систему (`linux`, `darwin` или `freebsd`)
- Определяет архитектуру процессора (`amd64` или `arm64`; на Linux также `loong64`, `386` для 32-битных x86 и `armv6` для 32-битных ARM, включая ARMv7)
- Скачивает последний выпущенный бинарный файл и man-страницы
- Проверяет их по файлу `SHA256SUMS` из релиза и останавливается, если суммы не совпадают
- Устанавливает бинарный файл в `/usr/local/bin/witr`
- Устанавливает man-страницы (`witr.1` и по одной на каждую подкоманду, например `witr-all.1`) в `/usr/local/share/man/man1/`

На FreeBSD скрипту нужны `bash` и `curl`, которых нет в базовой системе: сначала выполните `pkg install bash curl` или установите witr командой `pkg install witr` (см. ниже).

Чтобы установить witr в другое место, например в `~/.local` (sudo не понадобится), задайте `INSTALL_PREFIX` для `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Подробнее о скрипте</summary>

Скрипт:
- Определяет архитектуру процессора (`amd64` или `arm64`)
- Скачивает zip-архив последнего релиза
- Проверяет его по файлу `SHA256SUMS` из релиза и останавливается, если суммы не совпадают
- Распаковывает `witr.exe` в `%LocalAppData%\witr\bin`
- Добавляет этот каталог в пользовательскую переменную `PATH`

</details>

---

### 2.2 Менеджеры пакетов

<details>
<summary><strong>APT (Debian, Ubuntu и производные)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Установите **witr** из его собственного apt-репозитория, где каждый новый релиз появляется сразу (Debian 11, Ubuntu 20.04 и новее, а также производные дистрибутивы; amd64, arm64, loong64, i386 и armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

После этого witr обновляется командой `sudo apt upgrade`. Репозиторий — часть релизов witr на GitHub, и в нём есть только последняя версия. apt сверяет каждый скачанный файл с подписанным списком пакетов из релиза.

В Debian и Ubuntu есть и собственный пакет **witr** (Ubuntu 26.04+, Debian testing и sid), как и в производных дистрибутивах, таких как Kali Linux, Devuan и Raspbian. Выпуск дистрибутива остаётся на той версии, с которой вышел, поэтому этот пакет может отставать на несколько версий:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS и Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


**witr** можно установить с помощью [Homebrew](https://brew.sh/) на macOS или Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


**witr** можно установить с помощью [MacPorts](https://www.macports.org/) на macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux и Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


**witr** можно установить с помощью [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) или [pixi](https://pixi.prefix.dev/latest/) на macOS, Linux и Windows:

```bash
conda install -c conda-forge witr
# или с помощью mamba
mamba install -c conda-forge witr
# или с помощью pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


В Arch Linux и производных дистрибутивах установите [пакет из AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# или с помощью paru
paru -S witr-bin
# или любого другого AUR-хелпера на ваш выбор
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


**witr** можно установить через [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (все платформы)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

**witr** можно установить с помощью [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>Порты FreeBSD</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="Порт FreeBSD"></a></summary>
<br>


**witr** можно установить на FreeBSD из [порта на FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# или
pkg install sysutils/witr
```

Или соберите его из портов:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


**witr** можно установить с помощью [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


**witr** можно установить с помощью [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


**witr** можно установить из [репозитория AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


**witr** можно установить из [репозитория GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS и Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

**witr** можно установить из [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Попробовать во временной оболочке
nix-shell -p witr

# Или установить в свой профиль
nix profile install nixpkgs#witr
```

В NixOS добавьте его в конфигурацию системы:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (оверлей gentoo-zh)</strong></summary>
<br>


В Gentoo **witr** есть в оверлее сообщества [gentoo-zh](https://github.com/microcai/gentoo-zh) ([пакет](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), он собирается из исходного кода:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Пакет помечен как тестовый; в стабильной системе сначала разрешите его:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

**witr** можно установить с помощью [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux и Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

**witr** можно установить с помощью [aqua](https://aquaproj.github.io/):

```bash
# Добавить пакет
aqua g -i pranshuparmar/witr

# Установить пакеты, перечисленные в aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

**witr** можно установить с помощью [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux и Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

**witr** можно установить с помощью [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# в mise до версии 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS и Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

**witr** можно установить с помощью `pkgm` из [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Готовые пакеты (deb, rpm, apk)</strong></summary>
<br>

Для основных дистрибутивов Linux у **witr** есть нативные пакеты: файлы `.deb`, `.rpm` и `.apk` для amd64, arm64, loong64, 32-битных x86 (`386`) и 32-битных ARM (`armv6`, работает и на ARMv7) на [странице релизов на GitHub](https://github.com/pranshuparmar/witr/releases/latest). В их именах указана версия, поэтому команды ниже находят последний пакет в файле `SHA256SUMS` из релиза и проверяют по нему скачанный файл:

```bash
FORMAT=deb   # deb, rpm или apk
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

Затем установите его:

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

На 32-битных ARM и x86:

- 32-битная система может работать на 64-битном ядре, как 32-битная Raspberry Pi OS на более новых моделях. Тогда `uname -m` сообщает архитектуру ядра, поэтому задайте `ARCH="armv6"` или `ARCH="386"` сами.
- Alpine принимает только пакеты, собранные именно для её архитектуры, поэтому её версия для ARMv7 отклоняет пакет `armv6`. Используйте там установочный скрипт.
</details>

---

### 2.3 Сборка из исходного кода и ручная установка

<details>
<summary><strong>Go (все платформы)</strong></summary>
<br>

Последнюю версию можно установить прямо из исходного кода:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Нужен Go 1.26 или новее. `witr` устанавливается в `$(go env GOBIN)`, а если эта переменная не задана — в `$(go env GOPATH)/bin`; этот каталог должен быть в `PATH`.
</details>

<details>
<summary><strong>Ручная установка</strong></summary>
<br>

Если вы предпочитаете ручную установку, выполните эти простые шаги для своей платформы:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Определить ОС и архитектуру
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Скачать бинарный файл под тем именем, под которым он указан в SHA256SUMS, и сам SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Проверить контрольную сумму (необязательно; если не выведено OK, не продолжайте)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# С GitHub CLI можно также проверить, что его собрал релизный workflow witr (witr 0.4.0 и новее)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Переименовать и установить
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Установить man-страницы (необязательно): witr.1 и по одной на каждую подкоманду, например witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Очистка
rm SHA256SUMS
```

Если вы включаете witr в состав собственного продукта, распространяйте вместе с ним `witr-licenses.txt` из того же релиза: в нём тексты лицензий witr и всего, что в него встроено. В пакетах и zip-архивах для Windows этот файл уже есть.

**Windows (PowerShell)**

```powershell
# 1. Определить архитектуру
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Скачать zip-архив
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Проверить контрольную сумму (необязательно; если не выведено OK, не продолжайте)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# С GitHub CLI можно также проверить, что его собрал релизный workflow witr (witr 0.4.0 и новее)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Распаковать zip-архив в отдельную папку
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Установить в локальный каталог bin
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Добавить в пользовательский Path (постоянно)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Очистка
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Запуск без установки

<details>
<summary><strong>Nix</strong></summary>
<br>

Если вы используете Nix, **witr** можно запустить без установки из готового пакета nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

Или соберите его из исходного кода с помощью собственного flake witr:

```bash
nix run github:pranshuparmar/witr -- --help
```

А чтобы вместо этого установить сборку из flake в свой профиль вместе с man-страницами и автодополнением для оболочек:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Если вы используете [pixi](https://pixi.prefix.dev/latest/), witr можно запустить без установки на Linux, macOS или Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Если вы используете [pkgx](https://pkgx.sh/), witr можно запустить без установки на macOS или Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Прочие операции

<details>
<summary><strong>Проверка установки</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS и FreeBSD
```
</details>

<details>
<summary><strong>Автодополнение в оболочке</strong></summary>
<br>

`witr` дополняет свои подкоманды и флаги, PID запущенных процессов для `--pid` и `--parent`, прослушиваемые порты для `--port` и значения `witr all --source`. Пакеты deb, rpm и apk, Homebrew и Nix flake устанавливают скрипты для Bash, Zsh и Fish; в остальных случаях добавьте строку для своей оболочки:

**Bash** (нужен пакет `bash-completion`; на macOS используйте Zsh или `bash` из Homebrew вместе с `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

Первая строка включает `compinit`; пропустите её, если ваш `~/.zshrc` уже его запускает.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Чтобы автодополнение работало постоянно:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Чтобы автодополнение работало постоянно:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Если после этого в новых окнах появляется сообщение, что выполнение скриптов отключено, разрешите собственный профиль командой `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Удаление</strong></summary>
<br>

Если вы устанавливали witr через менеджер пакетов (Homebrew, Conda и т. д.), используйте соответствующую команду удаления (например, `brew uninstall witr`). Если вы пользовались apt-репозиторием witr, удалите также два его файла:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Чтобы полностью удалить **witr**, установленный скриптом или вручную:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Если вы устанавливали witr с `INSTALL_PREFIX`, укажите этот каталог вместо `/usr/local` (без `sudo`, если каталог принадлежит вам).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Удалить каталог установки из пользовательского PATH
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Использование witr с ИИ-агентами для программирования

ИИ-агенты для программирования (Claude Code, Codex, Cursor и другие) регулярно сталкиваются с занятыми портами, забытыми dev-серверами и непонятными контейнерами и, чтобы разобраться, выстраивают цепочки из `lsof`, `ps`, `netstat` и `docker ps`. witr отвечает одной командой:

- **`--json`** выводит полный отчёт, а неудачный поиск — в виде `{Target, Error}`. `witr all --json` делает то же самое для всех процессов или для всех, которые подходят под имя или фильтр. См. [8.3 Вывод в формате JSON](#83-вывод-в-формате-json).
- **Коды завершения** сообщают, что произошло, без разбора текста. Код `1` означает, что процесс найден и для него есть предупреждения; это не ошибка witr. См. [8.1 Коды завершения](#81-коды-завершения).
- **Документация для агентов:** в [llms.txt](../llms.txt) перечислены все страницы в виде обычного Markdown, а в [подробном описании witr](../docs/reference.md) — точные правила, все форматы JSON и то, что скрывает каждая система.

Добавьте примерно такую заметку в инструкции для агентов в своём проекте (`AGENTS.md`, `CLAUDE.md` или аналогичный файл):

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

### Официальный навык для агентов

Для более подробных инструкций установите официальный навык (skill): он подсказывает агенту, какая команда подходит к ситуации, как читать JSON и коды завершения, а также учит спрашивать разрешения, прежде чем останавливать что-либо, найденное witr. Сам бинарный файл `witr` всё равно нужно установить.

- **Claude Code:** выполните `/plugin marketplace add pranshuparmar/witr`, затем `/plugin install witr@witr`.
- **Другие агенты, поддерживающие Agent Skills, или ручная установка:** скопируйте [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) в папку навыков агента (для Claude Code — `~/.claude/skills/`).

---

## 4. Использование witr в GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

Задания CI часто падают по причинам, которые witr объясняет одной командой: например, порт всё ещё занят сервером из предыдущего шага или на self-hosted раннере скапливаются процессы.

[setup-witr](https://github.com/pranshuparmar/setup-witr) устанавливает witr на раннеры Linux, macOS и Windows и проверяет его подлинность. Например, чтобы объяснить, кто занял порт, когда шаг завершился с ошибкой:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не даёт собственному коду завершения witr провалить шаг (см. [8.1 Коды завершения](#81-коды-завершения)).

На self-hosted раннере `witr all` показывает, что задание оставило запущенным и что запустило каждый процесс. Эта команда всегда завершается с кодом 0, если смогла отработать, поэтому `|| true` ей не нужен:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

В [README setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) есть и другие рецепты, например как сохранить снимок всех процессов вместе с результатами задания.

---

## 5. Интерактивный режим (TUI)

Запуск `witr` без аргументов или с `-i` открывает панель в терминале, обновляемую в реальном времени. Чтобы сразу открыть её на нужном объекте, добавьте цель: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` или `witr -i --file <path>`.

- **Processes:** все процессы, с сортировкой и поиском; рядом показаны источник и предки выделенного процесса.
- **Ports:** прослушиваемые порты и процессы, которым они принадлежат; `a` показывает все сокеты.
- **Containers:** запущенные контейнеры из всех сред выполнения, которые находит witr, в одном списке.
- **Locks:** блокировки файлов во всей системе; `a` добавляет все открытые файлы. На Windows этой вкладки нет.
- **Подробности:** Enter открывает полный отчёт с дочерними процессами, открытыми файлами и переменными окружения.
- **Действия:** принудительное завершение (kill), завершение (terminate), разрыв связи (hang up), прерывание (interrupt), приостановка (pause), возобновление (resume) или изменение приоритета (renice) процесса — после подтверждения, в котором этот процесс назван. witr не трогает ни себя, ни оболочку и терминал, в которых он запущен. На Windows нет hang up и interrupt.

Каждая вкладка сама обновляется каждые 3 секунды, а если машина слишком загружена и не успевает — реже. Цвета подстраиваются под светлый или тёмный терминал.

### Клавиши

| Где | Клавиши |
|-------|------|
| Везде | `1`–`4` переключают вкладки (`1`–`3` на Windows); `/` ищет на текущей вкладке строки, в которых есть все введённые слова в любом порядке (`python 8000`); `q` или Esc — назад или выход; Ctrl+C всегда завершает работу |
| Списки | ↑/↓ или `j`/`k` — перемещение; Enter открывает строку; Tab, ←/→ или `h`/`l` переключают между списком и его боковой панелью; `a` открывает действия (Processes) либо показывает все сокеты (Ports) или открытые файлы (Locks) |
| Сортировка (повторное нажатие меняет порядок) | Processes: `p` — PID, `n` — имя, `u` — пользователь, `c` — CPU, `m` — память, `t` — время запуска · Ports: `p` — порт, `t` — протокол, `n` — адрес, `s` — состояние · Containers: `i` — ID, `n` — имя, `r` — среда выполнения, `g` — образ, `s` — статус · Locks: `p` — PID, `n` — процесс, `t` — тип, `m` — режим, `f` — путь |
| Подробности о процессе | ↑/↓ — прокрутка; Tab, ←/→ или `h`/`l` переключают между отчётом и переменными окружения; `a` открывает действия |
| Действия (после `a`) | `k` — принудительно завершить (kill), `t` — завершить (terminate), `h` — разорвать связь (hang up, SIGHUP), `i` — прервать (interrupt, SIGINT, как Ctrl+C), `p` — приостановить, `r` — возобновить, `n` — изменить приоритет (renice); затем `y` подтверждает, а `n` или Esc отменяет. Для изменения приоритета вместо этого запрашивается значение nice (от −20 до 19) |

Мышь тоже работает: щелчок выделяет, двойной щелчок открывает, щелчок по заголовку столбца включает сортировку.

---

## 6. Примеры вывода

> 💡 Предпочитаете учиться на практике? Эти примеры взяты с симулированной машины из [интерактивного руководства в браузере](https://pranshuparmar.github.io/witr/?lang=ru), где их можно запустить самостоятельно. А для настоящего witr есть [настоящая машина с Linux во вкладке браузера](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Запрос по имени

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

### 6.2 Краткий вывод

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Вывод в виде дерева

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

В дереве показаны и прямые дочерние процессы цели (до 10).

---

### 6.4 Несколько совпадений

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

witr просит выбрать, только когда совпадения — отдельные программы. Если один из процессов запустил остальные, как сервер запускает свои рабочие процессы, witr объясняет именно его и перечисляет остальные:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` и `--file` работают так же. `witr all nginx` объясняет каждый процесс.

Имена сопоставляются как подстроки, поэтому `ssh` находит и все `sshd`; `witr ssh -x` ищет только полное совпадение имени. Точные правила — в разделе [Поиск процесса](../docs/reference.md#finding-a-process).

---

### 6.5 Запрос по файлу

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

`--file` находит процессы, которые держат файл открытым: файл блокировки, лог, файл работающей программы (об этом и говорит ошибка «Text file busy») или сервер за Unix-сокетом.

---

### 6.6 Запрос по контейнеру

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

Ищет контейнер по имени, ID, образу, команде или проекту/сервису Compose во всех средах выполнения, которые находит witr. Если контейнер работает внутри виртуальной машины (Docker Desktop, Podman machine, `container` от Apple), witr вместо этого показывает его таким, каким его видит среда выполнения.

---

### 6.7 Несколько целей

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

Флаги целей можно повторять и сочетать, и любой режим вывода работает с несколькими целями. Если цель обработать не удалось, её ошибка показывается в отдельном разделе.

---

### 6.8 Предупреждения, подробный вывод и JSON

Стандартный отчёт завершают примечания и предупреждения, если они есть. Примечания — это полезные факты, обычные для многих процессов, например работа от root (см. 6.6). Предупреждения — это признаки того, что что-то не так, и с ними witr завершается с кодом `1`. `--warnings` показывает только примечания и предупреждения:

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

Здесь Node.js обновили, не остановив PM2, поэтому PM2 до сих пор работает на старой копии.

<details>
<summary><strong><code>--verbose</code></strong>: добавляет к стандартному отчёту CPU, память, ввод-вывод, открытые файлы и блокировки, файловые дескрипторы, потоки и дочерние процессы</summary>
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
<summary><strong><code>--json</code></strong>: тот же отчёт для скриптов и ИИ-агентов (в сокращении)</summary>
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

В разделе [8.3 Вывод в формате JSON](#83-вывод-в-формате-json) сказано, на что могут полагаться скрипты.
</details>

---

### 6.9 Все процессы (`witr all`)

`witr all` объясняет все работающие процессы по состоянию на один момент или только те, которые подходят под имя или фильтр. `--summary` показывает всю машину целиком, с группировкой по тому, что запустило каждый процесс:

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
<summary><strong><code>--summary --tree</code></strong>: все процессы одним деревом, с указанием того, что их запустило</summary>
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

Без `--summary` для каждого процесса выводится собственный отчёт либо `--short`, `--tree`, `--warnings` (только процессы с предупреждениями) или `--env`. Несколько примеров:

```bash
witr all nginx                      # все процессы nginx, а не только тот, который запустил остальные
witr all --source unknown --short   # то, чему нет объяснения, по одной строке
witr all --listening                # все, кто слушает порты, и почему они работают
witr all --user postgres --since 1h # процессы пользователя, запущенные за последний час
witr all --parent 1234 --tree       # всё, что запустил процесс, напрямую или через другие
witr all --json | gzip > snapshot.json.gz   # снимок, чтобы сохранить его и изучить позже
```

witr не хранит историю: сохранять и сравнивать снимки — ваша задача. Фильтры описаны в разделе [7.1](#71-witr-all).

---

## 7. Флаги и параметры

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

- **Имена** сопоставляются как подстроки: сначала с именами процессов, а с командными строками — только если ни у одного процесса нет такого имени.
- **Списки:** `--pid`, `--port` и `--container` также принимают значения через запятую (`--pid 1234,5678`). `--file` принимает по одному пути на флаг, поскольку путь может содержать запятую.
- **Без цели** открывается TUI. В скрипте, конвейере или CI, а также с режимом вывода, например `--json`, вместо этого выдаётся ошибка (код `4`).
- **Цвет** используется только в терминале. `--no-color` или переменная окружения `NO_COLOR` отключает его. `--force-color` сохраняет его в конвейере: для пейджера (`witr nginx --force-color | less -R`) или предпросмотра в [fzf или skim](../docs/reference.md#fzf-and-skim).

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

- Повторённый фильтр совпадает с любым из своих значений (`--user root --user www-data`); разные фильтры должны выполняться все сразу.
- Пустое значение (`--pid "$PID"` при незаданной переменной `PID`) — это ошибка, а не фильтр, который молча подходит подо всё.
- Для `--container` нужно, чтобы процессы контейнера работали на этом хосте (Linux, FreeBSD). Для контейнера в виртуальной машине (Docker Desktop, macOS, Windows) используйте `witr --container <name>`.
- Сам witr и потоки ядра не выводятся. Процессы, которые не удалось прочитать, перечисляются в конце.

---

## 8. Особенности вывода

### 8.1 Коды завершения

| Код | Значение |
|------|---------|
| 0 | Всё чисто: процесс найден, предупреждений нет (примечания возможны) |
| 1 | Предупреждения: процесс найден, но есть одно или несколько предупреждений |
| 2 | Не найдено: нет подходящего процесса, службы или контейнера либо нет таких, которые вам разрешено видеть (тогда об этом сказано в сообщении) |
| 3 | Доступ запрещён: недостаточно прав, или среда выполнения контейнеров вам отказывает (повторите с sudo; см. [9.2](#92-о-правах-доступа)) |
| 4 | Неверный ввод: некорректные аргументы или совпадение с несколькими отдельными программами |
| 5 | Внутренняя ошибка: произошёл непредвиденный сбой или среда выполнения контейнеров не ответила вовремя |
| 6 | Причина неизвестна: процесс найден, но проследить, что его запустило, нельзя (почему — сказано в его предупреждениях) |

При нескольких целях итоговым становится самый серьёзный результат. «Причина неизвестна» стоит выше предупреждений, но ниже любой ошибки (от 2 до 5).

`witr all` завершается с кодом `0`, если отработал, с предупреждениями или без них. Код `2` — если его именам, `--pid`, `--port`, `--file` или `--container` ничего не соответствует (`3` — если запрошенное может быть от вас скрыто), `4` — при неверном вводе, `5` или `3` — если не удаётся прочитать список процессов.

---

### 8.2 Разделы стандартного отчёта

| Раздел | Что показывает |
|---------|---------------|
| **Process** (процесс) | Имя, PID, пользователь, команда, время запуска и состояние (`zombie`, `stopped`, `high-cpu`, `high-mem`). Когда применимо: число перезапусков и политика перезапуска, контейнер с его образом, портами и проектом Compose, а также то, как ограничен процесс (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** (почему процесс существует) | Цепочка процессов, которая привела к появлению этого процесса. `? (original parent exited)` отмечает место, где звено пропало, а не приписывает запуск тому, кто усыновил процесс |
| **Source** (источник) | Что запустило процесс или управляет им, с unit-файлом, расписанием и настройкой перезапуска, если они есть |
| **Logs** (логи) | Где читать логи процесса: файлы, в которые идёт его вывод, или команда, которая их показывает, например `journalctl -u nginx.service` |
| **Контекст** | Рабочий каталог, Git-репозиторий и ветка, а также сокеты: сначала слушающие, затем соединения в виде `local → remote` |
| **Notes** (примечания) | Факты, обычные для многих процессов |
| **Warnings** (предупреждения) | Признаки того, что что-то не так |

#### Источник (Source)

witr называет один основной источник:

- Юнит systemd, задание launchd, служба Windows или служба rc.d во FreeBSD
- Контейнер (Docker, Podman, Kubernetes и другие) или песочница Snap/Flatpak (Linux)
- Менеджер процессов (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- Задание cron
- SSH-сессия (с удалённым IP и терминалом)
- Интерактивная оболочка (с её сессией tmux или screen)
- `unknown`, если исходный родительский процесс завершился и больше ничто не объясняет, откуда взялся этот процесс

Настройки перезапуска (`Restart=` в systemd, KeepAlive в launchd, действия восстановления службы Windows, политика контейнера) показываются в том виде, в каком они сохранены. Они не обещают, что убитый процесс запустится снова.

#### Предупреждения (Warnings)

При любом из них witr завершается с кодом `1` (или `6`, если нельзя проследить, что запустило процесс):

- Процесс — зомби (defunct) или остановлен
- Служба или контейнер перезапускались более 5 раз
- Нет известного супервизора или менеджера служб
- Исходный родительский процесс завершился
- Исполняемый файл находится во временном каталоге или был удалён после запуска
- Задана переменная `LD_PRELOAD` (Linux, FreeBSD) или `DYLD_*` (macOS), через которую можно внедрить библиотеку

#### Примечания (Notes)

Они не меняют код завершения:

- Процесс работает от root или с повышенными привилегиями (capabilities, Linux)
- Процесс слушает все интерфейсы
- Необычный рабочий каталог (`/tmp`, `/var/tmp` либо `/` без менеджера служб)
- Использовано более 2 часов процессорного времени, занято более 1 ГБ памяти или процесс работает более 90 дней
- Для его контейнера не настроен healthcheck
- Процесс приостановлен (Windows)

Каждая часть подробно описана в разделе [Как читать отчёт](../docs/reference.md#reading-the-report).

---

### 8.3 Вывод в формате JSON

`--json` предназначен для скриптов и инструментов, и его вывод — это контракт:

- **Стабильно:** имена полей, их смысл и типы. В новых релизах могут появляться поля, поэтому игнорируйте незнакомые.
- **Не входит в контракт:** порядок полей, пробельные символы и формулировки сообщений (`Error`, `Note`, `Notes`, `Description`, предупреждения). Ориентируйтесь на поля и коды завершения, а не на фразы.
- **Пустые значения** могут быть `null`, пустым списком или вовсе отсутствовать. Если числа нет, значит, witr не смог его прочитать или система его не сообщает; 0 — это настоящий 0.
- **Несовместимые изменения** выходят только в релизе, в примечаниях к которому они явно указаны.

| Команда | Вывод |
|---------|--------|
| `witr <target> --json` | Полный отчёт: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` и остальное. Переменные окружения не включаются: используйте `--env --json` |
| `--short`, `--tree`, `--warnings` или `--env` вместе с `--json` | Только эта часть отчёта |
| Неудачный поиск | `{Target, Error}`, а также `Matches`, если совпало несколько программ |
| Несколько целей | Список, по одной записи на цель, в заданном порядке |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; с `--summary` вместо `Processes` — `Sources`, а с `--summary --tree` — `Tree` |

Полное описание каждого формата — в разделе [Форматы JSON](../docs/reference.md#json-shapes).

---

## 9. Поддерживаемые платформы

- **Linux:** x86_64, arm64, loong64, 32-битные x86, 32-битные ARM (ARMv6 и новее)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Матрица совместимости функций

#### На всех системах

| Функция | Linux | macOS | Windows | FreeBSD | Примечания |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Поиск по имени, PID, порту, файлу или контейнеру | ✅ | ✅ | ✅ | ✅ | Несколько сразу, в любом сочетании |
| Все процессы сразу (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Предки, завершившиеся родительские процессы | ✅ | ✅ | ✅ | ✅ | |
| Командная строка, время запуска, рабочий каталог | ✅ | ✅ | ✅ | ✅ | |
| Git-репозиторий и ветка | ✅ | ✅ | ✅ | ✅ | |
| Прослушиваемые порты, соединения | ✅ | ✅ | ✅ | ✅ | |
| Опубликованные порты контейнеров | ✅ | ✅ | ✅ | ✅ | Прослеживаются до контейнера, который за ними стоит |
| Менеджер служб | ✅ | ✅ | ✅ | ✅ | systemd, launchd, службы Windows, rc.d; с unit-файлом, plist, ключом реестра или rc-скриптом |
| Менеджеры процессов | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM и другие |
| Контейнеры | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl и Kubernetes (crictl) — через их собственные команды; Colima на Linux и macOS; Incus, LXC и LXD на Linux; jails на FreeBSD; `container` от Apple на macOS |
| SSH-сессии | ✅ | ✅ | ✅ | ✅ | |
| CPU, память, состояние | ✅ | ✅ | ✅ | ✅ | |
| Как ограничен процесс | ✅ | ✅ | ✅ | ✅ | AppArmor или SELinux; App Sandbox, hardened runtime; уровень целостности; Capsicum, метка MAC |
| Предупреждения и примечания, вывод в формате JSON | ✅ | ✅ | ✅ | ✅ | |
| Вкладки Processes, Ports и Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Зависит от системы

| Функция | Linux | macOS | Windows | FreeBSD | Примечания |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Задания cron | ✅ | ✅ | ❌ | ✅ | |
| Расписания | ✅ | ✅ | ❌ | ❌ | Таймеры systemd, интервалы и календарь launchd |
| Настройка перезапуска | ✅ | ✅ | ✅ | ❌ | `Restart=` в systemd, KeepAlive в launchd, действия восстановления в Windows. Политика перезапуска контейнера — везде |
| Число перезапусков | ✅ | ⚠️ | ⚠️ | ⚠️ | Службы systemd на Linux, контейнеры — везде. На FreeBSD — только контейнеры Podman пользователя root, найденные через `--container` |
| Расположение логов | ✅ | ✅ | ⚠️ | ✅ | Windows: «Просмотр событий» (Event Viewer) для служб, но не файлы, в которые пишет процесс |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Имя сессии tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Переменные окружения | ✅ | ⚠️ | ⚠️ | ✅ | macOS скрывает переменные собственных программ, Windows — переменные защищённых процессов |
| Повышенные привилегии (capabilities) | ✅ | ❌ | ❌ | ❌ | |
| Открытые файлы (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: количество и первые десять. Windows и FreeBSD: только количество |
| Блокировки файлов, вкладка Locks | ✅ | ✅ | ❌ | ✅ | macOS: для некоторых папок нужен полный доступ к диску (Full Disk Access). FreeBSD: 13.2 и новее |
| Действия с процессами (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate действует так же, как Kill, а hang up и interrupt нет |

✅ Полная поддержка | ⚠️ Частичная поддержка | ❌ Недоступно

### 9.2 О правах доступа

witr работает и без прав root, но система может скрывать от него процессы других пользователей. Если это влияет на ответ, witr сообщает об этом (часто с кодом `3`), а запуск через `sudo` или, на Windows, из терминала, открытого **от имени администратора**, показывает остальное:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` при запуске через sudo:** sudo не ищет в папке, где лежит witr (часто это `~/go/bin`). Укажите полный путь: `sudo "$(command -v witr)" [your arguments]`.
- **В контейнере** root обычно тоже не видит процессы других пользователей. Запустите контейнер с `--cap-add SYS_PTRACE`.
- **На macOS** некоторые системные процессы остаются закрытыми даже с sudo. Кроме того, macOS 27 скрывает сокеты других пользователей от копии witr, которую подписали заново, и от witr, запущенного внутри tmux из Homebrew. Тогда witr сообщает об этом, а с sudo они видны.
- **Контейнеры при запуске через sudo:** witr опрашивает и ваш собственный rootless Podman или nerdctl, и тот, что принадлежит root.

> [!WARNING]
> Не разрешайте никому запускать witr через `sudo` без пароля, если не готовы доверить этому человеку root: в интерактивном режиме witr может остановить или приостановить любой процесс.

Что скрывает каждая система и как witr от root запускает вспомогательные программы, описано в разделе [Что видит witr](../docs/reference.md#what-witr-can-see).

---

## 10. Спонсоры

Особая благодарность всем, кто поддержал **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
