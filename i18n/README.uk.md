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
*Дослідіть змодельовану Linux-машину в покроковому посібнику або в пісочниці для вільних експериментів, без жодного встановлення.*

<a href="https://pranshuparmar.github.io/witr/?lang=uk"><img width="1232" alt="Інтерактивний TUI witr; witr all --listening --summary --tree пояснює кожен процес, що прослуховує порт, і те, що підтримує його роботу; witr --port 5000 --short простежує порт до node через PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

Коли в системі щось працює — процес, служба чи щось прив'язане до порту, — на це завжди є причина. Часто вона непряма, неочевидна або розподілена між кількома рівнями: супервізорами, контейнерами, службами чи оболонками.

Наявні інструменти (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) відображають стан і метадані. Вони показують, _що_ працює, але _чому_ — користувачеві доводиться з'ясовувати самому, вручну зіставляючи вивід різних інструментів.

**witr** робить цей причинно-наслідковий зв'язок явним. Порти, служби, контейнери й файли зводяться до **PID**, а witr відповідає на питання:

1. Що запущено?
2. Як воно запустилося?
3. Що підтримує його роботу?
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
- Визначає архітектуру процесора (`amd64`, `arm64` або `loong64` на Linux)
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


**witr** можна встановити з офіційних репозиторіїв Debian і Ubuntu (Ubuntu 26.04+, Debian sid і новіші), а також у похідних дистрибутивах, як-от Kali Linux, Devuan і Raspbian:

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

