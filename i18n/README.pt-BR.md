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
*Investigue uma máquina Linux simulada em um tutorial guiado ou em um sandbox livre, sem instalar nada.*

<a href="https://pranshuparmar.github.io/witr/?lang=pt-BR"><img width="1232" alt="A TUI interativa do witr, witr all --listening --summary --tree explicando cada processo em escuta e o que o mantém rodando, e witr --port 5000 --short rastreando uma porta até o node via PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

Quando algo está rodando em um sistema, seja um processo, um serviço ou algo vinculado a uma porta, sempre há uma causa. Essa causa costuma ser indireta, pouco evidente ou espalhada por várias camadas, como supervisores, contêineres, serviços ou shells.

As ferramentas existentes (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) expõem estado e metadados. Elas mostram _o que_ está rodando, mas deixam para o usuário deduzir _por quê_, correlacionando manualmente as saídas de várias ferramentas.

O **witr** torna essa causalidade explícita. Portas, serviços, contêineres e arquivos remetem todos a um **PID**, e o witr responde:

1. O que está rodando?
2. Como foi iniciado?
3. O que o mantém rodando?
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
- Detectar a arquitetura da sua CPU (`amd64`, `arm64` ou `loong64` no Linux)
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


Você pode instalar o **witr** pelos repositórios oficiais do Debian e do Ubuntu (Ubuntu 26.04+, Debian sid e posteriores), além de distribuições derivadas como Kali Linux, Devuan e Raspbian:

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

