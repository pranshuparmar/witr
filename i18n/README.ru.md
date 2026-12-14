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
*Исследуйте симулированную Linux-машину в пошаговом руководстве или в песочнице для свободных экспериментов — ничего не нужно устанавливать.*

<a href="https://pranshuparmar.github.io/witr/?lang=ru"><img width="1232" alt="Интерактивный TUI witr; witr all --listening --summary --tree объясняет каждый прослушивающий процесс и то, что поддерживает его работу; witr --port 5000 --short прослеживает порт до node через PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

Если в системе что-то работает — процесс, служба или что-то, привязанное к порту, — у этого всегда есть причина. Часто она косвенная, неочевидная или распределена по нескольким уровням: супервизорам, контейнерам, службам, оболочкам.

Существующие инструменты (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) показывают состояние и метаданные. Они сообщают, _что_ запущено, но выяснять, _почему_, пользователю приходится самому, вручную сопоставляя вывод разных инструментов.

**witr** делает эту причинно-следственную связь явной. Порты, службы, контейнеры и файлы в итоге сводятся к **PID**, и witr отвечает на вопросы:

1. Что запущено?
2. Как оно запустилось?
3. Что поддерживает его работу?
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
- Определяет архитектуру процессора (`amd64`, `arm64` или `loong64` на Linux)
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


**witr** можно установить из официальных репозиториев Debian и Ubuntu (Ubuntu 26.04+, Debian sid и новее), а также в производных дистрибутивах, таких как Kali Linux, Devuan и Raspbian:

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

