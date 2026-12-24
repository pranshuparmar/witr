<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · **Português (Brasil)** · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Esta é uma tradução do [README em inglês](../README.md), que é a referência e pode estar mais atualizado.</sub>

# witr

### Por que isso está rodando?
Rastreie qualquer processo, porta, contêiner ou arquivo até a cadeia exata que o iniciou.<br>
Um só comando, JSON legível por máquina ou uma [TUI interativa](#5-modo-interativo-tui).

[![Última versão](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Plataformas](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-suporte-a-plataformas) <br> [![Gerenciadores de pacotes](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr no Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repositório Go do mês no Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN do mês no Hacker News, dezembro de 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Por que isso está rodando? Rastreie processos, portas, contêineres ou arquivos. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-todos-os-processos-witr-all) para todos os processos &nbsp;·&nbsp; 🤖 [**Agentes de IA**](#3-usando-o-witr-com-agentes-de-programação-com-ia) com JSON e skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-usando-o-witr-no-github-actions) com setup-witr

### 🎮 [**Experimente o witr no navegador →**](https://pranshuparmar.github.io/witr/?lang=pt-BR)
*Investigue uma máquina Linux simulada em um tutorial guiado ou em um sandbox livre, sem instalar nada.*<br>
*Ou rode o witr real em uma [**máquina Linux real dentro de uma aba do seu navegador**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=pt-BR"><img width="1232" alt="A TUI interativa do witr, witr all --listening --summary --tree mostrando o que iniciou cada processo em escuta, witr --port 5000 --short rastreando uma porta até o node via PM2, e um workflow do GitHub Actions usando o setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Objetivo**](#1-objetivo) • [**Instalação**](#2-instalação) • [**Agentes de IA**](#3-usando-o-witr-com-agentes-de-programação-com-ia) • [**GitHub Actions**](#4-usando-o-witr-no-github-actions) • [**TUI**](#5-modo-interativo-tui)
<br>
[**Exemplos**](#6-exemplos-de-saída) • [**Flags**](#7-flags-e-opções) • [**Comportamento da saída**](#8-comportamento-da-saída) • [**Plataformas**](#9-suporte-a-plataformas) • [**Patrocinadores**](#10-patrocinadores)

</div>

---

## 1. Objetivo

O **witr** existe para responder a uma única pergunta:

> **Por que isso está rodando?**

Quando algo está rodando em um sistema, sempre há uma causa. Ela costuma ser indireta ou estar espalhada por supervisores, contêineres, serviços e shells.

As ferramentas existentes (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) mostram _o que_ está rodando e deixam para você descobrir _por quê_, combinando as saídas delas.

O **witr** torna essa causa explícita. Portas, serviços, contêineres e arquivos remetem todos a um **PID**, e o witr responde:

1. O que está rodando?
2. O que o iniciou?
3. O que o gerencia?
4. A que contexto pertence?
5. O que mais está rodando neste sistema, e por quê?

A resposta vem como um único relatório legível para humanos, como JSON para scripts e agentes de IA, ou em um **painel TUI interativo**.

```bash
witr node                 # por que este processo node está rodando?
witr --port 8080          # o que está ocupando a porta 8080, e por quê?
witr --pid 1234 --tree    # seus ancestrais e filhos, em árvore
witr --container redis    # um contêiner, no Docker, Podman, Kubernetes e outros
witr all --summary --tree # todos os processos da máquina, e por que cada um roda
witr --port 8080 --json   # a mesma resposta, para scripts e agentes de IA
witr                      # navegue por tudo na TUI interativa
```

O witr só lê, e não tem telemetria. Ele só para ou altera um processo quando você manda, no modo interativo.

> 📖 Quer saber como o witr surgiu? [Leia a história](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Instalação

O witr é distribuído como um único binário estático para Linux, macOS, FreeBSD e Windows. A partir da 0.4.0, todo arquivo listado no `SHA256SUMS` de uma release também tem um [atestado de build](https://github.com/pranshuparmar/witr/attestations): um registro assinado de que o próprio workflow de release do witr o gerou. A [Instalação manual](#23-código-fonte-e-instalação-manual) mostra como conferi-lo.

Ele também é empacotado por muitas distribuições e gerenciadores de pacotes (situação no [Repology](https://repology.org/project/witr/versions)); os pacotes da comunidade podem estar defasados em relação às releases do GitHub.

> [!TIP]
> Se você usa um gerenciador de pacotes (Homebrew, Conda, Winget etc.), recomendamos instalar por ele, para facilitar as atualizações. Caso contrário, o script de instalação é o jeito mais rápido de começar.

---

### 2.1 Instalação rápida

#### Unix (Linux, macOS e FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Detalhes do script</summary>

O script vai:
- Detectar seu sistema operacional (`linux`, `darwin` ou `freebsd`)
- Detectar a arquitetura da sua CPU (`amd64` ou `arm64`; no Linux também `loong64`, `386` para x86 de 32 bits e `armv6` para ARM de 32 bits, incluindo ARMv7)
- Baixar o binário e as páginas de manual da versão mais recente
- Verificá-los com o `SHA256SUMS` da release e parar se não coincidirem
- Instalar o binário em `/usr/local/bin/witr`
- Instalar as páginas de manual (`witr.1` e uma por subcomando, como `witr-all.1`) em `/usr/local/share/man/man1/`

No FreeBSD, o script precisa de `bash` e `curl`, que o sistema base não inclui: rode `pkg install bash curl` antes, ou instale o witr com `pkg install witr` (veja abaixo).

Para instalar em outro lugar, como `~/.local` (sem precisar de sudo), defina `INSTALL_PREFIX` no `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Detalhes do script</summary>

O script vai:
- Detectar a arquitetura da sua CPU (`amd64` ou `arm64`)
- Baixar o zip da versão mais recente
- Verificá-lo com o `SHA256SUMS` da release e parar se não coincidir
- Extrair o `witr.exe` em `%LocalAppData%\witr\bin`
- Adicionar essa pasta ao `PATH` do seu usuário

</details>

---

### 2.2 Gerenciadores de pacotes

<details>
<summary><strong>APT (Debian, Ubuntu e derivados)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Instale o **witr** pelo repositório apt do próprio projeto, que recebe cada nova versão na hora (a partir do Debian 11 e do Ubuntu 20.04, e derivados; amd64, arm64, loong64, i386 e armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

Depois disso, `sudo apt upgrade` o mantém atualizado. O repositório faz parte das releases do witr no GitHub e só tem a versão mais recente. O apt confere cada download com a lista de pacotes assinada da release.

O Debian e o Ubuntu também empacotam o **witr** por conta própria (Ubuntu 26.04+, Debian testing e sid), e o mesmo vale para derivados como Kali Linux, Devuan e Raspbian. Cada versão de uma distribuição mantém a versão do witr com que foi lançada, então esta pode estar várias versões atrás:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS e Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Você pode instalar o **witr** com o [Homebrew](https://brew.sh/) no macOS ou no Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Você pode instalar o **witr** com o [MacPorts](https://www.macports.org/) no macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux e Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Você pode instalar o **witr** com o [conda](https://docs.conda.io/en/latest/), o [mamba](https://mamba.readthedocs.io/en/latest/) ou o [pixi](https://pixi.prefix.dev/latest/) no macOS, Linux e Windows:

```bash
conda install -c conda-forge witr
# ou, com o mamba
mamba install -c conda-forge witr
# ou, com o pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


No Arch Linux e derivados, instale pelo [pacote do AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# ou, com o paru
paru -S witr-bin
# ou use o AUR helper de sua preferência
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Você pode instalar o **witr** pelo [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (multiplataforma)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Você pode instalar o **witr** com o [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>Ports do FreeBSD</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="Port do FreeBSD"></a></summary>
<br>


Você pode instalar o **witr** no FreeBSD a partir do [port no FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# ou
pkg install sysutils/witr
```

Ou compile a partir dos Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Você pode instalar o **witr** com o [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Você pode instalar o **witr** com o [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Você pode instalar o **witr** pelo [repositório do AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Você pode instalar o **witr** pelo [repositório do GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS e Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Você pode instalar o **witr** pelo [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Experimente em um shell temporário
nix-shell -p witr

# Ou instale no seu perfil
nix profile install nixpkgs#witr
```

No NixOS, adicione-o à configuração do sistema:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (overlay gentoo-zh)</strong></summary>
<br>


No Gentoo, o **witr** está no overlay comunitário [gentoo-zh](https://github.com/microcai/gentoo-zh) ([pacote](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) e é compilado a partir do código-fonte:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Ele está marcado como de teste (testing); em um sistema estável, aceite-o primeiro:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Você pode instalar o **witr** com o [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux e Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Você pode instalar o **witr** com o [aqua](https://aquaproj.github.io/):

```bash
# Adicione o pacote
aqua g -i pranshuparmar/witr

# Instale os pacotes listados no aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Você pode instalar o **witr** com o [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux e Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Você pode instalar o **witr** com o [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# em versões do mise anteriores à 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS e Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Você pode instalar o **witr** com o `pkgm` do [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Pacotes pré-compilados (deb, rpm, apk)</strong></summary>
<br>

O **witr** oferece pacotes nativos para as principais distribuições Linux: arquivos `.deb`, `.rpm` e `.apk` para amd64, arm64, loong64, x86 de 32 bits (`386`) e ARM de 32 bits (`armv6`, que também roda em ARMv7) na [página de releases do GitHub](https://github.com/pranshuparmar/witr/releases/latest). Os nomes incluem a versão, então estes comandos procuram o mais recente no `SHA256SUMS` da release e conferem o download com ele:

```bash
FORMAT=deb   # deb, rpm ou apk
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

Depois, instale-o:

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

Em ARM e x86 de 32 bits:

- Um sistema de 32 bits pode rodar sobre um kernel de 64 bits, como faz o Raspberry Pi OS de 32 bits nos modelos mais novos. Nesse caso, `uname -m` informa a arquitetura do kernel, então defina você mesmo `ARCH="armv6"` ou `ARCH="386"`.
- O Alpine só aceita pacotes feitos para a sua arquitetura exata, então a edição ARMv7 recusa o pacote `armv6`. Nesse caso, use o script de instalação.
</details>

---

### 2.3 Código-fonte e instalação manual

<details>
<summary><strong>Go (multiplataforma)</strong></summary>
<br>

Você pode instalar a versão mais recente direto do código-fonte:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Requer Go 1.26 ou posterior e coloca o `witr` em `$(go env GOBIN)`, ou em `$(go env GOPATH)/bin` quando essa variável não está definida; esse diretório precisa estar no seu `PATH`.
</details>

<details>
<summary><strong>Instalação manual</strong></summary>
<br>

Se você prefere instalar manualmente, siga estes passos simples para a sua plataforma:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Descubra o SO e a arquitetura
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Baixe o binário, com o nome que consta no SHA256SUMS, e o próprio SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verifique o checksum (opcional; pare aqui se não aparecer OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Com a CLI do GitHub, confira também que o workflow de release do witr o gerou (witr 0.4.0 e posteriores)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Renomeie e instale
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Instale as páginas de manual (opcional): witr.1 e uma por subcomando, como witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Limpeza
rm SHA256SUMS
```

Se você distribuir o witr dentro de algo seu, inclua também o `witr-licenses.txt` da mesma release: ele contém os textos das licenças do witr e de tudo o que está embutido nele. Os pacotes e os zips para Windows já o incluem.

**Windows (PowerShell)**

```powershell
# 1. Descubra a arquitetura
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Baixe o zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verifique o checksum (opcional; pare aqui se não aparecer OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Com a CLI do GitHub, confira também que o workflow de release do witr o gerou (witr 0.4.0 e posteriores)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Extraia o zip em uma pasta própria
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Instale no diretório bin local
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Adicione ao Path do usuário (persistente)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Limpeza
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Executar sem instalar

<details>
<summary><strong>Nix</strong></summary>
<br>

Se você usa Nix, pode executar o **witr** sem instalar com o pacote pré-compilado do nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

Ou compilá-lo a partir do código-fonte com o flake do próprio witr:

```bash
nix run github:pranshuparmar/witr -- --help
```

Para instalar no seu perfil o build do flake, com as páginas de manual e o autocompletar do shell:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Se você usa o [pixi](https://pixi.prefix.dev/latest/), pode executar sem instalar no Linux, macOS ou Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Se você usa o [pkgx](https://pkgx.sh/), pode executar sem instalar no macOS ou Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Outras operações

<details>
<summary><strong>Verificar a instalação</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS e FreeBSD
```
</details>

<details>
<summary><strong>Autocompletar do shell</strong></summary>
<br>

O `witr` completa seus subcomandos e flags, os PIDs em execução para `--pid` e `--parent`, as portas em escuta para `--port` e os valores de `witr all --source`. Os pacotes deb, rpm e apk, o Homebrew e o flake do Nix instalam os scripts para Bash, Zsh e Fish; caso contrário, adicione a linha do seu shell:

**Bash** (precisa do pacote `bash-completion`; no macOS, use o Zsh ou o `bash` do Homebrew com `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

A primeira linha ativa o `compinit`; omita-a se o seu `~/.zshrc` já o executa.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Para tornar permanente:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Para tornar permanente:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Se depois disso as novas janelas disserem que a execução de scripts está desabilitada, permita o seu próprio perfil com `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Desinstalação</strong></summary>
<br>

Se você instalou por um gerenciador de pacotes (Homebrew, Conda etc.), use o comando de desinstalação correspondente (por exemplo, `brew uninstall witr`). Se usou o repositório apt do witr, remova também os dois arquivos dele:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Para remover por completo uma instalação do **witr** feita pelo script ou manualmente:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Se você instalou com `INSTALL_PREFIX`, use essa pasta no lugar de `/usr/local` (sem `sudo`, se a pasta for sua).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Remova o diretório de instalação do PATH do seu usuário
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Usando o witr com agentes de programação com IA

Agentes de programação com IA (Claude Code, Codex, Cursor e outros) vivem esbarrando em portas ocupadas, servidores de desenvolvimento esquecidos e contêineres confusos, e encadeiam `lsof`, `ps`, `netstat` e `docker ps` para entender o que está acontecendo. O witr responde com um só comando:

- **`--json`** imprime o relatório completo, e uma consulta que falhou como `{Target, Error}`. `witr all --json` faz o mesmo para todos os processos, ou para todos os que correspondem a um nome ou filtro. Veja [8.3 Saída JSON](#83-saída-json).
- **Códigos de saída** dizem o que aconteceu sem que seja preciso analisar texto. O código de saída `1` significa que o processo foi encontrado e tem avisos; não é uma falha do witr. Veja [8.1 Códigos de saída](#81-códigos-de-saída).
- **Documentação para agentes:** o [llms.txt](../llms.txt) lista todas as páginas em Markdown puro, e [witr em detalhes](../docs/reference.md) traz as regras exatas, todos os formatos JSON e o que cada sistema esconde.

Adicione uma nota curta como esta às instruções para agentes do seu projeto (`AGENTS.md`, `CLAUDE.md` ou similar):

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

Para uma orientação mais completa, instale a skill oficial: ela diz ao agente qual comando se encaixa em cada situação, como ler o JSON e os códigos de saída, e que ele deve perguntar antes de parar qualquer coisa que o witr encontrar. O binário `witr` continua precisando estar instalado.

- **Claude Code:** rode `/plugin marketplace add pranshuparmar/witr` e depois `/plugin install witr@witr`.
- **Outros agentes compatíveis com Agent Skills, ou instalação manual:** copie [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) para a pasta de skills do agente (no Claude Code, `~/.claude/skills/`).

---

## 4. Usando o witr no GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

Jobs de CI muitas vezes falham por motivos que o witr explica com um só comando, como uma porta que o servidor de uma etapa anterior ainda ocupa, ou processos se acumulando em um runner auto-hospedado.

O [setup-witr](https://github.com/pranshuparmar/setup-witr) instala e verifica o witr em runners Linux, macOS e Windows. Por exemplo, para explicar uma porta ocupada quando uma etapa falha:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

O `|| true` impede que o código de saída do próprio witr faça a etapa falhar (veja [8.1 Códigos de saída](#81-códigos-de-saída)).

Em um runner auto-hospedado, `witr all` lista o que um job deixou rodando e o que iniciou cada processo. Ele sai com 0 sempre que roda, então não precisa de `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

O [README do setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) tem mais receitas, como guardar um snapshot de todos os processos junto com os resultados do job.

---

## 5. Modo interativo (TUI)

Rodar `witr` sem argumentos, ou com `-i`, abre um painel ao vivo no terminal. Adicione um alvo para vê-lo ali: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` ou `witr -i --file <path>`.

- **Processes:** todos os processos, com ordenação e busca; ao lado aparecem a origem e os ancestrais do processo destacado.
- **Ports:** portas em escuta e os processos donos de cada uma; `a` mostra todos os sockets.
- **Containers:** contêineres em execução de todos os runtimes que o witr encontra, em uma só lista.
- **Locks:** bloqueios de arquivo em todo o sistema; `a` adiciona todos os arquivos abertos. Não disponível no Windows.
- **Detalhes:** Enter abre o relatório completo, com processos filhos, arquivos abertos e variáveis de ambiente.
- **Ações:** matar (kill), encerrar (terminate), interromper (interrupt), pausar ou retomar um processo, enviar a ele um hang up (SIGHUP) ou mudar a prioridade dele (renice), depois de uma confirmação que mostra qual é o processo. O witr não age sobre si mesmo nem sobre o shell e o terminal em que está rodando. No Windows não há hang up nem interrupt.

Cada aba se atualiza sozinha a cada 3 segundos, ou com menos frequência quando a máquina está ocupada demais para dar conta. As cores acompanham um terminal claro ou escuro.

### Teclas

| Onde | Teclas |
|-------|------|
| Em qualquer lugar | `1`–`4` trocam de aba (`1`–`3` no Windows); `/` busca na aba atual as linhas que contêm todas as palavras digitadas, em qualquer ordem (`python 8000`); `q` ou Esc volta ou encerra o programa; Ctrl+C sempre encerra |
| Listas | ↑/↓ ou `j`/`k` movem a seleção; Enter abre a linha; Tab, ←/→ ou `h`/`l` alternam entre a lista e o painel lateral; `a` abre as ações (Processes), ou mostra todos os sockets (Ports) ou os arquivos abertos (Locks) |
| Ordenação (repita para inverter) | Processes: `p` PID, `n` nome, `u` usuário, `c` CPU, `m` memória, `t` hora de início · Ports: `p` porta, `t` protocolo, `n` endereço, `s` estado · Containers: `i` ID, `n` nome, `r` runtime, `g` imagem, `s` status · Locks: `p` PID, `n` processo, `t` tipo, `m` modo, `f` caminho |
| Detalhes do processo | ↑/↓ rolam; Tab, ←/→ ou `h`/`l` alternam entre o relatório e as variáveis de ambiente; `a` abre as ações |
| Ações (depois de `a`) | `k` mata (kill), `t` encerra (terminate), `h` envia hang up (SIGHUP), `i` interrompe (SIGINT, como Ctrl+C), `p` pausa, `r` retoma, `n` muda a prioridade (renice); em seguida, `y` confirma, e `n` ou Esc cancela. O renice, em vez disso, pede um valor de nice (−20 a 19) |

O mouse também funciona: clique para selecionar, dê um duplo clique para abrir e clique no cabeçalho de uma coluna para ordenar.

---

## 6. Exemplos de saída

> 💡 Prefere aprender na prática? Estes exemplos vêm da máquina simulada do [tutorial interativo no navegador](https://pranshuparmar.github.io/witr/?lang=pt-BR), onde você mesmo pode executá-los. Para usar o witr real, há uma [máquina Linux real em uma aba do seu navegador](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Consulta por nome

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

### 6.2 Saída curta

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Saída em árvore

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

A árvore inclui os processos filhos diretos do alvo (até 10).

---

### 6.4 Várias correspondências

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

O witr só pergunta quando as correspondências são programas separados. Quando um dos processos iniciou os outros, como um servidor que inicia seus workers, ele explica esse e informa quais são os demais:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` e `--file` fazem o mesmo. `witr all nginx` explica cada um deles.

Os nomes são comparados como substrings, então `ssh` também encontra todos os `sshd`; `witr ssh -x` corresponde apenas ao nome inteiro. [Como encontrar um processo](../docs/reference.md#finding-a-process) traz as regras exatas.

---

### 6.5 Consulta por arquivo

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

`--file` encontra os processos que mantêm um arquivo aberto: um arquivo de lock, um log, um programa em execução (o motivo do erro "Text file busy") ou o servidor por trás de um socket Unix.

---

### 6.6 Consulta por contêiner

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

Procura um contêiner por nome, ID, imagem, comando ou projeto/serviço do Compose em todos os runtimes que o witr encontra. Quando o contêiner roda dentro de uma VM (Docker Desktop, uma Podman machine, o `container` da Apple), o witr mostra a visão que o runtime tem dele.

---

### 6.7 Várias entradas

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

As flags de alvo podem ser repetidas e combinadas, e todos os modos de saída funcionam com vários alvos. Um alvo que falha mostra o erro em uma seção própria.

---

### 6.8 Avisos, saída detalhada e JSON

O relatório padrão termina com as notas e os avisos, quando houver. Notas são fatos que vale a pena saber e que são normais em muitos processos, como rodar como root (veja 6.6). Avisos são sinais de que algo está errado e fazem o witr sair com `1`. `--warnings` mostra só as notas e os avisos:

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

Aqui o Node.js foi atualizado enquanto o PM2 continuava rodando, então o PM2 ainda roda a cópia antiga.

<details>
<summary><strong><code>--verbose</code></strong>: adiciona ao relatório padrão CPU, memória, E/S, arquivos abertos e bloqueios, descritores de arquivo, threads e processos filhos</summary>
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
<summary><strong><code>--json</code></strong>: o mesmo relatório, para scripts e agentes de IA (abreviado)</summary>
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

[8.3 Saída JSON](#83-saída-json) diz com o que os scripts podem contar.
</details>

---

### 6.9 Todos os processos (`witr all`)

`witr all` explica todos os processos em execução em um dado momento, ou todos os que correspondem a um nome ou filtro. `--summary` mostra a máquina inteira de relance, com os processos agrupados pelo que iniciou cada um:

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
<summary><strong><code>--summary --tree</code></strong>: todos os processos como uma única árvore, com rótulos que dizem o que os iniciou</summary>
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

Sem `--summary`, cada processo recebe o seu próprio relatório, ou `--short`, `--tree`, `--warnings` (só os processos com avisos) ou `--env`. Alguns usos:

```bash
witr all nginx                      # todos os processos nginx, não só o que iniciou os demais
witr all --source unknown --short   # o que nada explica, uma linha cada
witr all --listening                # tudo o que está em escuta, e por que roda
witr all --user postgres --since 1h # os processos de um usuário iniciados na última hora
witr all --parent 1234 --tree       # tudo o que um processo iniciou, diretamente ou por meio de outros
witr all --json | gzip > snapshot.json.gz   # um snapshot para guardar e revisar depois
```

O witr não guarda histórico: armazenar e comparar snapshots fica por sua conta. Os filtros estão em [7.1](#71-witr-all).

---

## 7. Flags e opções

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

- **Nomes** são comparados como substrings, primeiro com os nomes dos processos e, só quando nenhum processo tem o nome, com as linhas de comando.
- **Listas:** `--pid`, `--port` e `--container` também aceitam valores separados por vírgula (`--pid 1234,5678`). `--file` aceita um caminho por flag, já que um caminho pode conter vírgula.
- **Sem alvo**, a TUI é aberta. Em um script, um pipe ou CI, ou com um modo de saída como `--json`, isso é um erro (código `4`).
- **Cores** só são usadas em um terminal. `--no-color` ou uma variável de ambiente `NO_COLOR` as desativa. `--force-color` as mantém em um pipe, para um paginador (`witr nginx --force-color | less -R`) ou para a pré-visualização do [fzf ou do skim](../docs/reference.md#fzf-and-skim).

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

- Um filtro repetido aceita qualquer um dos seus valores (`--user root --user www-data`); filtros diferentes precisam ser todos atendidos.
- Um valor vazio (`--pid "$PID"` com `PID` não definida) é um erro, nunca um filtro que corresponde a tudo silenciosamente.
- `--container` precisa que os processos do contêiner rodem neste host (Linux, FreeBSD). Para um contêiner em uma VM (Docker Desktop, macOS, Windows), use `witr --container <name>`.
- O próprio witr e as threads do kernel ficam de fora. Os processos que não puderam ser lidos são listados no final.

---

## 8. Comportamento da saída

### 8.1 Códigos de saída

| Código | Significado |
|------|---------|
| 0 | Limpo: processo encontrado, sem avisos (pode ter notas) |
| 1 | Avisos: processo encontrado, mas com um ou mais avisos |
| 2 | Não encontrado: nenhum processo, serviço ou contêiner correspondente, ou nenhum que você possa ver (nesse caso, a mensagem diz isso) |
| 3 | Permissão negada: privilégios insuficientes, ou um runtime de contêiner que nega o acesso a você (tente de novo com sudo; veja [9.2](#92-nota-sobre-permissões)) |
| 4 | Entrada inválida: argumentos inválidos, ou vários programas separados correspondem |
| 5 | Erro interno: ocorreu uma falha inesperada, ou um runtime de contêiner não respondeu a tempo |
| 6 | Causa desconhecida: processo encontrado, mas não é possível rastrear o que o iniciou (os avisos dizem por quê) |

Com vários alvos, prevalece o resultado mais grave. Causa desconhecida fica acima de avisos, mas abaixo de qualquer falha (2 a 5).

`witr all` sai com `0` sempre que roda, com ou sem avisos. Ele sai com `2` quando seus nomes, `--pid`, `--port`, `--file` ou `--container` não correspondem a nada (`3` quando o que você pediu pode estar oculto para você), `4` com entrada inválida e `5` ou `3` quando não consegue ler a lista de processos.

---

### 8.2 Seções da saída padrão

| Seção | O que mostra |
|---------|---------------|
| **Process** | Nome, PID, usuário, comando, hora de início e estado de saúde (`zombie`, `stopped`, `high-cpu`, `high-mem`). Quando se aplicam: as reinicializações com a política de reinicialização, o contêiner com sua imagem, suas portas e seu projeto do Compose, e como o processo está confinado (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | A cadeia de processos que levou a este. `? (original parent exited)` marca onde falta um elo, em vez de atribuir o processo a quem quer que o tenha adotado |
| **Source** | O que iniciou ou gerencia o processo, com o arquivo de unit, o agendamento e a configuração de reinicialização, quando houver |
| **Logs** | Onde ler os logs dele: os arquivos para onde vai a saída do processo, ou o comando que os mostra, como `journalctl -u nginx.service` |
| **Contexto** | Diretório de trabalho, repositório e branch Git, e sockets: primeiro os listeners, depois as conexões, no formato `local → remote` |
| **Notes** | Fatos que são normais em muitos processos |
| **Warnings** | Sinais de que algo está errado |

#### Origem

O witr indica uma origem principal:

- unit do systemd, job do launchd, serviço do Windows ou serviço rc.d do FreeBSD
- contêiner (Docker, Podman, Kubernetes e outros), ou sandbox do Snap/Flatpak (Linux)
- gerenciador de processos (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- tarefa do cron
- sessão SSH, com o IP remoto e o terminal
- shell interativo, com sua sessão do tmux ou do screen
- `unknown`, quando o processo que o iniciou já terminou e nada mais o explica

As configurações de reinicialização (`Restart=` do systemd, KeepAlive do launchd, as ações de recuperação de um serviço do Windows, a política de um contêiner) são mostradas como estão armazenadas. Elas não garantem que um processo que você matar volte a rodar.

#### Avisos

Qualquer um deles faz o witr sair com `1` (ou com `6`, quando não é possível rastrear o que iniciou o processo):

- Processo zumbi (defunct) ou parado
- Serviço ou contêiner reiniciado mais de 5 vezes
- Nenhum supervisor ou gerenciador de serviços conhecido
- O processo pai original já terminou
- Executável em um diretório temporário, ou excluído depois que o processo foi iniciado
- `LD_PRELOAD` (Linux, FreeBSD) ou `DYLD_*` (macOS) definidas, o que pode injetar uma biblioteca

#### Notas

Elas não mudam o código de saída:

- Rodando como root, ou com capabilities elevadas (Linux)
- Escutando em todas as interfaces
- Diretório de trabalho incomum (`/tmp`, `/var/tmp`, ou `/` sem um gerenciador de serviços)
- Mais de 2 horas de tempo de CPU consumidas, mais de 1 GB de memória em uso, ou rodando há mais de 90 dias
- Contêiner sem healthcheck configurado
- Suspenso (Windows)

[Como ler o relatório](../docs/reference.md#reading-the-report) explica cada parte em detalhes.

---

### 8.3 Saída JSON

`--json` foi pensado para scripts e ferramentas, e sua saída é um contrato:

- **Estável:** os nomes dos campos, o que significam e seus tipos. Novas versões podem adicionar campos, então ignore os que você não reconhecer.
- **Fora do contrato:** a ordem dos campos, os espaços em branco e a redação das mensagens (`Error`, `Note`, `Notes`, `Description`, avisos). Baseie-se nos campos e nos códigos de saída, não em frases.
- **Valores vazios** podem ser `null`, uma lista vazia ou simplesmente omitidos. Um número omitido é um que o witr não conseguiu ler ou que o sistema não fornece; 0 é um 0 de verdade.
- **Mudanças incompatíveis** só saem em uma versão cujas notas de release as destaquem.

| Comando | Saída |
|---------|--------|
| `witr <target> --json` | O relatório completo: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` e os demais. As variáveis de ambiente ficam de fora: use `--env --json` |
| `--short`, `--tree`, `--warnings` ou `--env` com `--json` | Só essa parte do relatório |
| Uma consulta que falhou | `{Target, Error}`, mais `Matches` quando vários programas correspondem |
| Vários alvos | Uma lista, com uma entrada por alvo, na ordem informada |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; com `--summary`, `Sources` no lugar de `Processes`, e com `--summary --tree`, `Tree` |

[Formatos JSON](../docs/reference.md#json-shapes) descreve todos por completo.

---

## 9. Suporte a plataformas

- **Linux:** x86_64, arm64, loong64, x86 de 32 bits, ARM de 32 bits (ARMv6 e posteriores)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Matriz de compatibilidade de recursos

#### Em todos os sistemas

| Recurso | Linux | macOS | Windows | FreeBSD | Observações |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Consulta por nome, PID, porta, arquivo ou contêiner | ✅ | ✅ | ✅ | ✅ | Vários de uma vez, em qualquer combinação |
| Todos os processos de uma vez (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Ancestrais, pais que já terminaram | ✅ | ✅ | ✅ | ✅ | |
| Linha de comando, hora de início, diretório de trabalho | ✅ | ✅ | ✅ | ✅ | |
| Repositório e branch Git | ✅ | ✅ | ✅ | ✅ | |
| Portas em escuta, conexões | ✅ | ✅ | ✅ | ✅ | |
| Portas publicadas de contêineres | ✅ | ✅ | ✅ | ✅ | Rastreadas até o contêiner por trás delas |
| Gerenciador de serviços | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Serviços do Windows, rc.d; com o arquivo de unit, o plist, a chave do Registro ou o script rc |
| Gerenciadores de processos | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM e outros |
| Contêineres | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl e Kubernetes (crictl) por meio dos seus próprios comandos; Colima no Linux e no macOS; Incus, LXC e LXD no Linux; jails no FreeBSD; `container` da Apple no macOS |
| Sessões SSH | ✅ | ✅ | ✅ | ✅ | |
| CPU, memória, estado de saúde | ✅ | ✅ | ✅ | ✅ | |
| Como um processo está confinado | ✅ | ✅ | ✅ | ✅ | AppArmor ou SELinux; App Sandbox, hardened runtime; nível de integridade; Capsicum, rótulo MAC |
| Avisos e notas, saída JSON | ✅ | ✅ | ✅ | ✅ | |
| Abas Processes, Ports e Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Depende do sistema

| Recurso | Linux | macOS | Windows | FreeBSD | Observações |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Tarefas do cron | ✅ | ✅ | ❌ | ✅ | |
| Agendamentos | ✅ | ✅ | ❌ | ❌ | Timers do systemd, intervalos e calendários do launchd |
| Configuração de reinicialização | ✅ | ✅ | ✅ | ❌ | `Restart=` do systemd, KeepAlive do launchd, ações de recuperação do Windows. A política de reinicialização de um contêiner, em todos os sistemas |
| Contagem de reinicializações | ✅ | ⚠️ | ⚠️ | ⚠️ | Serviços do systemd no Linux, contêineres em todos os sistemas. No FreeBSD, só os contêineres Podman do root consultados com `--container` |
| Local dos logs | ✅ | ✅ | ⚠️ | ✅ | Windows: Visualizador de Eventos para os serviços, mas não os arquivos em que um processo grava |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Nome da sessão do tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Variáveis de ambiente | ✅ | ⚠️ | ⚠️ | ✅ | O macOS mantém privadas as dos seus próprios programas; o Windows, as dos processos protegidos |
| Capabilities elevadas | ✅ | ❌ | ❌ | ❌ | |
| Arquivos abertos (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: a contagem e os dez primeiros. Windows e FreeBSD: a contagem |
| Bloqueios de arquivo, aba Locks | ✅ | ✅ | ❌ | ✅ | macOS: algumas pastas exigem Acesso Total ao Disco. FreeBSD: 13.2 e posteriores |
| Ações do processo (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate equivale a Kill, e não há hang up nem interrupt |

✅ Suporte completo | ⚠️ Suporte parcial | ❌ Não disponível

### 9.2 Nota sobre permissões

O witr funciona sem root, mas o sistema pode esconder dele os processos de outros usuários. Quando isso afeta a resposta, o witr diz isso (muitas vezes com o código `3`), e rodá-lo com `sudo`, ou em um terminal de **Administrador** no Windows, mostra o restante:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` com sudo:** o sudo não procura na pasta em que o witr está (muitas vezes `~/go/bin`). Informe o caminho completo: `sudo "$(command -v witr)" [your arguments]`.
- **Em um contêiner**, o root geralmente também não consegue ver os processos de outros usuários. Inicie o contêiner com `--cap-add SYS_PTRACE`.
- **No macOS**, alguns processos do sistema continuam privados mesmo com sudo. O macOS 27 também esconde os sockets de outros usuários de uma cópia do witr que foi reassinada, ou que roda dentro de um tmux compilado pelo Homebrew. Nesse caso o witr avisa, e com sudo eles aparecem.
- **Contêineres com sudo:** o witr consulta o seu próprio Podman ou nerdctl rootless, além do que pertence ao root.

> [!WARNING]
> Não deixe ninguém rodar o witr com `sudo` sem senha, a não ser que você confie a essa pessoa o acesso de root: o modo interativo do witr pode parar ou pausar qualquer processo.

O que cada sistema esconde, e como o witr executa programas auxiliares como root, está em [O que o witr consegue ver](../docs/reference.md#what-witr-can-see).

---

## 10. Patrocinadores

Um agradecimento especial às pessoas que apoiaram o **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
