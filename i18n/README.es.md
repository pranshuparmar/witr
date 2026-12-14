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
*Investiga una máquina Linux simulada en un tutorial guiado o en un sandbox de exploración libre, sin instalar nada.*

<a href="https://pranshuparmar.github.io/witr/?lang=es"><img width="1232" alt="La TUI interactiva de witr, witr all --listening --summary --tree explicando cada proceso en escucha y qué lo mantiene en ejecución, y witr --port 5000 --short rastreando un puerto hasta node a través de PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

Cuando algo se está ejecutando en un sistema, ya sea un proceso, un servicio o algo asociado a un puerto, siempre hay una causa. Esa causa suele ser indirecta, poco evidente o estar repartida entre varias capas, como supervisores, contenedores, servicios o shells.

Las herramientas existentes (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) exponen el estado y los metadatos. Muestran _qué_ se está ejecutando, pero dejan que el usuario deduzca el _porqué_ correlacionando a mano las salidas de varias herramientas.

**witr** hace explícita esa causalidad. Los puertos, servicios, contenedores y archivos se remontan todos a un **PID**, y witr responde:

1. ¿Qué se está ejecutando?
2. ¿Cómo se inició?
3. ¿Qué lo mantiene en ejecución?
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
- Detecta la arquitectura de tu CPU (`amd64`, `arm64` o `loong64` en Linux)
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


Puedes instalar **witr** desde los repositorios oficiales de Debian y Ubuntu (Ubuntu 26.04+, Debian sid y posteriores), así como en distribuciones derivadas como Kali Linux, Devuan y Raspbian:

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