Для основных дистрибутивов Linux у **witr** есть нативные пакеты: файлы `.deb`, `.rpm` и `.apk` для amd64, arm64 и loong64 на [странице релизов на GitHub](https://github.com/pranshuparmar/witr/releases/latest). В их именах указана версия, поэтому команды ниже находят последний пакет в файле `SHA256SUMS` из релиза и проверяют по нему скачанный файл:

```bash
FORMAT=deb   # deb, rpm или apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# Чтобы автодополнение работало постоянно, добавьте строку выше в свой $PROFILE
```
</details>

<details>
<summary><strong>Удаление</strong></summary>
<br>

Если вы устанавливали witr через менеджер пакетов (Homebrew, Conda и т. д.), используйте соответствующую команду удаления (например, `brew uninstall witr`).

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

ИИ-агенты для программирования (Claude Code, Codex, Cursor и другие) регулярно сталкиваются с уже занятыми портами, забытыми dev-серверами и непонятными контейнерами и обходят эти проблемы, выстраивая цепочки из `lsof`, `ps`, `netstat` и `docker ps`. witr отвечает на те же вопросы одной командой, а пользоваться им агенту удобно благодаря двум вещам:

- **`--json`** выводит полный отчёт (процесс, цепочку его предков, источник, который его запустил, и все предупреждения), а неудачный поиск — в виде `{Target, Error}`. `witr all --json` делает то же самое сразу для всех процессов или для всех, которые подходят под имя или фильтр. Все форматы описаны в разделе [8.3 Вывод в формате JSON](#83-вывод-в-формате-json).
- **Коды завершения** сообщают, что произошло, без разбора текста (см. [8.1 Коды завершения](#81-коды-завершения)). Код `1` означает, что процесс найден и для него есть предупреждения; это не ошибка.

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

Задания CI часто падают по причинам, которые witr объясняет одной командой: порт уже занят сервисным контейнером или сервером, который остался работать после предыдущего шага; на self-hosted раннере скапливаются процессы; сборка запускает что-то неожиданное.

[setup-witr](https://github.com/pranshuparmar/setup-witr) устанавливает witr на раннеры Linux, macOS и Windows и проверяет его по контрольным суммам релиза, а начиная с 0.4.0 также по его аттестациям сборки. Например, чтобы объяснить, кто занял порт, когда шаг завершился с ошибкой:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не даёт собственному коду завершения witr провалить шаг (см. [8.1 Коды завершения](#81-коды-завершения)).

На self-hosted раннере `witr all` показывает, что задание оставило запущенным и почему каждый процесс всё ещё работает. Эта команда всегда завершается с кодом 0, если смогла отработать, поэтому `|| true` ей не нужен:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

В README setup-witr есть и другие рецепты, например как сохранить снимок всех процессов вместе с результатами задания.

---

## 5. Интерактивный режим (TUI)

Запуск `witr` без аргументов или с `-i` открывает панель в терминале, обновляемую в реальном времени, с вкладками для процессов, портов, контейнеров и блокировок файлов (на Windows вкладки Locks нет). Чтобы сразу открыть её на нужном объекте, добавьте цель: `witr -i -p 1234` выделяет этот PID, `witr -i nginx` фильтрует список процессов, а `-o 5432`, `-c web` или `-f /path` открывают вкладку Ports, Containers или Locks с фильтром по этой цели.

### Основные возможности:
- **Вкладка Processes**: обновляемый в реальном времени список всех процессов с сортировкой и фильтрацией; предки выделенного процесса показаны на боковой панели.
- **Вкладка Ports**: прослушиваемые (или, после нажатия `a`, все) порты; процессы-владельцы показаны на боковой панели. Enter открывает владельца или контейнер, для которого опубликован порт.
- **Вкладка Containers**: запущенные контейнеры из всех сред выполнения, которые находит witr (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, FreeBSD jails, `container` от Apple), в одном списке; для каждого доступен подробный просмотр.
- **Вкладка Locks**: блокировки файлов во всей системе; `a` добавляет все открытые файлы. Примечание сообщает, что не удалось охватить при сканировании, например блокировки других пользователей без sudo.
- **Подробности о процессе**: полное дерево предков, дочерние процессы, переменные окружения, рабочий каталог, сокеты, открытые файлы и многое другое.
- **Действия с процессами**: принудительное завершение (kill), завершение (terminate), приостановка, возобновление или изменение приоритета (renice) — из списка или из подробностей (`a`); в запросе подтверждения сначала указывается, о каком именно процессе идёт речь. witr не трогает ни себя, ни оболочку, `sudo`, tmux или терминал, в которых он запущен.
- **Адаптивная тема**: цвета подстраиваются под светлый или тёмный фон терминала; `NO_COLOR` или `--no-color` отключают их.
- **Автообновление**: каждая вкладка сама обновляется каждые 3 секунды, а под нагрузкой — реже.

### Клавиши

| Где | Клавиши |
|-------|------|
| Везде | `1`–`4` переключают вкладки (`1`–`3` на Windows); `/` — поиск по текущей вкладке (Enter или Esc закрывает поле поиска); `q` или Esc — выход, а Ctrl+C работает всегда |
| Списки | ↑/↓ — перемещение; Enter открывает выделенный процесс, владельца порта или контейнер; Tab, Shift+Tab, ←/→ или `h`/`l` переключают между списком и его боковой панелью (вкладки Processes и Ports); `a` открывает действия (Processes), переключает LISTEN/ALL (Ports) или показ всех открытых файлов (Locks) |
| Сортировка (повторное нажатие меняет порядок) | Processes: `p` — PID, `n` — имя, `u` — пользователь, `c` — CPU, `m` — память, `t` — время запуска · Ports: `p` — порт, `t` — протокол, `n` — адрес, `s` — состояние · Containers: `i` — ID, `n` — имя, `r` — среда выполнения, `g` — образ, `s` — статус · Locks: `p` — PID, `n` — процесс, `t` — тип, `m` — режим, `f` — путь |
| Подробности о процессе | ↑/↓ — прокрутка; ←/→, `h`/`l` или Tab переключают между подробностями и переменными окружения; `a` открывает действия; Esc, `q` или Backspace — назад |
| Действия (после `a`) | `k` — принудительно завершить (kill), `t` — завершить (terminate), `p` — приостановить, `r` — возобновить, `n` — изменить приоритет (renice); затем `y` подтверждает, а `n` или Esc отменяет. Для изменения приоритета вместо этого запрашивается значение nice (от −20 до 19): Enter применяет его, Esc отменяет |

Мышь тоже работает: щелчок по строке выделяет её, двойной щелчок открывает, щелчок по заголовку столбца включает сортировку, а колесо прокручивает список.

---

## 6. Примеры вывода

> 💡 Предпочитаете учиться на практике? Эти примеры взяты с симулированной машины из [интерактивного руководства в браузере](https://pranshuparmar.github.io/witr/?lang=ru), где их можно запустить самостоятельно, ничего не устанавливая.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

Примечание: _в представлении дерева показаны прямые дочерние процессы цели (до 10), а сам целевой процесс выделен._

---

### 6.4 Несколько совпадений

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

Имена сопоставляются как подстроки, поэтому `ssh` находит и все `sshd`. `witr ssh -x` ищет только полное совпадение имени (или целого аргумента), а `witr all ssh` объясняет каждое совпадение (см. [6.9](#69-все-процессы-witr-all)).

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
```

`--file` находит процессы, которые держат файл открытым: файл блокировки, лог, именованный канал или сервер за Unix-сокетом (сам сервер и принятые им соединения, но не его клиентов).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

Флаги целей можно повторять и сочетать, результаты выводятся в том порядке, в котором вы их указали, и любой режим вывода работает с несколькими целями. Если цель обработать не удалось, её ошибка показывается в отдельном разделе.

---

### 6.8 Предупреждения, подробный вывод и JSON

Предупреждения завершают стандартный отчёт (см. 6.6). `--warnings` показывает только их:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Все форматы JSON описаны в разделе [8.3 Вывод в формате JSON](#83-вывод-в-формате-json).
</details>

---

### 6.9 Все процессы (`witr all`)

`witr all` объясняет все работающие процессы по состоянию на один момент и даёт по каждому тот же ответ, что witr даёт для одного процесса. Имена и фильтры сужают выборку до подходящих процессов, и с этой командой работает любой режим вывода. `--summary` показывает всю машину целиком, с группировкой по тому, что поддерживает работу каждого процесса:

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

`--summary --tree` рисует все процессы одним деревом и подписывает, что запустило процесс, в тех местах, где это меняется:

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

Без `--summary` для каждого процесса под разделителем выводится результат основной команды, как при нескольких целях: полный отчёт или `--short` (по одной строке на процесс), `--tree`, `--warnings` (только процессы с предупреждениями) или `--env`. Несколько примеров:

```bash
witr all nginx                      # все процессы nginx, тогда как witr nginx попросил бы выбрать один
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

Позиционные аргументы — это имена процессов, которые сопоставляются как подстроки. Сначала процесс ищется по собственному имени, а по командной строке (имени скрипта, аргументу) — только если ни у одного процесса нет такого имени. `--exact` требует совпадения с целым именем, целым аргументом или сегментом пути (`app.py` в `/srv/app.py`).

`--pid`, `--port` и `--container` также принимают списки через запятую (`--pid 1234,5678`); `--file` принимает по одному пути на флаг, поскольку путь может содержать запятую.

`--container` сопоставляется с именем контейнера, образом, командой, проектом или сервисом Compose либо с его ID (или префиксом ID не короче 4 символов). Если подходят только остановленные контейнеры, witr называет их (код `2`). На ответ каждой среде выполнения даётся 10 секунд; если какая-то из них не ответила и больше ничего не подошло, witr сообщает, что не может сказать наверняка (код `5`), а не утверждает, что контейнера нет.

Без цели witr открывает TUI. Если терминала нет (скрипт, конвейер, CI) или задан режим вывода, например `--json`, но не указана цель, witr вместо этого завершается с кодом `4` и просит указать цель; `-i` вместе с режимом вывода тоже даёт код `4`.

Цвет используется, только когда вывод идёт в терминал. `--no-color` или переменная окружения `NO_COLOR` с любым значением отключают его, в том числе в TUI.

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

- Позиционные аргументы — это имена процессов; они сопоставляются так же, как в основной команде.
- Повторённый фильтр совпадает с любым из своих значений (`--user root --user www-data`); разные фильтры должны выполняться все сразу. Пустое значение (`--pid "$PID"` при незаданной переменной `PID`) — это ошибка (код `4`), а не фильтр, который молча подходит подо всё.
- Имена, `--pid`, `--port`, `--file` и `--container` отбирают процессы заранее, поэтому `witr all nginx` требует примерно столько же ресурсов, сколько `witr nginx`.
- `--container` берёт все процессы контейнера. Для этого они должны работать на этом хосте (Linux, FreeBSD jails); для контейнера в виртуальной машине (Docker Desktop, macOS, Windows) используйте `witr --container <name>`.
- `--port` находит то же, что и `witr --port`, включая контейнер за опубликованным портом.
- `--warnings` всегда оставляет только процессы с предупреждениями, в любом представлении; `--summary --tree` рисует одно дерево.
- Сам witr и потоки ядра не выводятся. Процессы, которые не удалось прочитать, перечисляются в конце (`Not read`), а `Note` сообщает, если фильтр мог пропустить процессы из-за нехватки прав, или называет несуществующего пользователя из `--user` либо незапущенный процесс из `--parent`.

---

## 8. Особенности вывода

### 8.1 Коды завершения

witr возвращает осмысленные коды завершения для использования в скриптах, CI-пайплайнах и мониторинге:

| Код | Значение |
|------|---------|
| 0 | Всё чисто: процесс найден, предупреждений нет |
| 1 | Предупреждения: процесс найден, но есть одно или несколько предупреждений |
| 2 | Не найдено: нет подходящего процесса, службы или контейнера |
| 3 | Доступ запрещён: недостаточно прав (повторите с sudo; см. [9.2](#92-о-правах-доступа)) |
| 4 | Неверный ввод: некорректные аргументы или неоднозначное совпадение |
| 5 | Внутренняя ошибка: произошёл непредвиденный сбой или среда выполнения контейнеров не ответила вовремя |
| 6 | Причина неизвестна: процесс найден, но проследить, что его запустило, нельзя (почему — сказано в его предупреждениях). Не используется на Windows, где это обычное дело |

При нескольких целях итоговым становится самый серьёзный результат. «Причина неизвестна» стоит выше предупреждений, но ниже любой ошибки (от 2 до 5).

`witr all` завершается с кодом `0`, если отработал, поскольку почти на любой машине есть процесс с предупреждениями. Код `2` — если его имена, `--pid`, `--port`, `--file` или `--container` не совпали ни с одним процессом (`3` — если процесс может быть от вас скрыт), `4` — при неверном вводе, `5` (или `3`) — если не удаётся прочитать список процессов. С `--json` в stdout всегда выводится документ-снимок, а причина указывается в `Errors`.

#### Пример использования:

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

### 8.2 Разделы стандартного отчёта

#### Цель (Target)

То, о чём спросил пользователь.

#### Процесс (Process)

Исполняемый файл, PID, пользователь, команда, время запуска и число перезапусков (по данным systemd или среды выполнения контейнеров, с политикой перезапуска контейнера), а для процесса в контейнере — его контейнер, образ, опубликованные порты и проект Compose. На Windows рядом с пользователем указывается уровень целостности, если он отличается от обычного Medium (`(elevated)` для администратора); на Linux строка `Security` показывает профиль AppArmor или контекст SELinux для процесса с ограничениями.

Время указывается в локальном часовом поясе; другой можно выбрать через `TZ` (`Europe/Berlin` или POSIX-правило, например `UTC+3`), кроме Windows.

#### Почему процесс существует (Why It Exists)

Причинно-следственная цепочка предков, показывающая, как появился процесс.
В этом основная ценность witr.

Если процесс, который его запустил, уже завершился, цепочка отмечает разрыв как `? (original parent exited)`, а не приписывает запуск тому, кто его усыновил.

#### Источник (Source)

Основная система, которая отвечает за запуск процесса или надзор за ним (по возможности).

Примеры:

- Юнит systemd с информацией о расписании для служб, запускаемых по таймеру (Linux)
- Служба launchd с подробностями о расписании/триггере (macOS)
- SSH-сессия (с удалённым IP и терминалом)
- Контейнер docker
- Менеджер процессов (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- Задание cron
- Интерактивная оболочка (распознаёт сессии tmux/screen)
- Песочница Snap/Flatpak (Linux)

Задание cron или программа, работу которой поддерживает менеджер процессов, приписывается cron или этому менеджеру; в описании указано, что запускает сам менеджер (например, `which systemd runs as cron.service`).

Строка **Logs** подсказывает, где читать логи источника: `journalctl` для systemd, команда `logs` среды выполнения для контейнера, файлы вывода задания launchd или единый журнал (unified log), «Просмотр событий» (Event Viewer) для служб Windows, `/var/log/messages` для rc.d, журнал cron, `pm2 logs <app>` или `supervisorctl tail <program>`.

Выбирается только **один основной источник**. Если исходный родитель завершился и ничто в самом процессе (его контейнер, юнит службы, сессия или задание launchd) его не объясняет, источником становится `unknown`, а не догадка; если источник — init, он остаётся `init` с пометкой, что init только усыновил процесс.

#### Контекст (по возможности)

- Рабочий каталог
- Имя Git-репозитория и ветка
- Сокеты: сначала слушающие, у каждого — число принятых соединений, затем остальные; соединение показывается как `local → remote`
- Привязка к публичному или приватному адресу

#### Предупреждения (Warnings)

Замечания, которые не мешают работе:

- Процесс — зомби (defunct) или остановлен (состояние T; на Windows — приостановлен)
- Процесс сильно нагружает CPU (суммарно более 2 часов процессорного времени) или потребляет много памяти (>1GB RSS)
- Процесс слушает публичный интерфейс (0.0.0.0 или ::)
- Процесс работает от root
- Опасные capabilities Linux у процесса, работающего не от root (CAP_SYS_ADMIN, CAP_SYS_PTRACE и т. д.)
- Служба или контейнер перезапускались более 5 раз
- Не обнаружено известного супервизора или менеджера служб
- Исходный родительский процесс завершился, поэтому проследить, что запустило процесс, невозможно (показывается вместо предыдущего предупреждения)
- Процесс работает более 90 дней
- Процесс запущен из подозрительного рабочего каталога (`/tmp` или `/var/tmp`, либо `/` для процесса, запущенного не менеджером служб)
- Процесс выполняет исполняемый файл из временного каталога (`/tmp`, `/var/tmp` или `/dev/shm`)
- Для контейнера не настроен healthcheck
- Имя службы не совпадает с именем процесса (кроме служб Windows, имена которых не являются именами программ)
- Процесс запущен из удалённого бинарного файла
- Признаки внедрения библиотек (`LD_PRELOAD` на Linux и FreeBSD, `DYLD_*` на macOS)

---

### 8.3 Вывод в формате JSON

`--json` предназначен для скриптов и инструментов, и его вывод — это контракт:

- **Стабильно:** имена полей, их смысл и типы. В новых релизах могут появляться поля, поэтому игнорируйте незнакомые.
- **Не входит в контракт:** порядок полей, пробельные символы и формулировки текста для людей (`Error`, `Note`, `Description` и тексты предупреждений). Ориентируйтесь на поля и коды завершения, а не на фразы.
- **Пустые значения** могут быть `null`, пустым списком или вовсе отсутствовать.
- **Несовместимые изменения** (переименование, удаление или смена типа поля) выходят только в релизе, в примечаниях к которому они явно указаны. Тест фиксирует каждое поле каждой структуры, поэтому случайное переименование ломает сборку.

| Команда | Вывод |
|---------|--------|
| `witr <target> --json` | Полный отчёт: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` и остальное. Переменные окружения не включаются: используйте `--env --json` |
| `--short --json` | Список `{PID, Command}` от вершины цепочки до процесса, с `PPID` и `ParentExited` там, где запустивший процесс завершился; в записи самого процесса также указан `Target`, на который она отвечает |
| `--tree --json` | `{Target, Ancestry, Children}`, где каждое поле — список таких же записей |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Контейнер, процессы которого не видны | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; здесь `Target` — текстовая метка (`container <name>` или `port <n>`), а не `{Type, Value}` |
| Неудачный поиск | `{Target, Error}`, а также `Matches`, если цель неоднозначна |
| Несколько целей | Список из перечисленного выше, по одной записи на цель, в заданном порядке |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` содержит по одной записи на процесс в порядке PID, в формате используемого режима (для `--short`, `--tree`, `--warnings` и `--env` — без `Target`; в полном отчёте `Target` — это PID). `Total` учитывает все процессы до фильтрации; `Errors` перечисляет процессы, которые не удалось прочитать (`{PID, Command, Error}`), цели, по которым ничего не найдено (`{Target, Error}`), или причину, по которой запуск не удался; `Notes` сообщает, что результаты могут упускать из-за нехватки прав |
| `witr all --summary --json` | То же, но вместо `Processes` — `Sources`: по одному `{Type, Name, Count, PIDs, WarningPIDs, Commands}` на источник |
| `witr all --summary --tree --json` | То же, но вместо `Processes` — `Tree`: вложенные `{PID, Command, Source, Warnings, Children}`, с `PPID` и `ParentExited` там, где родитель завершился, и `Context` у предков, которые показаны только для связи между подошедшими процессами |

---

## 9. Поддерживаемые платформы

- **Linux** (x86_64, arm64, loong64) — полная поддержка всех функций (`/proc`).
- **macOS** (x86_64, arm64) — использует `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) — нативные API Win32 (ToolHelp32, PSAPI, Service Control Manager). Без зависимости от PowerShell или WMI.
- **FreeBSD** (x86_64, arm64) — читает таблицы процессов ядра (`kern.proc.*`, `kern.lockf`) и использует `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Матрица совместимости функций

| Функция | Linux | macOS | Windows | FreeBSD | Примечания |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Выбор процесса** |
| По имени | ✅ | ✅ | ✅ | ✅ | |
| По PID | ✅ | ✅ | ✅ | ✅ | |
| По порту | ✅ | ✅ | ✅ | ✅ | |
| По файлу | ✅ | ✅ | ✅ | ✅ | |
| По контейнеру | ✅ | ✅ | ✅ | ✅ | Нужен CLI среды выполнения в PATH. |
| Несколько/смешанные цели | ✅ | ✅ | ✅ | ✅ | |
| Точное совпадение | ✅ | ✅ | ✅ | ✅ | |
| Полная командная строка | ✅ | ✅ | ✅ | ✅ | |
| Время запуска процесса | ✅ | ✅ | ✅ | ✅ | |
| Рабочий каталог | ✅ | ✅ | ✅ | ✅ | |
| Переменные окружения | ✅ | ⚠️ | ⚠️ | ✅ | macOS скрывает переменные собственных программ (`/bin/zsh`); Windows скрывает переменные защищённых процессов даже от администраторов. |
| **Сеть** |
| Прослушиваемые порты | ✅ | ✅ | ✅ | ✅ | |
| Соединения (удалённая сторона) | ✅ | ✅ | ✅ | ✅ | |
| Адреса привязки | ✅ | ✅ | ✅ | ✅ | |
| Определение PID по порту | ✅ | ✅ | ✅ | ✅ | |
| Порт → контейнер (запасной вариант) | ✅ | ✅ | ✅ | ✅ | Порт, который занят PID 1 (активация через сокет), механизмом проброса портов контейнера (`docker-proxy`, Docker Desktop, Podman, RootlessKit) или не занят ни одним процессом, прослеживается до стоящей за ним службы или контейнера. |
| **Обнаружение служб** |
| Менеджер служб | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: службы, FreeBSD: rc.d |
| Описание службы | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: заголовок `rc` |
| Источник конфигурации | ✅ | ✅ | ✅ | ✅ | Linux: unit-файл, macOS: plist, Windows: ключ реестра, FreeBSD: rc-скрипт |
| Расположение логов | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: файлы вывода launchd или единый журнал, Windows: «Просмотр событий», FreeBSD: `/var/log/messages`; контейнеры и PM2 — везде. |
| Супервизор | ✅ | ✅ | ✅ | ✅ | |
| Контейнеры | ✅ | ✅ | ✅ | ✅ | Docker (с Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima на macOS и Linux; Incus, LXC и LXD на Linux; jails на FreeBSD; `container` от Apple на macOS. |
| Обнаружение SSH-сессий | ✅ | ✅ | ✅ | ✅ | Определяет удалённый IP и терминал. |
| Обнаружение tmux/screen | ✅ | ✅ | ❌ | ✅ | Показывает имя сессии в источнике. |
| Обнаружение расписания | ✅ | ✅ | ❌ | ❌ | Linux: таймеры systemd, macOS: интервалы/календарь launchd. |
| Число перезапусков | ✅ | ⚠️ | ⚠️ | ⚠️ | Службы systemd на Linux; контейнеры везде, где работают Docker, Podman, nerdctl или Kubernetes. На FreeBSD — только контейнеры Podman пользователя root, найденные через `--container`. |
| Обнаружение завершившегося родителя | ✅ | ✅ | ⚠️ | ✅ | Windows отмечает разрыв, но не выдаёт предупреждение, так как программы запуска там обычно завершаются. |
| Обнаружение Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Состояние и диагностика** |
| Определение загрузки CPU | ✅ | ✅ | ✅ | ✅ | |
| Определение использования памяти | ✅ | ✅ | ✅ | ✅ | |
| Определение состояния работоспособности | ✅ | ✅ | ✅ | ✅ | |
| Открытые файлы / дескрипторы | ✅ | ⚠️ | ⚠️ | ✅ | macOS и Windows: только количество. |
| Блокировки файлов | ✅ | ✅ | ❌ | ✅ | macOS: без полного доступа к диску (Full Disk Access) не проверяются файлы в защищённых папках («Рабочий стол», «Документы», «Загрузки», iCloud), на других томах и в сетевых файловых системах; их количество указывается в примечании. FreeBSD: 13.2 и новее. |
| Обнаружение удалённого бинарного файла | ✅ | ✅ | ✅ | ✅ | Предупреждает, если исполняемый файл отсутствует. |
| Предупреждения о capabilities | ✅ | ❌ | ❌ | ❌ | Предупреждает об опасных capabilities у процессов, работающих не от root. |
| Контекст безопасности | ✅ | ❌ | ✅ | ❌ | Linux: профиль AppArmor или контекст SELinux; Windows: уровень целостности (elevated, system, low). |
| **Контекст** |
| Определение Git-репозитория/ветки | ✅ | ✅ | ✅ | ✅ | |
| **Интерактивный режим (TUI)** |
| Вкладка Processes | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Ports | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Containers | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Locks | ✅ | ✅ | ❌ | ✅ | Переключатель (`a`) показывает все открытые файлы. |
| Подробности о процессе | ✅ | ✅ | ✅ | ✅ | |
| Действия с процессами | ✅ | ✅ | ✅ | ✅ | Windows: Terminate равносильно Kill; Renice задаёт класс приоритета. |

**Обозначения:** ✅ Полная поддержка | ⚠️ Частичная/ограниченная поддержка | ❌ Недоступно

---

### 9.2 О правах доступа

#### Linux/FreeBSD

witr обращается к системным каталогам, для доступа к которым могут потребоваться повышенные права.

Если вы не видите ожидаемой информации, попробуйте запустить witr через sudo:

```bash
sudo witr [your arguments]
```

На Linux без прав root для порта, занятого процессом другого пользователя, показывается, какому пользователю он принадлежит, но не сам процесс; а если ни один видимый вам процесс не держит файл, который вам не принадлежит, witr сообщает, что его может держать процесс другого пользователя (код `3`). FreeBSD показывает сокеты всех пользователей и без прав root, если только `security.bsd.see_other_uids` или `see_other_gids` не равны 0 или `see_jail_proc` не равен 0 при запущенном jail: тогда witr сообщает, какие сокеты он не видит, и завершается с кодом `2` (проверить можно через sudo). С правами root порт, который не занят ни одним процессом, считается ненайденным (код `2`): в WSL это обычно процесс в другом дистрибутиве, поскольку у всех дистрибутивов общая сеть. Rootless-контейнеры Podman и nerdctl принадлежат пользователю, который их запускает: под `sudo` witr опрашивает среду выполнения этого пользователя наряду со средой root, а под root без `sudo` — среды выполнения всех пользователей, у которых запущены rootless-контейнеры. На FreeBSD, где у Podman нет rootless-режима, witr запускает Podman только от root.

В контейнере root обычно работает без `CAP_SYS_PTRACE`, поэтому Linux скрывает от него подробности о процессах других пользователей, как и от любого другого пользователя; тогда witr вместо sudo называет эту capability (код `3`). Запустите контейнер с `--cap-add SYS_PTRACE`, чтобы witr видел все процессы.

#### macOS

Для некоторых операций могут потребоваться повышенные права:

```bash
sudo witr [your arguments]
```

Примечание: из-за защиты целостности системы macOS (System Integrity Protection, SIP) некоторые сведения о системных процессах могут быть недоступны даже с sudo.

Без root witr сам читает таблицы сокетов macOS, поэтому видит слушающие сокеты всех пользователей. macOS 27 скрывает их от копии witr, подписанной только ad-hoc или самоподписанным сертификатом (копия из `go install` или `go build` либо переподписанная копия), от копии, запущенной из-под программы с ad-hoc-подписью (например, tmux, собранного через Homebrew), и от сборки для Intel под Rosetta (используйте сборку для arm64); тогда witr сообщает, что сокеты других пользователей скрыты (код `3`). Кроме того, macOS скрывает окружение собственных программ (например, `/bin/zsh`), и `--env` об этом сообщает.

#### Запуск witr от root (Linux, macOS, FreeBSD)

Под root witr запускает вспомогательные программы, такие как `docker`, `crictl` или `tmux`, от root только из каталогов, которые может изменять только root, и пропускает их копии в каталоге Homebrew или в вашем домашнем каталоге. Если такой копии нет, он запускает их от имени пользователя, который выполнил `sudo` (а без `sudo` не запускает вовсе). На Mac это означает, что под `sudo` `docker` из Docker Desktop запускается от вашего имени, а значит, видит именно ваши контейнеры.

Не разрешайте никому запускать witr через `sudo` без пароля, если не готовы доверить этому человеку root: в интерактивном режиме witr может остановить или приостановить любой процесс.

#### Windows

Чтобы видеть подробности о процессах других пользователей и о системных службах, запустите терминал **от имени администратора**.

```powershell
# Выполните в PowerShell от имени администратора
.\witr.exe [your arguments]
```

Windows не сообщает, подключён ли UDP-сокет, поэтому UDP-сокет на порту 49152 и выше (диапазон, который Windows выделяет клиентам) не считается прослушивающим (нет предупреждения о публичном интерфейсе, нет совпадения с `witr all --listening`).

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
