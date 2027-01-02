<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · **Italiano** · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Questa è una traduzione del [README in inglese](../README.md), che è il riferimento e potrebbe essere più aggiornato.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Perché questo è in esecuzione? E perché quello no?

Chiedi di una porta, di un processo, di un container o di un file.<br>
witr ti dice cosa lo ha avviato, cosa lo gestisce e dove sono i suoi log.<br>
[`witr all`](#lintera-macchina-in-una-volta) fa lo stesso per tutto ciò che è in esecuzione, in una volta sola.<br>
E quando qualcosa *non* è in esecuzione, [`witr down`](#quando-non-è-in-esecuzione) dice com'è finito e cosa gli è d'ostacolo.

[![Ultima release](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Piattaforme](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#piattaforme)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr su Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repository Go del mese su Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN del mese su Hacker News, dicembre 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Perché è in esecuzione? Risali all'origine di processi, porte, container o file. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Installazione](#installazione) &nbsp;·&nbsp; [Esempi di domande](#fagli-una-domanda) &nbsp;·&nbsp; [Dashboard](#la-dashboard) &nbsp;·&nbsp; [Agenti AI](#per-gli-agenti-ai) &nbsp;·&nbsp; [GitHub Actions](#in-github-actions) &nbsp;·&nbsp; [Riferimento rapido](#riferimento-rapido)

<a href="https://pranshuparmar.github.io/witr/?lang=it"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 mostra il processo node (pid 14233), avviato 2 giorni fa dalla catena systemd, PM2, node. La sua origine è pm2, che systemd esegue come pm2-pranshu.service. Il report indica anche i suoi log, la sua directory di lavoro, il suo repository Git e le sue connessioni.">
</picture></a>

**Provalo nel tuo browser:** [un tour guidato](https://pranshuparmar.github.io/witr/?lang=it) o [una macchina Linux reale](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Una domanda invece di cinque

La porta 5000 è occupata e vuoi sapere da cosa. Di solito va così:

```bash
sudo lsof -i :5000         # node, PID 14233. Quale node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Chi lo ha avviato?
docker ps                  # non è un container
systemctl status node      # e nemmeno un servizio con quel nome
sudo kill 14233            # e un attimo dopo è di nuovo lì, con un nuovo PID
```

`witr --port 5000` risponde in un colpo solo, come nell'immagine qui sopra: lo ha avviato PM2, e systemd esegue PM2 come `pm2-pranshu.service`. Quindi a fermarlo è `pm2 stop`, non `kill`. Il comando è lo stesso su Linux, macOS, Windows e FreeBSD.

<details>
<summary>Il report dell'immagine, come testo</summary>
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

witr conosce systemd, launchd, i servizi Windows e rc.d; Docker, Podman, Kubernetes e altri container; cron; i gestori di processi come PM2 e supervisord; le sessioni SSH, tmux e le semplici shell.

- **Legge soltanto.** Nulla viene fermato o modificato, a meno che non sia tu a chiederlo nella [dashboard](#la-dashboard).
- **Non invia nulla da nessuna parte.** Nessuna telemetria, e non conserva alcuno storico: ogni risposta viene da ciò che il sistema sa già.
- **È un solo file.** Un binario statico senza dipendenze, che funziona senza root.
- **Non inventa nulla.** Quando un anello della catena non c'è più, lo dice.

Ti incuriosisce come è nato? [Leggi la storia](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Installazione

**Linux, macOS e FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

Su FreeBSD serve prima `pkg install bash curl`. Oppure installa direttamente witr con `pkg install witr`.

**Windows**, in PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, su macOS e Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian e Ubuntu**, dal repository apt di witr stesso

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Altro sul repository apt</b>: in un Dockerfile, versioni supportate, aggiornamenti</summary>
<br>

In un Dockerfile, esegui i comandi qui sopra senza `sudo`, dopo `apt-get install -y curl ca-certificates`, e termina con `apt-get install -y witr`.

Questo repository va bene per Debian 11, Ubuntu 20.04 e versioni successive, e per le loro derivate, su tutti i processori per cui witr viene compilato. `sudo apt upgrade` tiene aggiornato witr.

Anche Debian testing e Ubuntu 26.04 offrono witr direttamente (`sudo apt install witr`), di solito in una versione meno recente.
</details>

<details>
<summary><b>Tutti i gestori di pacchetti</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise e altri</summary>
<br>

| | Comando | Versione |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · qualsiasi Linux | [scarica il file](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · qualsiasi sistema | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay gentoo-zh](https://github.com/gentoo-zh/overlay) | [tre comandi](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, poi `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

La maggior parte di questi pacchetti è mantenuta da volontari, quindi alcuni sono indietro di una o due release. [Repology](https://repology.org/project/witr/versions) mostra la versione di witr nelle varie distribuzioni.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Eseguire senza installare</b>: con Nix, Pixi o pkgx, oppure come singolo file scaricato</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Se non hai nessuno di questi strumenti, [scarica il programma stesso](../docs/install.md#without-installing), un unico file, ed eseguilo da dove si trova. Quando hai finito, elimina il file: witr non lascia nient'altro.
</details>

<a id="with-an-ai-coding-agent"></a>

**Con un agente AI per la programmazione** (Claude Code, Codex, Cursor e altri): incolla questo, e l'agente installa witr e impara a usarlo.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

L'installazione a mano, la verifica della firma di un download, il completamento della shell e la rimozione di witr sono descritti in [Installare witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Fagli una domanda

| Ti chiedi | Digiti |
|------------|----------|
| Cosa sta usando la porta 8080? | `witr --port 8080` |
| Perché nginx è in esecuzione? | `witr nginx` |
| Che cos'è il processo 14233? | `witr --pid 14233` |
| Quale processo tiene aperto questo file, questo log o questo lock? | `witr --file /var/lib/dpkg/lock` |
| Che container è questo, e dov'è il suo file Compose? | `witr --container api` |
| Perché il mio servizio si è fermato? | `witr certbot` |
| Un `certbot` è in esecuzione, ma che ne è di quello che è fallito? | `witr down certbot` |
| Cosa è fallito mentre non c'ero? | `witr down` |
| Cosa è in ascolto su questa macchina? | `witr all --listening --summary --tree` |
| Cosa hanno avviato gli utenti via SSH? | `witr all --source ssh` |
| Cosa è stato avviato da `deploy` nell'ultima ora? | `witr all --since 1h --user deploy` |
| Di quali processi non si può risalire all'origine? | `witr all --source unknown` |
| Posso semplicemente dare un'occhiata? | `witr` |

Puoi fare più domande insieme combinandole: `witr nginx --port 5432 --pid 8123`. Poi scegli quanto vuoi leggere:

| Aggiungi | Ottieni |
|-----|---------|
| `--short` | Solo la catena, su una riga: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | La catena ad albero, con i processi che il target ha avviato |
| `--verbose` | Il report, più CPU, memoria, I/O, thread, file aperti, lock e processi figli |
| `--warnings` | Solo i suoi avvisi e le sue note |
| `--env` | Le sue variabili d'ambiente, che possono contenere password o token |
| `--json` | Il report in JSON, per gli [script](#json) e gli agenti AI. Memoria e I/O si aggiungono con `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Quando non è in esecuzione

La risposta a "perché è in esecuzione?" a volte è che non lo è. In quel caso witr cerca com'è andata a finire:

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

Sotto compare l'ultimo output del programma stesso. L'[exit code](#exit-code) è 2, come per tutto ciò che non è in esecuzione.

Se con quel nome è in esecuzione qualcos'altro, ottieni quello, con una riga su ciò che è fallito. `witr down certbot` guarda solo ciò che non è in esecuzione, e spiega per intero fino a dieci corrispondenze, o tutte con `--verbose`.

`witr down` senza un nome elenca tutto ciò che, da quando il sistema è stato avviato, è fallito, è andato in crash o è stato terminato, e non è tornato in esecuzione:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr non conserva alcuno storico a questo scopo. Legge ciò che il sistema ha già: il gestore dei servizi, i suoi log, i messaggi del kernel, i report dei crash e i runtime dei container. Quando nessuno di questi lo sa, [non lo sa nemmeno witr](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### L'intera macchina in una volta

`witr all` spiega tutti i processi, o quelli che corrispondono a un nome o a un filtro. Ecco tutto ciò che è in ascolto su un piccolo server web, e cosa lo ha avviato:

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

Qui due cose meritano attenzione: l'API di Docker è in ascolto su tutte le interfacce di rete (`:2375`), e la sessione SSH di qualcuno sta ancora servendo una cartella sulla porta 8000. Questa vista serve proprio a questo. In JSON, `witr all --listening --summary --json` dà le stesse informazioni, con le `Ports` di ogni origine. Per conservare uno snapshot e confrontarlo in seguito, salva l'output di `witr all --json`.

### Quando witr non è sicuro

**Più programmi hanno quel nome.** witr mostra cosa ha avviato ciascuno, e lascia a te la scelta:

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

Un server e i worker che ha avviato contano come uno solo: ottieni il server, e i PID dei worker.

**Nulla ha quel nome.** Ottieni il comando che forse intendevi:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Ciò che lo ha avviato è terminato.** La catena riporta `? (original parent exited)`, e witr cerca ciò che resta: la sessione di login, il servizio, e quello che l'ambiente del processo stesso dice su dove è stato avviato, per esempio uno script npm, un agente AI o un job di CI.

Il modo in cui i nomi vengono confrontati, e tutte le altre regole, si trovano in [witr in dettaglio](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## La dashboard

`witr` da solo la apre. Aggiungi `-i` per aprirla su un target: `witr -i nginx`, oppure `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="La dashboard: schede per processi, porte, container, lock e ciò che è fuori servizio, un elenco di processi con il loro uso di CPU e memoria e, accanto, l'origine, gli antenati e il comando di quello selezionato.">
</picture></p>

- **Cinque schede:** processi, porte, container, lock sui file (non su Windows) e ciò che è fuori servizio. Si aggiornano da sole.
- **Enter** apre il report completo. **/** cerca, **Tab** passa da un pannello all'altro, e **?** mostra tutti i tasti della schermata in cui ti trovi. Funziona anche il mouse.
- **a** ferma un processo, lo mette in pausa, lo riprende o ne cambia la priorità (renice), dopo una conferma che ne indica il nome. witr non agisce su se stesso né sulla shell in cui viene eseguito.

I tasti e il comportamento di ogni scheda sono descritti in [Modalità interattiva](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Per gli agenti AI

Gli agenti per la programmazione si imbattono tutto il giorno in porte occupate e server di sviluppo rimasti attivi, e ricompongono la risposta a partire da `lsof`, `ps` e `docker ps`. witr risponde con una sola chiamata, in un JSON [descritto campo per campo](#json), con un exit code che dice cosa è successo.

Se witr non c'è ancora, basta [una frase](#with-an-ai-coding-agent) perché l'agente lo installi e ne legga la guida. Altrimenti, scegli ciò che fa per te.

<a id="official-agent-skill"></a>

### Una skill

Insegna a un agente quale comando è adatto, come leggere la risposta, e a chiedere prima di fermare qualsiasi cosa:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, poi `/plugin install witr@witr`
- Altri agenti: copia [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) nella cartella delle skill dell'agente
- Ovunque: `witr skill` stampa la guida per la versione di witr che hai, senza usare la rete. Per conservarla: `witr skill > SKILL.md`, oppure, in Windows PowerShell 5.1, `cmd /c "witr skill > SKILL.md"`

### Server MCP

Per le app che parlano il [Model Context Protocol](https://modelcontextprotocol.io). Chiedi con parole tue: "cosa c'è sulla porta 3000?", "perché nginx si è fermato su web1?" In Claude Code:

```bash
claude mcp add witr -- witr mcp
```

Nella maggior parte delle altre app si configura nelle impostazioni. La seconda voce interroga un'altra macchina, tramite l'accesso SSH che usi già (con una chiave, perché l'app non può digitare una password):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Offre tre strumenti, `explain`, `list` e `down`, che leggono soltanto. Non apre porte, non mostra mai le variabili d'ambiente e ha i permessi dell'utente che esegue l'app. L'app vede però le righe di comando, che a volte contengono password o token. [Maggiori informazioni](../docs/reference.md#mcp-server).

### Una nota per il tuo progetto

<details>
<summary>Cosa mettere in <code>AGENTS.md</code> o <code>CLAUDE.md</code>, perché gli agenti si ricordino di witr</summary>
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

[llms.txt](../llms.txt) elenca la documentazione di witr in semplice Markdown.

<a id="4-using-witr-in-github-actions"></a>

## In GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) installa witr sui runner Linux, macOS e Windows. Quando un test fallisce perché la sua porta è già occupata, il log dice poi da cosa:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` evita che l'[exit code](#exit-code) di witr faccia fallire lo step. setup-witr ha [altre ricette](https://github.com/pranshuparmar/setup-witr#recipes), per esempio per elencare cosa un job ha lasciato in esecuzione su un runner self-hosted.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Riferimento rapido

### Opzioni

```text
witr <name>                  la corrispondenza più vicina; con -x, --exact solo il nome intero
  -o, --port <number>        chi usa questa porta
  -p, --pid <number>         questo processo
  -f, --file <path>          chi tiene aperto questo file
  -c, --container <name>     questo container
      --short, --tree, --verbose, --warnings, --env, --json     quanto vuoi leggere
  -i, --interactive          apre la dashboard

witr all                     tutti i processi, o quelli che superano tutti i filtri indicati:
                             un nome, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              raggruppati in base a cosa li ha avviati; con --tree, in un unico albero
      --short, --tree, --verbose, --env, --json     quanto vuoi leggere

witr down                    ciò che è finito male ed è ancora fuori servizio
witr down <name>             tutto ciò che ha quel nome e non è in esecuzione
      --since 1d             solo ciò che è finito in quel lasso di tempo
      --short, --verbose, --json     quanto vuoi leggere

witr skill, witr mcp         per gli agenti AI
witr completion <shell>      per bash, zsh, fish e powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- I target si possono ripetere e combinare. Tutti tranne `--file` accettano anche un elenco: `--port 80,443`.
- Il colore è solo per i terminali. `--no-color` o `NO_COLOR` lo disattiva, e `--force-color` lo mantiene in una pipe, per `less -R` o [fzf](../docs/reference.md#fzf-and-skim).
- Se un processo si chiama come uno dei comandi di witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`), metti `--` davanti: `witr -- down`.

Tutte le opzioni si trovano nel [riferimento della CLI](../docs/cli/witr.md) e in `man witr`.

<a id="81-exit-codes"></a>

### Exit code

| Codice | Significato |
|:----:|---------|
| 0 | Trovato, e nulla sembra anomalo |
| 1 | Trovato, con avvisi |
| 2 | Non trovato, o non in esecuzione, anche quando witr sa dire come è terminato. Se è possibile che ti sia soltanto nascosto, il messaggio lo dice |
| 3 | C'è, o potrebbe esserci, ma il sistema o un runtime dei container non te lo lascia vedere, come una porta occupata dal processo di un altro utente: riprova con `sudo` |
| 4 | Input non valido, oppure più programmi corrispondono ugualmente bene |
| 5 | Qualcosa è fallito, oppure un runtime dei container, un disco di rete o `lsof` di macOS non ha risposto in tempo |
| 6 | Trovato, ma non è possibile risalire a cosa lo ha avviato |

Con più target conta il codice più grave; il 6 viene sopra l'1 e sotto gli altri. `witr all` esce con 0 ogni volta che è stato eseguito, a meno che i target indicati non corrispondano a nulla (2, o 3 quando potrebbero essere nascosti). `witr down` esce con 1 quando qualcosa è finito male ed è ancora fuori servizio, con 0 quando non c'è nulla del genere, e con 2 quando gli è stato dato un nome che non corrisponde a nulla.

<a id="82-standard-output-sections"></a>

### Avvisi e note

**Gli avvisi** sono segnali che qualcosa non va. Impostano l'exit code a 1, o a 6 quando non è possibile risalire a cosa ha avviato il processo:

- un processo zombie o fermo
- più di 5 riavvii automatici
- nessun gestore di servizi o supervisor dietro il processo
- il processo che lo ha avviato è terminato
- un programma eliminato dopo l'avvio, o eseguito da una cartella temporanea
- `LD_PRELOAD` o `DYLD_*` impostata, che può iniettare una libreria

**Le note** sono fatti utili da sapere, ma normali: esecuzione come root, ascolto su tutte le interfacce, un container senza healthcheck, oltre 90 giorni di esecuzione, e [qualche altra](../docs/reference.md#warnings-and-notes).

[Leggere il report](../docs/reference.md#reading-the-report) passa in rassegna ogni riga.

<a id="83-json-output"></a>

### JSON

`--json` funziona con ogni vista. Questo è `witr --port 5000 --json`, con solo i campi che rispondono alla maggior parte delle domande:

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

`Source` è ciò che gestisce il processo, e `Ancestry` la catena che lo ha avviato, dal primo processo fino a questo.

Anche una ricerca senza una risposta univoca produce JSON: `{Target, Error}`, con `Matches` quando ci sono più risultati tra cui scegliere, `Suggestions` per ciò che forse intendevi, e `NotRunning` per com'è finito. Ogni voce di quest'ultimo elenco ha uno `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` o `ended`), una `Chain` di ciò che ha portato a quel punto, e il suo `LastOutput`. [Tutti i formati](../docs/reference.md#json-shapes) sono elencati con i loro campi.

L'output è un contratto:

- **I nomi, i tipi e il significato dei campi non cambiano.** Le release aggiungono soltanto campi, quindi ignora quelli che non conosci. Qualsiasi altra modifica verrebbe segnalata nelle note di rilascio.
- **La formulazione può cambiare.** Basati sui campi e sugli exit code, non sul testo di errori, note, avvisi o descrizioni.
- **Ogni documento indica il proprio schema.** `$schema`, il primo campo, è l'indirizzo di un [JSON Schema](https://json-schema.org) che dice cosa significa ogni campo.
- **Mancante non vuol dire zero.** Un numero che witr non è riuscito a leggere viene omesso; uno 0 è un vero 0, con un'[eccezione](../docs/reference.md#json-shapes). Un elenco vuoto è `[]` o viene omesso, mai `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Piattaforme

**Linux** su x86_64, arm64, loong64, x86 a 32 bit e ARM a 32 bit (ARMv6 e successivi). **macOS, Windows e FreeBSD** su x86_64 e arm64.

Ogni tipo di ricerca funziona su tutti e quattro, e lo stesso vale per la catena, i gestori di servizi e di processi, i container, le sessioni SSH, i socket, Git, gli avvisi, il JSON e la dashboard. Il resto dipende da ciò che offre il sistema:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Perché qualcosa non è in esecuzione, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: manca l'ultimo output. FreeBSD: un servizio che termina da solo, o che root ferma senza `sudo`, non lascia traccia |
| Com'è finita l'esecuzione precedente | ✅ | ✅ | ✅ | ◐ | FreeBSD: solo container |
| Job cron | ✅ | ✅ | – | ✅ | Windows: le attività dell'Utilità di pianificazione non vengono riconosciute come tali |
| Pianificazioni | ✅ | ✅ | – | – | timer di systemd, intervalli e calendari di launchd |
| Impostazione di riavvio | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, azioni di ripristino. Quella dei container, ovunque |
| Numero di riavvii | ✅ | ◐ | ◐ | ◐ | Linux: servizi e container. Gli altri: container |
| Posizione dei log | ✅ | ✅ | ◐ | ✅ | Windows: Visualizzatore eventi, non i file su cui scrive un processo |
| Variabili d'ambiente | ✅ | ◐ | ◐ | ✅ | macOS e Windows mantengono private quelle dei programmi protetti |
| Lock sui file | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 e successivi |
| File aperti (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: il conteggio e i primi dieci. Gli altri: il conteggio |
| L'utente connesso che lo ha avviato, per esempio con `sudo` | ✅ | – | – | ✅ | |
| La chiave usata per un accesso SSH | ✅ | ◐ | – | ✅ | Con `sudo`; su macOS anche con `--verbose` |
| Sessione tmux o screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capability elevate | ✅ | – | – | – | |
| Pausa, renice e segnali | ✅ | ✅ | ◐ | ✅ | Windows: niente hangup né interruzione, e Terminate equivale a Kill |

✅ sì &nbsp; ◐ in parte &nbsp; – no

Container: Docker, Podman, nerdctl e Kubernetes ovunque; Colima su Linux e macOS; Incus, LXC e LXD su Linux; le jail su FreeBSD; `container` di Apple su macOS.

<a id="92-permissions-note"></a>

### Permessi

witr funziona senza root, ma il sistema può nascondergli i processi degli altri utenti. Quando questo conta per la risposta, witr lo dice, e `sudo` (o un terminale aperto come amministratore) di solito mostra il resto.

- **`sudo: witr: command not found`:** sudo non cerca nella cartella in cui si trova witr. Usa invece `sudo "$(command -v witr)"`.
- **In un container,** persino root potrebbe non vedere i processi degli altri utenti. Avvia il container con `--cap-add SYS_PTRACE`.
- **Per sapere perché qualcosa non è in esecuzione su Linux,** occorre leggere il journal di sistema, con `sudo` o facendo parte del gruppo `adm` o `systemd-journal`.

Ciò che ogni sistema nasconde è descritto in [Cosa può vedere witr](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Ora sai perché questo è in esecuzione. E perché quello no.**

witr ha sbagliato, o non ha saputo rispondere? [Apri una issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Domande e idee sono benvenute nelle [Discussions](https://github.com/pranshuparmar/witr/discussions), e il codice nelle [pull request](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Sicurezza](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/?lang=it) &nbsp;·&nbsp; [Macchina Linux reale](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
