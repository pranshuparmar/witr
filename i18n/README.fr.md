<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · **Français** · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Ceci est une traduction du [README en anglais](../README.md), qui fait référence et peut être plus récent.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Pourquoi ceci tourne-t-il ? Et pourquoi pas cela ?

Posez une question sur un port, un processus, un conteneur ou un fichier.<br>
witr vous dit ce qui l’a lancé, ce qui le gère et où se trouvent ses journaux.<br>
[`witr all`](#toute-la-machine-dun-coup) fait de même pour tout ce qui tourne, en une seule fois.<br>
Et quand quelque chose *ne tourne pas*, [`witr down`](#quand-cela-ne-tourne-pas) dit comment cela s’est terminé et ce qui bloque.

[![Dernière version](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Plateformes](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#plateformes)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr sur Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Dépôt Go n° 1 du mois sur Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Show HN n° 1 du mois sur Hacker News, décembre 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Pourquoi cela tourne-t-il ? Retracez un processus, un port, un conteneur ou un fichier. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Installation](#installation) &nbsp;·&nbsp; [Exemples de questions](#posez-lui-une-question) &nbsp;·&nbsp; [Tableau de bord](#le-tableau-de-bord) &nbsp;·&nbsp; [Agents IA](#pour-les-agents-ia) &nbsp;·&nbsp; [GitHub Actions](#dans-github-actions) &nbsp;·&nbsp; [Aide-mémoire](#aide-mémoire)

<a href="https://pranshuparmar.github.io/witr/?lang=fr"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 présente le processus node (pid 14233), lancé il y a 2 jours par la chaîne systemd, PM2, node. Sa source est pm2, que systemd exécute sous le nom pm2-pranshu.service. Le rapport indique aussi ses journaux, son répertoire de travail, son dépôt Git et ses connexions.">
</picture></a>

**Essayez-le dans votre navigateur :** [une visite guidée](https://pranshuparmar.github.io/witr/?lang=fr) ou [une vraie machine Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Une question au lieu de cinq

Le port 5000 est pris, et vous voulez savoir par quoi. En général, cela se passe ainsi :

```bash
sudo lsof -i :5000         # node, PID 14233. Quel node ?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Qui l’a lancé ?
docker ps                  # pas un conteneur
systemctl status node      # aucun service de ce nom non plus
sudo kill 14233            # et un instant plus tard il est de retour, avec un nouveau PID
```

`witr --port 5000` y répond d’un seul coup, comme sur l’image ci-dessus : PM2 l’a lancé, et systemd exécute PM2 sous le nom `pm2-pranshu.service`. C’est donc `pm2 stop` qui l’arrête, pas `kill`. La commande est la même sous Linux, macOS, Windows et FreeBSD.

<details>
<summary>Le rapport de l’image, en texte</summary>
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

witr connaît systemd, launchd, les services Windows et rc.d ; Docker, Podman, Kubernetes et d’autres conteneurs ; cron ; les gestionnaires de processus comme PM2 et supervisord ; les sessions SSH, tmux et les simples shells.

- **Il ne fait que lire.** Rien n’est arrêté ni modifié, sauf si vous le demandez dans le [tableau de bord](#le-tableau-de-bord).
- **Il n’envoie rien nulle part.** Aucune télémétrie, et il ne tient aucun historique : chaque réponse vient de ce que le système sait déjà.
- **C’est un seul fichier.** Un binaire statique sans dépendances, qui fonctionne sans root.
- **Il n’invente rien.** Quand un maillon de la chaîne a disparu, il le dit.

Curieux de savoir comment witr est né ? [Lisez son histoire](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Installation

**Linux, macOS et FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

Sous FreeBSD, lancez d’abord `pkg install bash curl`. Ou installez directement witr avec `pkg install witr`.

**Windows**, dans PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, sous macOS et Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian et Ubuntu**, depuis le dépôt apt de witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>En savoir plus sur le dépôt apt</b> : dans un Dockerfile, versions prises en charge, mises à jour</summary>
<br>

Dans un Dockerfile, lancez les commandes ci-dessus sans `sudo`, après `apt-get install -y curl ca-certificates`, et terminez par `apt-get install -y witr`.

Ce dépôt convient à Debian 11, à Ubuntu 20.04 et aux versions ultérieures, ainsi qu’à leurs dérivées, sur tous les processeurs pour lesquels witr est compilé. `sudo apt upgrade` garde witr à jour.

Debian testing et Ubuntu 26.04 proposent aussi witr elles-mêmes (`sudo apt install witr`), le plus souvent dans une version plus ancienne.
</details>

<details>
<summary><b>Tous les gestionnaires de paquets</b> : Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise et d’autres</summary>
<br>

| | Commande | Version |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · tout Linux | [télécharger le fichier](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · tout système | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay gentoo-zh](https://github.com/gentoo-zh/overlay) | [trois commandes](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, puis `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

La plupart de ces paquets sont maintenus par des bénévoles ; certains ont donc une ou deux versions de retard. [Repology](https://repology.org/project/witr/versions) suit la version de witr dans les différentes distributions.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Exécuter sans installer</b> : avec Nix, Pixi ou pkgx, ou sous la forme d’un seul fichier téléchargé</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Si vous n’avez aucun de ces outils, [téléchargez le programme lui-même](../docs/install.md#without-installing), un fichier unique, et lancez-le là où il se trouve. Supprimez ce fichier quand vous avez terminé : witr ne laisse rien d’autre derrière lui.
</details>

<a id="with-an-ai-coding-agent"></a>

**Avec un agent de codage IA** (Claude Code, Codex, Cursor et d’autres) : collez ceci, et il installe witr et apprend à s’en servir.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

L’installation à la main, la vérification de la signature d’un téléchargement, la complétion shell et la désinstallation de witr sont décrites dans [Installer witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Posez-lui une question

| Vous vous demandez | Vous tapez |
|------------|----------|
| Qu’est-ce qui utilise le port 8080 ? | `witr --port 8080` |
| Pourquoi nginx tourne-t-il ? | `witr nginx` |
| Qu’est-ce que le processus 14233 ? | `witr --pid 14233` |
| Quel processus détient ce fichier, ce journal ou ce verrou ? | `witr --file /var/lib/dpkg/lock` |
| Quel est ce conteneur, et où est son fichier Compose ? | `witr --container api` |
| Pourquoi mon service s’est-il arrêté ? | `witr certbot` |
| Un `certbot` tourne, mais qu’en est-il de celui qui a échoué ? | `witr down certbot` |
| Qu’est-ce qui a échoué pendant mon absence ? | `witr down` |
| Qu’est-ce qui écoute sur cette machine ? | `witr all --listening --summary --tree` |
| Qu’est-ce que les utilisateurs ont lancé via SSH ? | `witr all --source ssh` |
| Qu’est-ce que `deploy` a lancé dans la dernière heure ? | `witr all --since 1h --user deploy` |
| Quels processus sont impossibles à retracer ? | `witr all --source unknown` |
| Puis-je simplement jeter un œil ? | `witr` |

Posez plusieurs questions à la fois en les combinant : `witr nginx --port 5432 --pid 8123`. Choisissez ensuite le niveau de détail :

| Ajoutez | Vous obtenez |
|-----|---------|
| `--short` | Seulement la chaîne, sur une ligne : `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | La chaîne sous forme d’arbre, avec les processus que la cible a lancés |
| `--verbose` | Le rapport, plus le CPU, la mémoire, les E/S, les threads, les fichiers ouverts, les verrous et les processus enfants |
| `--warnings` | Seulement ses avertissements et ses notes |
| `--env` | Ses variables d’environnement, qui peuvent contenir des mots de passe ou des jetons |
| `--json` | Le rapport en JSON, pour les [scripts](#json) et les agents IA. La mémoire et les E/S s’ajoutent avec `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Quand cela ne tourne pas

À la question « pourquoi cela tourne-t-il ? », la réponse est parfois que cela ne tourne pas. witr cherche alors comment l’exécution s’est terminée :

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

En dessous vient la dernière sortie du programme lui-même. Le [code de sortie](#codes-de-sortie) est 2, comme pour tout ce qui ne tourne pas.

Si autre chose tourne sous ce nom, c’est ce que vous obtenez, avec une ligne sur ce qui a échoué. `witr down certbot` ne regarde que ce qui ne tourne pas, et explique en détail jusqu’à dix correspondances, ou toutes avec `--verbose`.

`witr down` sans nom liste tout ce qui a échoué, planté ou été tué depuis le démarrage du système et n’est pas revenu :

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr ne tient aucun historique pour cela. Il lit ce que le système a déjà : le gestionnaire de services, ses journaux, les messages du noyau, les rapports de plantage et les runtimes de conteneurs. Quand aucun d’eux ne sait, [witr ne sait pas non plus](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Toute la machine d’un coup

`witr all` explique tous les processus, ou ceux qui correspondent à un nom ou à un filtre. Voici tout ce qui écoute sur un petit serveur web, et ce qui l’a lancé :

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

Deux choses méritent ici votre attention : l’API de Docker écoute sur toutes les interfaces réseau (`:2375`), et la session SSH de quelqu’un sert encore un dossier sur le port 8000. C’est à cela que sert cette vue. En JSON, `witr all --listening --summary --json` donne la même chose, avec les `Ports` de chaque source. Pour garder un instantané et le comparer plus tard, enregistrez la sortie de `witr all --json`.

### Quand witr n’est pas sûr

**Plusieurs programmes portent ce nom.** witr montre ce qui a lancé chacun d’eux et vous laisse choisir :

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

Un serveur et les workers qu’il a lancés comptent pour un seul : vous obtenez le serveur, et les PID des workers.

**Rien ne porte ce nom.** Vous obtenez la commande que vous vouliez peut-être taper :

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Ce qui l’a lancé s’est terminé.** La chaîne indique `? (original parent exited)`, et witr cherche ce qui reste : la session de connexion, le service, et ce que l’environnement du processus lui-même dit de l’endroit où il a été lancé, par exemple un script npm, un agent IA ou un job de CI.

La façon dont les noms sont comparés et toutes les autres règles se trouvent dans [witr en détail](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## Le tableau de bord

`witr` tout seul l’ouvre. Ajoutez `-i` pour l’ouvrir sur une cible : `witr -i nginx`, ou `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Le tableau de bord : des onglets pour les processus, les ports, les conteneurs, les verrous et ce qui est en panne, une liste de processus avec leur utilisation du CPU et de la mémoire et, à côté, la source, l’ascendance et la commande du processus sélectionné.">
</picture></p>

- **Cinq onglets :** les processus, les ports, les conteneurs, les verrous de fichiers (pas sous Windows) et ce qui est en panne. Ils se rafraîchissent tout seuls.
- **Enter** ouvre le rapport complet. **/** lance une recherche, **Tab** passe d’un panneau à l’autre, et **?** affiche toutes les touches de l’écran où vous êtes. La souris fonctionne aussi.
- **a** arrête un processus, le met en pause, le reprend ou change sa priorité (renice), après une confirmation qui le nomme. witr refuse d’agir sur lui-même ou sur le shell dans lequel il s’exécute.

Les touches et le comportement de chaque onglet sont décrits dans [Mode interactif](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Pour les agents IA

Les agents de codage tombent à longueur de journée sur des ports occupés et des serveurs de développement oubliés, et reconstituent la réponse à partir de `lsof`, `ps` et `docker ps`. witr répond en un seul appel, avec du JSON [décrit champ par champ](#json) et un code de sortie qui dit ce qui s’est passé.

Si witr n’est pas encore là, [une seule phrase](#with-an-ai-coding-agent) suffit pour que l’agent l’installe et lise son guide. Sinon, choisissez ce qui vous convient.

<a id="official-agent-skill"></a>

### Un skill

Il apprend à un agent quelle commande convient, comment lire la réponse, et à demander avant d’arrêter quoi que ce soit :

- Claude Code : `/plugin marketplace add pranshuparmar/witr`, puis `/plugin install witr@witr`
- Autres agents : copiez [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) dans le dossier des skills de l’agent
- Partout : `witr skill` affiche le guide de la version de witr que vous avez, sans réseau. Pour le conserver : `witr skill > SKILL.md`, ou, dans Windows PowerShell 5.1, `cmd /c "witr skill > SKILL.md"`

### Serveur MCP

Pour les applications qui parlent le [Model Context Protocol](https://modelcontextprotocol.io). Vous demandez avec vos propres mots : « qu’est-ce qui occupe le port 3000 ? », « pourquoi nginx s’est-il arrêté sur web1 ? » Dans Claude Code :

```bash
claude mcp add witr -- witr mcp
```

Dans la plupart des autres applications, il se déclare dans les réglages. La deuxième entrée interroge une autre machine, via la connexion SSH que vous utilisez déjà (avec une clé, car l’application ne peut pas saisir de mot de passe) :

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Il propose trois outils, `explain`, `list` et `down`, qui ne font que lire. Il n’ouvre aucun port, ne montre jamais les variables d’environnement et a les droits de l’utilisateur qui exécute l’application. L’application voit en revanche les lignes de commande, qui contiennent parfois des mots de passe ou des jetons. [En savoir plus](../docs/reference.md#mcp-server).

### Une note pour votre projet

<details>
<summary>Que mettre dans <code>AGENTS.md</code> ou <code>CLAUDE.md</code> pour que les agents pensent à witr</summary>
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

[llms.txt](../llms.txt) liste la documentation de witr en Markdown brut.

<a id="4-using-witr-in-github-actions"></a>

## Dans GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) installe witr sur les runners Linux, macOS et Windows. Quand un test échoue parce que son port est déjà occupé, le journal dit alors par quoi :

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` empêche le [code de sortie](#codes-de-sortie) de witr de faire échouer l’étape. setup-witr propose [d’autres recettes](https://github.com/pranshuparmar/setup-witr#recipes), par exemple pour lister ce qu’un job a laissé tourner sur un runner auto-hébergé.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Aide-mémoire

### Options

```text
witr <name>                  la correspondance la plus proche ; avec -x, --exact seulement le nom entier
  -o, --port <number>        qui utilise ce port
  -p, --pid <number>         ce processus
  -f, --file <path>          qui détient ce fichier
  -c, --container <name>     ce conteneur
      --short, --tree, --verbose, --warnings, --env, --json     le niveau de détail
  -i, --interactive          ouvre le tableau de bord

witr all                     tous les processus, ou ceux qui passent tous les filtres donnés :
                             un nom, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              regroupés selon ce qui les a lancés ; avec --tree, en un seul arbre
      --short, --tree, --verbose, --env, --json     le niveau de détail

witr down                    ce qui s’est mal terminé et est toujours en panne
witr down <name>             tout ce qui porte ce nom et ne tourne pas
      --since 1d             seulement ce qui s’est terminé dans ce laps de temps
      --short, --verbose, --json     le niveau de détail

witr skill, witr mcp         pour les agents IA
witr completion <shell>      pour bash, zsh, fish et powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Les cibles peuvent être répétées et combinées. Toutes sauf `--file` acceptent aussi une liste : `--port 80,443`.
- La couleur est réservée aux terminaux. `--no-color` ou `NO_COLOR` la désactive, et `--force-color` la conserve dans un pipe, pour `less -R` ou [fzf](../docs/reference.md#fzf-and-skim).
- Si un processus porte le nom d’une commande de witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`), mettez `--` devant : `witr -- down`.

Toutes les options se trouvent dans la [référence de la CLI](../docs/cli/witr.md) et dans `man witr`.

<a id="81-exit-codes"></a>

### Codes de sortie

| Code | Signification |
|:----:|---------|
| 0 | Trouvé, et rien ne semble anormal |
| 1 | Trouvé, avec des avertissements |
| 2 | Introuvable, ou à l’arrêt, même si witr peut dire comment cela s’est terminé. S’il est possible que cela vous soit seulement masqué, le message le dit |
| 3 | C’est là, ou peut-être là, mais le système ou un runtime de conteneurs ne vous laisse pas le voir, comme un port occupé par le processus d’un autre utilisateur : réessayez avec `sudo` |
| 4 | Entrée invalide, ou plusieurs programmes correspondent aussi bien les uns que les autres |
| 5 | Quelque chose a échoué, ou un runtime de conteneurs, un disque réseau ou le `lsof` de macOS n’a pas répondu à temps |
| 6 | Trouvé, mais impossible de retracer ce qui l’a lancé |

Avec plusieurs cibles, c’est le code le plus grave qui compte ; le 6 se classe au-dessus du 1 et en dessous des autres. `witr all` renvoie 0 dès qu’il s’est exécuté, sauf si les cibles qu’on lui a données ne correspondent à rien (2, ou 3 quand elles sont peut-être masquées). `witr down` renvoie 1 quand quelque chose s’est mal terminé et est toujours en panne, 0 quand il n’y a rien de tel, et 2 quand on lui a donné un nom que rien ne porte.

<a id="82-standard-output-sections"></a>

### Avertissements et notes

**Les avertissements** sont le signe que quelque chose ne va pas. Ils mettent le code de sortie à 1, ou à 6 quand il est impossible de retracer ce qui a lancé le processus :

- un processus zombie ou arrêté
- plus de 5 redémarrages automatiques
- aucun gestionnaire de services ni superviseur derrière le processus
- le processus qui l’a lancé s’est terminé
- un programme supprimé depuis son lancement, ou qui s’exécute depuis un dossier temporaire
- `LD_PRELOAD` ou `DYLD_*` définie, ce qui peut injecter une bibliothèque

**Les notes** sont des faits bons à savoir, mais normaux : exécution en tant que root, écoute sur toutes les interfaces, conteneur sans healthcheck, plus de 90 jours d’exécution, et [quelques autres](../docs/reference.md#warnings-and-notes).

[Lire le rapport](../docs/reference.md#reading-the-report) passe chaque ligne en revue.

<a id="83-json-output"></a>

### JSON

`--json` fonctionne avec toutes les vues. Voici `witr --port 5000 --json`, avec seulement les champs qui répondent à la plupart des questions :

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

`Source` est ce qui gère le processus, et `Ancestry` la chaîne qui l’a lancé, du premier processus jusqu’à celui-ci.

Une recherche sans réponse unique donne aussi du JSON : `{Target, Error}`, avec `Matches` quand il y a plusieurs résultats au choix, `Suggestions` pour ce que vous vouliez peut-être dire, et `NotRunning` pour la façon dont cela s’est terminé. Chaque entrée de cette dernière liste a un `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` ou `ended`), une `Chain` de ce qui y a mené, et son `LastOutput`. [Toutes les structures](../docs/reference.md#json-shapes) sont listées avec leurs champs.

La sortie est un contrat :

- **Les noms, les types et le sens des champs ne changent pas.** Les nouvelles versions ne font qu’ajouter des champs ; ignorez donc ceux que vous ne connaissez pas. Tout autre changement serait signalé dans les notes de version.
- **La formulation peut changer.** Fiez-vous aux champs et aux codes de sortie, pas au texte des erreurs, des notes, des avertissements ou des descriptions.
- **Chaque document indique son schéma.** `$schema`, le premier champ, est l’adresse d’un [JSON Schema](https://json-schema.org) qui dit ce que signifie chaque champ.
- **Absent ne veut pas dire zéro.** Un nombre que witr n’a pas pu lire est omis ; un 0 est un vrai 0, à une [exception](../docs/reference.md#json-shapes) près. Une liste vide est `[]` ou omise, jamais `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Plateformes

**Linux** sur x86_64, arm64, loong64, x86 32 bits et ARM 32 bits (ARMv6 et versions ultérieures). **macOS, Windows et FreeBSD** sur x86_64 et arm64.

Tous les types de recherche fonctionnent sur les quatre, tout comme la chaîne, les gestionnaires de services et de processus, les conteneurs, les sessions SSH, les sockets, Git, les avertissements, le JSON et le tableau de bord. Le reste dépend de ce que le système offre :

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Pourquoi quelque chose ne tourne pas, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows : pas de dernière sortie. FreeBSD : un service qui se termine de lui-même, ou que root arrête sans `sudo`, ne laisse aucune trace |
| Comment l’exécution précédente s’est terminée | ✅ | ✅ | ✅ | ◐ | FreeBSD : conteneurs uniquement |
| Tâches cron | ✅ | ✅ | – | ✅ | Windows : les tâches du Planificateur de tâches ne sont pas reconnues comme telles |
| Planifications | ✅ | ✅ | – | – | timers systemd, intervalles et calendriers launchd |
| Réglage de redémarrage | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, actions de récupération. Celui des conteneurs, partout |
| Nombre de redémarrages | ✅ | ◐ | ◐ | ◐ | Linux : services et conteneurs. Les autres : conteneurs |
| Emplacement des journaux | ✅ | ✅ | ◐ | ✅ | Windows : l’Observateur d’événements, pas les fichiers dans lesquels un processus écrit |
| Variables d’environnement | ✅ | ◐ | ◐ | ✅ | macOS et Windows gardent privées celles des programmes protégés |
| Verrous de fichiers | ✅ | ✅ | – | ✅ | FreeBSD : 13.2 et versions ultérieures |
| Fichiers ouverts (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS : le nombre et les dix premiers. Les autres : le nombre |
| L’utilisateur connecté qui l’a lancé, par exemple via `sudo` | ✅ | – | – | ✅ | |
| La clé utilisée par une connexion SSH | ✅ | ◐ | – | ✅ | Avec `sudo`, et sous macOS aussi `--verbose` |
| Session tmux ou screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capacités élevées | ✅ | – | – | – | |
| Pause, renice et signaux | ✅ | ✅ | ◐ | ✅ | Windows : ni raccrocher (hang up) ni interrompre, et Terminate revient à Kill |

✅ oui &nbsp; ◐ en partie &nbsp; – non

Conteneurs : Docker, Podman, nerdctl et Kubernetes partout ; Colima sous Linux et macOS ; Incus, LXC et LXD sous Linux ; les jails sous FreeBSD ; `container` d’Apple sous macOS.

<a id="92-permissions-note"></a>

### Permissions

witr fonctionne sans root, mais le système peut lui masquer les processus des autres utilisateurs. Quand cela compte pour la réponse, witr le dit, et `sudo` (ou un terminal lancé en tant qu’administrateur) montre généralement le reste.

- **`sudo: witr: command not found` :** sudo ne cherche pas dans le dossier où se trouve witr. Utilisez plutôt `sudo "$(command -v witr)"`.
- **Dans un conteneur,** même root ne voit pas toujours les processus des autres utilisateurs. Démarrez le conteneur avec `--cap-add SYS_PTRACE`.
- **Pour savoir pourquoi quelque chose ne tourne pas sous Linux,** il faut pouvoir lire le journal du système, donc utiliser `sudo` ou appartenir au groupe `adm` ou `systemd-journal`.

Ce que chaque système masque est décrit dans [Ce que witr peut voir](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Vous savez maintenant pourquoi ceci tourne. Et pourquoi cela ne tourne pas.**

witr s’est trompé, ou n’a pas su répondre ? [Ouvrez une issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Les questions et les idées sont les bienvenues dans les [Discussions](https://github.com/pranshuparmar/witr/discussions), et le code dans les [pull requests](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Sécurité](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/?lang=fr) &nbsp;·&nbsp; [Vraie machine Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
