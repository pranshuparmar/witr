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
*Enquêtez sur une machine Linux simulée, dans un tutoriel guidé ou un bac à sable en accès libre, sans rien installer.*<br>
*Ou lancez le vrai witr sur une [**vraie machine Linux dans l'onglet de votre navigateur**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=fr"><img width="1232" alt="La TUI interactive de witr, witr all --listening --summary --tree qui montre ce qui a lancé chaque processus en écoute, witr --port 5000 --short qui remonte d'un port jusqu'à node via PM2, et un workflow GitHub Actions qui utilise setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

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

Quand quelque chose tourne sur un système, il y a toujours une cause. Elle est souvent indirecte, ou répartie entre superviseurs, conteneurs, services et shells.

Les outils existants (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) montrent _ce qui_ tourne et vous laissent trouver _pourquoi_ en recoupant leurs sorties.

**witr** rend cette cause explicite. Ports, services, conteneurs et fichiers se ramènent tous à un **PID**, et witr répond à ces questions :

1. Qu'est-ce qui tourne ?
2. Qu'est-ce qui l'a lancé ?
3. Qu'est-ce qui le gère ?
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

witr ne fait que lire, et n'envoie aucune télémétrie. Il n'arrête ou ne modifie un processus que si vous le lui demandez dans la vue interactive.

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
- Détecter l'architecture de votre CPU (`amd64` ou `arm64` ; sous Linux, aussi `loong64`, `386` pour le x86 32 bits et `armv6` pour l'ARM 32 bits, ARMv7 compris)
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


Installez **witr** depuis son propre dépôt apt, qui propose chaque nouvelle version dès sa sortie (Debian 11, Ubuntu 20.04 et versions ultérieures, et dérivées ; amd64, arm64, loong64, i386 et armhf) :

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

`sudo apt upgrade` le met ensuite à jour. Le dépôt fait partie des versions de witr publiées sur GitHub et ne contient que la plus récente. apt vérifie chaque téléchargement par rapport à la liste de paquets signée de la version.

Debian et Ubuntu empaquettent aussi **witr** elles-mêmes (Ubuntu 26.04+, Debian testing et sid), tout comme des distributions dérivées telles que Kali Linux, Devuan et Raspbian. Une version de distribution conserve le witr avec lequel elle est sortie ; ce paquet peut donc avoir plusieurs versions de retard :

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

