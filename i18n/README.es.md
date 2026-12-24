<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · **Español** · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Esta es una traducción del [README en inglés](../README.md), que es la referencia y puede ser más reciente.</sub>

# witr

### ¿Por qué se está ejecutando esto?
Rastrea cualquier proceso, puerto, contenedor o archivo hasta la cadena exacta que lo inició.<br>
Un solo comando, JSON legible por máquinas o una [TUI interactiva](#5-modo-interactivo-tui).

[![Última versión](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Acción setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Plataformas](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-plataformas-compatibles) <br> [![Gestores de paquetes](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr en Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repositorio de Go del mes en Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN del mes en Hacker News, diciembre de 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - ¿Por qué se está ejecutando esto? Rastrea procesos, puertos, contenedores o archivos. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-todos-los-procesos-witr-all) para todos los procesos &nbsp;·&nbsp; 🤖 [**Agentes de IA**](#3-uso-de-witr-con-agentes-de-ia-para-programación) con JSON y skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-uso-de-witr-en-github-actions) con setup-witr

### 🎮 [**Prueba witr en tu navegador →**](https://pranshuparmar.github.io/witr/?lang=es)
*Investiga una máquina Linux simulada en un tutorial guiado o en un sandbox de exploración libre, sin instalar nada.*<br>
*O ejecuta el witr real en una [**máquina Linux real dentro de una pestaña de tu navegador**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=es"><img width="1232" alt="La TUI interactiva de witr, witr all --listening --summary --tree mostrando qué inició cada proceso en escucha, witr --port 5000 --short rastreando un puerto hasta node a través de PM2, y un flujo de trabajo de GitHub Actions que usa setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Propósito**](#1-propósito) • [**Instalación**](#2-instalación) • [**Agentes de IA**](#3-uso-de-witr-con-agentes-de-ia-para-programación) • [**GitHub Actions**](#4-uso-de-witr-en-github-actions) • [**TUI**](#5-modo-interactivo-tui)
<br>
[**Ejemplos**](#6-ejemplos-de-salida) • [**Flags**](#7-flags-y-opciones) • [**Comportamiento de la salida**](#8-comportamiento-de-la-salida) • [**Plataformas**](#9-plataformas-compatibles) • [**Patrocinadores**](#10-patrocinadores)

</div>

---

## 1. Propósito

**witr** existe para responder una sola pregunta:

> **¿Por qué se está ejecutando esto?**

Cuando algo se está ejecutando en un sistema, siempre hay una causa. Suele ser indirecta o estar repartida entre supervisores, contenedores, servicios y shells.

Las herramientas existentes (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) muestran _qué_ se está ejecutando y te dejan a ti la tarea de deducir el _porqué_ combinando sus salidas.

**witr** hace explícita esa causa. Los puertos, servicios, contenedores y archivos se remontan todos a un **PID**, y witr responde:

1. ¿Qué se está ejecutando?
2. ¿Qué lo inició?
3. ¿Qué lo gestiona?
4. ¿A qué contexto pertenece?
5. ¿Qué más se está ejecutando en este sistema y por qué?

La respuesta llega como un único informe legible para humanos, como JSON para scripts y agentes de IA, o en un **panel TUI interactivo**.

```bash
witr node                 # ¿por qué se está ejecutando este proceso de node?
witr --port 8080          # ¿qué ocupa el puerto 8080 y por qué?
witr --pid 1234 --tree    # sus ancestros e hijos en forma de árbol
witr --container redis    # un contenedor, en Docker, Podman, Kubernetes y más
witr all --summary --tree # todos los procesos de la máquina y por qué se ejecuta cada uno
witr --port 8080 --json   # la misma respuesta para scripts y agentes de IA
witr                      # explora todo en la TUI interactiva
```

witr solo lee y no tiene telemetría. Únicamente detiene o modifica un proceso cuando se lo indicas en el modo interactivo.

> 📖 ¿Tienes curiosidad por saber cómo nació witr? [Lee la historia](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Instalación

witr se distribuye como un único binario estático para Linux, macOS, FreeBSD y Windows. A partir de 0.4.0, cada archivo que una versión lista en su `SHA256SUMS` también lleva una [atestación de compilación](https://github.com/pranshuparmar/witr/attestations): un registro firmado de que lo compiló el propio flujo de publicación de witr. [Instalación manual](#23-instalación-desde-el-código-fuente-o-manual) muestra cómo comprobarla.

También lo empaquetan muchas distribuciones y gestores de paquetes (estado en [Repology](https://repology.org/project/witr/versions)); los paquetes de la comunidad pueden ir por detrás de las versiones publicadas en GitHub.

> [!TIP]
> Si usas un gestor de paquetes (Homebrew, Conda, Winget, etc.), te recomendamos instalar witr con él para actualizarlo más fácilmente. Si no, el script de instalación es la forma más rápida de empezar.

---

### 2.1 Instalación rápida

#### Unix (Linux, macOS y FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Detalles del script</summary>

El script:
- Detecta tu sistema operativo (`linux`, `darwin` o `freebsd`)
- Detecta la arquitectura de tu CPU (`amd64` o `arm64`; en Linux también `loong64`, `386` para x86 de 32 bits y `armv6` para ARM de 32 bits, incluido ARMv7)
- Descarga el binario de la última versión publicada y las páginas man
- Los verifica con el `SHA256SUMS` de la versión y se detiene si no coinciden
- Instala el binario en `/usr/local/bin/witr`
- Instala las páginas man (`witr.1` y una por subcomando, como `witr-all.1`) en `/usr/local/share/man/man1/`

En FreeBSD el script necesita `bash` y `curl`, que el sistema base no incluye: ejecuta antes `pkg install bash curl`, o instala witr con `pkg install witr` (más abajo).

Para instalarlo en otro lugar, como `~/.local` (sin necesidad de sudo), define `INSTALL_PREFIX` en el comando `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Detalles del script</summary>

El script:
- Detecta la arquitectura de tu CPU (`amd64` o `arm64`)
- Descarga el zip de la última versión
- Lo verifica con el `SHA256SUMS` de la versión y se detiene si no coincide
- Extrae `witr.exe` en `%LocalAppData%\witr\bin`
- Añade esa carpeta al `PATH` de tu usuario

</details>

---

### 2.2 Gestores de paquetes

<details>
<summary><strong>APT (Debian, Ubuntu y derivadas)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Instala **witr** desde su propio repositorio apt, que ofrece cada nueva versión de inmediato (a partir de Debian 11 y Ubuntu 20.04, y sus derivadas; amd64, arm64, loong64, i386 y armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

Después, `sudo apt upgrade` lo mantiene actualizado. El repositorio forma parte de las versiones de witr publicadas en GitHub y solo contiene la más reciente. apt comprueba cada descarga con la lista de paquetes firmada de la versión.

Debian y Ubuntu también empaquetan **witr** por su cuenta (Ubuntu 26.04+, Debian testing y sid), al igual que distribuciones derivadas como Kali Linux, Devuan y Raspbian. Cada edición de una distribución conserva la versión de witr con la que salió, así que esta puede ir varias versiones por detrás:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS y Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Puedes instalar **witr** con [Homebrew](https://brew.sh/) en macOS o Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Puedes instalar **witr** con [MacPorts](https://www.macports.org/) en macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux y Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Puedes instalar **witr** con [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) o [pixi](https://pixi.prefix.dev/latest/) en macOS, Linux y Windows:

```bash
conda install -c conda-forge witr
# o bien, con mamba
mamba install -c conda-forge witr
# o bien, con pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


En Arch Linux y sus derivadas, instálalo desde el [paquete de AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# o bien, con paru
paru -S witr-bin
# o usa el ayudante de AUR que prefieras
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Puedes instalar **witr** con [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (multiplataforma)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Puedes instalar **witr** con [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>Ports de FreeBSD</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="Port de FreeBSD"></a></summary>
<br>


Puedes instalar **witr** en FreeBSD desde el [port de FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# o
pkg install sysutils/witr
```

O compílalo desde los Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Puedes instalar **witr** con [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Puedes instalar **witr** con [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Puedes instalar **witr** desde el [repositorio de AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Puedes instalar **witr** desde el [repositorio de GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS y Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Puedes instalar **witr** desde [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Probarlo en un shell temporal
nix-shell -p witr

# O instalarlo en tu perfil
nix profile install nixpkgs#witr
```

En NixOS, añádelo a la configuración de tu sistema:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (overlay gentoo-zh)</strong></summary>
<br>


En Gentoo, **witr** está en el overlay comunitario [gentoo-zh](https://github.com/microcai/gentoo-zh) ([paquete](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) y se compila desde el código fuente:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Está marcado como de pruebas (testing); en un sistema estable, acéptalo primero:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Puedes instalar **witr** con [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux y Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Puedes instalar **witr** con [aqua](https://aquaproj.github.io/):

```bash
# Añadir el paquete
aqua g -i pranshuparmar/witr

# Instalar los paquetes que lista aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Puedes instalar **witr** con [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux y Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Puedes instalar **witr** con [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# en versiones de mise anteriores a la 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS y Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Puedes instalar **witr** con el `pkgm` de [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Paquetes precompilados (deb, rpm, apk)</strong></summary>
<br>

**witr** ofrece paquetes nativos para las principales distribuciones de Linux: archivos `.deb`, `.rpm` y `.apk` para amd64, arm64, loong64, x86 de 32 bits (`386`) y ARM de 32 bits (`armv6`, que también funciona en ARMv7) en la [página de versiones de GitHub](https://github.com/pranshuparmar/witr/releases/latest). Sus nombres incluyen la versión, así que estos comandos buscan el último en el `SHA256SUMS` de la versión y comprueban la descarga con él:

```bash
FORMAT=deb   # deb, rpm o apk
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

Después, instálalo:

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

En ARM y x86 de 32 bits:

- Un sistema de 32 bits puede ejecutarse sobre un kernel de 64 bits, como hace Raspberry Pi OS de 32 bits en los modelos más recientes. En ese caso, `uname -m` indica la arquitectura del kernel, así que define tú mismo `ARCH="armv6"` o `ARCH="386"`.
- Alpine solo acepta paquetes creados para su arquitectura exacta, así que su edición para ARMv7 rechaza el de `armv6`. En ese caso, usa el script de instalación.
</details>

---

### 2.3 Instalación desde el código fuente o manual

<details>
<summary><strong>Go (multiplataforma)</strong></summary>
<br>

Puedes instalar la última versión directamente desde el código fuente:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Necesita Go 1.26 o posterior, y coloca `witr` en `$(go env GOBIN)`, o en `$(go env GOPATH)/bin` si esa variable no está definida; ese directorio debe estar en tu `PATH`.
</details>

<details>
<summary><strong>Instalación manual</strong></summary>
<br>

Si prefieres instalarlo a mano, sigue estos sencillos pasos para tu plataforma:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Determinar el sistema operativo y la arquitectura
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Descargar el binario, con el nombre con el que figura en SHA256SUMS, y el propio SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verificar el checksum (opcional; detente aquí si no indica OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Con la CLI de GitHub, comprueba también que lo compiló el flujo de publicación de witr (witr 0.4.0 y posteriores)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Renombrar e instalar
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Instalar las páginas man (opcional): witr.1 y una por subcomando, como witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Limpieza
rm SHA256SUMS
```

Si distribuyes witr dentro de algo tuyo, incluye también el `witr-licenses.txt` de la misma versión: contiene los textos de las licencias de witr y de todo lo que lleva integrado. Los paquetes y los zips para Windows ya lo incluyen.

**Windows (PowerShell)**

```powershell
# 1. Determinar la arquitectura
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Descargar el zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verificar el checksum (opcional; detente aquí si no indica OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Con la CLI de GitHub, comprueba también que lo compiló el flujo de publicación de witr (witr 0.4.0 y posteriores)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Extraer el zip en una carpeta propia
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Instalar en el directorio bin local
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Añadir al Path del usuario (de forma persistente)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Limpieza
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Ejecutar sin instalar

<details>
<summary><strong>Nix</strong></summary>
<br>

Si usas Nix, puedes ejecutar **witr** sin instalarlo con el paquete precompilado de nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

O compilarlo desde el código fuente con el flake propio de witr:

```bash
nix run github:pranshuparmar/witr -- --help
```

Si prefieres instalar en tu perfil la compilación del flake, con sus páginas man y el autocompletado del shell:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Si usas [pixi](https://pixi.prefix.dev/latest/), puedes ejecutarlo sin instalarlo en Linux, macOS o Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Si usas [pkgx](https://pkgx.sh/), puedes ejecutarlo sin instalarlo en macOS o Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Otras operaciones

<details>
<summary><strong>Verificar la instalación</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS y FreeBSD
```
</details>

<details>
<summary><strong>Autocompletado del shell</strong></summary>
<br>

`witr` autocompleta sus subcomandos y flags, los PID en ejecución para `--pid` y `--parent`, los puertos en escucha para `--port` y los valores de `witr all --source`. Los paquetes deb, rpm y apk, Homebrew y el flake de Nix instalan los scripts para Bash, Zsh y Fish; si no, añade la línea correspondiente a tu shell:

**Bash** (necesita el paquete `bash-completion`; en macOS, usa Zsh o el `bash` de Homebrew con `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

La primera línea activa `compinit`; omítela si tu `~/.zshrc` ya lo ejecuta.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Para que sea permanente:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Para que sea permanente:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Si después las ventanas nuevas avisan de que la ejecución de scripts está deshabilitada, permite tu propio perfil con `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Desinstalación</strong></summary>
<br>

Si lo instalaste con un gestor de paquetes (Homebrew, Conda, etc.), usa el comando de desinstalación correspondiente (p. ej., `brew uninstall witr`). Si usaste el repositorio apt de witr, elimina también sus dos archivos:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Para eliminar por completo una instalación de **witr** hecha con el script o a mano:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Si lo instalaste con `INSTALL_PREFIX`, usa esa carpeta en lugar de `/usr/local` (sin `sudo` si la carpeta es tuya).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Quitar el directorio de instalación del PATH de tu usuario
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Uso de witr con agentes de IA para programación

Los agentes de IA para programación (Claude Code, Codex, Cursor y otros) se topan a menudo con puertos ocupados, servidores de desarrollo que quedaron en ejecución y contenedores confusos, y encadenan `lsof`, `ps`, `netstat` y `docker ps` para averiguar qué ocurre. witr responde con un solo comando:

- **`--json`** imprime el informe completo y, si la búsqueda falla, `{Target, Error}`. `witr all --json` hace lo mismo para todos los procesos, o para todos los que coincidan con un nombre o un filtro. Consulta [8.3 Salida JSON](#83-salida-json).
- **Los códigos de salida** indican lo que ha ocurrido sin tener que analizar ningún texto. El código de salida `1` significa que se encontró el proceso y que tiene advertencias; no es un fallo de witr. Consulta [8.1 Códigos de salida](#81-códigos-de-salida).
- **Documentación para agentes:** [llms.txt](../llms.txt) enumera todas las páginas en Markdown puro, y [witr en detalle](../docs/reference.md) recoge las reglas exactas, todas las estructuras JSON y lo que oculta cada sistema.

Añade una nota breve como esta a las instrucciones para agentes de tu proyecto (`AGENTS.md`, `CLAUDE.md` o similar):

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

### Skill oficial para agentes

Para una guía más completa, instala la skill oficial: le indica al agente qué comando conviene en cada situación, cómo interpretar el JSON y los códigos de salida, y que pregunte antes de detener cualquier cosa que encuentre witr. El binario `witr` tiene que estar instalado igualmente.

- **Claude Code:** ejecuta `/plugin marketplace add pranshuparmar/witr` y después `/plugin install witr@witr`.
- **Otros agentes compatibles con Agent Skills, o instalación manual:** copia [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) en la carpeta de skills del agente (en Claude Code, `~/.claude/skills/`).

---

## 4. Uso de witr en GitHub Actions&nbsp;[![Acción setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

Los trabajos de CI suelen fallar por motivos que witr explica con un solo comando, como un puerto que aún ocupa el servidor de un paso anterior, o procesos que se acumulan en un ejecutor autohospedado.

[setup-witr](https://github.com/pranshuparmar/setup-witr) instala y verifica witr en ejecutores Linux, macOS y Windows. Por ejemplo, para explicar un puerto ocupado cuando falla un paso:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` evita que el propio código de salida de witr haga fallar el paso (consulta [8.1 Códigos de salida](#81-códigos-de-salida)).

En un ejecutor autohospedado, `witr all` enumera lo que un trabajo dejó en ejecución y qué inició cada proceso. Sale con 0 siempre que llega a ejecutarse, así que no necesita `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

El [README de setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) tiene más recetas, como guardar una instantánea de todos los procesos junto con los resultados del trabajo.

---

## 5. Modo interactivo (TUI)

Al ejecutar `witr` sin argumentos, o con `-i`, se abre un panel en vivo en la terminal. Añade un objetivo para verlo ahí: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` o `witr -i --file <path>`.

- **Processes:** todos los procesos, con ordenación y búsqueda; al lado se muestran el origen y los ancestros del proceso resaltado.
- **Ports:** puertos en escucha y los procesos que los ocupan; `a` muestra todos los sockets.
- **Containers:** contenedores en ejecución de todos los runtimes que witr encuentra, en una sola lista.
- **Locks:** bloqueos de archivos de todo el sistema; `a` añade todos los archivos abiertos. No está disponible en Windows.
- **Detalles:** Enter abre el informe completo, con los procesos hijos, los archivos abiertos y las variables de entorno.
- **Acciones:** matar, terminar, interrumpir, pausar o reanudar un proceso, enviarle un hang up (SIGHUP) o cambiar su prioridad (renice), tras una confirmación que indica de qué proceso se trata. witr no actúa sobre sí mismo ni sobre el shell y la terminal en los que se ejecuta. En Windows no hay hang up ni interrumpir.

Cada pestaña se actualiza sola cada 3 segundos, o con menos frecuencia cuando la máquina está demasiado ocupada para seguir el ritmo. Los colores se ajustan a una terminal clara u oscura.

### Teclas

| Dónde | Teclas |
|-------|------|
| En todas partes | `1`–`4` cambian de pestaña (`1`–`3` en Windows); `/` busca en la pestaña actual las filas que contienen todas las palabras escritas, en cualquier orden (`python 8000`); `q` o Esc vuelven atrás o cierran witr; Ctrl+C lo cierra siempre |
| Listas | ↑/↓ o `j`/`k` mueven la selección; Enter abre la fila; Tab, ←/→ o `h`/`l` alternan entre la lista y su panel lateral; `a` abre las acciones (Processes), o muestra todos los sockets (Ports) o los archivos abiertos (Locks) |
| Ordenación (repite para invertir) | Processes: `p` PID, `n` nombre, `u` usuario, `c` CPU, `m` memoria, `t` hora de inicio · Ports: `p` puerto, `t` protocolo, `n` dirección, `s` estado · Containers: `i` ID, `n` nombre, `r` runtime, `g` imagen, `s` estado · Locks: `p` PID, `n` proceso, `t` tipo, `m` modo, `f` ruta |
| Detalles del proceso | ↑/↓ desplazan; Tab, ←/→ o `h`/`l` alternan entre el informe y las variables de entorno; `a` abre las acciones |
| Acciones (tras `a`) | `k` matar, `t` terminar, `h` hang up (SIGHUP), `i` interrumpir (SIGINT, como Ctrl+C), `p` pausar, `r` reanudar, `n` renice; después, `y` confirma, y `n` o Esc cancelan. Renice pide en su lugar un valor nice (de −20 a 19) |

También funciona con el mouse: clic para seleccionar, doble clic para abrir y clic en el encabezado de una columna para ordenar.

---

## 6. Ejemplos de salida

> 💡 ¿Prefieres aprender practicando? Estos ejemplos provienen de la máquina simulada del [tutorial interactivo en el navegador](https://pranshuparmar.github.io/witr/?lang=es), donde puedes ejecutarlos tú mismo. Para usar el witr real, hay una [máquina Linux real en una pestaña de tu navegador](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Consulta por nombre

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

### 6.2 Salida corta

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Salida en árbol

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

El árbol incluye los procesos hijos directos del objetivo (hasta 10).

---

### 6.4 Varias coincidencias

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

witr solo pregunta cuando las coincidencias son programas independientes. Cuando uno de los procesos inició a los demás, como un servidor que inicia sus workers, explica ese y nombra el resto:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` y `--file` hacen lo mismo. `witr all nginx` explica cada uno de ellos.

Los nombres se buscan como subcadenas, así que `ssh` también encuentra todos los `sshd`; `witr ssh -x` solo busca el nombre completo. [Buscar un proceso](../docs/reference.md#finding-a-process) recoge las reglas exactas.

---

### 6.5 Consulta por archivo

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

`--file` encuentra los procesos que tienen un archivo abierto: un archivo de bloqueo, un log, un programa en ejecución (el motivo del error "Text file busy") o el servidor que hay detrás de un socket Unix.

---

### 6.6 Consulta por contenedor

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

Busca un contenedor por nombre, ID, imagen, comando o proyecto/servicio de Compose en todos los runtimes que witr encuentra. Cuando el contenedor se ejecuta dentro de una VM (Docker Desktop, una máquina de Podman, `container` de Apple), witr muestra en su lugar lo que el runtime informa sobre él.

---

### 6.7 Varias entradas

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

Los flags de objetivo se pueden repetir y combinar, y todos los modos de salida funcionan con varios objetivos. Un objetivo que falla muestra su error en su propia sección.

---

### 6.8 Advertencias, modo detallado y JSON

El informe estándar termina con las notas y las advertencias, cuando las hay. Las notas son datos que conviene conocer y que son normales en muchos procesos, como ejecutarse como root (consulta 6.6). Las advertencias son señales de que algo va mal y hacen que witr salga con `1`. `--warnings` muestra solo las notas y las advertencias:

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

Aquí, Node.js se actualizó mientras PM2 seguía en ejecución, así que PM2 todavía ejecuta la copia antigua.

<details>
<summary><strong><code>--verbose</code></strong>: añade al informe estándar la CPU, la memoria, la E/S, los archivos abiertos y los bloqueos, los descriptores de archivo, los hilos y los procesos hijos</summary>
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
<summary><strong><code>--json</code></strong>: el mismo informe para scripts y agentes de IA (recortado)</summary>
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

[8.3 Salida JSON](#83-salida-json) indica con qué pueden contar los scripts.
</details>

---

### 6.9 Todos los procesos (`witr all`)

`witr all` explica todos los procesos en ejecución en un momento dado, o todos los que coincidan con un nombre o un filtro. `--summary` muestra toda la máquina de un vistazo, con los procesos agrupados según lo que inició cada uno:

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
<summary><strong><code>--summary --tree</code></strong>: todos los procesos como un solo árbol, con etiquetas que indican qué los inició</summary>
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

Sin `--summary`, cada proceso recibe su propio informe, o `--short`, `--tree`, `--warnings` (solo los procesos con advertencias) o `--env`. Algunos usos:

```bash
witr all nginx                      # todos los procesos de nginx, no solo el que inició los demás
witr all --source unknown --short   # lo que nada explica, una línea por proceso
witr all --listening                # todo lo que está en escucha y por qué se ejecuta
witr all --user postgres --since 1h # los procesos de un usuario iniciados en la última hora
witr all --parent 1234 --tree       # todo lo que inició un proceso, directamente o a través de otros
witr all --json | gzip > snapshot.json.gz   # una instantánea para guardar y revisar más tarde
```

witr no guarda ningún historial: almacenar y comparar instantáneas depende de ti. Los filtros están en [7.1](#71-witr-all).

---

## 7. Flags y opciones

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

- **Los nombres** se buscan como subcadenas, primero en los nombres de los procesos y, solo cuando ningún proceso tiene ese nombre, en las líneas de comandos.
- **Listas:** `--pid`, `--port` y `--container` también aceptan valores separados por comas (`--pid 1234,5678`). `--file` acepta una sola ruta por flag, ya que una ruta puede contener comas.
- **Sin objetivo**, se abre la TUI. En un script, una tubería o CI, o con un modo de salida como `--json`, es en cambio un error (código de salida `4`).
- **El color** solo se usa en una terminal. `--no-color` o una variable de entorno `NO_COLOR` lo desactivan. `--force-color` lo conserva en una tubería, para un paginador (`witr nginx --force-color | less -R`) o para la vista previa de [fzf o skim](../docs/reference.md#fzf-and-skim).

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

- Repetir un filtro busca cualquiera de sus valores (`--user root --user www-data`); los distintos filtros deben cumplirse todos.
- Un valor vacío (`--pid "$PID"` con `PID` sin definir) es un error, nunca un filtro que coincide en silencio con todo.
- `--container` necesita que los procesos del contenedor se ejecuten en este host (Linux, FreeBSD). Para un contenedor en una VM (Docker Desktop, macOS, Windows), usa `witr --container <name>`.
- Se excluyen el propio witr y los hilos del kernel. Los procesos que no se pueden leer se listan al final.

---

## 8. Comportamiento de la salida

### 8.1 Códigos de salida

| Código | Significado |
|------|---------|
| 0 | Correcto: proceso encontrado, sin advertencias (puede tener notas) |
| 1 | Advertencias: proceso encontrado, pero con una o más advertencias |
| 2 | No encontrado: ningún proceso, servicio o contenedor coincide, o ninguno que puedas ver (en ese caso, el mensaje lo indica) |
| 3 | Permiso denegado: privilegios insuficientes, o un runtime de contenedores que te deniega el acceso (vuelve a intentarlo con sudo; consulta [9.2](#92-nota-sobre-permisos)) |
| 4 | Entrada no válida: argumentos incorrectos, o coinciden varios programas independientes |
| 5 | Error interno: se produjo un fallo inesperado, o un runtime de contenedores no respondió a tiempo |
| 6 | Causa desconocida: proceso encontrado, pero no se puede rastrear qué lo inició (sus advertencias explican por qué) |

Con varios objetivos, prevalece el resultado más grave. La causa desconocida se sitúa por encima de las advertencias, pero por debajo de cualquier fallo (de 2 a 5).

`witr all` sale con `0` siempre que se haya ejecutado, con o sin advertencias. Sale con `2` cuando sus nombres, `--pid`, `--port`, `--file` o `--container` no coinciden con nada (`3` cuando puede que lo que pediste esté oculto para ti), con `4` ante una entrada no válida, y con `5` o `3` cuando no puede leer la lista de procesos.

---

### 8.2 Secciones del informe estándar

| Sección | Qué muestra |
|---------|---------------|
| **Process** | Nombre, PID, usuario, comando, hora de inicio y estado de salud (`zombie`, `stopped`, `high-cpu`, `high-mem`). Cuando corresponda: los reinicios con la política de reinicio, el contenedor con su imagen, sus puertos y su proyecto de Compose, y cómo está confinado el proceso (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | La cadena de procesos que llevó hasta este. `? (original parent exited)` marca dónde falta un eslabón, en lugar de atribuir el proceso a quien lo haya adoptado |
| **Source** | Qué inició o gestiona el proceso, con su archivo de unidad, su programación y su ajuste de reinicio, si los hay |
| **Logs** | Dónde leer sus logs: los archivos a los que va su salida o el comando que los muestra, como `journalctl -u nginx.service` |
| **Contexto** | Directorio de trabajo, repositorio y rama de Git, y sockets: primero los que están en escucha y luego las conexiones, en la forma `local → remote` |
| **Notes** | Datos que son normales en muchos procesos |
| **Warnings** | Señales de que algo va mal |

#### Origen

witr indica un origen principal:

- Unidad de systemd, trabajo de launchd, servicio de Windows o servicio rc.d de FreeBSD
- Contenedor (Docker, Podman, Kubernetes y otros), o sandbox de Snap/Flatpak (Linux)
- Gestor de procesos (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- Tarea de cron
- Sesión SSH, con la IP remota y la terminal
- Shell interactivo, con su sesión de tmux o screen
- `unknown`, cuando el proceso que lo inició ya ha terminado y nada más lo explica

Los ajustes de reinicio (`Restart=` de systemd, KeepAlive de launchd, las acciones de recuperación de un servicio de Windows, la política de un contenedor) se muestran tal como están guardados. No garantizan que un proceso que mates vuelva a iniciarse.

#### Advertencias

Cualquiera de ellas hace que witr salga con `1` (o con `6` cuando no se puede rastrear qué inició el proceso):

- Proceso zombi (defunct) o detenido
- Servicio o contenedor reiniciado más de 5 veces
- Ningún supervisor ni gestor de servicios conocido
- El proceso padre original ha terminado
- Ejecutable en un directorio temporal, o eliminado después de iniciarse el proceso
- `LD_PRELOAD` (Linux, FreeBSD) o `DYLD_*` (macOS) definidas, lo que puede inyectar una biblioteca

#### Notas

No cambian el código de salida:

- Ejecución como root, o con capacidades elevadas (Linux)
- Escucha en todas las interfaces
- Directorio de trabajo inusual (`/tmp`, `/var/tmp`, o `/` sin un gestor de servicios)
- Más de 2 horas de tiempo de CPU consumido, más de 1 GB de memoria en uso, o más de 90 días en ejecución
- Contenedor sin ningún healthcheck configurado
- Suspendido (Windows)

[Cómo leer el informe](../docs/reference.md#reading-the-report) explica cada parte en detalle.

---

### 8.3 Salida JSON

`--json` está pensado para scripts y herramientas, y su salida es un contrato:

- **Estable:** los nombres de los campos, su significado y sus tipos. Las nuevas versiones pueden añadir campos, así que ignora los que no reconozcas.
- **Fuera del contrato:** el orden de los campos, los espacios en blanco y la redacción de los mensajes (`Error`, `Note`, `Notes`, `Description`, advertencias). Básate en los campos y en los códigos de salida, no en las frases.
- **Los valores vacíos** pueden ser `null`, una lista vacía u omitirse. Un número omitido es uno que witr no pudo leer o que el sistema no proporciona; 0 es un 0 real.
- **Los cambios incompatibles** solo se publican en una versión cuyas notas los mencionen expresamente.

| Comando | Salida |
|---------|--------|
| `witr <target> --json` | El informe completo: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` y el resto. Las variables de entorno no se incluyen: usa `--env --json` |
| `--short`, `--tree`, `--warnings` o `--env` con `--json` | Solo esa parte del informe |
| Una búsqueda fallida | `{Target, Error}`, más `Matches` cuando coinciden varios programas |
| Varios objetivos | Una lista, con una entrada por objetivo, en el orden indicado |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; con `--summary`, `Sources` en lugar de `Processes`, y con `--summary --tree`, `Tree` |

[Estructuras JSON](../docs/reference.md#json-shapes) las describe todas por completo.

---

## 9. Plataformas compatibles

- **Linux:** x86_64, arm64, loong64, x86 de 32 bits, ARM de 32 bits (ARMv6 y posteriores)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Matriz de compatibilidad de funciones

#### En todos los sistemas

| Función | Linux | macOS | Windows | FreeBSD | Notas |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Consulta por nombre, PID, puerto, archivo o contenedor | ✅ | ✅ | ✅ | ✅ | Varios a la vez, en cualquier combinación |
| Todos los procesos a la vez (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Ancestros, padres que ya han terminado | ✅ | ✅ | ✅ | ✅ | |
| Línea de comandos, hora de inicio, directorio de trabajo | ✅ | ✅ | ✅ | ✅ | |
| Repositorio y rama de Git | ✅ | ✅ | ✅ | ✅ | |
| Puertos en escucha, conexiones | ✅ | ✅ | ✅ | ✅ | |
| Puertos de contenedores publicados | ✅ | ✅ | ✅ | ✅ | Se rastrean hasta el contenedor que hay detrás |
| Gestor de servicios | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Servicios de Windows, rc.d; con el archivo de unidad, el plist, la clave del Registro o el script rc |
| Gestores de procesos | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM y otros |
| Contenedores | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl y Kubernetes (crictl) mediante sus propios comandos; Colima en Linux y macOS; Incus, LXC y LXD en Linux; jails en FreeBSD; `container` de Apple en macOS |
| Sesiones SSH | ✅ | ✅ | ✅ | ✅ | |
| CPU, memoria, estado de salud | ✅ | ✅ | ✅ | ✅ | |
| Cómo está confinado un proceso | ✅ | ✅ | ✅ | ✅ | AppArmor o SELinux; App Sandbox, hardened runtime; nivel de integridad; Capsicum, etiqueta MAC |
| Advertencias y notas, salida JSON | ✅ | ✅ | ✅ | ✅ | |
| Pestañas Processes, Ports y Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Según el sistema

| Función | Linux | macOS | Windows | FreeBSD | Notas |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Tareas de cron | ✅ | ✅ | ❌ | ✅ | |
| Programaciones | ✅ | ✅ | ❌ | ❌ | Temporizadores de systemd, intervalos y calendarios de launchd |
| Ajuste de reinicio | ✅ | ✅ | ✅ | ❌ | `Restart=` de systemd, KeepAlive de launchd, acciones de recuperación de Windows. La política de reinicio de un contenedor, en todos los sistemas |
| Número de reinicios | ✅ | ⚠️ | ⚠️ | ⚠️ | Servicios de systemd en Linux, contenedores en todos los sistemas. En FreeBSD, solo los contenedores de Podman de root buscados con `--container` |
| Ubicación de los logs | ✅ | ✅ | ⚠️ | ✅ | Windows: el Visor de eventos para los servicios, pero no los archivos en los que escribe un proceso |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Nombre de la sesión de tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Variables de entorno | ✅ | ⚠️ | ⚠️ | ✅ | macOS mantiene privadas las de sus propios programas; Windows, las de los procesos protegidos |
| Capacidades elevadas | ✅ | ❌ | ❌ | ❌ | |
| Archivos abiertos (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: el recuento y los diez primeros. Windows y FreeBSD: el recuento |
| Bloqueos de archivos, pestaña Locks | ✅ | ✅ | ❌ | ✅ | macOS: algunas carpetas requieren acceso total al disco. FreeBSD: 13.2 y posteriores |
| Acciones sobre procesos (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: terminar equivale a matar, y no hay hang up ni interrumpir |

✅ Compatibilidad completa | ⚠️ Compatibilidad parcial | ❌ No disponible

### 9.2 Nota sobre permisos

witr funciona sin root, pero el sistema puede ocultarle los procesos de otros usuarios. Cuando eso afecta a la respuesta, witr lo indica (a menudo con el código de salida `3`), y ejecutarlo con `sudo`, o desde una terminal de **Administrador** en Windows, muestra el resto:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` con sudo:** sudo no busca en la carpeta donde está witr (a menudo `~/go/bin`). Indica la ruta completa: `sudo "$(command -v witr)" [your arguments]`.
- **En un contenedor**, root tampoco suele poder ver los procesos de otros usuarios. Inicia el contenedor con `--cap-add SYS_PTRACE`.
- **En macOS**, algunos procesos del sistema siguen siendo privados incluso con sudo. macOS 27 también oculta los sockets de otros usuarios a una copia de witr que se haya vuelto a firmar, o que se ejecute dentro de un tmux compilado por Homebrew. En ese caso witr lo indica, y con sudo se ven.
- **Contenedores con sudo:** witr consulta tu propio Podman o nerdctl rootless además del de root.

> [!WARNING]
> No permitas que nadie ejecute witr con `sudo` sin contraseña a menos que estés dispuesto a confiarle el acceso root: su modo interactivo puede detener o pausar cualquier proceso.

Lo que oculta cada sistema, y cómo ejecuta witr los programas auxiliares como root, se explica en [Qué puede ver witr](../docs/reference.md#what-witr-can-see).

---

## 10. Patrocinadores

Un agradecimiento especial a las personas que han apoyado **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