O **witr** oferece pacotes nativos para as principais distribuições Linux: arquivos `.deb`, `.rpm` e `.apk` para amd64, arm64 e loong64 na [página de releases do GitHub](https://github.com/pranshuparmar/witr/releases/latest). Os nomes incluem a versão, então estes comandos procuram o mais recente no `SHA256SUMS` da release e conferem o download com ele:

```bash
FORMAT=deb   # deb, rpm ou apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# Para tornar permanente, adicione a linha acima ao seu $PROFILE
```
</details>

<details>
<summary><strong>Desinstalação</strong></summary>
<br>

Se você instalou por um gerenciador de pacotes (Homebrew, Conda etc.), use o comando de desinstalação correspondente (por exemplo, `brew uninstall witr`).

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

Agentes de programação com IA (Claude Code, Codex, Cursor e outros) vivem esbarrando em portas já em uso, servidores de desenvolvimento esquecidos e contêineres confusos, e contornam isso encadeando `lsof`, `ps`, `netstat` e `docker ps`. O witr responde às mesmas perguntas com um só comando, e duas coisas facilitam o seu uso por um agente:

- **`--json`** imprime o relatório completo (o processo, sua cadeia de ancestrais, a origem que o iniciou e eventuais avisos), e uma consulta que falhou como `{Target, Error}`. `witr all --json` faz o mesmo para todos os processos de uma vez, ou para todos os que correspondem a um nome ou filtro. Todos os formatos estão listados em [8.3 Saída JSON](#83-saída-json).
- **Códigos de saída** dizem o que aconteceu sem que seja preciso analisar texto (veja [8.1 Códigos de saída](#81-códigos-de-saída)). O código de saída `1` significa que o processo foi encontrado e tem avisos; não é uma falha.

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

Jobs de CI muitas vezes falham por motivos que o witr explica com um só comando: uma porta já ocupada por um contêiner de serviço ou por um servidor que uma etapa anterior deixou rodando, processos se acumulando em um runner auto-hospedado, ou um build que inicia algo inesperado.

O [setup-witr](https://github.com/pranshuparmar/setup-witr) instala o witr em runners Linux, macOS e Windows, conferido com os checksums da release e, a partir da 0.4.0, com seus atestados de build. Por exemplo, para explicar uma porta ocupada quando uma etapa falha:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

O `|| true` impede que o código de saída do próprio witr faça a etapa falhar (veja [8.1 Códigos de saída](#81-códigos-de-saída)).

Em um runner auto-hospedado, `witr all` lista o que um job deixou rodando e por que cada processo ainda está lá. Ele sai com 0 sempre que roda, então não precisa de `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

O README do setup-witr tem mais receitas, como guardar um snapshot de todos os processos junto com os resultados do job.

---

## 5. Modo interativo (TUI)

Rodar `witr` sem argumentos, ou com `-i`, abre um painel ao vivo no terminal, com abas para processos, portas, contêineres e bloqueios de arquivo (sem a aba Locks no Windows). Adicione um alvo para abri-lo já focado: `witr -i -p 1234` seleciona esse PID, `witr -i nginx` filtra a lista de processos, e `-o 5432`, `-c web` ou `-f /path` abrem a aba Ports, Containers ou Locks já filtrada.

### Principais recursos:
- **Aba Processes**: lista ao vivo, ordenável e filtrável de todos os processos, com os ancestrais do processo destacado em um painel lateral.
- **Aba Ports**: portas em escuta (ou, com `a`, todas), com os processos donos de cada uma em um painel lateral. Enter abre um dono, ou o contêiner para o qual a porta é publicada.
- **Aba Containers**: contêineres em execução de todos os runtimes que o witr encontra (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, jails do FreeBSD, `container` da Apple) em uma só lista, cada um com uma visão detalhada.
- **Aba Locks**: bloqueios de arquivo em todo o sistema; `a` adiciona todos os arquivos abertos. Uma nota indica o que a varredura não conseguiu cobrir, como os bloqueios de outros usuários sem sudo.
- **Detalhes do processo**: a árvore completa de ancestrais, processos filhos, variáveis de ambiente, diretório de trabalho, sockets, arquivos abertos e mais.
- **Ações do processo**: matar (kill), encerrar (terminate), pausar, retomar ou mudar a prioridade (renice) a partir da lista ou dos detalhes (`a`); antes, a confirmação mostra exatamente qual é o processo. O witr não age sobre si mesmo nem sobre o shell, o `sudo`, o tmux ou o terminal em que está rodando.
- **Tema adaptável**: as cores acompanham o fundo claro ou escuro do terminal; `NO_COLOR` ou `--no-color` as desativam.
- **Atualização automática**: todas as abas se atualizam sozinhas a cada 3 segundos, espaçando as atualizações quando o sistema está sobrecarregado.

### Teclas

| Onde | Teclas |
|-------|------|
| Em qualquer lugar | `1`–`4` trocam de aba (`1`–`3` no Windows); `/` busca na aba atual (Enter ou Esc sai da caixa de busca); `q` ou Esc encerra o programa, e Ctrl+C sempre encerra |
| Listas | ↑/↓ movem a seleção; Enter abre o processo destacado, o dono de uma porta ou um contêiner; Tab, Shift+Tab, ←/→ ou `h`/`l` alternam entre a lista e o painel lateral (abas Processes e Ports); `a` abre as ações (Processes), alterna entre LISTEN/ALL (Ports) ou mostra todos os arquivos abertos (Locks) |
| Ordenação (repita para inverter) | Processes: `p` PID, `n` nome, `u` usuário, `c` CPU, `m` memória, `t` hora de início · Ports: `p` porta, `t` protocolo, `n` endereço, `s` estado · Containers: `i` ID, `n` nome, `r` runtime, `g` imagem, `s` status · Locks: `p` PID, `n` processo, `t` tipo, `m` modo, `f` caminho |
| Detalhes do processo | ↑/↓ rolam; ←/→, `h`/`l` ou Tab alternam entre os detalhes e as variáveis de ambiente; `a` abre as ações; Esc, `q` ou Backspace voltam |
| Ações (depois de `a`) | `k` mata (kill), `t` encerra (terminate), `p` pausa, `r` retoma, `n` muda a prioridade (renice); em seguida, `y` confirma, e `n` ou Esc cancela. O renice pede um valor de nice (−20 a 19): Enter aplica, Esc cancela |

O mouse também funciona: clique em uma linha para selecioná-la, dê um duplo clique para abri-la, clique no cabeçalho de uma coluna para ordenar e role com a roda do mouse.

---

## 6. Exemplos de saída

> 💡 Prefere aprender na prática? Estes exemplos vêm da máquina simulada do [tutorial interativo no navegador](https://pranshuparmar.github.io/witr/?lang=pt-BR), onde você mesmo pode executá-los, sem instalar nada.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

Observação: _a visão em árvore inclui os processos filhos diretos do alvo (até 10) e destaca o processo alvo._

---

### 6.4 Várias correspondências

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

Os nomes são comparados como substrings, então `ssh` também encontra todos os `sshd`. `witr ssh -x` corresponde apenas ao nome inteiro (ou a um argumento inteiro), e `witr all ssh` explica todas as correspondências (veja [6.9](#69-todos-os-processos-witr-all)).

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
```

`--file` encontra os processos que mantêm um arquivo aberto: um arquivo de lock, um log, um named pipe ou o servidor por trás de um socket Unix (o servidor e as conexões que ele aceitou, não os seus clientes).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

As flags de alvo podem ser repetidas e combinadas, os resultados seguem a ordem em que você as digitou, e todos os modos de saída funcionam com vários alvos. Um alvo que falha mostra o erro em uma seção própria.

---

### 6.8 Avisos, saída detalhada e JSON

Os avisos aparecem no fim do relatório padrão (veja 6.6). `--warnings` mostra só os avisos:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Todos os formatos de JSON estão listados em [8.3 Saída JSON](#83-saída-json).
</details>

---

### 6.9 Todos os processos (`witr all`)

`witr all` explica todos os processos em execução em um dado momento, com a mesma resposta que o witr dá para um único processo. Nomes e filtros restringem o resultado aos processos que correspondem, e todos os modos de saída funcionam com ele. `--summary` mostra a máquina inteira de relance, agrupada pelo que mantém cada processo rodando:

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

`--summary --tree` desenha todos os processos como uma única árvore, rotulada com o que iniciou cada um nos pontos em que isso muda:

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

Sem `--summary`, cada processo recebe a saída do comando principal abaixo de um separador, como em várias entradas: o relatório completo, ou `--short` (uma linha cada), `--tree`, `--warnings` (só os processos com avisos) ou `--env`. Alguns usos:

```bash
witr all nginx                      # todos os processos nginx, quando witr nginx pediria para você escolher um
witr all --source unknown --short   # o que nada explica, uma linha cada
witr all --listening                # tudo o que está em escuta, e por que roda
witr all --user postgres --since 1h # os processos de um usuário iniciados na última hora
witr all --parent 1234 --tree       # tudo o que um processo iniciou, diretamente ou por meio de outros
witr all --json | gzip > snapshot.json.gz   # um snapshot para guardar e revisar depois
```

O witr não guarda histórico: armazenar e comparar snapshots fica por sua conta. Veja os filtros em [7.1](#71-witr-all).

---

## 7. Flags e opções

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

Os argumentos posicionais são nomes de processos, comparados como substrings. Um processo é encontrado primeiro pelo próprio nome, e pela linha de comando (o nome de um script, um argumento) só quando nenhum processo tem esse nome. `--exact` corresponde a um nome inteiro, ou a um argumento ou segmento de caminho inteiro (`app.py` em `/srv/app.py`).

`--pid`, `--port` e `--container` também aceitam listas separadas por vírgula (`--pid 1234,5678`); `--file` aceita um caminho por flag, já que um caminho pode conter vírgula.

`--container` procura pelo nome, imagem, comando, projeto ou serviço do Compose ou pelo ID do contêiner (ou por um prefixo de pelo menos 4 caracteres). Quando só contêineres parados correspondem, o witr informa os nomes deles (código `2`). Cada runtime tem 10 segundos para responder; quando um não responde e nada mais corresponde, o witr diz que não consegue determinar (código `5`), em vez de dizer que o contêiner não existe.

Sem um alvo, o witr abre a TUI. Sem um terminal (um script, um pipe, CI), ou com um modo de saída como `--json` mas sem alvo, ele sai com código `4` e pede um alvo; `-i` com um modo de saída também sai com `4`.

As cores só são usadas quando a saída é um terminal. `--no-color`, ou uma variável de ambiente `NO_COLOR` com qualquer valor, as desativa, inclusive na TUI.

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

- Os argumentos posicionais são nomes de processos, comparados como no comando principal.
- Um filtro repetido aceita qualquer um dos seus valores (`--user root --user www-data`); filtros diferentes precisam ser todos atendidos. Um valor vazio (`--pid "$PID"` com `PID` não definida) é um erro (código `4`), nunca um filtro que corresponde a tudo silenciosamente.
- Nomes, `--pid`, `--port`, `--file` e `--container` selecionam os processos logo de início, então `witr all nginx` custa mais ou menos o mesmo que `witr nginx`.
- `--container` pega todos os processos do contêiner. Para isso, eles precisam rodar neste host (Linux, jails do FreeBSD); para um contêiner em uma VM (Docker Desktop, macOS, Windows), use `witr --container <name>`.
- `--port` encontra o mesmo que `witr --port`, incluindo o contêiner por trás de uma porta publicada.
- `--warnings` sempre restringe aos processos com avisos, seja qual for a visão; `--summary --tree` desenha uma única árvore.
- O próprio witr e as threads do kernel ficam de fora. Os processos que não puderam ser lidos são listados no final (`Not read`), e uma `Note` avisa quando um filtro pode deixar processos de fora por falta de acesso, ou aponta um `--user` que não existe ou um `--parent` que não está rodando.

---

## 8. Comportamento da saída

### 8.1 Códigos de saída

O witr retorna códigos de saída significativos para uso em scripts, pipelines de CI e monitoramento:

| Código | Significado |
|------|---------|
| 0 | Limpo: processo encontrado, sem avisos |
| 1 | Avisos: processo encontrado, mas com um ou mais avisos |
| 2 | Não encontrado: nenhum processo, serviço ou contêiner correspondente |
| 3 | Permissão negada: privilégios insuficientes (tente de novo com sudo; veja [9.2](#92-nota-sobre-permissões)) |
| 4 | Entrada inválida: argumentos inválidos ou correspondência ambígua |
| 5 | Erro interno: ocorreu uma falha inesperada, ou um runtime de contêiner não respondeu a tempo |
| 6 | Causa desconhecida: processo encontrado, mas não é possível rastrear o que o iniciou (os avisos dizem por quê). Não é usado no Windows, onde isso é rotineiro |

Com vários alvos, prevalece o resultado mais grave. Causa desconhecida fica acima de avisos, mas abaixo de qualquer falha (2 a 5).

`witr all` sai com `0` sempre que roda, já que quase toda máquina tem algum processo com avisos. Ele sai com `2` quando seus nomes, `--pid`, `--port`, `--file` ou `--container` não correspondem a nenhum processo (`3` quando o processo pode estar oculto para você), `4` com entrada inválida e `5` (ou `3`) quando não consegue ler a lista de processos. Com `--json`, o stdout é sempre o documento do snapshot, com o motivo em `Errors`.

#### Exemplo de uso:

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

### 8.2 Seções da saída padrão

#### Alvo

Aquilo sobre o que o usuário perguntou.

#### Processo

Executável, PID, usuário, comando, hora de início e número de reinicializações (do systemd ou do runtime de contêiner, com a política de reinicialização do contêiner) e, para um processo em contêiner, o contêiner, a imagem, as portas publicadas e o projeto do Compose. No Windows, o campo de usuário mostra o nível de integridade quando ele não é o Medium normal (`(elevated)` para administrador); no Linux, uma linha `Security` mostra o perfil do AppArmor ou o contexto do SELinux de um processo confinado.

Os horários estão no fuso horário local; `TZ` escolhe outro (`Europe/Berlin`, ou uma regra POSIX como `UTC+3`), exceto no Windows.

#### Por que existe

Uma cadeia causal de ancestrais que mostra como o processo passou a existir.
Este é o valor central do witr.

Quando o processo que o iniciou já terminou, a cadeia marca a quebra com `? (original parent exited)`, em vez de atribuí-lo a quem quer que o tenha adotado.

#### Origem

O sistema principal responsável por iniciar ou supervisionar o processo (melhor esforço).

Exemplos:

- unit do systemd, com informações de agendamento para serviços disparados por timer (Linux)
- serviço do launchd, com detalhes de agendamento/gatilho (macOS)
- sessão SSH (com IP remoto e terminal)
- contêiner do docker
- gerenciador de processos (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- tarefa do cron
- shell interativo (detecta sessões do tmux/screen)
- sandbox do Snap/Flatpak (Linux)

Uma tarefa do cron, ou um programa que um gerenciador de processos mantém rodando, é atribuído ao cron ou a esse gerenciador; a descrição diz o que executa o gerenciador (por exemplo, `which systemd runs as cron.service`).

Uma linha **Logs** diz onde ler os logs da origem: `journalctl` para o systemd, o comando `logs` do runtime para um contêiner, os arquivos de saída de um job do launchd ou o log unificado, o Visualizador de Eventos para serviços do Windows, `/var/log/messages` para o rc.d, o log do cron, `pm2 logs <app>` ou `supervisorctl tail <program>`.

Só **uma origem principal** é selecionada. Se o pai original já terminou e nada no próprio processo (seu contêiner, unit de serviço, sessão ou job do launchd) o explica, a origem é `unknown`, em vez de um palpite; quando a origem é o init, ela continua `init`, com a observação de que o init apenas o adotou.

#### Contexto (melhor esforço)

- Diretório de trabalho
- Nome e branch do repositório Git
- Sockets: primeiro os listeners, cada um com o número de conexões que aceitou, depois os demais sockets; uma conexão aparece como `local → remote`
- Bind público vs. privado

#### Avisos

Observações não bloqueantes:

- O processo é um zumbi (defunct) ou está parado (estado T; suspenso no Windows)
- O processo usa muita CPU (mais de 2 horas de tempo de CPU no total) ou muita memória (>1GB de RSS)
- O processo está escutando em uma interface pública (0.0.0.0 ou ::)
- O processo está rodando como root
- Capabilities perigosas do Linux em um processo não root (CAP_SYS_ADMIN, CAP_SYS_PTRACE etc.)
- O serviço ou contêiner reiniciou mais de 5 vezes
- Nenhum supervisor ou gerenciador de serviços conhecido foi detectado
- O processo pai original já terminou, então não é possível rastrear o que iniciou o processo (mostrado no lugar do aviso anterior)
- O processo está rodando há mais de 90 dias
- O processo está rodando a partir de um diretório de trabalho suspeito (`/tmp` ou `/var/tmp`, ou `/` para um processo que nenhum gerenciador de serviços iniciou)
- O processo está rodando um executável a partir de um diretório temporário (`/tmp`, `/var/tmp` ou `/dev/shm`)
- O contêiner não tem healthcheck configurado
- O nome do serviço e o nome do processo não coincidem (não se aplica a serviços do Windows, cujos nomes não são nomes de programas)
- O processo está rodando a partir de um binário excluído
- Indícios de injeção de bibliotecas (`LD_PRELOAD` no Linux e no FreeBSD, `DYLD_*` no macOS)

---

### 8.3 Saída JSON

`--json` foi pensado para scripts e ferramentas, e sua saída é um contrato:

- **Estável:** os nomes dos campos, o que significam e seus tipos. Novas versões podem adicionar campos, então ignore os que você não reconhecer.
- **Fora do contrato:** a ordem dos campos, os espaços em branco e a redação dos textos legíveis por humanos (`Error`, `Note`, `Description` e as mensagens de aviso). Baseie-se nos campos e nos códigos de saída, não em frases.
- **Valores vazios** podem ser `null`, uma lista vazia ou simplesmente omitidos.
- **Mudanças incompatíveis** (renomear, remover ou mudar o tipo de um campo) só saem em uma versão cujas notas de release as destaquem. Um teste fixa todos os campos de todos os formatos, então uma renomeação acidental quebra o build.

| Comando | Saída |
|---------|--------|
| `witr <target> --json` | O relatório completo: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` e os demais. As variáveis de ambiente ficam de fora: use `--env --json` |
| `--short --json` | Uma lista de `{PID, Command}` do topo da cadeia até o processo, com `PPID` e `ParentExited` onde o processo que o iniciou já terminou; a entrada do próprio processo também indica o `Target` a que ela responde |
| `--tree --json` | `{Target, Ancestry, Children}`, cada um uma lista das mesmas entradas |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Um contêiner cujos processos não estão visíveis | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; aqui `Target` é um rótulo de texto (`container <name>` ou `port <n>`), não `{Type, Value}` |
| Uma consulta que falhou | `{Target, Error}`, mais `Matches` quando o alvo era ambíguo |
| Vários alvos | Uma lista dos formatos acima, uma entrada por alvo, na ordem informada |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` tem uma entrada por processo, em ordem de PID, no formato do modo usado (os de `--short`, `--tree`, `--warnings` e `--env` sem `Target`; no relatório completo, `Target` é o PID). `Total` conta todos os processos antes da filtragem; `Errors` lista os processos que não puderam ser lidos (`{PID, Command, Error}`), os alvos que não encontraram nada (`{Target, Error}`) ou por que a execução não pôde começar; `Notes` diz o que os resultados podem deixar de fora por falta de acesso |
| `witr all --summary --json` | O mesmo, com `Sources` no lugar de `Processes`: um `{Type, Name, Count, PIDs, WarningPIDs, Commands}` por origem |
| `witr all --summary --tree --json` | O mesmo, com `Tree` no lugar de `Processes`: `{PID, Command, Source, Warnings, Children}` aninhados, com `PPID` e `ParentExited` onde o pai terminou, e `Context` nos ancestrais mostrados só para conectar os processos que corresponderam |

---

## 9. Suporte a plataformas

- **Linux** (x86_64, arm64, loong64) - Suporte a todos os recursos (`/proc`).
- **macOS** (x86_64, arm64) - Usa `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - APIs nativas do Win32 (ToolHelp32, PSAPI, Service Control Manager). Sem dependência de PowerShell ou WMI.
- **FreeBSD** (x86_64, arm64) - Lê as tabelas de processos do kernel (`kern.proc.*`, `kern.lockf`) e usa `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Matriz de compatibilidade de recursos

| Recurso | Linux | macOS | Windows | FreeBSD | Observações |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Seleção de processos** |
| Por nome | ✅ | ✅ | ✅ | ✅ | |
| Por PID | ✅ | ✅ | ✅ | ✅ | |
| Por porta | ✅ | ✅ | ✅ | ✅ | |
| Por arquivo | ✅ | ✅ | ✅ | ✅ | |
| Por contêiner | ✅ | ✅ | ✅ | ✅ | Requer a CLI do runtime no PATH. |
| Entradas múltiplas/combinadas | ✅ | ✅ | ✅ | ✅ | |
| Correspondência exata | ✅ | ✅ | ✅ | ✅ | |
| Linha de comando completa | ✅ | ✅ | ✅ | ✅ | |
| Hora de início do processo | ✅ | ✅ | ✅ | ✅ | |
| Diretório de trabalho | ✅ | ✅ | ✅ | ✅ | |
| Variáveis de ambiente | ✅ | ⚠️ | ⚠️ | ✅ | O macOS mantém privadas as dos seus próprios programas (`/bin/zsh`); o Windows esconde as dos processos protegidos até de administradores. |
| **Rede** |
| Portas em escuta | ✅ | ✅ | ✅ | ✅ | |
| Conexões (extremidade remota) | ✅ | ✅ | ✅ | ✅ | |
| Endereços de bind | ✅ | ✅ | ✅ | ✅ | |
| Resolução porta → PID | ✅ | ✅ | ✅ | ✅ | |
| Fallback porta → contêiner | ✅ | ✅ | ✅ | ✅ | Uma porta ocupada pelo PID 1 (ativação por socket), por um encaminhador de portas de contêiner (`docker-proxy`, Docker Desktop, Podman, RootlessKit) ou por nenhum processo é rastreada até o serviço ou contêiner por trás dela. |
| **Detecção de serviços** |
| Gerenciador de serviços | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Serviços, FreeBSD: rc.d |
| Descrição do serviço | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: cabeçalho `rc` |
| Origem da configuração | ✅ | ✅ | ✅ | ✅ | Linux: arquivo de unit, macOS: plist, Windows: chave do Registro, FreeBSD: script rc |
| Local dos logs | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: arquivos de saída do launchd ou o log unificado, Windows: Visualizador de Eventos, FreeBSD: `/var/log/messages`; contêineres e PM2 em todas as plataformas. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Contêineres | ✅ | ✅ | ✅ | ✅ | Docker (com Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima no macOS e no Linux; Incus, LXC e LXD no Linux; jails no FreeBSD; `container` da Apple no macOS. |
| Detecção de sessão SSH | ✅ | ✅ | ✅ | ✅ | Detecta o IP remoto e o terminal. |
| Detecção de tmux/screen | ✅ | ✅ | ❌ | ✅ | Mostra o nome da sessão na origem. |
| Detecção de agendamento | ✅ | ✅ | ❌ | ❌ | Linux: timers do systemd, macOS: intervalos/calendário do launchd. |
| Contagem de reinicializações | ✅ | ⚠️ | ⚠️ | ⚠️ | Serviços do systemd no Linux; contêineres onde quer que rodem Docker, Podman, nerdctl ou Kubernetes. No FreeBSD, só os contêineres Podman do root consultados com `--container`. |
| Detecção de pai encerrado | ✅ | ✅ | ⚠️ | ✅ | O Windows marca a quebra, mas não emite aviso, já que lá é rotina os programas inicializadores terminarem. |
| Detecção de Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Saúde e diagnóstico** |
| Detecção de uso de CPU | ✅ | ✅ | ✅ | ✅ | |
| Detecção de uso de memória | ✅ | ✅ | ✅ | ✅ | |
| Detecção do estado de saúde | ✅ | ✅ | ✅ | ✅ | |
| Arquivos abertos / handles | ✅ | ⚠️ | ⚠️ | ✅ | macOS e Windows: só a contagem. |
| Bloqueios de arquivo | ✅ | ✅ | ❌ | ✅ | macOS: sem Acesso Total ao Disco, os arquivos em pastas protegidas por privacidade (Mesa, Documentos, Downloads, iCloud), em outros volumes ou em sistemas de arquivos de rede não são verificados; uma nota informa quantos são. FreeBSD: 13.2 e posteriores. |
| Detecção de binário excluído | ✅ | ✅ | ✅ | ✅ | Avisa se o executável não existe mais. |
| Avisos de capabilities | ✅ | ❌ | ❌ | ❌ | Avisa sobre capabilities perigosas em processos não root. |
| Contexto de segurança | ✅ | ❌ | ✅ | ❌ | Linux: perfil do AppArmor ou contexto do SELinux; Windows: nível de integridade (elevated, system, low). |
| **Contexto** |
| Detecção de repositório/branch Git | ✅ | ✅ | ✅ | ✅ | |
| **Modo interativo (TUI)** |
| Aba Processes | ✅ | ✅ | ✅ | ✅ | |
| Aba Ports | ✅ | ✅ | ✅ | ✅ | |
| Aba Containers | ✅ | ✅ | ✅ | ✅ | |
| Aba Locks | ✅ | ✅ | ❌ | ✅ | A alternância (`a`) mostra todos os arquivos abertos. |
| Detalhes do processo | ✅ | ✅ | ✅ | ✅ | |
| Ações do processo | ✅ | ✅ | ✅ | ✅ | Windows: Terminate equivale a Kill; Renice define a classe de prioridade. |

**Legenda:** ✅ Suporte completo | ⚠️ Suporte parcial/limitado | ❌ Não disponível

---

### 9.2 Nota sobre permissões

#### Linux/FreeBSD

O witr inspeciona diretórios do sistema que podem exigir permissões elevadas.

Se você não estiver vendo as informações esperadas, tente rodar o witr com sudo:

```bash
sudo witr [your arguments]
```

No Linux sem root, uma porta ocupada pelo processo de outro usuário mostra a qual usuário ela pertence, mas não o processo; e quando nenhum processo visível para você mantém aberto um arquivo que não é seu, o witr diz que o processo de outro usuário pode estar com ele aberto (código `3`). O FreeBSD mostra os sockets de todos os usuários sem root, a menos que `security.bsd.see_other_uids` ou `see_other_gids` seja 0, ou que `see_jail_proc` seja 0 enquanto uma jail estiver em execução: nesse caso, o witr diz quais sockets não consegue ver e sai com código `2` (com sudo é possível verificar). Com root, uma porta que nenhum processo ocupa é informada como não encontrada (código `2`): no WSL, isso normalmente é um processo em outra distro, já que todas as distros compartilham a mesma rede. Contêineres rootless do Podman e do nerdctl pertencem ao usuário que os executa: sob `sudo`, o witr consulta o runtime desse usuário além do runtime do root, e como root sem `sudo`, o runtime de cada usuário que tenha contêineres rootless rodando. No FreeBSD, onde o Podman não tem modo rootless, o witr só executa o Podman como root.

Em um contêiner, o root geralmente roda sem `CAP_SYS_PTRACE`, então o Linux esconde dele os detalhes dos processos de outros usuários, como faria com qualquer outro usuário; o witr então aponta essa capability em vez do sudo (código `3`). Inicie o contêiner com `--cap-add SYS_PTRACE` para que o witr veja todos os processos.

#### macOS

Algumas operações podem exigir permissões elevadas:

```bash
sudo witr [your arguments]
```

Observação: por causa da Proteção da Integridade do Sistema (SIP) do macOS, alguns detalhes de processos do sistema podem ficar inacessíveis mesmo com sudo.

Sem root, o witr lê por conta própria as tabelas de sockets do macOS, então vê os listeners de todos os usuários. O macOS 27 os esconde de uma cópia do witr que tenha apenas assinatura ad-hoc ou autoassinada (uma cópia feita com `go install` ou `go build`, ou reassinada), de uma cópia executada sob um programa com assinatura ad-hoc (como um tmux compilado pelo Homebrew) e do build para Intel sob o Rosetta (use o build arm64); o witr então diz que os sockets de outros usuários estão ocultos (código `3`). O macOS também mantém privados os ambientes dos seus próprios programas (como `/bin/zsh`), e o `--env` avisa isso.

#### Executando o witr como root (Linux, macOS, FreeBSD)

Como root, o witr só executa programas auxiliares como `docker`, `crictl` ou `tmux` como root a partir de pastas que apenas o root pode alterar, ignorando cópias na pasta do Homebrew ou na sua pasta pessoal. Sem uma cópia assim, ele os executa como o usuário que rodou o `sudo` (e, sem `sudo`, não os executa). Em um Mac, isso significa que o `docker` do Docker Desktop roda como você sob `sudo`, que é onde estão os seus contêineres.

Não deixe ninguém rodar o witr com `sudo` sem senha, a não ser que você confie a essa pessoa o acesso de root: o modo interativo do witr pode parar ou pausar qualquer processo.

#### Windows

Para ver detalhes de processos de outros usuários e de serviços do sistema, execute o terminal como **Administrador**.

```powershell
# Execute em um PowerShell como Administrador
.\witr.exe [your arguments]
```

O Windows não informa se um socket UDP está conectado, então um socket UDP na porta 49152 ou acima, a faixa que o Windows destina a clientes, não é contado como em escuta (sem aviso de interface pública e sem correspondência em `witr all --listening`).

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
