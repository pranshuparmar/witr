<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · **Français** · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Ceci est une traduction du [README en anglais](../README.md), qui fait référence et peut être plus récent.</sub>

# witr

### Pourquoi cela tourne-t-il ?
Retracez la chaîne exacte qui a lancé n'importe quel processus, port, conteneur ou fichier.<br>
Une seule commande, du JSON exploitable par des machines, ou une [TUI interactive](#5-mode-interactif-tui).

[![Dernière version](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Plateformes](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-plateformes-prises-en-charge) <br> [![Gestionnaires de paquets](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr sur Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Dépôt Go n° 1 du mois sur Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Show HN n° 1 du mois sur Hacker News, décembre 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Pourquoi cela tourne-t-il ? Retracez un processus, un port, un conteneur ou un fichier. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-tous-les-processus-witr-all) pour tous les processus &nbsp;·&nbsp; 🤖 [**Agents IA**](#3-utiliser-witr-avec-les-agents-de-codage-ia) avec JSON et un skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-utiliser-witr-dans-github-actions) avec setup-witr

### 🎮 [**Essayez witr dans votre navigateur →**](https://pranshuparmar.github.io/witr/?lang=fr)
*Enquêtez sur une machine Linux simulée, dans un tutoriel guidé ou un bac à sable en accès libre, sans rien installer.*

<a href="https://pranshuparmar.github.io/witr/?lang=fr"><img width="1232" alt="La TUI interactive de witr, witr all --listening --summary --tree qui explique chaque processus en écoute et ce qui le maintient en exécution, et witr --port 5000 --short qui remonte d'un port jusqu'à node via PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**Objectif**](#1-objectif) • [**Installation**](#2-installation) • [**Agents IA**](#3-utiliser-witr-avec-les-agents-de-codage-ia) • [**GitHub Actions**](#4-utiliser-witr-dans-github-actions) • [**TUI**](#5-mode-interactif-tui)
<br>
[**Exemples**](#6-exemples-de-sortie) • [**Flags**](#7-flags-et-options) • [**Comportement de la sortie**](#8-comportement-de-la-sortie) • [**Plateformes**](#9-plateformes-prises-en-charge) • [**Sponsors**](#10-sponsors)

</div>

---

## 1. Objectif

**witr** existe pour répondre à une seule question :

> **Pourquoi cela tourne-t-il ?**

Quand quelque chose tourne sur un système, qu'il s'agisse d'un processus, d'un service ou de quelque chose lié à un port, il y a toujours une cause. Cette cause est souvent indirecte, peu évidente, ou répartie sur plusieurs couches : superviseurs, conteneurs, services ou shells.

Les outils existants (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) exposent l'état et les métadonnées. Ils montrent _ce qui_ tourne, mais laissent l'utilisateur deviner _pourquoi_ en recoupant à la main les sorties de plusieurs outils.

**witr** rend cette causalité explicite. Ports, services, conteneurs et fichiers se ramènent tous à un **PID**, et witr répond à ces questions :

1. Qu'est-ce qui tourne ?
2. Comment cela a-t-il démarré ?
3. Qu'est-ce qui le maintient en exécution ?
4. À quel contexte appartient-il ?
5. Qu'est-ce qui tourne d'autre sur ce système, et pourquoi ?

La réponse prend la forme d'un rapport unique lisible par un humain, de JSON pour les scripts et les agents IA, ou d'un **tableau de bord TUI interactif**.

```bash
witr node                 # pourquoi ce processus node tourne-t-il ?
witr --port 8080          # qu'est-ce qui occupe le port 8080, et pourquoi ?
witr --pid 1234 --tree    # son ascendance et ses enfants sous forme d'arbre
witr --container redis    # un conteneur, sous Docker, Podman, Kubernetes et d'autres
witr all --summary --tree # tous les processus de la machine, et pourquoi chacun tourne
witr --port 8080 --json   # la même réponse pour les scripts et les agents IA
witr                      # tout parcourir dans la TUI interactive
```

> 📖 Vous vous demandez comment witr est né ? [Lisez son histoire](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Installation

witr est distribué sous la forme d'un binaire statique unique pour Linux, macOS, FreeBSD et Windows. À partir de 0.4.0, chaque fichier listé dans le `SHA256SUMS` d'une version porte aussi une [attestation de build](https://github.com/pranshuparmar/witr/attestations) : un enregistrement signé attestant que le workflow de publication de witr lui-même l'a compilé. [Installation manuelle](#23-compilation-depuis-les-sources-et-installation-manuelle) montre comment la vérifier.

Il est aussi empaqueté par de nombreuses distributions et de nombreux gestionnaires de paquets (état sur [Repology](https://repology.org/project/witr/versions)) ; les paquets communautaires peuvent être en retard sur les versions publiées sur GitHub.

> [!TIP]
> Si vous utilisez un gestionnaire de paquets (Homebrew, Conda, Winget, etc.), nous vous recommandons d'installer witr avec celui-ci pour simplifier les mises à jour. Sinon, le script d'installation est le moyen le plus rapide de commencer.

---

### 2.1 Installation rapide

#### Unix (Linux, macOS et FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Détails du script</summary>

Le script va :
- Détecter votre système d'exploitation (`linux`, `darwin` ou `freebsd`)
- Détecter l'architecture de votre CPU (`amd64`, `arm64` ou `loong64` sous Linux)
- Télécharger le dernier binaire publié et les pages de manuel
- Les vérifier par rapport au fichier `SHA256SUMS` de la version, et s'arrêter s'ils ne correspondent pas
- L'installer dans `/usr/local/bin/witr`
- Installer les pages de manuel (`witr.1` et une par sous-commande, comme `witr-all.1`) dans `/usr/local/share/man/man1/`

Sous FreeBSD, le script a besoin de `bash` et de `curl`, absents du système de base : lancez d'abord `pkg install bash curl`, ou installez witr avec `pkg install witr` (voir plus bas).

Pour l'installer ailleurs, par exemple dans `~/.local` (sans sudo), définissez `INSTALL_PREFIX` pour `bash` :

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Détails du script</summary>

Le script va :
- Détecter l'architecture de votre CPU (`amd64` ou `arm64`)
- Télécharger le zip de la dernière version
- Le vérifier par rapport au fichier `SHA256SUMS` de la version, et s'arrêter s'il ne correspond pas
- Extraire `witr.exe` dans `%LocalAppData%\witr\bin`
- Ajouter ce répertoire à votre `PATH` utilisateur

</details>

---

### 2.2 Gestionnaires de paquets

<details>
<summary><strong>APT (Debian, Ubuntu et dérivées)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Vous pouvez installer **witr** depuis les dépôts officiels de Debian et d'Ubuntu (Ubuntu 26.04+, Debian sid et versions ultérieures), ainsi que sur des distributions dérivées comme Kali Linux, Devuan et Raspbian :

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS et Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Vous pouvez installer **witr** avec [Homebrew](https://brew.sh/) sur macOS ou Linux :

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Vous pouvez installer **witr** avec [MacPorts](https://www.macports.org/) sur macOS :

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux et Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Vous pouvez installer **witr** avec [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) ou [pixi](https://pixi.prefix.dev/latest/) sur macOS, Linux et Windows :

```bash
conda install -c conda-forge witr
# ou bien avec mamba
mamba install -c conda-forge witr
# ou bien avec pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Sur Arch Linux et ses dérivées, installez-le depuis le [paquet AUR](https://aur.archlinux.org/packages/witr-bin) :

```bash
yay -S witr-bin
# ou bien avec paru
paru -S witr-bin
# ou avec votre assistant AUR préféré
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Vous pouvez installer **witr** via [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) :

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (multiplateforme)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Vous pouvez installer **witr** avec [npm](https://www.npmjs.com/package/@pranshuparmar/witr) :

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>Ports FreeBSD</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="Port FreeBSD"></a></summary>
<br>


Vous pouvez installer **witr** sous FreeBSD depuis le [port FreshPorts](https://www.freshports.org/sysutils/witr/) :

```bash
pkg install witr
# ou
pkg install sysutils/witr
```

Ou le compiler depuis les Ports :

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Vous pouvez installer **witr** avec [Chocolatey](https://community.chocolatey.org) :

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Vous pouvez installer **witr** avec [Scoop](https://scoop.sh) :

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Vous pouvez installer **witr** depuis le [dépôt AOSC OS](https://packages.aosc.io/packages/witr) :

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Vous pouvez installer **witr** depuis le [dépôt GNU Guix](https://packages.guix.gnu.org/packages/witr/) :

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS et Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Vous pouvez installer **witr** depuis [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) :

```bash
# L'essayer dans un shell temporaire
nix-shell -p witr

# Ou l'installer dans votre profil
nix profile install nixpkgs#witr
```

Sous NixOS, ajoutez-le à la configuration de votre système :

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (overlay gentoo-zh)</strong></summary>
<br>


Sous Gentoo, **witr** se trouve dans l'overlay communautaire [gentoo-zh](https://github.com/microcai/gentoo-zh) ([paquet](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), compilé depuis les sources :

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Il n'est disponible que dans la branche de test ; sur un système stable, acceptez-le d'abord :

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Vous pouvez installer **witr** avec [uniget](https://uniget.dev/) :

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux et Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Vous pouvez installer **witr** avec [aqua](https://aquaproj.github.io/) :

```bash
# Ajouter le paquet
aqua g -i pranshuparmar/witr

# Installer les paquets listés dans aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Vous pouvez installer **witr** avec [brioche](https://brioche.dev/) :

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux et Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Vous pouvez installer **witr** avec [mise](https://mise.jdx.dev/) :

```bash
mise use -g witr
# avec mise antérieur à 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS et Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Vous pouvez installer **witr** avec `pkgm` de [pkgx](https://pkgx.sh/) :

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Paquets précompilés (deb, rpm, apk)</strong></summary>
<br>

**witr** fournit des paquets natifs pour les principales distributions Linux : des fichiers `.deb`, `.rpm` et `.apk` pour amd64, arm64 et loong64 sur la [page des versions sur GitHub](https://github.com/pranshuparmar/witr/releases/latest). Leur nom contient la version, donc ces commandes cherchent le dernier paquet dans le fichier `SHA256SUMS` de la version et vérifient le téléchargement par rapport à lui :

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

Puis installez-le :

- **Debian/Ubuntu (.deb) :**
  ```bash
  sudo apt install "./${PKG}"
  ```
- **Fedora/RHEL/CentOS (.rpm) :**
  ```bash
  sudo dnf install "./${PKG}"
  ```
- **Alpine Linux (.apk) :**
  ```bash
  sudo apk add --allow-untrusted "./${PKG}"
  ```
</details>

---

### 2.3 Compilation depuis les sources et installation manuelle

<details>
<summary><strong>Go (multiplateforme)</strong></summary>
<br>

Vous pouvez installer la dernière version directement depuis les sources :

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Il faut Go 1.26 ou plus récent. La commande place `witr` dans `$(go env GOBIN)`, ou dans `$(go env GOPATH)/bin` si `GOBIN` n'est pas défini ; ce répertoire doit figurer dans votre `PATH`.
</details>

<details>
<summary><strong>Installation manuelle</strong></summary>
<br>

Si vous préférez une installation manuelle, suivez ces étapes simples pour votre plateforme :

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Déterminer l'OS et l'architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

# 2. Télécharger le binaire, sous le nom qu'utilise SHA256SUMS, ainsi que SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Vérifier la somme de contrôle (facultatif ; arrêtez-vous ici si le résultat n'indique pas OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Avec la CLI GitHub, vérifiez aussi que le workflow de publication de witr l'a compilé (witr 0.4.0 et ultérieur)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Renommer et installer
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Installer les pages de manuel (facultatif) : witr.1 et une par sous-commande, comme witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Nettoyage
rm SHA256SUMS
```

**Windows (PowerShell)**

```powershell
# 1. Déterminer l'architecture
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Télécharger le zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Vérifier la somme de contrôle (facultatif ; arrêtez-vous ici si le résultat n'indique pas OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Avec la CLI GitHub, vérifiez aussi que le workflow de publication de witr l'a compilé (witr 0.4.0 et ultérieur)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Extraire le zip dans un dossier dédié
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Installer dans le répertoire bin local
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Ajouter au Path utilisateur (de façon persistante)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Nettoyage
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Exécuter sans installation

<details>
<summary><strong>Nix</strong></summary>
<br>

Si vous utilisez Nix, vous pouvez exécuter **witr** sans l'installer grâce au paquet précompilé de nixpkgs :

```bash
nix run nixpkgs#witr -- --help
```

Ou compilez-le depuis les sources avec le flake de witr :

```bash
nix run github:pranshuparmar/witr -- --help
```

Pour installer plutôt la version compilée par le flake dans votre profil, avec ses pages de manuel et ses complétions shell :

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Si vous utilisez [pixi](https://pixi.prefix.dev/latest/), vous pouvez l'exécuter sans installation sous Linux, macOS ou Windows :

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Si vous utilisez [pkgx](https://pkgx.sh/), vous pouvez l'exécuter sans installation sous macOS ou Linux :

```bash
pkgx witr --help
```
</details>

---

### 2.5 Autres opérations

<details>
<summary><strong>Vérifier l'installation</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS et FreeBSD
```
</details>

<details>
<summary><strong>Complétions shell</strong></summary>
<br>

`witr` complète ses sous-commandes et ses flags, les PID en cours d'exécution pour `--pid` et `--parent`, les ports en écoute pour `--port`, et les valeurs de `witr all --source`. Les paquets deb, rpm et apk, Homebrew et le flake Nix installent les scripts pour Bash, Zsh et Fish ; sinon, ajoutez la ligne correspondant à votre shell :

**Bash** (nécessite le paquet `bash-completion` ; sur macOS, utilisez Zsh ou le `bash` de Homebrew avec `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

La première ligne active `compinit` ; omettez-la si votre `~/.zshrc` le lance déjà.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Pour le rendre permanent :
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Pour le rendre permanent, ajoutez la ligne ci-dessus à votre $PROFILE
```
</details>

<details>
<summary><strong>Désinstallation</strong></summary>
<br>

Si vous avez installé witr avec un gestionnaire de paquets (Homebrew, Conda, etc.), utilisez la commande de désinstallation correspondante (par exemple `brew uninstall witr`).

Pour supprimer complètement une installation de **witr** faite par script ou à la main :

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Si vous avez utilisé `INSTALL_PREFIX`, remplacez `/usr/local` par ce dossier (sans `sudo` si le dossier vous appartient).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Retirer le répertoire d'installation de votre PATH utilisateur
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Utiliser witr avec les agents de codage IA

Les agents de codage IA (Claude Code, Codex, Cursor et d'autres) tombent régulièrement sur des ports déjà utilisés, des serveurs de développement oubliés et des conteneurs déroutants, qu'ils contournent en enchaînant `lsof`, `ps`, `netstat` et `docker ps`. witr répond aux mêmes questions en une seule commande, et deux choses le rendent facile à utiliser pour un agent :

- **`--json`** affiche le rapport complet (le processus, sa chaîne d'ascendance, la source qui l'a lancé et les éventuels avertissements), et un échec de recherche sous la forme `{Target, Error}`. `witr all --json` fait de même pour tous les processus à la fois, ou pour tous ceux qui correspondent à un nom ou à un filtre. Toutes les structures sont listées dans [8.3 Sortie JSON](#83-sortie-json).
- **Les codes de sortie** indiquent ce qui s'est passé sans qu'il faille analyser de texte (voir [8.1 Codes de sortie](#81-codes-de-sortie)). Le code de sortie `1` signifie que le processus a été trouvé et présente des avertissements ; ce n'est pas un échec.

Ajoutez une courte note comme celle-ci aux instructions pour agents de votre projet (`AGENTS.md`, `CLAUDE.md` ou équivalent) :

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

### Skill officiel pour les agents

Pour des consignes plus complètes, installez le skill officiel : il indique à un agent quelle commande convient à la situation, comment lire le JSON et les codes de sortie, et qu'il doit demander confirmation avant d'arrêter ce que witr a trouvé. Le binaire `witr` doit tout de même être installé.

- **Claude Code :** lancez `/plugin marketplace add pranshuparmar/witr`, puis `/plugin install witr@witr`.
- **Autres agents compatibles avec les Agent Skills, ou installation manuelle :** copiez [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) dans le dossier des skills de l'agent (pour Claude Code, `~/.claude/skills/`).

---

## 4. Utiliser witr dans GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

Les jobs de CI échouent souvent pour des raisons que witr explique en une commande : un port déjà pris par un conteneur de service ou par un serveur qu'une étape précédente a laissé tourner, des processus qui s'accumulent sur un runner auto-hébergé, ou un build qui lance quelque chose d'inattendu.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installe witr sur les runners Linux, macOS et Windows, en le vérifiant avec les sommes de contrôle de la version et, à partir de 0.4.0, avec ses attestations de build. Par exemple, pour expliquer un port occupé quand une étape échoue :

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` empêche le code de sortie de witr lui-même de faire échouer l'étape (voir [8.1 Codes de sortie](#81-codes-de-sortie)).

Sur un runner auto-hébergé, `witr all` liste ce qu'un job a laissé tourner, et pourquoi chaque processus est toujours là. Il renvoie 0 dès qu'il s'exécute, il n'a donc pas besoin de `|| true` :

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

Le README de setup-witr propose d'autres recettes, comme conserver un instantané de tous les processus avec les résultats du job.

---

## 5. Mode interactif (TUI)

Lancer `witr` sans argument, ou avec `-i`, ouvre un tableau de bord en direct dans le terminal, avec des onglets pour les processus, les ports, les conteneurs et les verrous de fichiers (pas d'onglet Locks sous Windows). Ajoutez une cible pour l'ouvrir directement dessus : `witr -i -p 1234` sélectionne ce PID, `witr -i nginx` filtre la liste des processus, et `-o 5432`, `-c web` ou `-f /path` ouvrent l'onglet Ports, Containers ou Locks filtré sur cette cible.

### Fonctionnalités principales :
- **Onglet Processes** : liste en direct, triable et filtrable, de tous les processus, avec l'ascendance du processus sélectionné dans un panneau latéral.
- **Onglet Ports** : les ports en écoute (ou, avec `a`, tous les ports), avec leurs processus propriétaires dans un panneau latéral. Entrée ouvre un propriétaire, ou le conteneur pour lequel le port est publié.
- **Onglet Containers** : les conteneurs en cours d'exécution de tous les runtimes que witr trouve (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, jails FreeBSD, `container` d'Apple) dans une seule liste, chacun avec une vue détaillée.
- **Onglet Locks** : les verrous de fichiers de tout le système ; `a` ajoute tous les fichiers ouverts. Une note indique ce que l'analyse n'a pas pu couvrir, par exemple les verrous des autres utilisateurs sans sudo.
- **Détails du processus** : l'arbre d'ascendance complet, les processus enfants, les variables d'environnement, le répertoire de travail, les sockets, les fichiers ouverts, et plus encore.
- **Actions sur les processus** : tuer, terminer, mettre en pause, reprendre ou modifier la priorité (renice) depuis la liste ou les détails (`a`) ; la confirmation nomme d'abord le processus exact. witr refuse d'agir sur lui-même ou sur le shell, le `sudo`, le tmux ou le terminal sous lequel il s'exécute.
- **Thème adaptatif** : les couleurs s'adaptent à un fond de terminal clair ou sombre ; `NO_COLOR` ou `--no-color` les désactive.
- **Rafraîchissement automatique** : chaque onglet se rafraîchit tout seul, toutes les 3 secondes, en ralentissant sous forte charge.

### Touches

| Où | Touches |
|-------|------|
| Partout | `1`–`4` changent d'onglet (`1`–`3` sous Windows) ; `/` lance une recherche dans l'onglet courant (Entrée ou Échap quitte le champ de recherche) ; `q` ou Échap quitte, et Ctrl+C fonctionne toujours |
| Listes | ↑/↓ déplacent la sélection ; Entrée ouvre le processus sélectionné, le propriétaire d'un port ou un conteneur ; Tab, Maj+Tab, ←/→ ou `h`/`l` passent de la liste à son panneau latéral (onglets Processes et Ports) ; `a` ouvre les actions (Processes), bascule entre LISTEN et ALL (Ports) ou affiche tous les fichiers ouverts (Locks) |
| Tri (une seconde fois pour inverser) | Processes : `p` PID, `n` nom, `u` utilisateur, `c` CPU, `m` mémoire, `t` heure de démarrage · Ports : `p` port, `t` protocole, `n` adresse, `s` état · Containers : `i` ID, `n` nom, `r` runtime, `g` image, `s` statut · Locks : `p` PID, `n` processus, `t` type, `m` mode, `f` chemin |
| Détails du processus | ↑/↓ font défiler ; ←/→, `h`/`l` ou Tab basculent entre les détails et les variables d'environnement ; `a` ouvre les actions ; Échap, `q` ou Retour arrière reviennent en arrière |
| Actions (après `a`) | `k` tuer, `t` terminer, `p` mettre en pause, `r` reprendre, `n` renice ; puis `y` confirme, et `n` ou Échap annule. Renice demande à la place une valeur de nice (de −20 à 19) : Entrée l'applique, Échap annule |

La souris fonctionne aussi : cliquez sur une ligne pour la sélectionner, double-cliquez pour l'ouvrir, cliquez sur un en-tête de colonne pour trier, et faites défiler avec la molette.

---

## 6. Exemples de sortie

> 💡 Vous préférez apprendre en pratiquant ? Ces exemples proviennent de la machine simulée du [tutoriel interactif dans le navigateur](https://pranshuparmar.github.io/witr/?lang=fr), où vous pouvez les exécuter vous-même, sans rien installer.

### 6.1 Requête par nom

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

### 6.2 Sortie courte

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Sortie en arbre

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

Remarque : _la vue en arbre inclut les processus enfants directs de la cible (jusqu'à 10) et met en évidence le processus cible._

---

### 6.4 Correspondances multiples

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

Les noms sont recherchés comme sous-chaînes, donc `ssh` trouve aussi chaque `sshd`. `witr ssh -x` ne retient que le nom complet (ou un argument complet), et `witr all ssh` explique chaque correspondance (voir [6.9](#69-tous-les-processus-witr-all)).

---

### 6.5 Requête par fichier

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

`--file` trouve les processus qui gardent un fichier ouvert : un fichier de verrou, un journal, un tube nommé, ou le serveur derrière un socket Unix (le serveur et les connexions qu'il a acceptées, pas ses clients).

---

### 6.6 Requête par conteneur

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

Recherche un conteneur par nom, ID, image, commande ou projet/service Compose dans tous les runtimes que witr trouve. Quand le conteneur tourne dans une VM (Docker Desktop, une machine Podman, `container` d'Apple), witr affiche à la place la vue qu'en a le runtime.

---

### 6.7 Entrées multiples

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

Les flags de cible peuvent être répétés et combinés, les résultats suivent l'ordre dans lequel vous les avez saisis, et tous les modes de sortie fonctionnent avec plusieurs cibles. Une cible en échec affiche son erreur dans sa propre section.

---

### 6.8 Avertissements, mode verbeux et JSON

Les avertissements terminent le rapport standard (voir 6.6). `--warnings` n'affiche qu'eux :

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
<summary><strong><code>--verbose</code></strong> : ajoute au rapport standard le CPU, la mémoire, les E/S, les fichiers ouverts et les verrous, les descripteurs de fichiers, les threads et les processus enfants</summary>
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
<summary><strong><code>--json</code></strong> : le même rapport pour les scripts et les agents IA (abrégé)</summary>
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

Toutes les structures JSON sont listées dans [8.3 Sortie JSON](#83-sortie-json).
</details>

---

### 6.9 Tous les processus (`witr all`)

`witr all` explique tous les processus en cours d'exécution à un instant donné, avec la même réponse que celle que witr donne pour un seul processus. Des noms et des filtres le restreignent aux processus correspondants, et tous les modes de sortie fonctionnent avec lui. `--summary` montre toute la machine d'un coup d'œil, en regroupant les processus selon ce qui les maintient en exécution :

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

`--summary --tree` dessine tous les processus sous la forme d'un seul arbre, en indiquant ce qui a lancé chacun d'eux là où cela change :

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

Sans `--summary`, chaque processus reçoit, sous un séparateur, la sortie de la commande principale, comme avec des entrées multiples : le rapport complet, ou `--short` (une ligne par processus), `--tree`, `--warnings` (seulement les processus avec des avertissements) ou `--env`. Quelques usages :

```bash
witr all nginx                      # tous les processus nginx, là où witr nginx vous demanderait d'en choisir un
witr all --source unknown --short   # ce que rien n'explique, une ligne par processus
witr all --listening                # tout ce qui écoute, et pourquoi cela tourne
witr all --user postgres --since 1h # les processus d'un utilisateur lancés dans la dernière heure
witr all --parent 1234 --tree       # tout ce qu'un processus a lancé, directement ou par l'intermédiaire d'autres
witr all --json | gzip > snapshot.json.gz   # un instantané à conserver et à examiner plus tard
```

witr ne conserve aucun historique : stocker et comparer les instantanés vous revient. Voir [7.1](#71-witr-all) pour les filtres.

---

## 7. Flags et options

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

Les arguments positionnels sont des noms de processus, recherchés comme sous-chaînes. Un processus est d'abord recherché par son propre nom, et par sa ligne de commande (le nom d'un script, un argument) seulement si aucun processus ne porte ce nom. `--exact` ne retient qu'un nom complet, ou un argument ou un segment de chemin complet (`app.py` dans `/srv/app.py`).

`--pid`, `--port` et `--container` acceptent aussi des listes séparées par des virgules (`--pid 1234,5678`) ; `--file` prend un seul chemin par flag, car un chemin peut contenir une virgule.

`--container` cherche une correspondance avec le nom, l'image, la commande, le projet ou le service Compose d'un conteneur, ou avec son ID (ou un préfixe d'au moins 4 caractères). Quand seuls des conteneurs arrêtés correspondent, witr les nomme (code de sortie `2`). Chaque runtime dispose de 10 secondes pour répondre ; si l'un d'eux ne répond pas et que rien d'autre ne correspond, witr indique qu'il ne peut pas conclure (code de sortie `5`) plutôt que d'affirmer qu'aucun conteneur n'existe.

Sans cible, witr ouvre la TUI. Sans terminal (un script, un pipe, la CI), ou avec un mode de sortie comme `--json` mais sans cible, il quitte avec le code `4` et demande une cible ; `-i` combiné à un mode de sortie quitte aussi avec le code `4`.

La couleur n'est utilisée que lorsque la sortie est un terminal. `--no-color`, ou une variable d'environnement `NO_COLOR` de valeur quelconque, la désactive, y compris dans la TUI.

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

- Les arguments positionnels sont des noms de processus, recherchés comme dans la commande principale.
- Un filtre répété retient les processus qui correspondent à l'une de ses valeurs (`--user root --user www-data`) ; des filtres différents doivent tous correspondre. Une valeur vide (`--pid "$PID"` avec `PID` non défini) est une erreur (code de sortie `4`), jamais un filtre qui correspondrait silencieusement à tout.
- Les noms, `--pid`, `--port`, `--file` et `--container` sélectionnent les processus en amont, donc `witr all nginx` coûte à peu près autant que `witr nginx`.
- `--container` prend tous les processus du conteneur. Ceux-ci doivent tourner sur cet hôte (Linux, jails FreeBSD) ; pour un conteneur dans une VM (Docker Desktop, macOS, Windows), utilisez `witr --container <name>`.
- `--port` trouve ce que `witr --port` trouve, y compris le conteneur derrière un port publié.
- `--warnings` restreint toujours aux processus avec des avertissements, quelle que soit la vue ; `--summary --tree` dessine un seul arbre.
- witr lui-même et les threads du noyau sont exclus. Les processus illisibles sont listés à la fin (`Not read`), et une `Note` signale quand un filtre risque de manquer des processus faute d'accès, ou nomme un `--user` qui n'existe pas ou un `--parent` qui ne tourne pas.

---

## 8. Comportement de la sortie

### 8.1 Codes de sortie

witr renvoie des codes de sortie significatifs, utilisables dans les scripts, les pipelines de CI et la supervision :

| Code | Signification |
|------|---------|
| 0 | OK : processus trouvé, aucun avertissement |
| 1 | Avertissements : processus trouvé, mais avec un ou plusieurs avertissements |
| 2 | Introuvable : aucun processus, service ou conteneur correspondant |
| 3 | Permission refusée : privilèges insuffisants (réessayez avec sudo ; voir [9.2](#92-remarque-sur-les-permissions)) |
| 4 | Entrée invalide : arguments incorrects ou correspondance ambiguë |
| 5 | Erreur interne : une défaillance inattendue s'est produite, ou un runtime de conteneurs n'a pas répondu à temps |
| 6 | Cause inconnue : processus trouvé, mais ce qui l'a lancé ne peut pas être retracé (ses avertissements expliquent pourquoi). Non utilisé sous Windows, où cette situation est courante |

Avec plusieurs cibles, le résultat le plus grave l'emporte. « Cause inconnue » se classe au-dessus des avertissements, mais en dessous de tous les échecs (2 à 5).

`witr all` renvoie `0` dès qu'il s'est exécuté, car presque toutes les machines ont un processus avec des avertissements. Il renvoie `2` quand ses noms, `--pid`, `--port`, `--file` ou `--container` ne correspondent à aucun processus (`3` quand ce processus vous est peut-être masqué), `4` en cas d'entrée invalide, et `5` (ou `3`) quand il ne peut pas lire la liste des processus. Avec `--json`, stdout contient toujours le document d'instantané, avec la raison dans `Errors`.

#### Exemple d'utilisation :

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

### 8.2 Sections du rapport standard

#### Cible

Ce que l'utilisateur a demandé.

#### Processus

L'exécutable, le PID, l'utilisateur, la commande, l'heure de démarrage et le nombre de redémarrages (fourni par systemd ou par le runtime du conteneur, avec la politique de redémarrage du conteneur), et, pour un processus dans un conteneur, son conteneur, son image, ses ports publiés et son projet Compose. Sous Windows, l'utilisateur est suivi du niveau d'intégrité lorsque celui-ci n'est pas le niveau normal Medium (`(elevated)` pour un administrateur) ; sous Linux, une ligne `Security` indique le profil AppArmor ou le contexte SELinux d'un processus confiné.

Les heures sont affichées dans le fuseau horaire local ; `TZ` permet d'en choisir un autre (`Europe/Berlin`, ou une règle POSIX comme `UTC+3`), sauf sous Windows.

#### Pourquoi il existe

Une chaîne d'ascendance causale qui montre comment le processus en est venu à exister.
C'est l'apport central de witr.

Quand le processus qui l'a lancé s'est terminé, la chaîne marque la rupture par `? (original parent exited)` au lieu d'attribuer le lancement au processus qui l'a adopté.

#### Source

Le système principal responsable du lancement ou de la supervision du processus (au mieux).

Exemples :

- unité systemd, avec les informations de planification pour les services déclenchés par un timer (Linux)
- service launchd, avec les détails de planification ou de déclenchement (macOS)
- session SSH (avec l'IP distante et le terminal)
- conteneur docker
- gestionnaire de processus (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- tâche cron
- shell interactif (détecte les sessions tmux/screen)
- bac à sable Snap/Flatpak (Linux)

Une tâche cron, ou un programme qu'un gestionnaire de processus maintient en exécution, est attribué à cron ou à ce gestionnaire ; la description indique ce qui exécute le gestionnaire (par exemple `which systemd runs as cron.service`).

Une ligne **Logs** indique où lire les journaux de la source : `journalctl` pour systemd, la commande `logs` du runtime pour un conteneur, les fichiers de sortie d'un job launchd ou le journal unifié, l'Observateur d'événements pour les services Windows, `/var/log/messages` pour rc.d, le journal de cron, `pm2 logs <app>` ou `supervisorctl tail <program>`.

Une seule **source principale** est retenue. Si le parent d'origine s'est terminé et que rien dans le processus lui-même (son conteneur, son unité de service, sa session ou son job launchd) ne l'explique, la source est `unknown` plutôt qu'une supposition ; lorsque init est la source, elle reste `init`, avec la précision qu'init n'a fait que l'adopter.

#### Contexte (au mieux)

- Répertoire de travail
- Nom et branche du dépôt Git
- Sockets : d'abord les sockets en écoute, chacun avec le nombre de connexions qu'il a acceptées, puis les autres sockets ; une connexion s'affiche sous la forme `local → remote`
- Liaison publique ou privée

#### Avertissements

Observations non bloquantes :

- Le processus est un zombie (defunct) ou est arrêté (état T ; suspendu sous Windows)
- Le processus consomme beaucoup de CPU (plus de 2 heures de temps CPU au total) ou de mémoire (> 1 Go de RSS)
- Le processus écoute sur une interface publique (0.0.0.0 ou ::)
- Le processus s'exécute en tant que root
- Capacités Linux dangereuses sur un processus non root (CAP_SYS_ADMIN, CAP_SYS_PTRACE, etc.)
- Le service ou le conteneur a redémarré plus de 5 fois
- Aucun superviseur ni gestionnaire de services connu n'a été détecté
- Le processus parent d'origine s'est terminé, donc ce qui a lancé le processus ne peut pas être retracé (affiché à la place de l'avertissement précédent)
- Le processus tourne depuis plus de 90 jours
- Le processus s'exécute depuis un répertoire de travail suspect (`/tmp` ou `/var/tmp`, ou `/` pour un processus qu'aucun gestionnaire de services n'a lancé)
- Le processus exécute un binaire situé dans un répertoire temporaire (`/tmp`, `/var/tmp` ou `/dev/shm`)
- Aucun healthcheck n'est configuré pour le conteneur
- Le nom du service et le nom du processus ne correspondent pas (sauf pour les services Windows, dont les noms ne sont pas des noms de programmes)
- Le processus s'exécute à partir d'un binaire supprimé
- Indices d'injection de bibliothèque (`LD_PRELOAD` sous Linux et FreeBSD, `DYLD_*` sous macOS)

---

### 8.3 Sortie JSON

`--json` est destiné aux scripts et aux outils, et sa sortie constitue un contrat :

- **Stable :** les noms des champs, leur signification et leurs types. Les nouvelles versions peuvent ajouter des champs ; ignorez donc ceux que vous ne reconnaissez pas.
- **Hors contrat :** l'ordre des champs, les espaces et la formulation du texte destiné aux humains (`Error`, `Note`, `Description` et messages d'avertissement). Fiez-vous aux champs et aux codes de sortie, pas aux phrases.
- **Les valeurs vides** peuvent être `null`, une liste vide, ou absentes.
- **Les changements incompatibles** (renommer, supprimer un champ ou en changer le type) ne sont publiés que dans une version dont les notes de version les signalent. Un test fige chaque champ de chaque structure, si bien qu'un renommage accidentel fait échouer le build.

| Commande | Sortie |
|---------|--------|
| `witr <target> --json` | Le rapport complet : `Target`, `Process`, `Ancestry`, `Source`, `Warnings` et le reste. Les variables d'environnement sont omises : utilisez `--env --json` |
| `--short --json` | Une liste de `{PID, Command}` du haut de la chaîne jusqu'au processus, avec `PPID` et `ParentExited` là où le processus qui l'a lancé s'est terminé ; l'entrée du processus lui-même indique aussi la `Target` à laquelle elle répond |
| `--tree --json` | `{Target, Ancestry, Children}`, chacun étant une liste des mêmes entrées |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Un conteneur dont les processus ne sont pas visibles | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}` ; ici, `Target` est un libellé texte (`container <name>` ou `port <n>`), et non `{Type, Value}` |
| Une recherche en échec | `{Target, Error}`, plus `Matches` quand la cible était ambiguë |
| Plusieurs cibles | Une liste des structures ci-dessus, une entrée par cible, dans l'ordre donné |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` contient une entrée par processus, dans l'ordre des PID, avec la structure du mode utilisé (celles de `--short`, `--tree`, `--warnings` et `--env` sans `Target` ; dans le rapport complet, `Target` est le PID). `Total` compte tous les processus avant filtrage ; `Errors` liste les processus qui n'ont pas pu être lus (`{PID, Command, Error}`), les cibles qui n'ont rien trouvé (`{Target, Error}`), ou la raison pour laquelle l'exécution n'a pas pu démarrer ; `Notes` indique ce que les résultats peuvent manquer faute d'accès |
| `witr all --summary --json` | La même chose, avec `Sources` à la place de `Processes` : un `{Type, Name, Count, PIDs, WarningPIDs, Commands}` par source |
| `witr all --summary --tree --json` | La même chose, avec `Tree` à la place de `Processes` : des `{PID, Command, Source, Warnings, Children}` imbriqués, avec `PPID` et `ParentExited` là où le parent s'est terminé, et `Context` sur les ancêtres affichés uniquement pour relier les processus correspondants |

---

## 9. Plateformes prises en charge

- **Linux** (x86_64, arm64, loong64) - Prise en charge complète des fonctionnalités (`/proc`).
- **macOS** (x86_64, arm64) - Utilise `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - API Win32 natives (ToolHelp32, PSAPI, Service Control Manager). Aucune dépendance à PowerShell ni à WMI.
- **FreeBSD** (x86_64, arm64) - Lit les tables de processus du noyau (`kern.proc.*`, `kern.lockf`) et utilise `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Matrice de compatibilité des fonctionnalités

| Fonctionnalité | Linux | macOS | Windows | FreeBSD | Remarques |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Sélection des processus** |
| Par nom | ✅ | ✅ | ✅ | ✅ | |
| Par PID | ✅ | ✅ | ✅ | ✅ | |
| Par port | ✅ | ✅ | ✅ | ✅ | |
| Par fichier | ✅ | ✅ | ✅ | ✅ | |
| Par conteneur | ✅ | ✅ | ✅ | ✅ | Nécessite la CLI du runtime dans le PATH. |
| Entrées multiples ou mixtes | ✅ | ✅ | ✅ | ✅ | |
| Correspondance exacte | ✅ | ✅ | ✅ | ✅ | |
| Ligne de commande complète | ✅ | ✅ | ✅ | ✅ | |
| Heure de démarrage du processus | ✅ | ✅ | ✅ | ✅ | |
| Répertoire de travail | ✅ | ✅ | ✅ | ✅ | |
| Variables d'environnement | ✅ | ⚠️ | ⚠️ | ✅ | macOS garde privées celles de ses propres programmes (`/bin/zsh`) ; Windows garde celles des processus protégés, même vis-à-vis des administrateurs. |
| **Réseau** |
| Ports en écoute | ✅ | ✅ | ✅ | ✅ | |
| Connexions (extrémité distante) | ✅ | ✅ | ✅ | ✅ | |
| Adresses de liaison | ✅ | ✅ | ✅ | ✅ | |
| Résolution port → PID | ✅ | ✅ | ✅ | ✅ | |
| Repli port → conteneur | ✅ | ✅ | ✅ | ✅ | Un port détenu par le PID 1 (activation par socket), par un redirecteur de ports de conteneurs (`docker-proxy`, Docker Desktop, Podman, RootlessKit) ou par aucun processus est rattaché au service ou au conteneur qui se trouve derrière. |
| **Détection des services** |
| Gestionnaire de services | ✅ | ✅ | ✅ | ✅ | Linux : systemd, macOS : launchd, Windows : Services, FreeBSD : rc.d |
| Description du service | ✅ | ✅ | ✅ | ✅ | Linux : `Description`, macOS : `Comment`, Windows : `Display Name`, FreeBSD : en-tête `rc` |
| Source de configuration | ✅ | ✅ | ✅ | ✅ | Linux : fichier d'unité, macOS : plist, Windows : clé de registre, FreeBSD : script rc |
| Emplacement des journaux | ✅ | ✅ | ✅ | ✅ | Linux : journalctl, macOS : fichiers de sortie launchd ou journal unifié, Windows : Observateur d'événements, FreeBSD : `/var/log/messages` ; conteneurs et PM2 partout. |
| Superviseur | ✅ | ✅ | ✅ | ✅ | |
| Conteneurs | ✅ | ✅ | ✅ | ✅ | Docker (avec Compose), Podman, nerdctl, Kubernetes (crictl), containerd ; Colima sur macOS et Linux ; Incus, LXC et LXD sur Linux ; jails sur FreeBSD ; `container` d'Apple sur macOS. |
| Détection des sessions SSH | ✅ | ✅ | ✅ | ✅ | Détecte l'IP distante et le terminal. |
| Détection tmux/screen | ✅ | ✅ | ❌ | ✅ | Affiche le nom de la session dans la source. |
| Détection des planifications | ✅ | ✅ | ❌ | ❌ | Linux : timers systemd, macOS : intervalles et calendrier launchd. |
| Nombre de redémarrages | ✅ | ⚠️ | ⚠️ | ⚠️ | Services systemd sous Linux ; conteneurs partout où tournent Docker, Podman, nerdctl ou Kubernetes. Sous FreeBSD, uniquement les conteneurs Podman de root recherchés avec `--container`. |
| Détection du parent terminé | ✅ | ✅ | ⚠️ | ✅ | Windows marque la rupture sans émettre d'avertissement, car ses lanceurs se terminent couramment. |
| Détection Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Santé et diagnostic** |
| Détection de l'utilisation CPU | ✅ | ✅ | ✅ | ✅ | |
| Détection de l'utilisation mémoire | ✅ | ✅ | ✅ | ✅ | |
| Détection de l'état de santé | ✅ | ✅ | ✅ | ✅ | |
| Fichiers ouverts / handles | ✅ | ⚠️ | ⚠️ | ✅ | macOS et Windows : nombre uniquement. |
| Verrous de fichiers | ✅ | ✅ | ❌ | ✅ | macOS : sans l'accès complet au disque, les fichiers des dossiers protégés (Bureau, Documents, Téléchargements, iCloud), d'autres volumes ou de systèmes de fichiers réseau ne sont pas vérifiés ; une note les compte. FreeBSD : 13.2 et versions ultérieures. |
| Détection des binaires supprimés | ✅ | ✅ | ✅ | ✅ | Avertit si l'exécutable a disparu. |
| Avertissements sur les capacités | ✅ | ❌ | ❌ | ❌ | Avertit des capacités dangereuses sur les processus non root. |
| Contexte de sécurité | ✅ | ❌ | ✅ | ❌ | Linux : profil AppArmor ou contexte SELinux ; Windows : niveau d'intégrité (elevated, system, low). |
| **Contexte** |
| Détection du dépôt et de la branche Git | ✅ | ✅ | ✅ | ✅ | |
| **Mode interactif (TUI)** |
| Onglet Processes | ✅ | ✅ | ✅ | ✅ | |
| Onglet Ports | ✅ | ✅ | ✅ | ✅ | |
| Onglet Containers | ✅ | ✅ | ✅ | ✅ | |
| Onglet Locks | ✅ | ✅ | ❌ | ✅ | La bascule (`a`) affiche tous les fichiers ouverts. |
| Détails du processus | ✅ | ✅ | ✅ | ✅ | |
| Actions sur les processus | ✅ | ✅ | ✅ | ✅ | Windows : terminer revient à tuer ; renice définit la classe de priorité. |

**Légende :** ✅ Prise en charge complète | ⚠️ Prise en charge partielle ou limitée | ❌ Non disponible

---

### 9.2 Remarque sur les permissions

#### Linux/FreeBSD

witr inspecte des répertoires système dont l'accès peut nécessiter des permissions élevées.

Si vous ne voyez pas les informations attendues, essayez d'exécuter witr avec sudo :

```bash
sudo witr [your arguments]
```

Sous Linux sans root, pour un port détenu par le processus d'un autre utilisateur, witr indique à quel utilisateur il appartient, mais pas le processus ; et quand aucun processus visible pour vous ne détient un fichier qui ne vous appartient pas, witr indique que le processus d'un autre utilisateur le détient peut-être (code de sortie `3`). FreeBSD montre les sockets de tous les utilisateurs sans root, sauf si `security.bsd.see_other_uids` ou `see_other_gids` vaut 0, ou si `see_jail_proc` vaut 0 pendant qu'une jail tourne : witr indique alors quels sockets il ne peut pas voir et quitte avec le code `2` (sudo permet de vérifier). Avec root, un port qu'aucun processus ne détient est signalé comme introuvable (code de sortie `2`) : sous WSL, il s'agit généralement d'un processus d'une autre distribution, puisque toutes les distributions partagent le même réseau. Les conteneurs Podman et nerdctl rootless appartiennent à l'utilisateur qui les exécute : sous `sudo`, witr interroge le runtime de cet utilisateur en plus de celui de root, et, en tant que root sans `sudo`, le runtime de chaque utilisateur qui a des conteneurs rootless en cours d'exécution. Sous FreeBSD, où Podman n'a pas de mode rootless, witr n'exécute Podman qu'en tant que root.

Dans un conteneur, root s'exécute généralement sans `CAP_SYS_PTRACE` ; Linux lui masque donc les détails des processus des autres utilisateurs, comme à n'importe qui d'autre. witr nomme alors cette capacité au lieu de sudo (code de sortie `3`). Démarrez le conteneur avec `--cap-add SYS_PTRACE` pour que witr voie tous les processus.

#### macOS

Certaines opérations peuvent nécessiter des permissions élevées :

```bash
sudo witr [your arguments]
```

Remarque : en raison de la protection de l'intégrité du système (SIP) de macOS, certains détails des processus système peuvent rester inaccessibles, même avec sudo.

Sans root, witr lit lui-même les tables de sockets de macOS ; il voit donc les sockets en écoute de tous les utilisateurs. macOS 27 les masque à une copie de witr dont la signature est seulement ad hoc ou auto-signée (une copie issue de `go install` ou de `go build`, ou re-signée), à une copie lancée sous un programme signé ad hoc (comme un tmux compilé par Homebrew), et au build Intel exécuté sous Rosetta (utilisez le build arm64) ; witr indique alors que les sockets des autres utilisateurs sont masqués (code de sortie `3`). macOS garde aussi privés les environnements de ses propres programmes (comme `/bin/zsh`), et `--env` le signale.

#### Exécuter witr en tant que root (Linux, macOS, FreeBSD)

En tant que root, witr n'exécute des programmes auxiliaires comme `docker`, `crictl` ou `tmux` en tant que root que depuis des dossiers que seul root peut modifier, en ignorant les copies situées dans le dossier de Homebrew ou dans votre répertoire personnel. À défaut d'une telle copie, il les exécute sous l'identité de l'utilisateur qui a lancé `sudo` (et, sans `sudo`, ne les exécute pas du tout). Sur un Mac, cela signifie qu'avec `sudo`, le `docker` de Docker Desktop s'exécute sous votre identité, celle à laquelle appartiennent vos conteneurs.

Ne laissez personne exécuter witr avec `sudo` sans mot de passe, à moins d'être prêt à lui confier les droits root : son mode interactif peut arrêter ou mettre en pause n'importe quel processus.

#### Windows

Pour voir les détails des processus des autres utilisateurs et des services système, lancez le terminal en tant qu'**administrateur**.

```powershell
# À exécuter dans un PowerShell administrateur
.\witr.exe [your arguments]
```

Windows n'indique pas si un socket UDP est connecté ; un socket UDP sur le port 49152 ou au-delà, la plage que Windows attribue aux clients, n'est donc pas compté comme en écoute (pas d'avertissement d'interface publique, pas de correspondance avec `witr all --listening`).

---

## 10. Sponsors

Un grand merci aux personnes qui ont soutenu **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
