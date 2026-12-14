<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · **Italiano** · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Questa è una traduzione del [README in inglese](../README.md), che è il riferimento e potrebbe essere più aggiornato.</sub>

# witr

### Perché è in esecuzione?
Risali da qualsiasi processo, porta, container o file fino alla catena esatta che lo ha avviato.<br>
Un solo comando, JSON leggibile dalle macchine o una [TUI interattiva](#5-modalità-interattiva-tui).

[![Ultima release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Piattaforme](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-piattaforme-supportate) <br> [![Gestori di pacchetti](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr su Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repository Go del mese su Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN del mese su Hacker News, dicembre 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Perché è in esecuzione? Risali all'origine di processi, porte, container o file. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-tutti-i-processi-witr-all) per tutti i processi insieme &nbsp;·&nbsp; 🤖 [**Agenti AI**](#3-usare-witr-con-gli-agenti-ai-per-la-programmazione) con JSON e una skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-usare-witr-in-github-actions) con setup-witr

### 🎮 [**Prova witr nel tuo browser →**](https://pranshuparmar.github.io/witr/?lang=it)
*Indaga su una macchina Linux simulata con un tutorial guidato o in una sandbox a esplorazione libera, senza installare nulla.*

<a href="https://pranshuparmar.github.io/witr/?lang=it"><img width="1232" alt="La TUI interattiva di witr, witr all --listening --summary --tree che spiega ogni processo in ascolto e cosa lo mantiene in esecuzione, e witr --port 5000 --short che risale da una porta fino a node passando per PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**Scopo**](#1-scopo) • [**Installazione**](#2-installazione) • [**Agenti AI**](#3-usare-witr-con-gli-agenti-ai-per-la-programmazione) • [**GitHub Actions**](#4-usare-witr-in-github-actions) • [**TUI**](#5-modalità-interattiva-tui)
<br>
[**Esempi**](#6-esempi-di-output) • [**Flag**](#7-flag-e-opzioni) • [**Comportamento dell'output**](#8-comportamento-delloutput) • [**Piattaforme**](#9-piattaforme-supportate) • [**Sponsor**](#10-sponsor)

</div>

---

## 1. Scopo

**witr** esiste per rispondere a una sola domanda:

> **Perché è in esecuzione?**

Quando qualcosa è in esecuzione su un sistema, che si tratti di un processo, di un servizio o di qualcosa associato a una porta, c'è sempre una causa. Spesso quella causa è indiretta, poco evidente o distribuita su più livelli, come supervisor, container, servizi o shell.

Gli strumenti esistenti (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) espongono stato e metadati. Mostrano _cosa_ è in esecuzione, ma lasciano a te il compito di dedurre _perché_, correlando a mano gli output di strumenti diversi.

**witr** rende esplicito questo nesso causale. Porte, servizi, container e file si riconducono tutti a un **PID**, e witr risponde a queste domande:

1. Cosa è in esecuzione?
2. Come è stato avviato?
3. Cosa lo mantiene in esecuzione?
4. A quale contesto appartiene?
5. Cos'altro è in esecuzione su questo sistema, e perché?

La risposta arriva come un unico report leggibile, come JSON per script e agenti AI, oppure in una **dashboard TUI interattiva**.

```bash
witr node                 # perché questo processo node è in esecuzione?
witr --port 8080          # cosa occupa la porta 8080, e perché?
witr --pid 1234 --tree    # antenati e processi figli, ad albero
witr --container redis    # un container, su Docker, Podman, Kubernetes e altri
witr all --summary --tree # tutti i processi della macchina, e perché ognuno è in esecuzione
witr --port 8080 --json   # la stessa risposta per script e agenti AI
witr                      # esplora tutto nella TUI interattiva
```

> 📖 Ti incuriosisce come è nato witr? [Leggi la storia](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Installazione

witr è distribuito come singolo binario statico per Linux, macOS, FreeBSD e Windows. Dalla 0.4.0, ogni file elencato nel `SHA256SUMS` di una release ha anche un'[attestazione di build](https://github.com/pranshuparmar/witr/attestations): un registro firmato del fatto che l'ha compilato il workflow di rilascio di witr stesso. [Installazione manuale](#23-installazione-dai-sorgenti-e-manuale) mostra come verificarla.

È anche pacchettizzato da molte distribuzioni e gestori di pacchetti (vedi lo stato su [Repology](https://repology.org/project/witr/versions)); i pacchetti della community possono essere in ritardo rispetto alle release su GitHub.

> [!TIP]
> Se usi un gestore di pacchetti (Homebrew, Conda, Winget, ecc.), ti consigliamo di installare witr tramite quello, per aggiornarlo più facilmente. Altrimenti, lo script di installazione è il modo più rapido per iniziare.

---

### 2.1 Installazione rapida

#### Unix (Linux, macOS e FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Dettagli dello script</summary>

Lo script:
- Rileva il sistema operativo (`linux`, `darwin` o `freebsd`)
- Rileva l'architettura della CPU (`amd64`, `arm64` o `loong64` su Linux)
- Scarica l'ultimo binario rilasciato e le pagine man
- Li verifica con il file `SHA256SUMS` della release e si ferma se non corrispondono
- Lo installa in `/usr/local/bin/witr`
- Installa le pagine man (`witr.1` e una per ogni sottocomando, come `witr-all.1`) in `/usr/local/share/man/man1/`

Su FreeBSD lo script richiede `bash` e `curl`, che il sistema base non include: esegui prima `pkg install bash curl`, oppure installa witr con `pkg install witr` (vedi sotto).

Per installarlo altrove, ad esempio in `~/.local` (senza bisogno di sudo), passa `INSTALL_PREFIX` a `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Dettagli dello script</summary>

Lo script:
- Rileva l'architettura della CPU (`amd64` o `arm64`)
- Scarica lo zip dell'ultima release
- Lo verifica con il file `SHA256SUMS` della release e si ferma se non corrisponde
- Estrae `witr.exe` in `%LocalAppData%\witr\bin`
- Aggiunge quella cartella al `PATH` del tuo utente

</details>

---

### 2.2 Gestori di pacchetti

<details>
<summary><strong>APT (Debian, Ubuntu e derivate)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Puoi installare **witr** dai repository ufficiali di Debian e Ubuntu (Ubuntu 26.04+, Debian sid e successive), oltre che da distribuzioni derivate come Kali Linux, Devuan e Raspbian:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS e Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Puoi installare **witr** con [Homebrew](https://brew.sh/) su macOS o Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Puoi installare **witr** con [MacPorts](https://www.macports.org/) su macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux e Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Puoi installare **witr** con [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) o [pixi](https://pixi.prefix.dev/latest/) su macOS, Linux e Windows:

```bash
conda install -c conda-forge witr
# in alternativa, con mamba
mamba install -c conda-forge witr
# in alternativa, con pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Su Arch Linux e derivate, installalo dal [pacchetto AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# in alternativa, con paru
paru -S witr-bin
# oppure usa il tuo AUR helper preferito
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Puoi installare **witr** tramite [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (multipiattaforma)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Puoi installare **witr** con [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


Puoi installare **witr** su FreeBSD dal [port su FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# oppure
pkg install sysutils/witr
```

Oppure compilalo dai Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Puoi installare **witr** con [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Puoi installare **witr** con [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Puoi installare **witr** dal [repository di AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Puoi installare **witr** dal [repository di GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS e Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Puoi installare **witr** da [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Provalo in una shell temporanea
nix-shell -p witr

# Oppure installalo nel tuo profilo
nix profile install nixpkgs#witr
```

Su NixOS, aggiungilo alla configurazione di sistema:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (gentoo-zh overlay)</strong></summary>
<br>


Su Gentoo, **witr** si trova nell'overlay della community [gentoo-zh](https://github.com/microcai/gentoo-zh) ([pacchetto](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) e viene compilato dai sorgenti:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

È contrassegnato come in test (testing); su un sistema stabile, accettalo prima:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Puoi installare **witr** con [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux e Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Puoi installare **witr** con [aqua](https://aquaproj.github.io/):

```bash
# Aggiungi il pacchetto
aqua g -i pranshuparmar/witr

# Installa i pacchetti elencati in aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Puoi installare **witr** con [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux e Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Puoi installare **witr** con [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# con versioni di mise precedenti alla 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS e Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Puoi installare **witr** con `pkgm` di [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Pacchetti precompilati (deb, rpm, apk)</strong></summary>
<br>

**witr** fornisce pacchetti nativi per le principali distribuzioni Linux: file `.deb`, `.rpm` e `.apk` per amd64, arm64 e loong64 sulla [pagina delle release su GitHub](https://github.com/pranshuparmar/witr/releases/latest). I loro nomi contengono la versione, quindi questi comandi cercano l'ultimo nel file `SHA256SUMS` della release e verificano il download con esso:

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

Poi installalo:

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

### 2.3 Installazione dai sorgenti e manuale

<details>
<summary><strong>Go (multipiattaforma)</strong></summary>
<br>

Puoi installare l'ultima versione direttamente dai sorgenti:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Richiede Go 1.26 o successivo e mette `witr` in `$(go env GOBIN)`, oppure in `$(go env GOPATH)/bin` se quella variabile non è impostata; la directory deve trovarsi nel tuo `PATH`.
</details>

<details>
<summary><strong>Installazione manuale</strong></summary>
<br>

Se preferisci l'installazione manuale, segui questi semplici passaggi per la tua piattaforma:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Determina sistema operativo e architettura
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

# 2. Scarica il binario, con il nome con cui compare in SHA256SUMS, e SHA256SUMS stesso
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verifica il checksum (facoltativo; fermati qui se non stampa OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Con la CLI di GitHub, verifica anche che l'abbia compilato il workflow di rilascio di witr (witr 0.4.0 e successive)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Rinomina e installa
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Installa le pagine man (facoltativo): witr.1 e una per ogni sottocomando, come witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Pulizia
rm SHA256SUMS
```

**Windows (PowerShell)**

```powershell
# 1. Determina l'architettura
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Scarica lo zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verifica il checksum (facoltativo; fermati qui se non stampa OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Con la CLI di GitHub, verifica anche che l'abbia compilato il workflow di rilascio di witr (witr 0.4.0 e successive)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Estrai lo zip in una cartella dedicata
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Installa nella directory bin locale
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Aggiungi al Path dell'utente (in modo permanente)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Pulizia
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Esecuzione senza installazione

<details>
<summary><strong>Nix</strong></summary>
<br>

Se usi Nix, puoi eseguire **witr** senza installarlo con il pacchetto precompilato di nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

Oppure compilarlo dai sorgenti con il flake di witr:

```bash
nix run github:pranshuparmar/witr -- --help
```

Per installare invece nel tuo profilo la build del flake, con le pagine man e i completamenti per la shell:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Se usi [pixi](https://pixi.prefix.dev/latest/), puoi eseguirlo senza installarlo su Linux, macOS o Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Se usi [pkgx](https://pkgx.sh/), puoi eseguirlo senza installarlo su macOS o Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Altre operazioni

<details>
<summary><strong>Verifica dell'installazione</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS e FreeBSD
```
</details>

<details>
<summary><strong>Completamento della shell</strong></summary>
<br>

`witr` completa i suoi sottocomandi e flag, i PID in esecuzione per `--pid` e `--parent`, le porte in ascolto per `--port` e i valori di `witr all --source`. I pacchetti deb, rpm e apk, Homebrew e il flake Nix installano gli script per Bash, Zsh e Fish; altrimenti aggiungi la riga per la tua shell:

**Bash** (richiede il pacchetto `bash-completion`; su macOS usa Zsh oppure la `bash` di Homebrew con `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

La prima riga abilita `compinit`; omettila se il tuo `~/.zshrc` lo esegue già.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Per renderlo permanente:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Per renderlo permanente, aggiungi la riga qui sopra al tuo $PROFILE
```
</details>

<details>
<summary><strong>Disinstallazione</strong></summary>
<br>

Se hai installato witr tramite un gestore di pacchetti (Homebrew, Conda, ecc.), usa il relativo comando di disinstallazione (ad es. `brew uninstall witr`).

Per rimuovere completamente un'installazione di **witr** fatta con lo script o a mano:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Se hai installato con `INSTALL_PREFIX`, usa quella cartella al posto di `/usr/local` (senza `sudo` se la cartella è tua).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Rimuovi la directory di installazione dal PATH dell'utente
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Usare witr con gli agenti AI per la programmazione

Gli agenti AI per la programmazione (Claude Code, Codex, Cursor e altri) si imbattono spesso in porte già in uso, server di sviluppo rimasti attivi e container poco chiari, e li aggirano concatenando `lsof`, `ps`, `netstat` e `docker ps`. witr risponde alle stesse domande con un solo comando, e due caratteristiche lo rendono facile da usare per un agente:

- **`--json`** stampa il report completo (il processo, la sua catena di antenati, l'origine che lo ha avviato ed eventuali avvisi) e, per una ricerca non riuscita, `{Target, Error}`. `witr all --json` fa lo stesso per tutti i processi in una volta, o per tutti quelli che corrispondono a un nome o a un filtro. Tutti i formati sono elencati in [8.3 Output JSON](#83-output-json).
- **Gli exit code** dicono cosa è successo senza dover analizzare alcun testo (vedi [8.1 Exit code](#81-exit-code)). L'exit code `1` significa che il processo è stato trovato e ha degli avvisi; non indica un errore.

Aggiungi una breve nota come questa alle istruzioni per gli agenti del tuo progetto (`AGENTS.md`, `CLAUDE.md` o simili):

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

### Skill ufficiale per agenti

Per indicazioni più complete, installa la skill ufficiale: dice all'agente quale comando si adatta alla situazione, come leggere il JSON e gli exit code, e di chiedere prima di fermare qualsiasi cosa trovata da witr. Il binario `witr` va comunque installato.

- **Claude Code:** esegui `/plugin marketplace add pranshuparmar/witr`, poi `/plugin install witr@witr`.
- **Altri agenti che leggono le Agent Skills, o installazione manuale:** copia [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) nella cartella delle skill dell'agente (per Claude Code, `~/.claude/skills/`).

---

## 4. Usare witr in GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

I job di CI falliscono spesso per motivi che witr spiega con un solo comando: una porta già occupata da un service container o da un server lasciato in esecuzione da uno step precedente, processi che si accumulano su un runner self-hosted, o una build che avvia qualcosa di inatteso.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installa witr sui runner Linux, macOS e Windows, verificandolo con i checksum della release e, dalla 0.4.0, con le sue attestazioni di build. Ad esempio, per spiegare una porta occupata quando uno step fallisce:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` evita che l'exit code di witr faccia fallire lo step (vedi [8.1 Exit code](#81-exit-code)).

Su un runner self-hosted, `witr all` elenca cosa ha lasciato in esecuzione un job, e perché ogni processo è ancora lì. Esce con 0 ogni volta che viene eseguito, quindi non ha bisogno di `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

Il README di setup-witr contiene altre ricette, ad esempio come conservare uno snapshot di tutti i processi insieme ai risultati del job.

---

## 5. Modalità interattiva (TUI)

Eseguire `witr` senza argomenti, o con `-i`, apre nel terminale una dashboard aggiornata in tempo reale, con schede per processi, porte, container e lock sui file (su Windows manca la scheda Locks). Aggiungi un target per aprirla già posizionata su di esso: `witr -i -p 1234` seleziona quel PID, `witr -i nginx` filtra l'elenco dei processi, e `-o 5432`, `-c web` o `-f /path` aprono la scheda Ports, Containers o Locks filtrata su quel valore.

### Funzionalità principali:
- **Scheda Processes**: elenco in tempo reale, ordinabile e filtrabile, di tutti i processi, con gli antenati di quello evidenziato in un pannello laterale.
- **Scheda Ports**: le porte in ascolto (oppure, con `a`, tutte), con i processi a cui appartengono in un pannello laterale. Invio apre il processo proprietario, oppure il container per cui la porta è pubblicata.
- **Scheda Containers**: i container in esecuzione di ogni runtime trovato da witr (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, jail di FreeBSD, `container` di Apple) in un unico elenco, ciascuno con una vista di dettaglio.
- **Scheda Locks**: i lock sui file di tutto il sistema; `a` aggiunge tutti i file aperti. Una nota indica cosa la scansione non ha potuto coprire, come i lock di altri utenti senza sudo.
- **Dettagli del processo**: l'albero completo degli antenati, i processi figli, le variabili d'ambiente, la directory di lavoro, i socket, i file aperti e altro ancora.
- **Azioni sui processi**: terminazione forzata (kill), terminazione, pausa, ripresa o modifica della priorità (renice) dall'elenco o dai dettagli (`a`); la conferma indica prima il processo esatto. witr non agisce su se stesso né sulla shell, su `sudo`, su tmux o sul terminale da cui viene eseguito.
- **Tema adattivo**: i colori seguono lo sfondo chiaro o scuro del terminale; `NO_COLOR` o `--no-color` li disattivano.
- **Aggiornamento automatico**: ogni scheda si aggiorna da sola ogni 3 secondi, rallentando quando il sistema è sotto carico.

### Tasti

| Dove | Tasti |
|-------|------|
| Ovunque | `1`–`4` cambiano scheda (`1`–`3` su Windows); `/` cerca nella scheda corrente (Invio o Esc escono dalla casella di ricerca); `q` o Esc chiudono witr, e Ctrl+C lo chiude sempre |
| Elenchi | ↑/↓ spostano la selezione; Invio apre il processo evidenziato, il proprietario di una porta o un container; Tab, Maiusc+Tab, ←/→ o `h`/`l` passano dall'elenco al suo pannello laterale e viceversa (schede Processes e Ports); `a` apre le azioni (Processes), alterna LISTEN/ALL (Ports) o mostra tutti i file aperti (Locks) |
| Ordinamento (ripremi per invertire) | Processes: `p` PID, `n` nome, `u` utente, `c` CPU, `m` memoria, `t` ora di avvio · Ports: `p` porta, `t` protocollo, `n` indirizzo, `s` stato · Containers: `i` ID, `n` nome, `r` runtime, `g` immagine, `s` stato · Locks: `p` PID, `n` processo, `t` tipo, `m` modalità, `f` percorso |
| Dettagli del processo | ↑/↓ scorrono; ←/→, `h`/`l` o Tab passano dai dettagli alle variabili d'ambiente e viceversa; `a` apre le azioni; Esc, `q` o Backspace tornano indietro |
| Azioni (dopo `a`) | `k` kill, `t` termina, `p` metti in pausa, `r` riprendi, `n` renice; poi `y` conferma, e `n` o Esc annullano. Renice chiede invece un valore di nice (da −20 a 19): Invio lo applica, Esc annulla |

Funziona anche il mouse: clicca una riga per selezionarla, fai doppio clic per aprirla, clicca l'intestazione di una colonna per ordinare e usa la rotellina per scorrere.

---

## 6. Esempi di output

> 💡 Preferisci imparare facendo? Questi esempi vengono dalla macchina simulata del [tutorial interattivo nel browser](https://pranshuparmar.github.io/witr/?lang=it), dove puoi eseguirli tu stesso, senza installare nulla.

### 6.1 Ricerca per nome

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

### 6.2 Output breve

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Output ad albero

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

Nota: _la vista ad albero include i processi figli diretti del target (fino a 10) ed evidenzia il processo target._

---

### 6.4 Corrispondenze multiple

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

I nomi vengono confrontati come sottostringhe, quindi `ssh` trova anche ogni `sshd`. `witr ssh -x` trova solo il nome intero (o un argomento intero), e `witr all ssh` spiega ogni corrispondenza (vedi [6.9](#69-tutti-i-processi-witr-all)).

---

### 6.5 Ricerca per file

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

`--file` trova i processi che tengono aperto un file: un file di lock, un log, una named pipe o il server dietro un socket Unix (il server e le connessioni che ha accettato, non i suoi client).

---

### 6.6 Ricerca per container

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

Cerca un container per nome, ID, immagine, comando o progetto/servizio Compose in ogni runtime trovato da witr. Quando il container gira dentro una VM (Docker Desktop, una Podman machine, `container` di Apple), witr mostra invece la vista che ne ha il runtime.

---

### 6.7 Input multipli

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

I flag dei target si possono ripetere e combinare, i risultati seguono l'ordine in cui li hai digitati e ogni modalità di output funziona con più target. Un target che non va a buon fine mostra il suo errore nella propria sezione.

---

### 6.8 Avvisi, output dettagliato e JSON

Gli avvisi chiudono il report standard (vedi 6.6). `--warnings` mostra solo quelli:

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
<summary><strong><code>--verbose</code></strong>: aggiunge al report standard CPU, memoria, I/O, file aperti e lock, file descriptor, thread e processi figli</summary>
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
<summary><strong><code>--json</code></strong>: lo stesso report per script e agenti AI (abbreviato)</summary>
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

Tutti i formati JSON sono elencati in [8.3 Output JSON](#83-output-json).
</details>

---

### 6.9 Tutti i processi (`witr all`)

`witr all` spiega tutti i processi in esecuzione in un dato momento, con la stessa risposta che witr dà per un singolo processo. Nomi e filtri lo restringono ai processi corrispondenti, e ogni modalità di output funziona anche qui. `--summary` mostra l'intera macchina a colpo d'occhio, raggruppata in base a cosa mantiene in esecuzione ogni processo:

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

`--summary --tree` disegna tutti i processi come un unico albero, con un'etichetta che indica cosa ha avviato ciascuno nei punti in cui cambia:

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

Senza `--summary`, ogni processo riceve l'output del comando principale sotto un separatore, come con gli input multipli: il report completo, oppure `--short` (una riga ciascuno), `--tree`, `--warnings` (solo i processi con avvisi) o `--env`. Alcuni usi:

```bash
witr all nginx                      # tutti i processi nginx, mentre witr nginx ti chiederebbe di sceglierne uno
witr all --source unknown --short   # ciò che nulla spiega, una riga ciascuno
witr all --listening                # tutto ciò che è in ascolto, e perché è in esecuzione
witr all --user postgres --since 1h # i processi di un utente avviati nell'ultima ora
witr all --parent 1234 --tree       # tutto ciò che un processo ha avviato, direttamente o tramite altri
witr all --json | gzip > snapshot.json.gz   # uno snapshot da conservare e rivedere in seguito
```

witr non conserva alcuno storico: salvare e confrontare gli snapshot spetta a te. Vedi [7.1](#71-witr-all) per i filtri.

---

## 7. Flag e opzioni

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

Gli argomenti posizionali sono nomi di processo, confrontati come sottostringhe. Un processo viene cercato prima per il suo nome, e per la sua riga di comando (il nome di uno script, un argomento) solo quando nessun processo ha quel nome. `--exact` richiede che corrisponda un nome intero, oppure un argomento o un segmento di percorso intero (`app.py` in `/srv/app.py`).

`--pid`, `--port` e `--container` accettano anche elenchi separati da virgole (`--pid 1234,5678`); `--file` accetta un solo percorso per flag, perché un percorso può contenere una virgola.

`--container` cerca corrispondenze con il nome, l'immagine, il comando, il progetto o il servizio Compose di un container, oppure con il suo ID (o un prefisso di almeno 4 caratteri). Quando corrispondono solo container fermi, witr li elenca per nome (exit `2`). Ogni runtime ha 10 secondi per rispondere; quando uno non risponde e nient'altro corrisponde, witr dice che non è in grado di stabilirlo (exit `5`) invece di affermare che non esiste alcun container.

Senza un target, witr apre la TUI. Senza un terminale (uno script, una pipe, la CI), oppure con una modalità di output come `--json` ma senza target, esce con `4` e chiede invece un target; anche `-i` con una modalità di output esce con `4`.

Il colore viene usato solo quando l'output è un terminale. `--no-color`, oppure una variabile d'ambiente `NO_COLOR` con qualsiasi valore, lo disattiva, anche nella TUI.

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

- Gli argomenti posizionali sono nomi di processo, confrontati come nel comando principale.
- Se ripeti un filtro, basta che corrisponda uno dei suoi valori (`--user root --user www-data`); filtri diversi devono corrispondere tutti. Un valore vuoto (`--pid "$PID"` con `PID` non impostata) è un errore (exit `4`), mai un filtro che corrisponde silenziosamente a tutto.
- Nomi, `--pid`, `--port`, `--file` e `--container` selezionano i processi fin dall'inizio, quindi `witr all nginx` costa più o meno quanto `witr nginx`.
- `--container` prende tutti i processi del container. Richiede che girino su questo host (Linux, jail di FreeBSD); per un container in una VM (Docker Desktop, macOS, Windows), usa `witr --container <name>`.
- `--port` trova ciò che trova `witr --port`, compreso il container dietro una porta pubblicata.
- `--warnings` restringe sempre ai processi con avvisi, qualunque sia la vista; `--summary --tree` disegna un unico albero.
- witr stesso e i thread del kernel sono esclusi. I processi che non è possibile leggere sono elencati alla fine (`Not read`), e una `Note` segnala quando un filtro potrebbe tralasciare processi per mancanza di accesso, oppure indica un `--user` che non esiste o un `--parent` che non è in esecuzione.

---

## 8. Comportamento dell'output

### 8.1 Exit code

witr restituisce exit code significativi da usare in script, pipeline di CI e sistemi di monitoraggio:

| Codice | Significato |
|------|---------|
| 0 | OK: processo trovato, nessun avviso |
| 1 | Avvisi: processo trovato, ma con uno o più avvisi |
| 2 | Non trovato: nessun processo, servizio o container corrispondente |
| 3 | Permesso negato: privilegi insufficienti (riprova con sudo; vedi [9.2](#92-nota-sui-permessi)) |
| 4 | Input non valido: argomenti errati o corrispondenza ambigua |
| 5 | Errore interno: si è verificato un errore imprevisto, oppure un runtime dei container non ha risposto in tempo |
| 6 | Causa sconosciuta: processo trovato, ma non è possibile risalire a cosa lo ha avviato (i suoi avvisi spiegano perché). Non usato su Windows, dove è la norma |

Con più target vince il risultato più grave. Il codice 6 (causa sconosciuta) si colloca sopra gli avvisi, ma sotto qualsiasi errore (da 2 a 5).

`witr all` esce con `0` ogni volta che è stato eseguito, perché quasi ogni macchina ha qualche processo con avvisi. Esce con `2` quando i suoi nomi, `--pid`, `--port`, `--file` o `--container` non corrispondono ad alcun processo (`3` quando il processo potrebbe esserti nascosto), con `4` in caso di input errato e con `5` (o `3`) quando non riesce a leggere l'elenco dei processi. Con `--json`, lo stdout è sempre il documento dello snapshot, con il motivo in `Errors`.

#### Esempio d'uso:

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

### 8.2 Sezioni del report standard

#### Target

Ciò su cui hai chiesto informazioni.

#### Processo (Process)

Eseguibile, PID, utente, comando, ora di avvio e numero di riavvii (da systemd o dal runtime dei container, con la policy di riavvio del container) e, per un processo in un container, il container, l'immagine, le porte pubblicate e il progetto Compose. Su Windows l'utente riporta il livello di integrità quando non è il normale Medium (`(elevated)` per l'amministratore); su Linux, una riga `Security` mostra il profilo AppArmor o il contesto SELinux di un processo confinato.

Gli orari sono nel fuso orario locale; `TZ` ne sceglie un altro (`Europe/Berlin`, o una regola POSIX come `UTC+3`), tranne che su Windows.

#### Perché esiste (Why It Exists)

Una catena causale di antenati che mostra come è nato il processo.
È il cuore di witr.

Quando il processo che lo ha avviato è terminato, la catena segna l'interruzione con `? (original parent exited)` invece di attribuirne il merito a chi lo ha adottato.

#### Origine (Source)

Il sistema principale responsabile dell'avvio o della supervisione del processo (per quanto possibile).

Esempi:

- unità systemd con informazioni sulla pianificazione per i servizi attivati da timer (Linux)
- servizio launchd con dettagli su pianificazione/attivazione (macOS)
- sessione SSH (con IP remoto e terminale)
- container docker
- gestore di processi (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- job cron
- shell interattiva (rileva le sessioni tmux/screen)
- sandbox Snap/Flatpak (Linux)

Un job cron, o un programma che un gestore di processi mantiene in esecuzione, viene attribuito a cron o a quel gestore; la descrizione dice cosa esegue il gestore (ad esempio `which systemd runs as cron.service`).

Una riga **Logs** indica dove leggere i log dell'origine: `journalctl` per systemd, il comando `logs` del runtime per un container, i file di output di un job launchd o il log unificato, il Visualizzatore eventi per i servizi Windows, `/var/log/messages` per rc.d, il log di cron, `pm2 logs <app>` o `supervisorctl tail <program>`.

Viene selezionata **una sola origine principale**. Se il processo padre originale è terminato e niente del processo stesso (il suo container, la sua unità di servizio, la sessione o il job launchd) lo spiega, l'origine è `unknown` anziché un'ipotesi; quando l'origine è init, resta `init`, con una nota che indica che init lo ha solo adottato.

#### Contesto (per quanto possibile)

- Directory di lavoro
- Nome e branch del repository Git
- Socket: prima quelli in ascolto, ciascuno con il numero di connessioni che ha accettato, poi gli altri socket; una connessione è mostrata come `local → remote`
- Bind pubblico o privato

#### Avvisi (Warnings)

Osservazioni non bloccanti:

- Il processo è uno zombie (defunct) o è fermo (stato T; sospeso su Windows)
- Il processo usa molta CPU (più di 2 ore di tempo di CPU in totale) o molta memoria (>1GB di RSS)
- Il processo è in ascolto su un'interfaccia pubblica (0.0.0.0 o ::)
- Il processo è in esecuzione come root
- Capability Linux pericolose su un processo non root (CAP_SYS_ADMIN, CAP_SYS_PTRACE, ecc.)
- Il servizio o il container si è riavviato più di 5 volte
- Nessun supervisor o gestore di servizi noto rilevato
- Il processo padre originale è terminato, quindi non è possibile risalire a cosa ha avviato il processo (mostrato al posto del precedente)
- Il processo è in esecuzione da oltre 90 giorni
- Il processo gira da una directory di lavoro sospetta (`/tmp` o `/var/tmp`, oppure `/` per un processo non avviato da un gestore di servizi)
- Il processo esegue un eseguibile da una directory temporanea (`/tmp`, `/var/tmp` o `/dev/shm`)
- Il container non ha un healthcheck configurato
- Il nome del servizio e il nome del processo non corrispondono (non per i servizi Windows, i cui nomi non sono nomi di programmi)
- Il processo è in esecuzione da un binario eliminato
- Indicatori di iniezione di librerie (`LD_PRELOAD` su Linux e FreeBSD, `DYLD_*` su macOS)

---

### 8.3 Output JSON

`--json` è pensato per script e strumenti, e il suo output è un contratto:

- **Stabili:** i nomi dei campi, il loro significato e i loro tipi. Le release possono aggiungere campi, quindi ignora quelli che non riconosci.
- **Fuori dal contratto:** l'ordine dei campi, gli spazi e la formulazione dei testi leggibili (`Error`, `Note`, `Description` e i messaggi di avviso). Fai affidamento sui campi e sugli exit code, non sulle frasi.
- **I valori vuoti** possono essere `null`, un elenco vuoto, oppure essere omessi.
- **Le modifiche incompatibili** (rinominare o rimuovere un campo, o cambiarne il tipo) arrivano solo in una release le cui note le segnalano esplicitamente. Un test verifica ogni campo di ogni formato, quindi una rinomina accidentale fa fallire la build.

| Comando | Output |
|---------|--------|
| `witr <target> --json` | Il report completo: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` e il resto. Le variabili d'ambiente sono escluse: usa `--env --json` |
| `--short --json` | Un elenco di `{PID, Command}` dalla cima della catena fino al processo, con `PPID` e `ParentExited` dove il processo che lo ha avviato è terminato; la voce del processo stesso indica anche il `Target` a cui risponde |
| `--tree --json` | `{Target, Ancestry, Children}`, ciascuno un elenco delle stesse voci |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Un container i cui processi non sono visibili | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; qui `Target` è un'etichetta testuale (`container <name>` o `port <n>`), non `{Type, Value}` |
| Una ricerca non riuscita | `{Target, Error}`, più `Matches` quando il target era ambiguo |
| Più target | Un elenco dei formati precedenti, una voce per target, nell'ordine indicato |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` ha una voce per processo, in ordine di PID, nel formato della modalità usata (quelli di `--short`, `--tree`, `--warnings` ed `--env` senza `Target`; il `Target` del report completo è il PID). `Total` conta tutti i processi prima del filtraggio; `Errors` elenca i processi che non è stato possibile leggere (`{PID, Command, Error}`), i target che non hanno trovato nulla (`{Target, Error}`) o il motivo per cui l'esecuzione non è potuta partire; `Notes` dice cosa potrebbe mancare nei risultati per mancanza di accesso |
| `witr all --summary --json` | Lo stesso, con `Sources` al posto di `Processes`: un `{Type, Name, Count, PIDs, WarningPIDs, Commands}` per ogni origine |
| `witr all --summary --tree --json` | Lo stesso, con `Tree` al posto di `Processes`: `{PID, Command, Source, Warnings, Children}` annidati, con `PPID` e `ParentExited` dove il padre è terminato, e `Context` sugli antenati mostrati solo per collegare i processi corrispondenti |

---

## 9. Piattaforme supportate

- **Linux** (x86_64, arm64, loong64) - Supporto completo di tutte le funzionalità (`/proc`).
- **macOS** (x86_64, arm64) - Usa `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - API Win32 native (ToolHelp32, PSAPI, Service Control Manager). Nessuna dipendenza da PowerShell o WMI.
- **FreeBSD** (x86_64, arm64) - Legge le tabelle dei processi del kernel (`kern.proc.*`, `kern.lockf`) e usa `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Matrice di compatibilità delle funzionalità

| Funzionalità | Linux | macOS | Windows | FreeBSD | Note |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Selezione dei processi** |
| Per nome | ✅ | ✅ | ✅ | ✅ | |
| Per PID | ✅ | ✅ | ✅ | ✅ | |
| Per porta | ✅ | ✅ | ✅ | ✅ | |
| Per file | ✅ | ✅ | ✅ | ✅ | |
| Per container | ✅ | ✅ | ✅ | ✅ | Richiede la CLI del runtime nel PATH. |
| Input multipli/misti | ✅ | ✅ | ✅ | ✅ | |
| Corrispondenza esatta | ✅ | ✅ | ✅ | ✅ | |
| Riga di comando completa | ✅ | ✅ | ✅ | ✅ | |
| Ora di avvio del processo | ✅ | ✅ | ✅ | ✅ | |
| Directory di lavoro | ✅ | ✅ | ✅ | ✅ | |
| Variabili d'ambiente | ✅ | ⚠️ | ⚠️ | ✅ | macOS mantiene private quelle dei propri programmi (`/bin/zsh`); Windows nasconde quelle dei processi protetti persino agli amministratori. |
| **Rete** |
| Porte in ascolto | ✅ | ✅ | ✅ | ✅ | |
| Connessioni (estremità remota) | ✅ | ✅ | ✅ | ✅ | |
| Indirizzi di bind | ✅ | ✅ | ✅ | ✅ | |
| Risoluzione porta → PID | ✅ | ✅ | ✅ | ✅ | |
| Fallback porta → container | ✅ | ✅ | ✅ | ✅ | Una porta occupata dal PID 1 (socket activation), da un port forwarder dei container (`docker-proxy`, Docker Desktop, Podman, RootlessKit) o da nessun processo viene ricondotta al servizio o al container che c'è dietro. |
| **Rilevamento dei servizi** |
| Gestore dei servizi | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Servizi, FreeBSD: rc.d |
| Descrizione del servizio | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: intestazione `rc` |
| Origine della configurazione | ✅ | ✅ | ✅ | ✅ | Linux: unit file, macOS: plist, Windows: chiave di registro, FreeBSD: script rc |
| Posizione dei log | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: file di output di launchd o log unificato, Windows: Visualizzatore eventi, FreeBSD: `/var/log/messages`; container e PM2 ovunque. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Container | ✅ | ✅ | ✅ | ✅ | Docker (con Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima su macOS e Linux; Incus, LXC e LXD su Linux; jail su FreeBSD; `container` di Apple su macOS. |
| Rilevamento delle sessioni SSH | ✅ | ✅ | ✅ | ✅ | Rileva IP remoto e terminale. |
| Rilevamento di tmux/screen | ✅ | ✅ | ❌ | ✅ | Mostra il nome della sessione nell'origine. |
| Rilevamento della pianificazione | ✅ | ✅ | ❌ | ❌ | Linux: timer di systemd, macOS: intervalli/calendario di launchd. |
| Numero di riavvii | ✅ | ⚠️ | ⚠️ | ⚠️ | Servizi systemd su Linux; container ovunque girino Docker, Podman, nerdctl o Kubernetes. Su FreeBSD, solo i container Podman di root cercati con `--container`. |
| Rilevamento del padre terminato | ✅ | ✅ | ⚠️ | ✅ | Windows segna l'interruzione ma non dà avvisi, perché i suoi launcher terminano abitualmente. |
| Rilevamento di Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Salute e diagnostica** |
| Rilevamento dell'uso della CPU | ✅ | ✅ | ✅ | ✅ | |
| Rilevamento dell'uso della memoria | ✅ | ✅ | ✅ | ✅ | |
| Rilevamento dello stato di salute | ✅ | ✅ | ✅ | ✅ | |
| File aperti / handle | ✅ | ⚠️ | ⚠️ | ✅ | macOS e Windows: solo il conteggio. |
| Lock sui file | ✅ | ✅ | ❌ | ✅ | macOS: senza Accesso completo al disco, i file nelle cartelle protette per la privacy (Scrivania, Documenti, Download, iCloud), su altri volumi o su file system di rete non vengono controllati; una nota ne indica il numero. FreeBSD: 13.2 e successivi. |
| Rilevamento dei binari eliminati | ✅ | ✅ | ✅ | ✅ | Avvisa se l'eseguibile non esiste più. |
| Avvisi sulle capability | ✅ | ❌ | ❌ | ❌ | Avvisa delle capability pericolose sui processi non root. |
| Contesto di sicurezza | ✅ | ❌ | ✅ | ❌ | Linux: profilo AppArmor o contesto SELinux; Windows: livello di integrità (elevated, system, low). |
| **Contesto** |
| Rilevamento di repository/branch Git | ✅ | ✅ | ✅ | ✅ | |
| **Modalità interattiva (TUI)** |
| Scheda Processes | ✅ | ✅ | ✅ | ✅ | |
| Scheda Ports | ✅ | ✅ | ✅ | ✅ | |
| Scheda Containers | ✅ | ✅ | ✅ | ✅ | |
| Scheda Locks | ✅ | ✅ | ❌ | ✅ | `a` mostra o nasconde tutti i file aperti. |
| Dettagli del processo | ✅ | ✅ | ✅ | ✅ | |
| Azioni sui processi | ✅ | ✅ | ✅ | ✅ | Windows: la terminazione equivale al kill; renice imposta la classe di priorità. |

**Legenda:** ✅ Supporto completo | ⚠️ Supporto parziale/limitato | ❌ Non disponibile

---

### 9.2 Nota sui permessi

#### Linux/FreeBSD

witr ispeziona directory di sistema che possono richiedere permessi elevati.

Se non vedi le informazioni attese, prova a eseguire witr con sudo:

```bash
sudo witr [your arguments]
```

Su Linux senza root, per una porta occupata dal processo di un altro utente witr mostra a quale utente appartiene, ma non il processo; e quando nessun processo che puoi vedere tiene aperto un file che non è tuo, witr dice che potrebbe tenerlo aperto un processo di un altro utente (exit `3`). FreeBSD mostra i socket di tutti gli utenti anche senza root, a meno che `security.bsd.see_other_uids` o `see_other_gids` valga 0, oppure `see_jail_proc` valga 0 mentre è in esecuzione una jail: in quel caso witr dice quali socket non può vedere ed esce con `2` (con sudo puoi verificarlo). Con root, una porta non occupata da alcun processo viene segnalata come non trovata (exit `2`): su WSL di solito si tratta di un processo in un'altra distro, perché tutte le distro condividono un'unica rete. I container rootless di Podman e nerdctl appartengono all'utente che li esegue: sotto `sudo`, witr interroga il runtime di quell'utente oltre a quello di root e, come root senza `sudo`, il runtime di ogni utente che ha container rootless in esecuzione. Su FreeBSD, dove Podman non ha una modalità rootless, witr esegue Podman solo come root.

In un container, root di solito gira senza `CAP_SYS_PTRACE`, quindi Linux gli nasconde i dettagli dei processi degli altri utenti come a chiunque altro; in quel caso witr indica quella capability invece di sudo (exit `3`). Avvia il container con `--cap-add SYS_PTRACE` per permettere a witr di vedere tutti i processi.

#### macOS

Alcune operazioni possono richiedere permessi elevati:

```bash
sudo witr [your arguments]
```

Nota: a causa della System Integrity Protection (SIP) di macOS, alcuni dettagli dei processi di sistema potrebbero non essere accessibili nemmeno con sudo.

Senza root, witr legge da sé le tabelle dei socket di macOS, quindi vede i processi in ascolto di tutti gli utenti. macOS 27 li nasconde a una copia di witr con firma solo ad hoc o autofirmata (una copia ottenuta con `go install` o `go build`, o una rifirmata), a una copia eseguita sotto un programma con firma ad hoc (come un tmux compilato da Homebrew) e alla build Intel sotto Rosetta (usa la build arm64); in quel caso witr dice che i socket degli altri utenti sono nascosti (exit `3`). macOS mantiene inoltre private le variabili d'ambiente dei propri programmi (come `/bin/zsh`), e `--env` lo segnala.

#### Eseguire witr come root (Linux, macOS, FreeBSD)

Come root, witr esegue programmi di supporto come `docker`, `crictl` o `tmux` come root solo da cartelle che solo root può modificare, ignorando le copie nella cartella di Homebrew o nella tua home. Se non trova una copia del genere, li esegue come l'utente che ha lanciato `sudo` (e senza `sudo`, non li esegue affatto). Su un Mac, questo significa che sotto `sudo` il `docker` di Docker Desktop gira con il tuo utente, ed è lì che si trovano i tuoi container.

Non permettere a nessuno di eseguire witr con `sudo` senza password, se non gli affideresti anche l'accesso root: la sua modalità interattiva può fermare o mettere in pausa qualsiasi processo.

#### Windows

Per vedere i dettagli dei processi di altri utenti e dei servizi di sistema, esegui il terminale come **amministratore**.

```powershell
# Esegui in PowerShell come amministratore
.\witr.exe [your arguments]
```

Windows non indica se un socket UDP è connesso, quindi un socket UDP sulla porta 49152 o superiore, l'intervallo che Windows assegna ai client, non viene considerato in ascolto (nessun avviso di interfaccia pubblica, nessuna corrispondenza con `witr all --listening`).

---

## 10. Sponsor

Un ringraziamento speciale a chi ha sostenuto **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
