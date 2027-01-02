<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · **Español** · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Esta es una traducción del [README en inglés](../README.md), que es la referencia y puede ser más reciente.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### ¿Por qué se está ejecutando esto? ¿Y por qué aquello no?

Pregunta por un puerto, un proceso, un contenedor o un archivo.<br>
witr te dice qué lo inició, qué lo gestiona y dónde están sus logs.<br>
[`witr all`](#toda-la-máquina-de-una-vez) hace lo mismo con todo lo que se está ejecutando, de una sola vez.<br>
Y cuando algo *no* se está ejecutando, [`witr down`](#cuando-no-se-está-ejecutando) te dice cómo terminó y qué le impide funcionar.

[![Última versión](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Acción setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Plataformas](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#plataformas)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr en Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repositorio de Go del mes en Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN del mes en Hacker News, diciembre de 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - ¿Por qué se está ejecutando esto? Rastrea procesos, puertos, contenedores o archivos. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Instalación](#instalación) &nbsp;·&nbsp; [Preguntas que responde](#hazle-una-pregunta) &nbsp;·&nbsp; [Panel](#el-panel) &nbsp;·&nbsp; [Agentes de IA](#para-agentes-de-ia) &nbsp;·&nbsp; [GitHub Actions](#en-github-actions) &nbsp;·&nbsp; [Referencia rápida](#referencia-rápida)

<a href="https://pranshuparmar.github.io/witr/?lang=es"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 muestra el informe del proceso node (pid 14233), iniciado hace 2 días por la cadena systemd, PM2, node. Su origen es pm2, que systemd ejecuta como pm2-pranshu.service. El informe también indica sus logs, su carpeta de trabajo, su repositorio de Git y sus conexiones.">
</picture></a>

**Pruébalo en tu navegador:** [un recorrido guiado](https://pranshuparmar.github.io/witr/?lang=es) o [una máquina Linux real](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Una pregunta en lugar de cinco

El puerto 5000 está ocupado y quieres saber qué lo ocupa. Normalmente, la búsqueda va así:

```bash
sudo lsof -i :5000         # node, PID 14233. ¿Qué node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. ¿Quién lo inició?
docker ps                  # no es un contenedor
systemctl status node      # tampoco es un servicio con ese nombre
sudo kill 14233            # y al momento está de vuelta, con un PID nuevo
```

`witr --port 5000` lo responde de una sola vez, como en la imagen de arriba: lo inició PM2, y systemd ejecuta PM2 como `pm2-pranshu.service`. Por eso, lo que lo detiene es `pm2 stop`, no `kill`. El comando es el mismo en Linux, macOS, Windows y FreeBSD.

<details>
<summary>El informe de la imagen, como texto</summary>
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

witr conoce systemd, launchd, los servicios de Windows y rc.d; Docker, Podman, Kubernetes y otros contenedores; cron; gestores de procesos como PM2 y supervisord; inicios de sesión por SSH, tmux y shells normales.

- **Solo lee.** No detiene ni cambia nada, a menos que se lo pidas en el [panel](#el-panel).
- **No envía nada a ninguna parte.** Sin telemetría y sin registros propios: todas las respuestas salen de lo que el sistema ya sabe.
- **Es un solo archivo.** Un binario estático, sin dependencias, que funciona sin root.
- **No se inventa nada.** Cuando falta un eslabón de la cadena, lo dice.

¿Quieres saber cómo surgió? [Lee la historia](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Instalación

**Linux, macOS y FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

En FreeBSD hace falta antes `pkg install bash curl`. O instala el propio witr con `pkg install witr`.

**Windows**, en PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, en macOS y Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian y Ubuntu**, desde el repositorio apt del propio witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Más sobre el repositorio apt</b>: en un Dockerfile, versiones compatibles, actualizaciones</summary>
<br>

En un Dockerfile, ejecuta los comandos anteriores sin `sudo`, después de `apt-get install -y curl ca-certificates`, y termina con `apt-get install -y witr`.

El repositorio sirve para Debian 11, Ubuntu 20.04 y versiones posteriores, así como para sus derivadas, en todos los procesadores para los que se compila witr. `sudo apt upgrade` mantiene witr actualizado.

Debian testing y Ubuntu 26.04 también incluyen witr en sus propios repositorios (`sudo apt install witr`), normalmente en una versión más antigua.
</details>

<details>
<summary><b>Todos los gestores de paquetes</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise y más</summary>
<br>

| | Comando | Versión |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · cualquier Linux | [descarga el archivo](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · cualquier sistema | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay gentoo-zh](https://github.com/gentoo-zh/overlay) | [tres comandos](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr` y luego `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

La mayoría los mantienen voluntarios, así que algunos van una o dos versiones por detrás. [Repology](https://repology.org/project/witr/versions) muestra la versión de witr en las distintas distribuciones.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Ejecutar sin instalar</b>: con Nix, Pixi o pkgx, o descargando un único archivo</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Si no tienes ninguno de ellos, [descarga el propio programa](../docs/install.md#without-installing), un único archivo, y ejecútalo desde donde esté. Borra el archivo cuando termines: witr no deja nada más.
</details>

<a id="with-an-ai-coding-agent"></a>

**Con un agente de IA para programación** (Claude Code, Codex, Cursor y otros): pégale esto, y él mismo instala witr y aprende a usarlo.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Los pasos para instalarlo a mano, cómo comprobar la firma de una descarga, el autocompletado del shell y cómo desinstalar witr están en [Cómo instalar witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Hazle una pregunta

| Te preguntas | Escribes |
|------------|----------|
| ¿Qué está usando el puerto 8080? | `witr --port 8080` |
| ¿Por qué se está ejecutando nginx? | `witr nginx` |
| ¿Qué es el proceso 14233? | `witr --pid 14233` |
| ¿Qué proceso tiene en uso este archivo, este log o este bloqueo? | `witr --file /var/lib/dpkg/lock` |
| ¿Qué es este contenedor y dónde está su archivo de Compose? | `witr --container api` |
| ¿Por qué se detuvo mi servicio? | `witr certbot` |
| Hay un `certbot` en ejecución, pero ¿qué pasó con el que falló? | `witr down certbot` |
| ¿Qué falló mientras yo no estaba? | `witr down` |
| ¿Qué está a la escucha en esta máquina? | `witr all --listening --summary --tree` |
| ¿Qué inició la gente por SSH? | `witr all --source ssh` |
| ¿Qué inició `deploy` en la última hora? | `witr all --since 1h --user deploy` |
| ¿Qué procesos no se pueden rastrear? | `witr all --source unknown` |
| ¿Puedo simplemente echar un vistazo? | `witr` |

Pregunta varias cosas a la vez combinándolas: `witr nginx --port 5432 --pid 8123`. Después elige cuánto quieres leer:

| Añade | Obtienes |
|-----|---------|
| `--short` | Solo la cadena, en una línea: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | La cadena en forma de árbol, con los hijos del proceso consultado |
| `--verbose` | El informe, más CPU, memoria, E/S, hilos, archivos abiertos, bloqueos y procesos hijos |
| `--warnings` | Solo sus advertencias y notas |
| `--env` | Sus variables de entorno, que pueden contener contraseñas o tokens |
| `--json` | El informe en JSON, para [scripts](#json) y agentes de IA. La memoria y la E/S se añaden con `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Cuando no se está ejecutando

A veces, la respuesta a "¿por qué se está ejecutando esto?" es que no se está ejecutando. Entonces witr busca cómo terminó:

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

Debajo aparece la última salida del propio programa. El [código de salida](#códigos-de-salida) es 2, como con todo lo que no se está ejecutando.

Si hay otra cosa con ese nombre que sí se está ejecutando, witr explica esa y añade una línea sobre la que falló. `witr down certbot` mira solo lo que no se está ejecutando y explica por completo hasta diez coincidencias, o todas con `--verbose`.

`witr down` sin un nombre lista todo lo que, desde que arrancó el sistema, falló, se cerró de forma inesperada o fue terminado a la fuerza y no ha vuelto a ejecutarse:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr no guarda ningún registro para esto. Lee lo que el sistema ya tiene: el gestor de servicios, sus logs, los mensajes del kernel, los informes de fallos y los runtimes de contenedores. Cuando ninguno de ellos lo sabe, [witr tampoco](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Toda la máquina de una vez

`witr all` explica todos los procesos, o los que coinciden con un nombre o un filtro. Esto es todo lo que está a la escucha en un pequeño servidor web, y qué lo inició:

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

Aquí hay dos cosas que merecen atención: la API de Docker escucha en todas las interfaces de red (`:2375`), y la sesión SSH de alguien sigue sirviendo una carpeta en el puerto 8000. Para eso sirve esta vista. En JSON, `witr all --listening --summary --json` da lo mismo, con los `Ports` de cada origen. Para conservar una instantánea y compararla más adelante, guarda la salida de `witr all --json`.

### Cuando no está seguro

**Varios programas tienen ese nombre.** witr muestra qué inició cada uno y te deja elegir:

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

Un servidor y los workers que inició cuentan como uno solo: verás el servidor y los PID de los workers.

**Nada tiene ese nombre.** witr sugiere el comando que quizá querías escribir:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Lo que lo inició ya terminó.** La cadena dice `? (original parent exited)`, y witr busca lo que queda: la sesión de usuario, el servicio y lo que el propio entorno del proceso dice sobre dónde se inició, como un script de npm, un agente de IA o un trabajo de CI.

En [witr en detalle](../docs/reference.md) se explica cómo se comparan los nombres, junto con todas las demás reglas.

<a id="5-interactive-mode-tui"></a>

## El panel

`witr` sin nada más lo abre. Añade `-i` para abrirlo en algo concreto: `witr -i nginx` o `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="El panel: pestañas para procesos, puertos, contenedores, bloqueos y lo que está caído; una lista de procesos con su uso de CPU y memoria y, al lado, el origen, los ancestros y el comando del que está seleccionado.">
</picture></p>

- **Cinco pestañas:** procesos, puertos, contenedores, bloqueos de archivos (no en Windows) y lo que está caído. Se actualizan solas.
- **Enter** abre el informe completo. **/** busca, **Tab** pasa de una zona de la pantalla a otra y **?** muestra todas las teclas de la pantalla en la que estás. También funciona con el mouse.
- **a** sirve para detener, pausar o reanudar un proceso, o cambiar su prioridad (renice), tras una confirmación que indica de qué proceso se trata. witr no actúa sobre sí mismo ni sobre el shell en el que se ejecuta.

Las teclas, y cómo se comporta cada pestaña, están en [Modo interactivo](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Para agentes de IA

Los agentes de programación se topan todo el día con puertos ocupados y servidores de desarrollo olvidados, y van componiendo la respuesta con `lsof`, `ps` y `docker ps`. witr responde en una sola llamada, con un JSON [descrito campo por campo](#json) y un código de salida que dice qué ocurrió.

Si witr aún no está instalado, basta [una frase](#with-an-ai-coding-agent) para que el agente lo instale y lea su guía. Si ya lo está, elige lo que más te convenga.

<a id="official-agent-skill"></a>

### Una skill

Le enseña al agente qué comando conviene en cada caso, cómo leer la respuesta y a preguntar antes de detener nada:

- Claude Code: `/plugin marketplace add pranshuparmar/witr` y luego `/plugin install witr@witr`
- Otros agentes: copia [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) en la carpeta de skills del agente
- En cualquier parte: `witr skill` imprime la guía de la versión de witr que tienes, sin usar la red. Para guardarla: `witr skill > SKILL.md` o, en Windows PowerShell 5.1, `cmd /c "witr skill > SKILL.md"`

### Servidor MCP

Para aplicaciones compatibles con el [Model Context Protocol](https://modelcontextprotocol.io). Preguntas con tus propias palabras: "¿qué hay en el puerto 3000?", "¿por qué se detuvo nginx en web1?". En Claude Code:

```bash
claude mcp add witr -- witr mcp
```

En la mayoría de las demás aplicaciones se añade en los ajustes. La segunda entrada consulta otra máquina, a través del acceso SSH que ya usas (con una clave SSH, porque la aplicación no puede escribir una contraseña):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Ofrece tres herramientas, `explain`, `list` y `down`, y las tres solo leen. No abre ningún puerto, nunca muestra variables de entorno y tiene los permisos del usuario que ejecuta la aplicación. La aplicación sí ve las líneas de comandos, que a veces contienen contraseñas o tokens. [Más información](../docs/reference.md#mcp-server).

### Una nota para tu proyecto

<details>
<summary>Qué poner en <code>AGENTS.md</code> o <code>CLAUDE.md</code> para que los agentes se acuerden de witr</summary>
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

[llms.txt](../llms.txt) enumera la documentación de witr en Markdown puro.

<a id="4-using-witr-in-github-actions"></a>

## En GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) instala witr en ejecutores Linux, macOS y Windows. Cuando una prueba falla porque algo ya ocupa su puerto, el log dice entonces qué es:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` evita que el [código de salida](#códigos-de-salida) del propio witr haga fallar el paso. setup-witr tiene [más recetas](https://github.com/pranshuparmar/setup-witr#recipes), como listar lo que un trabajo dejó en ejecución en un ejecutor autohospedado.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Referencia rápida

### Opciones

```text
witr <name>                  la coincidencia más cercana; con -x, --exact, solo el nombre completo
  -o, --port <number>        quién usa este puerto
  -p, --pid <number>         este proceso
  -f, --file <path>          quién tiene en uso este archivo
  -c, --container <name>     este contenedor
      --short, --tree, --verbose, --warnings, --env, --json     cuánto se muestra
  -i, --interactive          abre el panel

witr all                     todos los procesos, o los que cumplen todos los filtros que indiques:
                             un nombre, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              agrupados por lo que los inició; con --tree, en un solo árbol
      --short, --tree, --verbose, --env, --json     cuánto se muestra

witr down                    lo que terminó mal y sigue caído
witr down <name>             todo lo de ese nombre que no se está ejecutando
      --since 1d             solo lo que terminó en ese plazo
      --short, --verbose, --json     cuánto se muestra

witr skill, witr mcp         para agentes de IA
witr completion <shell>      para bash, zsh, fish y powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Los objetivos se pueden repetir y combinar. Todos menos `--file` aceptan también una lista: `--port 80,443`.
- El color es solo para terminales. `--no-color` o `NO_COLOR` lo desactiva, y `--force-color` lo conserva en una tubería, para `less -R` o [fzf](../docs/reference.md#fzf-and-skim).
- Un proceso que se llame como uno de los comandos de witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`) necesita `--` delante: `witr -- down`.

Todas las opciones están en la [referencia de la CLI](../docs/cli/witr.md) y en `man witr`.

<a id="81-exit-codes"></a>

### Códigos de salida

| Código | Significado |
|:----:|---------|
| 0 | Encontrado, y nada parece ir mal |
| 1 | Encontrado, con advertencias |
| 2 | No encontrado, o no se está ejecutando, aunque witr pueda decir cómo terminó. Si es posible que solo esté oculto para ti, el mensaje lo dice |
| 3 | Está ahí, o puede que esté, pero el sistema o un runtime de contenedores no te deja verlo, como un puerto que ocupa el proceso de otro usuario: vuelve a intentarlo con `sudo` |
| 4 | Entrada no válida, o varios programas coinciden igual de bien |
| 5 | Algo falló, o un runtime de contenedores, un disco de red o el `lsof` de macOS no respondió a tiempo |
| 6 | Encontrado, pero no se puede rastrear qué lo inició |

Con varios objetivos, cuenta el resultado más grave; el 6 está por encima del 1 y por debajo de los demás. `witr all` sale con 0 siempre que se haya ejecutado, salvo que los objetivos que recibió no coincidan con nada (2, o 3 cuando puede que estén ocultos). `witr down` sale con 1 cuando algo terminó mal y sigue caído, con 0 cuando no hay nada así, y con 2 cuando recibió un nombre con el que no coincide nada.

<a id="82-standard-output-sections"></a>

### Advertencias y notas

Las **advertencias** son señales de que algo va mal. Hacen que el código de salida sea 1, o 6 cuando no se puede rastrear qué inició el proceso:

- un proceso zombi o detenido
- más de 5 reinicios automáticos
- ningún gestor de servicios ni supervisor detrás del proceso
- el proceso que lo inició ya terminó
- un programa que se borró después de iniciarse, o que se ejecuta desde una carpeta temporal
- `LD_PRELOAD` o `DYLD_*` definidas, lo que puede inyectar una biblioteca

Las **notas** son datos que conviene saber, pero normales: ejecución como root, escucha en todas las interfaces, un contenedor sin healthcheck, más de 90 días en ejecución y [algunas más](../docs/reference.md#warnings-and-notes).

[Cómo leer el informe](../docs/reference.md#reading-the-report) explica cada línea.

<a id="83-json-output"></a>

### JSON

`--json` funciona con todas las vistas. Esto es `witr --port 5000 --json`, solo con los campos que responden a la mayoría de las preguntas:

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

`Source` es lo que gestiona el proceso, y `Ancestry`, la cadena que lo inició, desde el primer proceso hasta este.

Una búsqueda sin una respuesta única también devuelve JSON: `{Target, Error}`, con `Matches` cuando hay varios entre los que elegir, `Suggestions`, con lo que quizá querías decir, y `NotRunning`, que dice cómo terminó. Cada entrada de este último tiene un `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` o `ended`), una `Chain` con lo que llevó a ese final y su `LastOutput`. [Todas las estructuras](../docs/reference.md#json-shapes) están descritas con sus campos.

La salida es un contrato:

- **Los nombres, los tipos y los significados de los campos no cambian.** Las nuevas versiones solo añaden campos, así que ignora los que no conozcas. Cualquier otro cambio se anunciaría expresamente en las notas de la versión.
- **La redacción puede cambiar.** Básate en los campos y en los códigos de salida, no en el texto de los errores, las notas, las advertencias o las descripciones.
- **Cada documento indica su esquema.** `$schema`, el primer campo, es la dirección de un [JSON Schema](https://json-schema.org) que dice qué significa cada campo.
- **Ausente no es cero.** Un número que witr no pudo leer se omite; un 0 es un 0 real, con una [excepción](../docs/reference.md#json-shapes). Una lista sin elementos es `[]` o se omite, nunca es `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Plataformas

**Linux** en x86_64, arm64, loong64, x86 de 32 bits y ARM de 32 bits (ARMv6 y posteriores). **macOS, Windows y FreeBSD** en x86_64 y arm64.

Todos los tipos de búsqueda funcionan en los cuatro sistemas, al igual que la cadena, los gestores de servicios y de procesos, los contenedores, los inicios de sesión por SSH, los sockets, Git, las advertencias, JSON y el panel. Lo demás depende de lo que ofrezca cada sistema:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Por qué algo no se está ejecutando, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: sin la última salida. FreeBSD: un servicio que termina por sí mismo, o que root detiene sin `sudo`, no deja constancia |
| Cómo terminó la ejecución anterior | ✅ | ✅ | ✅ | ◐ | FreeBSD: solo contenedores |
| Tareas de cron | ✅ | ✅ | – | ✅ | Windows: las tareas del Programador de tareas no se reconocen como tales |
| Programaciones | ✅ | ✅ | – | – | Temporizadores de systemd, intervalos y calendarios de launchd |
| Ajuste de reinicio | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, acciones de recuperación. El de los contenedores, en todos los sistemas |
| Número de reinicios | ✅ | ◐ | ◐ | ◐ | Linux: servicios y contenedores. Los demás: contenedores |
| Ubicación de los logs | ✅ | ✅ | ◐ | ✅ | Windows: el Visor de eventos, no los archivos en los que escribe un proceso |
| Variables de entorno | ✅ | ◐ | ◐ | ✅ | macOS y Windows mantienen privadas las de los programas protegidos |
| Bloqueos de archivos | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 y posteriores |
| Archivos abiertos (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: el recuento y los diez primeros. Los demás: el recuento |
| De qué usuario era la sesión que lo inició, como con `sudo` | ✅ | – | – | ✅ | |
| Qué clave SSH se usó para iniciar sesión | ✅ | ◐ | – | ✅ | Con `sudo`; en macOS, además, con `--verbose` |
| Sesión de tmux o screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capacidades elevadas | ✅ | – | – | – | |
| Pausar, cambiar la prioridad (renice) y enviar señales | ✅ | ✅ | ◐ | ✅ | Windows: no hay hang up ni interrupt, y Terminate hace lo mismo que Kill |

✅ sí &nbsp; ◐ en parte &nbsp; – no

Contenedores: Docker, Podman, nerdctl y Kubernetes en todos los sistemas; Colima en Linux y macOS; Incus, LXC y LXD en Linux; jails en FreeBSD; `container` de Apple en macOS.

<a id="92-permissions-note"></a>

### Permisos

witr funciona sin root, pero el sistema puede ocultarle los procesos de otros usuarios. Cuando eso afecta a la respuesta, witr lo dice, y `sudo` (o una terminal abierta como Administrador) suele mostrar el resto.

- **`sudo: witr: command not found`:** sudo no busca en la carpeta donde está witr. Usa en su lugar `sudo "$(command -v witr)"`.
- **Dentro de un contenedor,** es posible que ni siquiera root vea los procesos de otros usuarios. Inicia el contenedor con `--cap-add SYS_PTRACE`.
- **Para saber por qué algo no se está ejecutando en Linux,** hace falta `sudo`, o pertenecer al grupo `adm` o `systemd-journal`, para leer el journal del sistema.

Lo que oculta cada sistema está en [Qué puede ver witr](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Ahora ya sabes por qué se está ejecutando esto. Y por qué aquello no.**

¿witr se equivocó o no supo responder? [Abre una issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Las preguntas y las ideas son bienvenidas en [Discussions](https://github.com/pranshuparmar/witr/discussions), y el código, en [pull requests](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Seguridad](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Zona de pruebas](https://pranshuparmar.github.io/witr/?lang=es) &nbsp;·&nbsp; [Máquina Linux real](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