**witr** fournit des paquets natifs pour les principales distributions Linux : des fichiers `.deb`, `.rpm` et `.apk` pour amd64, arm64, loong64, x86 32 bits (`386`) et ARM 32 bits (`armv6`, qui fonctionne aussi sur ARMv7) sur la [page des versions sur GitHub](https://github.com/pranshuparmar/witr/releases/latest). Leur nom contient la version, donc ces commandes cherchent le dernier paquet dans le fichier `SHA256SUMS` de la version et vérifient le téléchargement par rapport à lui :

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

Sur ARM et x86 32 bits :

- Un système 32 bits peut tourner sur un noyau 64 bits, comme le fait Raspberry Pi OS 32 bits sur les modèles récents. `uname -m` indique alors l'architecture du noyau ; définissez donc vous-même `ARCH="armv6"` ou `ARCH="386"`.
- Alpine n'accepte que les paquets construits pour son architecture exacte ; son édition ARMv7 refuse donc le paquet `armv6`. Utilisez-y le script d'installation.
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
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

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

Si vous distribuez witr au sein d'un de vos propres produits, joignez-y le fichier `witr-licenses.txt` de la même version : il contient les textes de licence de witr et de tout ce qui y est intégré. Les paquets et les zips Windows le contiennent déjà.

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
# Pour le rendre permanent :
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Si les nouvelles fenêtres signalent ensuite que l'exécution de scripts est désactivée, autorisez votre propre profil avec `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Désinstallation</strong></summary>
<br>

Si vous avez installé witr avec un gestionnaire de paquets (Homebrew, Conda, etc.), utilisez la commande de désinstallation correspondante (par exemple `brew uninstall witr`). Avec le dépôt apt de witr, supprimez aussi ses deux fichiers :

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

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

Les agents de codage IA (Claude Code, Codex, Cursor et d'autres) tombent régulièrement sur des ports occupés, des serveurs de développement oubliés et des conteneurs déroutants, et enchaînent `lsof`, `ps`, `netstat` et `docker ps` pour y voir clair. witr répond en une seule commande :

- **`--json`** affiche le rapport complet, et un échec de recherche sous la forme `{Target, Error}`. `witr all --json` fait de même pour tous les processus, ou pour tous ceux qui correspondent à un nom ou à un filtre. Voir [8.3 Sortie JSON](#83-sortie-json).
- **Les codes de sortie** indiquent ce qui s'est passé sans qu'il faille analyser de texte. Le code de sortie `1` signifie que le processus a été trouvé et présente des avertissements ; ce n'est pas un échec de witr. Voir [8.1 Codes de sortie](#81-codes-de-sortie).
- **Documentation pour les agents :** [llms.txt](../llms.txt) liste toutes les pages en Markdown brut, et [witr en détail](../docs/reference.md) donne les règles exactes, toutes les structures JSON et ce que chaque système masque.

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

Les jobs de CI échouent souvent pour des raisons que witr explique en une commande, comme un port que le serveur d'une étape précédente occupe encore, ou des processus qui s'accumulent sur un runner auto-hébergé.

[setup-witr](https://github.com/pranshuparmar/setup-witr) installe et vérifie witr sur les runners Linux, macOS et Windows. Par exemple, pour expliquer un port occupé quand une étape échoue :

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` empêche le code de sortie de witr lui-même de faire échouer l'étape (voir [8.1 Codes de sortie](#81-codes-de-sortie)).

Sur un runner auto-hébergé, `witr all` liste ce qu'un job a laissé tourner, et ce qui a lancé chaque processus. Il renvoie 0 dès qu'il s'exécute, il n'a donc pas besoin de `|| true` :

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[Le README de setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) propose d'autres recettes, comme conserver un instantané de tous les processus avec les résultats du job.

---

## 5. Mode interactif (TUI)

Lancer `witr` sans argument, ou avec `-i`, ouvre un tableau de bord en direct dans le terminal. Ajoutez une cible pour l'ouvrir directement dessus : `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` ou `witr -i --file <path>`.

- **Processes :** tous les processus, avec tri et recherche, et, à côté, la source et l'ascendance du processus sélectionné.
- **Ports :** les ports en écoute et les processus auxquels ils appartiennent ; `a` affiche tous les sockets.
- **Containers :** les conteneurs en cours d'exécution de tous les runtimes que witr trouve, dans une seule liste.
- **Locks :** les verrous de fichiers de tout le système ; `a` ajoute tous les fichiers ouverts. Absent sous Windows.
- **Détails :** Entrée ouvre le rapport complet, avec les processus enfants, les fichiers ouverts et les variables d'environnement.
- **Actions :** tuer, terminer, raccrocher (hang up), interrompre, mettre en pause ou reprendre un processus, ou modifier sa priorité (renice), après une confirmation qui le nomme. witr refuse d'agir sur lui-même ou sur le shell et le terminal dans lesquels il s'exécute. Raccrocher et interrompre n'existent pas sous Windows.

Chaque onglet se rafraîchit tout seul toutes les 3 secondes, moins souvent quand la machine est trop chargée pour suivre. Les couleurs s'adaptent à un terminal clair ou sombre.

### Touches

| Où | Touches |
|-------|------|
| Partout | `1`–`4` changent d'onglet (`1`–`3` sous Windows) ; `/` cherche dans l'onglet courant les lignes qui contiennent tous les mots saisis, dans n'importe quel ordre (`python 8000`) ; `q` ou Échap revient en arrière ou quitte ; Ctrl+C quitte toujours |
| Listes | ↑/↓ ou `j`/`k` déplacent la sélection ; Entrée ouvre la ligne ; Tab, ←/→ ou `h`/`l` passent de la liste à son panneau latéral et inversement ; `a` ouvre les actions (Processes), ou affiche tous les sockets (Ports) ou les fichiers ouverts (Locks) |
| Tri (une seconde fois pour inverser) | Processes : `p` PID, `n` nom, `u` utilisateur, `c` CPU, `m` mémoire, `t` heure de démarrage · Ports : `p` port, `t` protocole, `n` adresse, `s` état · Containers : `i` ID, `n` nom, `r` runtime, `g` image, `s` statut · Locks : `p` PID, `n` processus, `t` type, `m` mode, `f` chemin |
| Détails du processus | ↑/↓ font défiler ; Tab, ←/→ ou `h`/`l` basculent entre le rapport et les variables d'environnement ; `a` ouvre les actions |
| Actions (après `a`) | `k` tuer, `t` terminer, `h` raccrocher (SIGHUP), `i` interrompre (SIGINT, comme Ctrl+C), `p` mettre en pause, `r` reprendre, `n` renice ; puis `y` confirme, et `n` ou Échap annule. Renice demande à la place une valeur de nice (de −20 à 19) |

La souris fonctionne aussi : cliquez pour sélectionner, double-cliquez pour ouvrir, cliquez sur un en-tête de colonne pour trier.

---

## 6. Exemples de sortie

> 💡 Vous préférez apprendre en pratiquant ? Ces exemples proviennent de la machine simulée du [tutoriel interactif dans le navigateur](https://pranshuparmar.github.io/witr/?lang=fr), où vous pouvez les exécuter vous-même. Pour le vrai witr, il y a une [vraie machine Linux dans l'onglet de votre navigateur](https://pranshuparmar.github.io/tabserver/?machine=witr).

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
Description : Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

L'arbre inclut les processus enfants directs de la cible (jusqu'à 10).

---

### 6.4 Correspondances multiples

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

witr ne vous demande de choisir que lorsque les correspondances sont des programmes distincts. Quand l'un d'eux a lancé les autres, comme un serveur lance ses workers, witr explique celui-là et indique les autres :

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` et `--file` font de même. `witr all nginx` les explique un par un.

Les noms sont recherchés comme sous-chaînes, donc `ssh` trouve aussi chaque `sshd` ; `witr ssh -x` ne retient que le nom complet. [Trouver un processus](../docs/reference.md#finding-a-process) donne les règles exactes.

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

Notes       : running as root
```

`--file` trouve les processus qui gardent un fichier ouvert : un fichier de verrou, un journal, un programme en cours d'exécution (la cause de l'erreur « Text file busy »), ou le serveur derrière un socket Unix.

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

Notes       : running as root, no container healthcheck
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

Les flags de cible peuvent être répétés et combinés, et tous les modes de sortie fonctionnent avec plusieurs cibles. Une cible en échec affiche son erreur dans sa propre section.

---

### 6.8 Avertissements, mode verbeux et JSON

Le rapport standard se termine par les notes et les avertissements, quand il y en a. Les notes sont des faits bons à savoir, mais normaux pour beaucoup de processus, comme l'exécution en tant que root (voir 6.6). Les avertissements sont le signe que quelque chose ne va pas, et witr quitte alors avec le code `1`. `--warnings` n'affiche que les notes et les avertissements :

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

Ici, Node.js a été mis à jour pendant que PM2 tournait ; PM2 exécute donc toujours l'ancienne copie.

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
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

[8.3 Sortie JSON](#83-sortie-json) précise ce sur quoi les scripts peuvent compter.
</details>

---

### 6.9 Tous les processus (`witr all`)

`witr all` explique tous les processus en cours d'exécution à un instant donné, ou tous ceux qui correspondent à un nom ou à un filtre. `--summary` montre toute la machine d'un coup d'œil, en regroupant les processus selon ce qui les a lancés :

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
<summary><strong><code>--summary --tree</code></strong> : tous les processus dans un seul arbre, étiquetés avec ce qui les a lancés</summary>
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

Sans `--summary`, chaque processus a son propre rapport, ou `--short`, `--tree`, `--warnings` (seulement les processus avec des avertissements) ou `--env`. Quelques usages :

```bash
witr all nginx                      # tous les processus nginx, pas seulement celui qui a lancé les autres
witr all --source unknown --short   # ce que rien n'explique, une ligne par processus
witr all --listening                # tout ce qui écoute, et pourquoi cela tourne
witr all --user postgres --since 1h # les processus d'un utilisateur lancés dans la dernière heure
witr all --parent 1234 --tree       # tout ce qu'un processus a lancé, directement ou par l'intermédiaire d'autres
witr all --json | gzip > snapshot.json.gz   # un instantané à conserver et à examiner plus tard
```

witr ne conserve aucun historique : stocker et comparer les instantanés vous revient. Les filtres sont décrits en [7.1](#71-witr-all).

---

## 7. Flags et options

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

- **Les noms** sont recherchés comme sous-chaînes, d'abord dans les noms de processus, et dans les lignes de commande seulement si aucun processus ne porte ce nom.
- **Listes :** `--pid`, `--port` et `--container` acceptent aussi des valeurs séparées par des virgules (`--pid 1234,5678`). `--file` prend un seul chemin par flag, car un chemin peut contenir une virgule.
- **Sans cible**, witr ouvre la TUI. Dans un script, un pipe ou la CI, ou avec un mode de sortie comme `--json`, c'est en revanche une erreur (code de sortie `4`).
- **La couleur** n'est utilisée que dans un terminal. `--no-color` ou une variable d'environnement `NO_COLOR` la désactive. `--force-color` la conserve dans un pipe, pour un pager (`witr nginx --force-color | less -R`) ou pour l'aperçu de [fzf ou skim](../docs/reference.md#fzf-and-skim).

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

- Un filtre répété retient les processus qui correspondent à l'une de ses valeurs (`--user root --user www-data`) ; des filtres différents doivent tous correspondre.
- Une valeur vide (`--pid "$PID"` avec `PID` non défini) est une erreur, jamais un filtre qui correspondrait silencieusement à tout.
- `--container` exige que les processus du conteneur tournent sur cet hôte (Linux, FreeBSD). Pour un conteneur dans une VM (Docker Desktop, macOS, Windows), utilisez `witr --container <name>`.
- witr lui-même et les threads du noyau sont exclus. Les processus illisibles sont listés à la fin.

---

## 8. Comportement de la sortie

### 8.1 Codes de sortie

| Code | Signification |
|------|---------|
| 0 | OK : processus trouvé, aucun avertissement (il peut avoir des notes) |
| 1 | Avertissements : processus trouvé, mais avec un ou plusieurs avertissements |
| 2 | Introuvable : aucun processus, service ou conteneur correspondant, ou aucun que vous ayez le droit de voir (le message le précise alors) |
| 3 | Permission refusée : privilèges insuffisants, ou runtime de conteneurs qui vous refuse l'accès (réessayez avec sudo ; voir [9.2](#92-remarque-sur-les-permissions)) |
| 4 | Entrée invalide : arguments incorrects, ou plusieurs programmes distincts correspondent |
| 5 | Erreur interne : une défaillance inattendue s'est produite, ou un runtime de conteneurs n'a pas répondu à temps |
| 6 | Cause inconnue : processus trouvé, mais ce qui l'a lancé ne peut pas être retracé (ses avertissements expliquent pourquoi) |

Avec plusieurs cibles, le résultat le plus grave l'emporte. « Cause inconnue » se classe au-dessus des avertissements, mais en dessous de tous les échecs (2 à 5).

`witr all` renvoie `0` dès qu'il s'est exécuté, avec ou sans avertissements. Il renvoie `2` quand ses noms, `--pid`, `--port`, `--file` ou `--container` ne correspondent à rien (`3` quand ce que vous avez demandé vous est peut-être masqué), `4` en cas d'entrée invalide, et `5` ou `3` quand il ne peut pas lire la liste des processus.

---

### 8.2 Sections du rapport standard

| Section | Ce qu'elle montre |
|---------|---------------|
| **Process** | Nom, PID, utilisateur, commande, heure de démarrage et état de santé (`zombie`, `stopped`, `high-cpu`, `high-mem`). Selon le cas : les redémarrages avec la politique de redémarrage, le conteneur avec son image, ses ports et son projet Compose, et la façon dont le processus est confiné (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | La chaîne de processus qui a mené à celui-ci. `? (original parent exited)` indique où un maillon a disparu, au lieu d'attribuer le lancement à ce qui a adopté le processus |
| **Source** | Ce qui a lancé le processus ou le gère, avec le fichier d'unité, la planification et le réglage de redémarrage s'il y en a |
| **Logs** | Où lire ses journaux : les fichiers dans lesquels va sa sortie, ou la commande qui les affiche, comme `journalctl -u nginx.service` |
| **Contexte** | Répertoire de travail, dépôt et branche Git, et sockets : d'abord ceux en écoute, puis les connexions sous la forme `local → remote` |
| **Notes** | Des faits normaux pour beaucoup de processus |
| **Warnings** | Des signes que quelque chose ne va pas |

#### Source

witr désigne une seule source principale :

- unité systemd, job launchd, service Windows ou service rc.d de FreeBSD
- conteneur (Docker, Podman, Kubernetes et d'autres), ou bac à sable Snap/Flatpak (Linux)
- gestionnaire de processus (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- tâche cron
- session SSH, avec l'IP distante et le terminal
- shell interactif, avec sa session tmux ou screen
- `unknown`, quand le processus qui l'a lancé s'est terminé et que rien d'autre ne l'explique

Les réglages de redémarrage (`Restart=` de systemd, KeepAlive de launchd, les actions de récupération d'un service Windows, la politique d'un conteneur) sont affichés tels qu'ils sont enregistrés. Ils ne garantissent pas qu'un processus tué revienne.

#### Avertissements

Un seul d'entre eux suffit pour que witr quitte avec le code `1` (ou `6` quand ce qui a lancé le processus ne peut pas être retracé) :

- Processus zombie (defunct) ou arrêté
- Service ou conteneur redémarré plus de 5 fois
- Aucun superviseur ni gestionnaire de services connu
- Processus parent d'origine terminé
- Exécutable situé dans un répertoire temporaire, ou supprimé depuis le lancement
- Variable `LD_PRELOAD` (Linux, FreeBSD) ou `DYLD_*` (macOS) définie, ce qui peut servir à injecter une bibliothèque

#### Notes

Elles ne changent pas le code de sortie :

- Exécution en tant que root, ou avec des capacités élevées (Linux)
- Écoute sur toutes les interfaces
- Répertoire de travail inhabituel (`/tmp`, `/var/tmp`, ou `/` sans gestionnaire de services)
- Plus de 2 heures de temps CPU consommées, plus de 1 Go de mémoire utilisée, ou plus de 90 jours d'exécution
- Aucun healthcheck configuré pour son conteneur
- Processus suspendu (Windows)

[Lire le rapport](../docs/reference.md#reading-the-report) explique chaque partie en détail.

---

### 8.3 Sortie JSON

`--json` est destiné aux scripts et aux outils, et sa sortie constitue un contrat :

- **Stable :** les noms des champs, leur signification et leurs types. Les nouvelles versions peuvent ajouter des champs ; ignorez donc ceux que vous ne reconnaissez pas.
- **Hors contrat :** l'ordre des champs, les espaces et la formulation des messages (`Error`, `Note`, `Notes`, `Description`, avertissements). Fiez-vous aux champs et aux codes de sortie, pas aux phrases.
- **Les valeurs vides** peuvent être `null`, une liste vide, ou absentes. Un nombre absent est un nombre que witr n'a pas pu lire ou que le système ne fournit pas ; 0 est un vrai 0.
- **Les changements incompatibles** ne sont publiés que dans une version dont les notes de version les signalent.

| Commande | Sortie |
|---------|--------|
| `witr <target> --json` | Le rapport complet : `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` et le reste. Les variables d'environnement sont omises : utilisez `--env --json` |
| `--short`, `--tree`, `--warnings` ou `--env` avec `--json` | Seulement cette partie du rapport |
| Une recherche en échec | `{Target, Error}`, plus `Matches` quand plusieurs programmes correspondent |
| Plusieurs cibles | Une liste, une entrée par cible, dans l'ordre donné |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}` ; avec `--summary`, `Sources` à la place de `Processes`, et avec `--summary --tree`, `Tree` |

[Structures JSON](../docs/reference.md#json-shapes) les détaille toutes.

---

## 9. Plateformes prises en charge

- **Linux :** x86_64, arm64, loong64, x86 32 bits, ARM 32 bits (ARMv6 et versions ultérieures)
- **macOS, Windows, FreeBSD :** x86_64, arm64

### 9.1 Matrice de compatibilité des fonctionnalités

#### Sur tous les systèmes

| Fonctionnalité | Linux | macOS | Windows | FreeBSD | Remarques |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Recherche par nom, PID, port, fichier ou conteneur | ✅ | ✅ | ✅ | ✅ | Plusieurs à la fois, dans n'importe quelle combinaison |
| Tous les processus à la fois (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Ascendance, parents terminés | ✅ | ✅ | ✅ | ✅ | |
| Ligne de commande, heure de démarrage, répertoire de travail | ✅ | ✅ | ✅ | ✅ | |
| Dépôt et branche Git | ✅ | ✅ | ✅ | ✅ | |
| Ports en écoute, connexions | ✅ | ✅ | ✅ | ✅ | |
| Ports de conteneurs publiés | ✅ | ✅ | ✅ | ✅ | Rattachés au conteneur qui se trouve derrière |
| Gestionnaire de services | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Services Windows, rc.d ; avec le fichier d'unité, le plist, la clé de registre ou le script rc |
| Gestionnaires de processus | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM et d'autres |
| Conteneurs | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl et Kubernetes (crictl) via leurs propres commandes ; Colima sur Linux et macOS ; Incus, LXC et LXD sur Linux ; jails sur FreeBSD ; `container` d'Apple sur macOS |
| Sessions SSH | ✅ | ✅ | ✅ | ✅ | |
| CPU, mémoire, état de santé | ✅ | ✅ | ✅ | ✅ | |
| Confinement du processus | ✅ | ✅ | ✅ | ✅ | AppArmor ou SELinux ; App Sandbox, hardened runtime ; niveau d'intégrité ; Capsicum, étiquette MAC |
| Avertissements et notes, sortie JSON | ✅ | ✅ | ✅ | ✅ | |
| Onglets Processes, Ports et Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Selon le système

| Fonctionnalité | Linux | macOS | Windows | FreeBSD | Remarques |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Tâches cron | ✅ | ✅ | ❌ | ✅ | |
| Planifications | ✅ | ✅ | ❌ | ❌ | Timers systemd, intervalles et calendriers launchd |
| Réglage de redémarrage | ✅ | ✅ | ✅ | ❌ | `Restart=` de systemd, KeepAlive de launchd, actions de récupération de Windows. La politique de redémarrage d'un conteneur, partout |
| Nombre de redémarrages | ✅ | ⚠️ | ⚠️ | ⚠️ | Services systemd sous Linux, conteneurs partout. Sous FreeBSD, uniquement les conteneurs Podman de root recherchés avec `--container` |
| Emplacement des journaux | ✅ | ✅ | ⚠️ | ✅ | Windows : l'Observateur d'événements pour les services, mais pas les fichiers dans lesquels un processus écrit |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Nom de la session tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Variables d'environnement | ✅ | ⚠️ | ⚠️ | ✅ | macOS garde privées celles de ses propres programmes, Windows celles des processus protégés |
| Capacités élevées | ✅ | ❌ | ❌ | ❌ | |
| Fichiers ouverts (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS : le nombre et les dix premiers. Windows et FreeBSD : le nombre |
| Verrous de fichiers, onglet Locks | ✅ | ✅ | ❌ | ✅ | macOS : certains dossiers nécessitent l'accès complet au disque. FreeBSD : 13.2 et versions ultérieures |
| Actions sur les processus (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows : terminer revient à tuer, et raccrocher et interrompre n'existent pas |

✅ Prise en charge complète | ⚠️ Prise en charge partielle | ❌ Non disponible

### 9.2 Remarque sur les permissions

witr fonctionne sans root, mais le système peut lui masquer les processus des autres utilisateurs. Quand cela affecte la réponse, witr le dit (souvent avec le code de sortie `3`), et l'exécuter avec `sudo`, ou depuis un terminal lancé en tant qu'**administrateur** sous Windows, montre le reste :

```bash
sudo witr [your arguments]
```

- **`witr: command not found` avec sudo :** sudo ne cherche pas dans le dossier où se trouve witr (souvent `~/go/bin`). Donnez le chemin complet : `sudo "$(command -v witr)" [your arguments]`.
- **Dans un conteneur,** root ne voit généralement pas non plus les processus des autres utilisateurs. Démarrez le conteneur avec `--cap-add SYS_PTRACE`.
- **Sous macOS,** certains processus système restent privés même avec sudo. macOS 27 masque aussi les sockets des autres utilisateurs à une copie de witr qui a été re-signée, ou lancée dans un tmux compilé par Homebrew. witr le signale alors, et sudo les affiche.
- **Conteneurs avec sudo :** witr interroge votre propre Podman ou nerdctl rootless en plus de celui de root.

> [!WARNING]
> Ne laissez personne exécuter witr avec `sudo` sans mot de passe, à moins d'être prêt à lui confier les droits root : son mode interactif peut arrêter ou mettre en pause n'importe quel processus.

[Ce que witr peut voir](../docs/reference.md#what-witr-can-see) décrit ce que chaque système masque et la façon dont witr exécute des programmes auxiliaires en tant que root.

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