**witr** надає нативні пакети для основних дистрибутивів Linux: файли `.deb`, `.rpm` і `.apk` для amd64, arm64 і loong64 на [сторінці релізів на GitHub](https://github.com/pranshuparmar/witr/releases/latest). Їхні назви містять версію, тому команди нижче знаходять останній пакет у файлі `SHA256SUMS` із релізу й перевіряють за ним завантажений файл:

```bash
FORMAT=deb   # deb, rpm або apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# Щоб це діяло постійно, додайте рядок вище до свого $PROFILE
```
</details>

<details>
<summary><strong>Видалення</strong></summary>
<br>

Якщо ви встановили witr через менеджер пакетів (Homebrew, Conda тощо), скористайтеся відповідною командою видалення (наприклад, `brew uninstall witr`).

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

ШІ-агенти для програмування (Claude Code, Codex, Cursor та інші) раз у раз натрапляють на вже зайняті порти, забуті dev-сервери й незрозумілі контейнери і обходять ці проблеми, вибудовуючи ланцюжки з `lsof`, `ps`, `netstat` і `docker ps`. witr відповідає на ті самі питання однією командою, а дві речі роблять його зручним для агентів:

- **`--json`** виводить повний звіт (процес, ланцюжок його предків, джерело, що його запустило, і всі попередження), а невдалий пошук — як `{Target, Error}`. `witr all --json` робить те саме для всіх процесів одразу або для всіх, що відповідають імені чи фільтру. Усі структури описано в розділі [8.3 Вивід JSON](#83-вивід-json).
- **Коди завершення** повідомляють, що сталося, без розбору тексту (див. [8.1 Коди завершення](#81-коди-завершення)). Код `1` означає, що процес знайдено і для нього є попередження; це не помилка.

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

CI-завдання часто падають із причин, які witr пояснює однією командою: порт уже зайнятий сервісним контейнером або сервером, який лишився працювати після попереднього кроку, на власному (self-hosted) ранері накопичуються процеси або збірка запускає щось неочікуване.

[setup-witr](https://github.com/pranshuparmar/setup-witr) встановлює witr на ранери Linux, macOS і Windows, перевіряючи його за контрольними сумами релізу, а починаючи з 0.4.0 також за його атестаціями збірки. Наприклад, щоб пояснити, чим зайнятий порт, коли крок завершився з помилкою:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не дає власному коду завершення witr позначити крок як невдалий (див. [8.1 Коди завершення](#81-коди-завершення)).

На власному ранері `witr all` показує, що лишилося працювати після завдання і чому кожен процес досі там. Ця команда завжди завершується з кодом 0, якщо відпрацювала, тож `|| true` їй не потрібен:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

У README setup-witr є більше рецептів, наприклад як зберегти знімок усіх процесів разом із результатами завдання.

---

## 5. Інтерактивний режим (TUI)

Запуск `witr` без аргументів або з `-i` відкриває в терміналі панель, що оновлюється наживо, із вкладками для процесів, портів, контейнерів і блокувань файлів (на Windows вкладки Locks немає). Додайте ціль, щоб одразу перейти до неї: `witr -i -p 1234` виділяє цей PID, `witr -i nginx` фільтрує список процесів, а `-o 5432`, `-c web` або `-f /path` відкривають вкладку Ports, Containers або Locks із відповідним фільтром.

### Основні можливості:
- **Вкладка Processes**: список усіх процесів, що оновлюється наживо, із сортуванням і фільтрацією; ланцюжок предків виділеного процесу показано на бічній панелі.
- **Вкладка Ports**: порти, що прослуховуються (або, після `a`, усі), з процесами-власниками на бічній панелі. Enter відкриває власника або контейнер, для якого опубліковано порт.
- **Вкладка Containers**: запущені контейнери з усіх середовищ виконання, які знаходить witr (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, FreeBSD jails, `container` від Apple), в одному списку, кожен із докладним переглядом.
- **Вкладка Locks**: блокування файлів у всій системі; `a` додає всі відкриті файли. Примітка повідомляє, чого сканування не змогло охопити, наприклад блокувань інших користувачів без sudo.
- **Подробиці процесу**: повне дерево предків, дочірні процеси, змінні середовища, робочий каталог, сокети, відкриті файли тощо.
- **Дії з процесами**: примусове завершення (kill), завершення (terminate), призупинення (pause), відновлення (resume) або зміна пріоритету (renice) зі списку чи з подробиць (`a`); у запиті на підтвердження спершу точно названо процес. witr не виконує дій ні над собою, ні над оболонкою, `sudo`, tmux чи терміналом, у яких він працює.
- **Адаптивна тема**: кольори підлаштовуються під світлий або темний фон термінала; `NO_COLOR` чи `--no-color` вимикає їх.
- **Автооновлення**: кожна вкладка оновлюється сама кожні 3 секунди, а під навантаженням — рідше.

### Клавіші

| Де | Клавіші |
|-------|------|
| Скрізь | `1`–`4` перемикають вкладки (`1`–`3` на Windows); `/` — пошук у поточній вкладці (Enter або Esc закриває поле пошуку); `q` або Esc — вихід, а Ctrl+C виходить завжди |
| Списки | ↑/↓ — переміщення; Enter відкриває виділений процес, власника порту або контейнер; Tab, Shift+Tab, ←/→ або `h`/`l` перемикають між списком і бічною панеллю (вкладки Processes і Ports); `a` відкриває дії (Processes), перемикає LISTEN/ALL (Ports) або показ усіх відкритих файлів (Locks) |
| Сортування (повторне натискання змінює порядок) | Processes: `p` PID, `n` ім'я, `u` користувач, `c` CPU, `m` пам'ять, `t` час запуску · Ports: `p` порт, `t` протокол, `n` адреса, `s` стан · Containers: `i` ID, `n` ім'я, `r` середовище виконання, `g` образ, `s` статус · Locks: `p` PID, `n` процес, `t` тип, `m` режим, `f` шлях |
| Подробиці процесу | ↑/↓ — прокручування; ←/→, `h`/`l` або Tab перемикають між подробицями та змінними середовища; `a` відкриває дії; Esc, `q` або Backspace — повернення назад |
| Дії (після `a`) | `k` kill, `t` terminate, `p` pause, `r` resume, `n` renice; потім `y` підтверджує, а `n` або Esc скасовує. Для renice натомість треба ввести значення nice (від −20 до 19): Enter застосовує його, Esc скасовує |

Працює й миша: клацніть рядок, щоб виділити його, двічі клацніть, щоб відкрити, клацніть заголовок стовпця, щоб відсортувати, і прокручуйте коліщатком.

---

## 6. Приклади виводу

> 💡 Любите вчитися на практиці? Ці приклади взято зі змодельованої машини в [інтерактивному посібнику в браузері](https://pranshuparmar.github.io/witr/?lang=uk), де їх можна запустити самостійно, без жодного встановлення.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

Примітка: _дерево містить безпосередні дочірні процеси цілі (до 10) і виділяє цільовий процес._

---

### 6.4 Кілька збігів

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

Імена зіставляються як підрядки, тож `ssh` знаходить і всі `sshd`. `witr ssh -x` шукає лише за повним іменем (або цілим аргументом), а `witr all ssh` пояснює кожен збіг (див. [6.9](#69-усі-процеси-witr-all)).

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
```

`--file` знаходить процеси, які тримають файл відкритим: файл блокування, журнал, іменований канал або сервер за Unix-сокетом (сервер і прийняті ним з'єднання, але не його клієнтів).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

Прапорці цілей можна повторювати й поєднувати, результати йдуть у тому порядку, в якому ви їх ввели, і всі режими виводу працюють із кількома цілями. Якщо ціль не вдалося обробити, помилку показано в її власному розділі.

---

### 6.8 Попередження, докладний вивід і JSON

Попередження завершують стандартний звіт (див. 6.6). `--warnings` показує лише їх:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Усі структури JSON описано в розділі [8.3 Вивід JSON](#83-вивід-json).
</details>

---

### 6.9 Усі процеси (`witr all`)

`witr all` пояснює всі запущені процеси станом на один момент і дає для кожного ту саму відповідь, що й witr для одного процесу. Імена та фільтри звужують вибірку до відповідних процесів, і з цією командою працюють усі режими виводу. `--summary` показує всю машину одним поглядом, згрупувавши процеси за тим, що підтримує їхню роботу:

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

`--summary --tree` малює всі процеси одним деревом і там, де джерело змінюється, підписує, що запустило процес:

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

Без `--summary` кожен процес отримує під роздільником той самий вивід, що й в основній команді, як у випадку з кількома цілями: повний звіт або `--short` (по одному рядку), `--tree`, `--warnings` (лише процеси з попередженнями) чи `--env`. Кілька прикладів:

```bash
witr all nginx                      # усі процеси nginx, тоді як witr nginx попросив би вибрати один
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

Позиційні аргументи — це імена процесів, які зіставляються як підрядки. Спершу процес шукається за власним ім'ям, а за командним рядком (ім'ям скрипта, аргументом) — лише якщо жоден процес не має такого імені. `--exact` шукає за повним іменем або цілим аргументом чи сегментом шляху (`app.py` у `/srv/app.py`).

`--pid`, `--port` і `--container` також приймають списки через кому (`--pid 1234,5678`); `--file` приймає один шлях на прапорець, бо шлях може містити кому.

`--container` зіставляє ім'я контейнера, образ, команду, проєкт чи сервіс Compose або ID контейнера (чи його префікс щонайменше з 4 символів). Якщо збігаються лише зупинені контейнери, witr називає їх (код завершення `2`). Кожне середовище виконання має 10 секунд на відповідь; якщо якесь не відповіло, а інших збігів немає, witr повідомляє, що не може визначити, чи є такий контейнер (код `5`), а не що його не існує.

Без цілі witr відкриває TUI. Без термінала (у скрипті, конвеєрі, CI) або з режимом виводу на кшталт `--json`, але без цілі, він натомість завершується з кодом `4` і просить указати ціль; `-i` разом із режимом виводу також дає код `4`.

Кольори використовуються, лише коли вивід іде в термінал. `--no-color` або змінна середовища `NO_COLOR` з будь-яким значенням вимикає їх, зокрема й у TUI.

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

- Позиційні аргументи — імена процесів, які зіставляються так само, як в основній команді.
- Повторений фільтр збігається з будь-яким зі своїх значень (`--user root --user www-data`); різні фільтри мають збігатися всі одночасно. Порожнє значення (`--pid "$PID"`, коли `PID` не задано) — це помилка (код `4`), а не фільтр, що непомітно збігається з усім.
- Імена, `--pid`, `--port`, `--file` і `--container` відбирають процеси заздалегідь, тому `witr all nginx` обходиться приблизно так само, як `witr nginx`.
- `--container` бере всі процеси в контейнері. Для цього вони мають працювати на цьому хості (Linux, FreeBSD jails); для контейнера у віртуальній машині (Docker Desktop, macOS, Windows) використовуйте `witr --container <name>`.
- `--port` знаходить те саме, що й `witr --port`, зокрема контейнер за опублікованим портом.
- `--warnings` завжди звужує вибірку до процесів із попередженнями, хоч би яке було подання; `--summary --tree` малює одне дерево.
- Сам witr і потоки ядра не враховуються. Процеси, які не вдалося прочитати, перелічено наприкінці (`Not read`), а `Note` повідомляє, коли фільтр може пропустити процеси через брак доступу, або вказує, що користувача з `--user` не існує чи процес із `--parent` не запущений.

---

## 8. Особливості виводу

### 8.1 Коди завершення

witr повертає змістовні коди завершення для використання в скриптах, CI-конвеєрах і моніторингу:

| Код | Значення |
|------|---------|
| 0 | Чисто: процес знайдено, попереджень немає |
| 1 | Попередження: процес знайдено, але є одне чи кілька попереджень |
| 2 | Не знайдено: немає відповідного процесу, служби чи контейнера |
| 3 | Доступ заборонено: недостатньо привілеїв (повторіть із sudo; див. [9.2](#92-примітка-щодо-прав-доступу)) |
| 4 | Некоректні вхідні дані: неправильні аргументи або неоднозначний збіг |
| 5 | Внутрішня помилка: стався неочікуваний збій або середовище виконання контейнерів не відповіло вчасно |
| 6 | Причина невідома: процес знайдено, але неможливо простежити, що його запустило (чому — пояснюють його попередження). Не використовується на Windows, де це звичайна ситуація |

Якщо цілей кілька, перемагає найсерйозніший результат. «Причина невідома» важить більше за попередження, але менше за будь-яку помилку (від 2 до 5).

`witr all` завершується з кодом `0` щоразу, коли відпрацював, бо майже на кожній машині є процес із попередженнями. Код `2` означає, що імена, `--pid`, `--port`, `--file` або `--container` не збіглися з жодним процесом (`3` — якщо процес може бути прихований від вас), `4` — некоректні вхідні дані, а `5` (або `3`) — не вдалося прочитати список процесів. З `--json` у stdout завжди виводиться документ знімка, а причина — у полі `Errors`.

#### Приклад використання:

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

### 8.2 Розділи стандартного виводу

#### Ціль

Те, про що запитав користувач.

#### Процес

Виконуваний файл, PID, користувач, команда, час запуску й кількість перезапусків (від systemd або середовища виконання контейнерів, разом із політикою перезапуску контейнера), а для процесу в контейнері — його контейнер, образ, опубліковані порти та проєкт Compose. На Windows поруч із користувачем показано рівень цілісності, якщо він відрізняється від звичайного Medium (`(elevated)` для адміністратора); на Linux рядок `Security` показує профіль AppArmor або контекст SELinux обмеженого процесу.

Час показано в локальному часовому поясі; `TZ` дає змогу вибрати інший (`Europe/Berlin` або правило POSIX, як-от `UTC+3`), крім Windows.

#### Чому він існує

Причинно-наслідковий ланцюжок предків, що показує, як з'явився процес.
У цьому головна цінність witr.

Якщо процес, що його запустив, уже завершився, ланцюжок позначає розрив як `? (original parent exited)`, а не приписує запуск процесу, який його всиновив.

#### Джерело

Основна система, відповідальна за запуск процесу або нагляд за ним (наскільки це вдається визначити).

Приклади:

- юніт systemd з інформацією про розклад для служб, що запускаються таймером (Linux)
- служба launchd з подробицями про розклад або тригер (macOS)
- SSH-сеанс (з віддаленою IP-адресою та терміналом)
- контейнер docker
- менеджер процесів (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- завдання cron
- інтерактивна оболонка (розпізнає сеанси tmux/screen)
- пісочниця Snap/Flatpak (Linux)

Завдання cron або програма, роботу якої підтримує менеджер процесів, приписується cron або цьому менеджерові; в описі сказано, що запускає сам менеджер (наприклад, `which systemd runs as cron.service`).

Рядок **Logs** указує, де читати журнали джерела: `journalctl` для systemd, команда `logs` середовища виконання для контейнера, файли виводу завдання launchd або уніфікований журнал (unified log), Event Viewer для служб Windows, `/var/log/messages` для rc.d, журнал cron, `pm2 logs <app>` або `supervisorctl tail <program>`.

Вибирається лише **одне основне джерело**. Якщо початковий батьківський процес завершився і ніщо в самому процесі (його контейнер, юніт служби, сеанс чи завдання launchd) не пояснює його появи, джерелом буде `unknown`, а не здогадка; якщо джерелом є init, воно лишається `init` із приміткою, що init лише всиновив процес.

#### Контекст (за можливості)

- Робочий каталог
- Назва Git-репозиторію та гілка
- Сокети: спершу ті, що прослуховують, кожен із кількістю прийнятих з'єднань, потім інші; з'єднання показано як `local → remote`
- Прив'язка до публічного чи приватного інтерфейсу

#### Попередження

Неблокувальні зауваження:

- Процес є зомбі (defunct) або зупинений (стан T; на Windows — призупинений)
- Процес інтенсивно використовує CPU (загалом понад 2 години процесорного часу) або пам'ять (>1GB RSS)
- Процес прослуховує публічний інтерфейс (0.0.0.0 або ::)
- Процес працює від імені root
- Небезпечні Linux capabilities у процесу, що працює не від root (CAP_SYS_ADMIN, CAP_SYS_PTRACE тощо)
- Служба або контейнер перезапускалися понад 5 разів
- Не виявлено відомого супервізора чи менеджера служб
- Початковий батьківський процес завершився, тож неможливо простежити, що запустило процес (показується замість попереднього)
- Процес працює понад 90 днів
- Процес працює з підозрілого робочого каталогу (`/tmp` чи `/var/tmp` або `/` для процесу, якого не запускав жоден менеджер служб)
- Процес виконує файл із тимчасового каталогу (`/tmp`, `/var/tmp` або `/dev/shm`)
- Для контейнера не налаштовано healthcheck
- Ім'я служби не збігається з ім'ям процесу (не стосується служб Windows, чиї імена не є іменами програм)
- Процес працює з видаленого бінарного файлу
- Ознаки впровадження бібліотек (`LD_PRELOAD` на Linux і FreeBSD, `DYLD_*` на macOS)

---

### 8.3 Вивід JSON

`--json` призначено для скриптів та інструментів, і його вивід — це контракт:

- **Стабільні:** імена полів, їхнє значення та типи. Нові релізи можуть додавати поля, тож ігноруйте ті, яких не знаєте.
- **Не входять до контракту:** порядок полів, пробіли та формулювання тексту для людей (`Error`, `Note`, `Description` і повідомлення попереджень). Орієнтуйтеся на поля й коди завершення, а не на речення.
- **Порожні значення** можуть бути `null`, порожнім списком або взагалі відсутні.
- **Несумісні зміни** (перейменування, видалення чи зміна типу поля) з'являються лише в релізі, у примітках до якого їх явно зазначено. Тест фіксує кожне поле кожної структури, тож випадкове перейменування ламає збірку.

| Команда | Вивід |
|---------|--------|
| `witr <target> --json` | Повний звіт: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` та інше. Змінні середовища не включено: використовуйте `--env --json` |
| `--short --json` | Список `{PID, Command}` від верхівки ланцюжка до процесу, з `PPID` і `ParentExited` там, де процес, що його запустив, завершився; запис самого процесу також містить `Target`, на який він відповідає |
| `--tree --json` | `{Target, Ancestry, Children}`, кожен — список таких самих записів |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Контейнер, процеси якого не видно | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; тут `Target` — текстова мітка (`container <name>` або `port <n>`), а не `{Type, Value}` |
| Невдалий пошук | `{Target, Error}`, а також `Matches`, якщо ціль неоднозначна |
| Кілька цілей | Список наведених вище структур, по одному запису на ціль, у заданому порядку |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` містить по одному запису на процес у порядку PID, у структурі використаного режиму (записи `--short`, `--tree`, `--warnings` і `--env` — без `Target`; у повному звіті `Target` — це PID). `Total` рахує всі процеси до фільтрації; `Errors` перелічує процеси, які не вдалося прочитати (`{PID, Command, Error}`), цілі, які нічого не знайшли (`{Target, Error}`), або причину, з якої запуск не вдався; `Notes` повідомляє, що результати можуть пропустити через брак доступу |
| `witr all --summary --json` | Те саме, але з `Sources` замість `Processes`: по одному `{Type, Name, Count, PIDs, WarningPIDs, Commands}` на джерело |
| `witr all --summary --tree --json` | Те саме, але з `Tree` замість `Processes`: вкладені `{PID, Command, Source, Warnings, Children}`, з `PPID` і `ParentExited` там, де батьківський процес завершився, і `Context` у предків, показаних лише для того, щоб з'єднати процеси, які збіглися |

---

## 9. Підтримка платформ

- **Linux** (x86_64, arm64, loong64) — повна підтримка всіх функцій (`/proc`).
- **macOS** (x86_64, arm64) — використовує `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) — нативні API Win32 (ToolHelp32, PSAPI, Service Control Manager). Без залежності від PowerShell чи WMI.
- **FreeBSD** (x86_64, arm64) — читає таблиці процесів ядра (`kern.proc.*`, `kern.lockf`) і використовує `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Матриця сумісності функцій

| Функція | Linux | macOS | Windows | FreeBSD | Примітки |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Вибір процесу** |
| За іменем | ✅ | ✅ | ✅ | ✅ | |
| За PID | ✅ | ✅ | ✅ | ✅ | |
| За портом | ✅ | ✅ | ✅ | ✅ | |
| За файлом | ✅ | ✅ | ✅ | ✅ | |
| За контейнером | ✅ | ✅ | ✅ | ✅ | Потрібен CLI середовища виконання в PATH. |
| Кілька цілей / різні типи цілей | ✅ | ✅ | ✅ | ✅ | |
| Точний збіг | ✅ | ✅ | ✅ | ✅ | |
| Повний командний рядок | ✅ | ✅ | ✅ | ✅ | |
| Час запуску процесу | ✅ | ✅ | ✅ | ✅ | |
| Робочий каталог | ✅ | ✅ | ✅ | ✅ | |
| Змінні середовища | ✅ | ⚠️ | ⚠️ | ✅ | macOS приховує змінні власних програм (`/bin/zsh`); Windows приховує змінні захищених процесів навіть від адміністраторів. |
| **Мережа** |
| Порти, що прослуховуються | ✅ | ✅ | ✅ | ✅ | |
| З'єднання (віддалена сторона) | ✅ | ✅ | ✅ | ✅ | |
| Адреси прив'язки | ✅ | ✅ | ✅ | ✅ | |
| Визначення PID за портом (порт → PID) | ✅ | ✅ | ✅ | ✅ | |
| Порт → контейнер (резервний варіант) | ✅ | ✅ | ✅ | ✅ | Порт, який утримує PID 1 (активація через сокет), переадресатор портів контейнерів (`docker-proxy`, Docker Desktop, Podman, RootlessKit) або жоден процес, простежується до служби чи контейнера, що за ним стоїть. |
| **Виявлення служб** |
| Менеджер служб | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| Опис служби | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: заголовок `rc` |
| Джерело конфігурації | ✅ | ✅ | ✅ | ✅ | Linux: unit-файл, macOS: plist, Windows: ключ реєстру, FreeBSD: rc-скрипт |
| Розташування журналів | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: файли виводу launchd або уніфікований журнал, Windows: Event Viewer, FreeBSD: `/var/log/messages`; контейнери та PM2 — скрізь. |
| Супервізор | ✅ | ✅ | ✅ | ✅ | |
| Контейнери | ✅ | ✅ | ✅ | ✅ | Docker (з Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima на macOS і Linux; Incus, LXC і LXD на Linux; jails на FreeBSD; `container` від Apple на macOS. |
| Виявлення SSH-сеансів | ✅ | ✅ | ✅ | ✅ | Визначає віддалену IP-адресу та термінал. |
| Виявлення tmux/screen | ✅ | ✅ | ❌ | ✅ | Показує ім'я сеансу в джерелі. |
| Виявлення розкладу | ✅ | ✅ | ❌ | ❌ | Linux: таймери systemd, macOS: інтервали/календар launchd. |
| Кількість перезапусків | ✅ | ⚠️ | ⚠️ | ⚠️ | Служби systemd на Linux; контейнери скрізь, де працює Docker, Podman, nerdctl або Kubernetes. На FreeBSD — лише контейнери Podman користувача root, знайдені через `--container`. |
| Виявлення завершеного батьківського процесу | ✅ | ✅ | ⚠️ | ✅ | Windows позначає розрив, але не попереджає, бо засоби запуску в ній зазвичай завершуються. |
| Виявлення Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Стан і діагностика** |
| Виявлення використання CPU | ✅ | ✅ | ✅ | ✅ | |
| Виявлення використання пам'яті | ✅ | ✅ | ✅ | ✅ | |
| Виявлення стану працездатності | ✅ | ✅ | ✅ | ✅ | |
| Відкриті файли / дескриптори | ✅ | ⚠️ | ⚠️ | ✅ | macOS і Windows: лише кількість. |
| Блокування файлів | ✅ | ✅ | ❌ | ✅ | macOS: без повного доступу до диска (Full Disk Access) файли в захищених приватністю теках (Робочий стіл, Документи, Завантаження, iCloud), на інших томах або в мережевих файлових системах не перевіряються; їхню кількість указано в примітці. FreeBSD: 13.2 і новіші. |
| Виявлення видаленого бінарного файлу | ✅ | ✅ | ✅ | ✅ | Попереджає, якщо виконуваний файл відсутній. |
| Попередження про capabilities | ✅ | ❌ | ❌ | ❌ | Попереджає про небезпечні capabilities у процесів, що працюють не від root. |
| Контекст безпеки | ✅ | ❌ | ✅ | ❌ | Linux: профіль AppArmor або контекст SELinux; Windows: рівень цілісності (elevated, system, low). |
| **Контекст** |
| Виявлення Git-репозиторію/гілки | ✅ | ✅ | ✅ | ✅ | |
| **Інтерактивний режим (TUI)** |
| Вкладка Processes | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Ports | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Containers | ✅ | ✅ | ✅ | ✅ | |
| Вкладка Locks | ✅ | ✅ | ❌ | ✅ | Перемикач (`a`) показує всі відкриті файли. |
| Подробиці процесу | ✅ | ✅ | ✅ | ✅ | |
| Дії з процесами | ✅ | ✅ | ✅ | ✅ | Windows: terminate — те саме, що kill; renice задає клас пріоритету. |

**Умовні позначення:** ✅ Повна підтримка | ⚠️ Часткова/обмежена підтримка | ❌ Недоступно

---

### 9.2 Примітка щодо прав доступу

#### Linux/FreeBSD

witr перевіряє системні каталоги, для доступу до яких можуть знадобитися підвищені права.

Якщо ви не бачите очікуваної інформації, спробуйте запустити witr через sudo:

```bash
sudo witr [your arguments]
```

На Linux без root для порту, який утримує процес іншого користувача, показано, якому користувачеві він належить, але не сам процес; а якщо жоден видимий вам процес не тримає файл, який вам не належить, witr повідомляє, що його може тримати процес іншого користувача (код `3`). FreeBSD показує сокети всіх користувачів і без root, якщо тільки `security.bsd.see_other_uids` або `see_other_gids` не дорівнює 0 або `see_jail_proc` не дорівнює 0, поки працює jail: тоді witr повідомляє, яких сокетів він не бачить, і завершується з кодом `2` (перевірити можна через sudo). З правами root порт, який не утримує жоден процес, вважається не знайденим (код `2`): у WSL це зазвичай процес в іншому дистрибутиві, бо всі дистрибутиви спільно використовують одну мережу. Rootless-контейнери Podman і nerdctl належать користувачеві, який їх запускає: під `sudo` witr опитує середовище виконання цього користувача, а також root, а від імені root без `sudo` — середовища виконання всіх користувачів, у яких працюють rootless-контейнери. На FreeBSD, де Podman не має rootless-режиму, witr запускає Podman лише від імені root.

У контейнері root зазвичай працює без `CAP_SYS_PTRACE`, тому Linux приховує від нього подробиці процесів інших користувачів, як і від будь-кого іншого; тоді witr радить не sudo, а цю capability (код `3`). Запустіть контейнер із `--cap-add SYS_PTRACE`, щоб witr бачив усі процеси.

#### macOS

Деякі операції можуть потребувати підвищених прав:

```bash
sudo witr [your arguments]
```

Примітка: через захист цілісності системи macOS (System Integrity Protection, SIP) деякі подробиці системних процесів можуть бути недоступні навіть із sudo.

Без root witr сам читає таблиці сокетів macOS, тож бачить сокети всіх користувачів, що прослуховують порти. macOS 27 приховує їх від копії witr, яка має лише ad-hoc або самопідписаний підпис (копія з `go install` чи `go build` або повторно підписана), від копії, запущеної з-під програми з ad-hoc підписом (наприклад, tmux, зібраного через Homebrew), і від збірки для Intel під Rosetta (використовуйте збірку arm64); тоді witr повідомляє, що сокети інших користувачів приховано (код `3`). Крім того, macOS не розкриває змінні середовища власних програм (як-от `/bin/zsh`), і `--env` про це повідомляє.

#### Запуск witr від імені root (Linux, macOS, FreeBSD)

Працюючи від імені root, witr запускає допоміжні програми, як-от `docker`, `crictl` чи `tmux`, від root лише з тек, які може змінювати тільки root, і оминає копії в теці Homebrew або у вашому домашньому каталозі. Якщо такої копії немає, він запускає їх від імені користувача, який виконав `sudo` (а без `sudo` — не запускає взагалі). На Mac це означає, що під `sudo` `docker` з Docker Desktop запускається від вашого імені, бо саме під вашим користувачем і працюють ваші контейнери.

Не дозволяйте нікому запускати witr через `sudo` без пароля, якщо не довірили б цій людині root: в інтерактивному режимі witr може зупинити або призупинити будь-який процес.

#### Windows

Щоб бачити подробиці процесів інших користувачів і системних служб, запускайте термінал **від імені адміністратора**.

```powershell
# Запускайте в PowerShell від імені адміністратора
.\witr.exe [your arguments]
```

Windows не повідомляє, чи з'єднаний UDP-сокет, тому UDP-сокет на порту 49152 або вищому (цей діапазон Windows виділяє клієнтам) не вважається таким, що прослуховує (немає ні попередження про публічний інтерфейс, ні збігу з `witr all --listening`).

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