**witr** ofrece paquetes nativos para las principales distribuciones de Linux: archivos `.deb`, `.rpm` y `.apk` para amd64, arm64 y loong64 en la [página de versiones de GitHub](https://github.com/pranshuparmar/witr/releases/latest). Sus nombres incluyen la versión, así que estos comandos buscan el último en el `SHA256SUMS` de la versión y comprueban la descarga con él:

```bash
FORMAT=deb   # deb, rpm o apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# Para que sea permanente, añade la línea anterior a tu $PROFILE
```
</details>

<details>
<summary><strong>Desinstalación</strong></summary>
<br>

Si lo instalaste con un gestor de paquetes (Homebrew, Conda, etc.), usa el comando de desinstalación correspondiente (p. ej., `brew uninstall witr`).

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

Los agentes de IA para programación (Claude Code, Codex, Cursor y otros) se topan a menudo con puertos ya en uso, servidores de desarrollo que quedaron en ejecución y contenedores confusos, y los sortean encadenando `lsof`, `ps`, `netstat` y `docker ps`. witr responde a esas mismas preguntas con un solo comando, y hay dos cosas que facilitan que un agente lo use:

- **`--json`** imprime el informe completo (el proceso, su cadena de ancestros, el origen que lo inició y las advertencias que haya) y, si la búsqueda falla, `{Target, Error}`. `witr all --json` hace lo mismo para todos los procesos a la vez, o para todos los que coincidan con un nombre o un filtro. Todas las estructuras se describen en [8.3 Salida JSON](#83-salida-json).
- **Los códigos de salida** indican lo que ha ocurrido sin tener que analizar ningún texto (consulta [8.1 Códigos de salida](#81-códigos-de-salida)). El código de salida `1` significa que se encontró el proceso y que tiene advertencias; no es un fallo.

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

Los trabajos de CI suelen fallar por motivos que witr explica con un solo comando: un puerto ya ocupado por un contenedor de servicio o por un servidor que un paso anterior dejó en ejecución, procesos que se acumulan en un ejecutor autohospedado, o una compilación que inicia algo inesperado.

[setup-witr](https://github.com/pranshuparmar/setup-witr) instala witr en ejecutores Linux, macOS y Windows y lo verifica con los checksums de la versión y, a partir de 0.4.0, con sus atestaciones de compilación. Por ejemplo, para explicar un puerto ocupado cuando falla un paso:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` evita que el propio código de salida de witr haga fallar el paso (consulta [8.1 Códigos de salida](#81-códigos-de-salida)).

En un ejecutor autohospedado, `witr all` enumera lo que un trabajo dejó en ejecución y por qué sigue ahí cada proceso. Sale con 0 siempre que llega a ejecutarse, así que no necesita `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

El README de setup-witr tiene más recetas, como guardar una instantánea de todos los procesos junto con los resultados del trabajo.

---

## 5. Modo interactivo (TUI)

Al ejecutar `witr` sin argumentos, o con `-i`, se abre un panel en vivo en la terminal con pestañas para procesos, puertos, contenedores y bloqueos de archivos (en Windows no hay pestaña Locks). Añade un objetivo para abrirlo ya enfocado: `witr -i -p 1234` selecciona ese PID, `witr -i nginx` filtra la lista de procesos, y `-o 5432`, `-c web` o `-f /path` abren la pestaña Ports, Containers o Locks filtrada por ese objetivo.

### Funciones principales:
- **Pestaña Processes**: lista en vivo de todos los procesos, ordenable y filtrable, con los ancestros del proceso resaltado en un panel lateral.
- **Pestaña Ports**: puertos en escucha (o todos, con `a`), con los procesos que los ocupan en un panel lateral. Enter abre uno de esos procesos, o el contenedor para el que se publica el puerto.
- **Pestaña Containers**: contenedores en ejecución de todos los runtimes que witr encuentra (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, jails de FreeBSD, `container` de Apple) en una sola lista, cada uno con una vista de detalle.
- **Pestaña Locks**: bloqueos de archivos de todo el sistema; `a` añade todos los archivos abiertos. Una nota indica lo que el análisis no pudo cubrir, como los bloqueos de otros usuarios sin sudo.
- **Detalles del proceso**: el árbol completo de ancestros, los procesos hijos, las variables de entorno, el directorio de trabajo, los sockets, los archivos abiertos y más.
- **Acciones sobre procesos**: matar, terminar, pausar, reanudar o cambiar la prioridad (renice) desde la lista o los detalles (`a`); la confirmación indica primero el proceso exacto. witr no actúa sobre sí mismo ni sobre el shell, `sudo`, tmux o la terminal desde los que se ejecuta.
- **Tema adaptable**: los colores se ajustan a un fondo de terminal claro u oscuro; `NO_COLOR` o `--no-color` los desactivan.
- **Actualización automática**: cada pestaña se actualiza sola cada 3 segundos y reduce la frecuencia cuando el sistema está cargado.

### Teclas

| Dónde | Teclas |
|-------|------|
| En todas partes | `1`–`4` cambian de pestaña (`1`–`3` en Windows); `/` busca en la pestaña actual (Enter o Esc salen del cuadro de búsqueda); `q` o Esc cierran witr, y Ctrl+C lo cierra siempre |
| Listas | ↑/↓ mueven la selección; Enter abre el proceso resaltado, el proceso que ocupa un puerto o un contenedor; Tab, Shift+Tab, ←/→ o `h`/`l` alternan entre la lista y su panel lateral (pestañas Processes y Ports); `a` abre las acciones (Processes), alterna LISTEN/ALL (Ports) o muestra u oculta todos los archivos abiertos (Locks) |
| Ordenación (repite para invertir) | Processes: `p` PID, `n` nombre, `u` usuario, `c` CPU, `m` memoria, `t` hora de inicio · Ports: `p` puerto, `t` protocolo, `n` dirección, `s` estado · Containers: `i` ID, `n` nombre, `r` runtime, `g` imagen, `s` estado · Locks: `p` PID, `n` proceso, `t` tipo, `m` modo, `f` ruta |
| Detalles del proceso | ↑/↓ desplazan; ←/→, `h`/`l` o Tab alternan entre los detalles y las variables de entorno; `a` abre las acciones; Esc, `q` o Backspace vuelven atrás |
| Acciones (tras `a`) | `k` matar, `t` terminar, `p` pausar, `r` reanudar, `n` renice; después, `y` confirma, y `n` o Esc cancelan. Renice pide en su lugar un valor nice (de −20 a 19): Enter lo aplica y Esc cancela |

También funciona con el mouse: haz clic en una fila para seleccionarla, doble clic para abrirla, clic en el encabezado de una columna para ordenar, y usa la rueda para desplazarte.

---

## 6. Ejemplos de salida

> 💡 ¿Prefieres aprender practicando? Estos ejemplos provienen de la máquina simulada del [tutorial interactivo en el navegador](https://pranshuparmar.github.io/witr/?lang=es), donde puedes ejecutarlos tú mismo, sin instalar nada.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

Nota: _La vista de árbol incluye los procesos hijos directos del objetivo (hasta 10) y resalta el proceso objetivo._

---

### 6.4 Varias coincidencias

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

Los nombres se buscan como subcadenas, así que `ssh` también encuentra todos los `sshd`. `witr ssh -x` solo busca el nombre completo (o un argumento completo), y `witr all ssh` explica todas las coincidencias (consulta [6.9](#69-todos-los-procesos-witr-all)).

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
```

`--file` encuentra los procesos que tienen un archivo abierto: un archivo de bloqueo, un log, una tubería con nombre o el servidor que hay detrás de un socket Unix (el servidor y las conexiones que aceptó, no sus clientes).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

Los flags de objetivo se pueden repetir y combinar, los resultados siguen el orden en que los escribiste y todos los modos de salida funcionan con varios objetivos. Un objetivo que falla muestra su error en su propia sección.

---

### 6.8 Advertencias, modo detallado y JSON

Las advertencias cierran el informe estándar (consulta 6.6). `--warnings` muestra solo las advertencias:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Todas las estructuras JSON se describen en [8.3 Salida JSON](#83-salida-json).
</details>

---

### 6.9 Todos los procesos (`witr all`)

`witr all` explica todos los procesos en ejecución en un momento dado, con la misma respuesta que witr da para un solo proceso. Los nombres y los filtros lo limitan a los procesos que coinciden, y todos los modos de salida funcionan con él. `--summary` muestra toda la máquina de un vistazo, con los procesos agrupados según lo que mantiene en ejecución a cada uno:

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

`--summary --tree` dibuja todos los procesos como un solo árbol, con una etiqueta que indica qué inició cada uno allí donde eso cambia:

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

Sin `--summary`, cada proceso recibe la salida del comando principal bajo un separador, como con varias entradas: el informe completo, o `--short` (una línea por proceso), `--tree`, `--warnings` (solo los procesos con advertencias) o `--env`. Algunos usos:

```bash
witr all nginx                      # todos los procesos de nginx, donde witr nginx te pediría elegir uno
witr all --source unknown --short   # lo que nada explica, una línea por proceso
witr all --listening                # todo lo que está en escucha y por qué se ejecuta
witr all --user postgres --since 1h # los procesos de un usuario iniciados en la última hora
witr all --parent 1234 --tree       # todo lo que inició un proceso, directamente o a través de otros
witr all --json | gzip > snapshot.json.gz   # una instantánea para guardar y revisar más tarde
```

witr no guarda ningún historial: almacenar y comparar instantáneas depende de ti. Consulta [7.1](#71-witr-all) para ver los filtros.

---

## 7. Flags y opciones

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

Los argumentos posicionales son nombres de procesos, que se buscan como subcadenas. Un proceso se busca primero por su propio nombre, y por su línea de comandos (el nombre de un script, un argumento) solo cuando ningún proceso tiene ese nombre. `--exact` busca un nombre completo, o un argumento o un segmento de ruta completo (`app.py` en `/srv/app.py`).

`--pid`, `--port` y `--container` también aceptan listas separadas por comas (`--pid 1234,5678`); `--file` acepta una sola ruta por flag, ya que una ruta puede contener comas.

`--container` busca por nombre, imagen, comando, proyecto o servicio de Compose del contenedor, o por su ID (o un prefijo de al menos 4 caracteres). Cuando solo coinciden contenedores detenidos, witr los nombra (código de salida `2`). Cada runtime tiene 10 segundos para responder; cuando uno no responde y nada más coincide, witr indica que no puede saberlo (código de salida `5`) en lugar de afirmar que no existe ningún contenedor.

Sin objetivo, witr abre la TUI. Sin terminal (un script, una tubería, CI), o con un modo de salida como `--json` pero sin objetivo, sale con el código `4` y pide un objetivo; `-i` con un modo de salida también sale con `4`.

El color solo se usa cuando la salida es una terminal. `--no-color`, o una variable de entorno `NO_COLOR` con cualquier valor, lo desactiva, también en la TUI.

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

- Los argumentos posicionales son nombres de procesos, que se buscan igual que en el comando principal.
- Repetir un filtro busca cualquiera de sus valores (`--user root --user www-data`); los distintos filtros deben cumplirse todos. Un valor vacío (`--pid "$PID"` con `PID` sin definir) es un error (código de salida `4`), nunca un filtro que coincide en silencio con todo.
- Los nombres, `--pid`, `--port`, `--file` y `--container` seleccionan los procesos de antemano, así que `witr all nginx` cuesta más o menos lo mismo que `witr nginx`.
- `--container` toma todos los procesos del contenedor. Necesita que se ejecuten en este host (Linux, jails de FreeBSD); para un contenedor en una VM (Docker Desktop, macOS, Windows), usa `witr --container <name>`.
- `--port` encuentra lo mismo que `witr --port`, incluido el contenedor que hay detrás de un puerto publicado.
- `--warnings` siempre limita la selección a los procesos con advertencias, sea cual sea la vista; `--summary --tree` dibuja un solo árbol.
- Se excluyen el propio witr y los hilos del kernel. Los procesos que no se pueden leer se listan al final (`Not read`), y una `Note` indica cuándo un filtro puede omitir procesos por falta de acceso, o señala un `--user` que no existe o un `--parent` que no está en ejecución.

---

## 8. Comportamiento de la salida

### 8.1 Códigos de salida

witr devuelve códigos de salida con significado para usarlos en scripts, pipelines de CI y monitorización:

| Código | Significado |
|------|---------|
| 0 | Correcto: proceso encontrado, sin advertencias |
| 1 | Advertencias: proceso encontrado, pero con una o más advertencias |
| 2 | No encontrado: ningún proceso, servicio o contenedor coincide |
| 3 | Permiso denegado: privilegios insuficientes (vuelve a intentarlo con sudo; consulta [9.2](#92-nota-sobre-permisos)) |
| 4 | Entrada no válida: argumentos incorrectos o coincidencia ambigua |
| 5 | Error interno: se produjo un fallo inesperado, o un runtime de contenedores no respondió a tiempo |
| 6 | Causa desconocida: proceso encontrado, pero no se puede rastrear qué lo inició (sus advertencias explican por qué). No se usa en Windows, donde esto es habitual |

Con varios objetivos, prevalece el resultado más grave. La causa desconocida se sitúa por encima de las advertencias, pero por debajo de cualquier fallo (de 2 a 5).

`witr all` sale con `0` siempre que se haya ejecutado, ya que casi todas las máquinas tienen algún proceso con advertencias. Sale con `2` cuando sus nombres, `--pid`, `--port`, `--file` o `--container` no coinciden con ningún proceso (`3` cuando puede que el proceso esté oculto para ti), con `4` ante una entrada no válida, y con `5` (o `3`) cuando no puede leer la lista de procesos. Con `--json`, stdout siempre contiene el documento de la instantánea, con el motivo en `Errors`.

#### Ejemplo de uso:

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

### 8.2 Secciones del informe estándar

#### Objetivo

Lo que preguntó el usuario.

#### Proceso

El ejecutable, el PID, el usuario, el comando, la hora de inicio y el número de reinicios (de systemd o del runtime de contenedores, con la política de reinicio del contenedor) y, para un proceso dentro de un contenedor, su contenedor, su imagen, sus puertos publicados y su proyecto de Compose. En Windows, el usuario muestra el nivel de integridad cuando no es el nivel Medium habitual (`(elevated)` para administrador); en Linux, una línea `Security` muestra el perfil de AppArmor o el contexto de SELinux de un proceso confinado.

Las horas se muestran en la zona horaria local; `TZ` permite elegir otra (`Europe/Berlin`, o una regla POSIX como `UTC+3`), excepto en Windows.

#### Por qué existe

Una cadena causal de ancestros que muestra cómo llegó a existir el proceso.
Este es el valor central de witr.

Cuando el proceso que lo inició ya ha terminado, la cadena marca la ruptura con `? (original parent exited)` en lugar de atribuírselo a quien lo haya adoptado.

#### Origen

El sistema principal responsable de iniciar o supervisar el proceso (en la medida de lo posible).

Ejemplos:

- Unidad de systemd con información de programación para servicios activados por temporizador (Linux)
- Servicio de launchd con detalles de programación/activación (macOS)
- Sesión SSH (con la IP remota y la terminal)
- Contenedor de Docker
- Gestor de procesos (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- Tarea de cron
- Shell interactivo (detecta sesiones de tmux/screen)
- Sandbox de Snap/Flatpak (Linux)

Una tarea de cron, o un programa que un gestor de procesos mantiene en ejecución, se atribuye a cron o a ese gestor; la descripción indica qué ejecuta a su vez al gestor (por ejemplo, `which systemd runs as cron.service`).

Una línea **Logs** indica dónde leer los logs del origen: `journalctl` para systemd, el comando `logs` del runtime para un contenedor, los archivos de salida de un trabajo de launchd o el registro unificado, el Visor de eventos para los servicios de Windows, `/var/log/messages` para rc.d, el log de cron, `pm2 logs <app>` o `supervisorctl tail <program>`.

Solo se selecciona **un origen principal**. Si el padre original ya ha terminado y nada del propio proceso (su contenedor, su unidad de servicio, su sesión o su trabajo de launchd) lo explica, el origen es `unknown` en lugar de una suposición; cuando el origen es init, se mantiene como `init`, con una nota de que init solo lo adoptó.

#### Contexto (en la medida de lo posible)

- Directorio de trabajo
- Nombre y rama del repositorio Git
- Sockets: primero los que están en escucha, cada uno con el número de conexiones que aceptó, y luego los demás sockets; una conexión se muestra como `local → remote`
- Dirección de enlace pública o privada

#### Advertencias

Observaciones no bloqueantes:

- El proceso es un zombi (defunct) o está detenido (estado T; suspendido en Windows)
- El proceso usa mucha CPU (más de 2 horas de tiempo de CPU en total) o mucha memoria (>1GB de RSS)
- El proceso escucha en una interfaz pública (0.0.0.0 o ::)
- El proceso se ejecuta como root
- Capacidades peligrosas de Linux en un proceso que no es root (CAP_SYS_ADMIN, CAP_SYS_PTRACE, etc.)
- El servicio o contenedor se ha reiniciado más de 5 veces
- No se detectó ningún supervisor ni gestor de servicios conocido
- El proceso padre original ha terminado, así que no se puede rastrear qué inició el proceso (se muestra en lugar de la anterior)
- El proceso lleva más de 90 días en ejecución
- El proceso se ejecuta desde un directorio de trabajo sospechoso (`/tmp` o `/var/tmp`, o `/` si no lo inició ningún gestor de servicios)
- El proceso ejecuta un binario ubicado en un directorio temporal (`/tmp`, `/var/tmp` o `/dev/shm`)
- El contenedor no tiene ningún healthcheck configurado
- El nombre del servicio y el del proceso no coinciden (no se aplica a los servicios de Windows, cuyos nombres no son nombres de programas)
- El proceso se ejecuta desde un binario eliminado
- Indicios de inyección de bibliotecas (`LD_PRELOAD` en Linux y FreeBSD, `DYLD_*` en macOS)

---

### 8.3 Salida JSON

`--json` está pensado para scripts y herramientas, y su salida es un contrato:

- **Estable:** los nombres de los campos, su significado y sus tipos. Las nuevas versiones pueden añadir campos, así que ignora los que no reconozcas.
- **Fuera del contrato:** el orden de los campos, los espacios en blanco y la redacción del texto legible para humanos (`Error`, `Note`, `Description` y los mensajes de advertencia). Básate en los campos y en los códigos de salida, no en las frases.
- **Los valores vacíos** pueden ser `null`, una lista vacía u omitirse.
- **Los cambios incompatibles** (renombrar, eliminar o cambiar el tipo de un campo) solo se publican en una versión cuyas notas los mencionen expresamente. Una prueba fija todos los campos de todas las estructuras, así que un renombrado accidental hace fallar la compilación.

| Comando | Salida |
|---------|--------|
| `witr <target> --json` | El informe completo: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` y el resto. Las variables de entorno no se incluyen: usa `--env --json` |
| `--short --json` | Una lista de `{PID, Command}` desde el inicio de la cadena hasta el proceso, con `PPID` y `ParentExited` donde el proceso que lo inició ya ha terminado; la entrada del propio proceso también indica el `Target` al que responde |
| `--tree --json` | `{Target, Ancestry, Children}`, cada uno una lista de las mismas entradas |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Un contenedor cuyos procesos no son visibles | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; aquí `Target` es una etiqueta de texto (`container <name>` o `port <n>`), no `{Type, Value}` |
| Una búsqueda fallida | `{Target, Error}`, más `Matches` cuando el objetivo era ambiguo |
| Varios objetivos | Una lista de lo anterior, una entrada por objetivo, en el orden indicado |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` tiene una entrada por proceso, en orden de PID, con la estructura del modo usado (las de `--short`, `--tree`, `--warnings` y `--env`, sin `Target`; en el informe completo, `Target` es el PID). `Total` cuenta todos los procesos antes de filtrar; `Errors` enumera los procesos que no se pudieron leer (`{PID, Command, Error}`), los objetivos que no encontraron nada (`{Target, Error}`) o el motivo por el que no se pudo iniciar la ejecución; `Notes` indica lo que los resultados pueden omitir por falta de acceso |
| `witr all --summary --json` | Lo mismo, con `Sources` en lugar de `Processes`: un `{Type, Name, Count, PIDs, WarningPIDs, Commands}` por origen |
| `witr all --summary --tree --json` | Lo mismo, con `Tree` en lugar de `Processes`: `{PID, Command, Source, Warnings, Children}` anidados, con `PPID` y `ParentExited` donde el padre ha terminado, y `Context` en los ancestros que se muestran solo para conectar los procesos que coincidieron |

---

## 9. Plataformas compatibles

- **Linux** (x86_64, arm64, loong64) - Compatibilidad completa (`/proc`).
- **macOS** (x86_64, arm64) - Usa `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - API nativas de Win32 (ToolHelp32, PSAPI, Service Control Manager). Sin dependencia de PowerShell ni de WMI.
- **FreeBSD** (x86_64, arm64) - Lee las tablas de procesos del kernel (`kern.proc.*`, `kern.lockf`) y usa `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Matriz de compatibilidad de funciones

| Función | Linux | macOS | Windows | FreeBSD | Notas |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Selección de procesos** |
| Por nombre | ✅ | ✅ | ✅ | ✅ | |
| Por PID | ✅ | ✅ | ✅ | ✅ | |
| Por puerto | ✅ | ✅ | ✅ | ✅ | |
| Por archivo | ✅ | ✅ | ✅ | ✅ | |
| Por contenedor | ✅ | ✅ | ✅ | ✅ | Necesita la CLI del runtime en el PATH. |
| Entradas múltiples/combinadas | ✅ | ✅ | ✅ | ✅ | |
| Coincidencia exacta | ✅ | ✅ | ✅ | ✅ | |
| Línea de comandos completa | ✅ | ✅ | ✅ | ✅ | |
| Hora de inicio del proceso | ✅ | ✅ | ✅ | ✅ | |
| Directorio de trabajo | ✅ | ✅ | ✅ | ✅ | |
| Variables de entorno | ✅ | ⚠️ | ⚠️ | ✅ | macOS mantiene privadas las de sus propios programas (`/bin/zsh`); Windows oculta las de los procesos protegidos incluso a los administradores. |
| **Red** |
| Puertos en escucha | ✅ | ✅ | ✅ | ✅ | |
| Conexiones (extremo remoto) | ✅ | ✅ | ✅ | ✅ | |
| Direcciones de enlace | ✅ | ✅ | ✅ | ✅ | |
| Resolución puerto → PID | ✅ | ✅ | ✅ | ✅ | |
| Puerto → contenedor (alternativa) | ✅ | ✅ | ✅ | ✅ | Un puerto ocupado por el PID 1 (activación por socket), por un reenviador de puertos de contenedores (`docker-proxy`, Docker Desktop, Podman, RootlessKit) o por ningún proceso se rastrea hasta el servicio o contenedor que hay detrás. |
| **Detección de servicios** |
| Gestor de servicios | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Servicios, FreeBSD: rc.d |
| Descripción del servicio | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: cabecera de `rc` |
| Origen de la configuración | ✅ | ✅ | ✅ | ✅ | Linux: archivo de unidad, macOS: plist, Windows: clave del Registro, FreeBSD: script rc |
| Ubicación de los logs | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: archivos de salida de launchd o el registro unificado, Windows: Visor de eventos, FreeBSD: `/var/log/messages`; contenedores y PM2 en todas las plataformas. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Contenedores | ✅ | ✅ | ✅ | ✅ | Docker (con Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima en macOS y Linux; Incus, LXC y LXD en Linux; jails en FreeBSD; `container` de Apple en macOS. |
| Detección de sesiones SSH | ✅ | ✅ | ✅ | ✅ | Detecta la IP remota y la terminal. |
| Detección de tmux/screen | ✅ | ✅ | ❌ | ✅ | Muestra el nombre de la sesión en el origen. |
| Detección de programaciones | ✅ | ✅ | ❌ | ❌ | Linux: temporizadores de systemd, macOS: intervalos/calendario de launchd. |
| Número de reinicios | ✅ | ⚠️ | ⚠️ | ⚠️ | Servicios de systemd en Linux; contenedores allí donde se ejecute Docker, Podman, nerdctl o Kubernetes. En FreeBSD, solo los contenedores de Podman de root buscados con `--container`. |
| Detección de padre terminado | ✅ | ✅ | ⚠️ | ✅ | Windows marca la ruptura pero no emite advertencia, ya que es habitual que sus lanzadores terminen. |
| Detección de Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Salud y diagnóstico** |
| Detección del uso de CPU | ✅ | ✅ | ✅ | ✅ | |
| Detección del uso de memoria | ✅ | ✅ | ✅ | ✅ | |
| Detección del estado de salud | ✅ | ✅ | ✅ | ✅ | |
| Archivos abiertos / identificadores | ✅ | ⚠️ | ⚠️ | ✅ | macOS y Windows: solo el recuento. |
| Bloqueos de archivos | ✅ | ✅ | ❌ | ✅ | macOS: sin acceso total al disco, no se comprueban los archivos de carpetas protegidas por privacidad (Escritorio, Documentos, Descargas, iCloud), de otros volúmenes ni de sistemas de archivos de red; una nota indica cuántos hay. FreeBSD: 13.2 y posteriores. |
| Detección de binarios eliminados | ✅ | ✅ | ✅ | ✅ | Advierte si falta el ejecutable. |
| Advertencias de capacidades | ✅ | ❌ | ❌ | ❌ | Advierte sobre capacidades peligrosas en procesos que no son root. |
| Contexto de seguridad | ✅ | ❌ | ✅ | ❌ | Linux: perfil de AppArmor o contexto de SELinux; Windows: nivel de integridad (elevated, system, low). |
| **Contexto** |
| Detección de repositorio/rama de Git | ✅ | ✅ | ✅ | ✅ | |
| **Modo interactivo (TUI)** |
| Pestaña Processes | ✅ | ✅ | ✅ | ✅ | |
| Pestaña Ports | ✅ | ✅ | ✅ | ✅ | |
| Pestaña Containers | ✅ | ✅ | ✅ | ✅ | |
| Pestaña Locks | ✅ | ✅ | ❌ | ✅ | El conmutador (`a`) muestra todos los archivos abiertos. |
| Detalles del proceso | ✅ | ✅ | ✅ | ✅ | |
| Acciones sobre procesos | ✅ | ✅ | ✅ | ✅ | Windows: terminar equivale a matar; renice establece la clase de prioridad. |

**Leyenda:** ✅ Compatibilidad completa | ⚠️ Compatibilidad parcial/limitada | ❌ No disponible

---

### 9.2 Nota sobre permisos

#### Linux/FreeBSD

witr inspecciona directorios del sistema que pueden requerir permisos elevados.

Si no ves la información esperada, intenta ejecutar witr con sudo:

```bash
sudo witr [your arguments]
```

En Linux sin root, un puerto ocupado por un proceso de otro usuario muestra a qué usuario pertenece, pero no el proceso; y cuando ningún proceso que puedas ver tiene abierto un archivo que no es tuyo, witr indica que puede tenerlo abierto un proceso de otro usuario (código de salida `3`). FreeBSD muestra los sockets de todos los usuarios sin root, salvo que `security.bsd.see_other_uids` o `see_other_gids` valgan 0, o que `see_jail_proc` valga 0 mientras se ejecuta una jail: en ese caso witr indica qué sockets no puede ver y sale con `2` (con sudo puedes comprobarlo). Con root, un puerto que ningún proceso ocupa se notifica como no encontrado (código de salida `2`): en WSL, eso suele ser un proceso de otra distribución, ya que todas las distribuciones comparten la misma red. Los contenedores rootless de Podman y nerdctl pertenecen al usuario que los ejecuta: con `sudo`, witr consulta el runtime de ese usuario además del de root, y como root sin `sudo`, el runtime de cada usuario que tenga contenedores rootless en ejecución. En FreeBSD, donde Podman no tiene modo rootless, witr solo ejecuta Podman como root.

Dentro de un contenedor, root suele ejecutarse sin `CAP_SYS_PTRACE`, así que Linux le oculta los detalles de los procesos de otros usuarios igual que a cualquier otro; en ese caso witr menciona esa capacidad en lugar de sudo (código de salida `3`). Inicia el contenedor con `--cap-add SYS_PTRACE` para que witr pueda ver todos los procesos.

#### macOS

Algunas operaciones pueden requerir permisos elevados:

```bash
sudo witr [your arguments]
```

Nota: debido a la Protección de la Integridad del Sistema (SIP) de macOS, es posible que algunos detalles de los procesos del sistema no estén accesibles ni siquiera con sudo.

Sin root, witr lee por sí mismo las tablas de sockets de macOS, así que ve los sockets en escucha de todos los usuarios. macOS 27 se los oculta a una copia de witr que solo tiene firma ad hoc o que está autofirmada (una copia de `go install` o `go build`, o una que se haya vuelto a firmar), a una que se ejecute bajo un programa con firma ad hoc (como un tmux compilado con Homebrew) y a la compilación para Intel bajo Rosetta (usa la compilación arm64); en ese caso witr indica que los sockets de otros usuarios están ocultos (código de salida `3`). macOS también mantiene privados los entornos de sus propios programas (como `/bin/zsh`), y `--env` lo indica.

#### Ejecutar witr como root (Linux, macOS, FreeBSD)

Cuando witr se ejecuta como root, solo lanza como root los programas auxiliares, como `docker`, `crictl` o `tmux`, que estén en carpetas que únicamente root puede modificar, e ignora las copias que haya en la carpeta de Homebrew o en tu directorio personal. Si no hay una copia así, los ejecuta como el usuario que ejecutó `sudo` (y sin `sudo`, no los ejecuta en absoluto). En un Mac, eso significa que el `docker` de Docker Desktop se ejecuta como tú con `sudo`, que es donde están tus contenedores.

No permitas que nadie ejecute witr con `sudo` sin contraseña a menos que estés dispuesto a confiarle el acceso root: su modo interactivo puede detener o pausar cualquier proceso.

#### Windows

Para ver los detalles de los procesos de otros usuarios y de los servicios del sistema, ejecuta la terminal como **Administrador**.

```powershell
# Ejecutar en una sesión de PowerShell como administrador
.\witr.exe [your arguments]
```

Windows no indica si un socket UDP está conectado, así que un socket UDP en el puerto 49152 o superior, el rango que Windows asigna a los clientes, no se cuenta como en escucha (no genera la advertencia de interfaz pública ni coincide con `witr all --listening`).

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
