<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · **Português (Brasil)** · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Esta é uma tradução do [README em inglês](../README.md), que é a referência e pode estar mais atualizado.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Por que isso está rodando? E por que aquilo não está?

Pergunte sobre uma porta, um processo, um contêiner ou um arquivo.<br>
O witr diz o que o iniciou, o que o gerencia e onde estão os logs dele.<br>
[`witr all`](#a-máquina-inteira-de-uma-vez) faz o mesmo com tudo o que está rodando, de uma só vez.<br>
E quando algo *não* está rodando, [`witr down`](#quando-não-está-rodando) diz como terminou e o que o impede de rodar.

[![Última versão](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Plataformas](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#plataformas)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr no Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 repositório Go do mês no Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN do mês no Hacker News, dezembro de 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Por que isso está rodando? Rastreie processos, portas, contêineres ou arquivos. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Instalação](#instalação) &nbsp;·&nbsp; [Perguntas que ele responde](#faça-uma-pergunta) &nbsp;·&nbsp; [Painel](#o-painel) &nbsp;·&nbsp; [Agentes de IA](#para-agentes-de-ia) &nbsp;·&nbsp; [GitHub Actions](#no-github-actions) &nbsp;·&nbsp; [Referência rápida](#referência-rápida)

<a href="https://pranshuparmar.github.io/witr/?lang=pt-BR"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 mostra o relatório do processo node (pid 14233), iniciado há 2 dias pela cadeia systemd, PM2, node. A origem é o pm2, que o systemd roda como pm2-pranshu.service. O relatório também informa os logs, a pasta de trabalho, o repositório Git e as conexões do processo.">
</picture></a>

**Experimente no navegador:** [um tour guiado](https://pranshuparmar.github.io/witr/?lang=pt-BR) ou [uma máquina Linux real](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Uma pergunta em vez de cinco

A porta 5000 está ocupada, e você quer saber o que a ocupa. Normalmente, a busca é assim:

```bash
sudo lsof -i :5000         # node, PID 14233. Qual node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Quem o iniciou?
docker ps                  # não é um contêiner
systemctl status node      # também não é um serviço com esse nome
sudo kill 14233            # e logo depois ele está de volta, com um novo PID
```

`witr --port 5000` responde tudo de uma só vez, como na imagem acima: o PM2 o iniciou, e o systemd roda o PM2 como `pm2-pranshu.service`. Por isso, o que o encerra é `pm2 stop`, e não `kill`. O comando é o mesmo no Linux, no macOS, no Windows e no FreeBSD.

<details>
<summary>O relatório da imagem, em texto</summary>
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

O witr conhece systemd, launchd, serviços do Windows e rc.d; Docker, Podman, Kubernetes e outros contêineres; cron; gerenciadores de processos como PM2 e supervisord; logins SSH, tmux e shells comuns.

- **Ele só lê.** Nada é parado nem alterado, a menos que você peça isso no [painel](#o-painel).
- **Ele não envia nada para lugar nenhum.** Sem telemetria e sem registros próprios: toda resposta vem do que o sistema já sabe.
- **É um só arquivo.** Um binário estático, sem dependências, que funciona sem root.
- **Ele não inventa nada.** Quando falta um elo na cadeia, ele diz isso.

Quer saber como ele surgiu? [Leia a história](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Instalação

**Linux, macOS e FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

No FreeBSD, rode antes `pkg install bash curl`. Ou instale o próprio witr com `pkg install witr`.

**Windows**, no PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, no macOS e no Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian e Ubuntu**, pelo repositório apt do próprio witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Mais sobre o repositório apt</b>: em um Dockerfile, versões compatíveis, atualizações</summary>
<br>

Em um Dockerfile, rode os comandos acima sem `sudo`, depois de `apt-get install -y curl ca-certificates`, e termine com `apt-get install -y witr`.

O repositório atende o Debian 11, o Ubuntu 20.04 e versões posteriores, além dos seus derivados, em todos os processadores para os quais o witr é compilado. `sudo apt upgrade` mantém o witr atualizado.

O Debian testing e o Ubuntu 26.04 também têm o witr nos próprios repositórios (`sudo apt install witr`), geralmente em uma versão mais antiga.
</details>

<details>
<summary><b>Todos os gerenciadores de pacotes</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise e outros</summary>
<br>

| | Comando | Versão |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · qualquer Linux | [baixe o arquivo](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · qualquer sistema | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay gentoo-zh](https://github.com/gentoo-zh/overlay) | [três comandos](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr` e depois `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

A maioria é mantida por voluntários, então alguns ficam uma ou duas versões atrás. O [Repology](https://repology.org/project/witr/versions) mostra a versão do witr em cada distribuição.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Rodar sem instalar</b>: com Nix, Pixi ou pkgx, ou baixando um único arquivo</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Se você não tem nenhum deles, [baixe o próprio programa](../docs/install.md#without-installing), um único arquivo, e rode-o de onde ele estiver. Apague o arquivo quando terminar: o witr não deixa mais nada para trás.
</details>

<a id="with-an-ai-coding-agent"></a>

**Com um agente de programação com IA** (Claude Code, Codex, Cursor e outros): cole isto, e ele instala o witr e aprende a usá-lo.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

O passo a passo manual, como conferir a assinatura de um download, o autocompletar do shell e como remover o witr estão em [Como instalar o witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Faça uma pergunta

| Você quer saber | Você digita |
|------------|----------|
| O que está usando a porta 8080? | `witr --port 8080` |
| Por que o nginx está rodando? | `witr nginx` |
| O que é o processo 14233? | `witr --pid 14233` |
| Qual processo está segurando este arquivo, log ou bloqueio? | `witr --file /var/lib/dpkg/lock` |
| Que contêiner é este, e onde está o arquivo do Compose dele? | `witr --container api` |
| Por que o meu serviço parou? | `witr certbot` |
| Um `certbot` está rodando, mas e o que falhou? | `witr down certbot` |
| O que falhou enquanto eu estava fora? | `witr down` |
| O que está escutando nesta máquina? | `witr all --listening --summary --tree` |
| O que as pessoas iniciaram por SSH? | `witr all --source ssh` |
| O que o `deploy` iniciou na última hora? | `witr all --since 1h --user deploy` |
| Quais processos não podem ser rastreados? | `witr all --source unknown` |
| Posso só dar uma olhada? | `witr` |

Pergunte várias coisas de uma vez, combinando-as: `witr nginx --port 5432 --pid 8123`. Depois escolha quanto você quer ler:

| Acrescente | Você recebe |
|-----|---------|
| `--short` | Só a cadeia, em uma linha: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | A cadeia em forma de árvore, com os filhos do processo consultado |
| `--verbose` | O relatório, mais CPU, memória, E/S, threads, arquivos abertos, bloqueios e processos filhos |
| `--warnings` | Só os avisos e as notas |
| `--env` | As variáveis de ambiente dele, que podem conter senhas ou tokens |
| `--json` | O relatório em JSON, para [scripts](#json) e agentes de IA. Memória e E/S entram com `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Quando não está rodando

Às vezes, a resposta para "por que isso está rodando?" é que não está. Nesse caso, o witr procura como terminou:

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

Abaixo disso vem a última saída do próprio programa. O [código de saída](#códigos-de-saída) é 2, como em tudo o que não está rodando.

Se outra coisa com esse nome estiver rodando, o witr explica essa e acrescenta uma linha sobre a que falhou. `witr down certbot` olha só para o que não está rodando e explica por completo até dez correspondências, ou todas com `--verbose`.

`witr down` sem um nome lista tudo o que, desde que o sistema iniciou, falhou, sofreu um crash ou foi encerrado à força e não voltou a rodar:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

O witr não mantém nenhum registro para isso. Ele lê o que o sistema já tem: o gerenciador de serviços, os logs dele, as mensagens do kernel, os relatórios de crash e os runtimes de contêiner. Quando nenhum deles sabe, [o witr também não](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### A máquina inteira de uma vez

`witr all` explica todos os processos, ou os que correspondem a um nome ou filtro. Aqui está tudo o que escuta em um pequeno servidor web, e o que iniciou cada coisa:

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

Duas coisas aqui merecem atenção: a API do Docker escuta em todas as interfaces de rede (`:2375`), e a sessão SSH de alguém ainda está servindo uma pasta na porta 8000. É para isso que esta visualização existe. Em JSON, `witr all --listening --summary --json` traz o mesmo, com as `Ports` de cada origem. Para guardar um snapshot e compará-lo depois, salve a saída de `witr all --json`.

### Quando ele não tem certeza

**Vários programas têm esse nome.** O witr mostra o que iniciou cada um e deixa você escolher:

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

Um servidor e os workers que ele iniciou contam como um só: você vê o servidor e os PIDs dos workers.

**Nada tem esse nome.** O witr sugere o comando que você talvez quisesse digitar:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**O que o iniciou já terminou.** A cadeia diz `? (original parent exited)`, e o witr procura o que restou: a sessão de login, o serviço e o que o ambiente do próprio processo diz sobre onde ele foi iniciado, como um script npm, um agente de IA ou um job de CI.

Em [witr em detalhes](../docs/reference.md) está explicado como os nomes são comparados, junto com todas as outras regras.

<a id="5-interactive-mode-tui"></a>

## O painel

`witr` sem mais nada abre o painel. Acrescente `-i` para abri-lo em algo específico: `witr -i nginx` ou `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="O painel: abas para processos, portas, contêineres, bloqueios e o que está fora do ar; uma lista de processos com o uso de CPU e memória e, ao lado, a origem, os ancestrais e o comando do processo selecionado.">
</picture></p>

- **Cinco abas:** processos, portas, contêineres, bloqueios de arquivo (não no Windows) e o que está fora do ar. Elas se atualizam sozinhas.
- **Enter** abre o relatório completo. **/** busca, **Tab** passa de uma área da tela para outra, e **?** mostra todas as teclas da tela em que você está. O mouse também funciona.
- **a** serve para parar, pausar ou retomar um processo, ou mudar a prioridade dele (renice), depois de uma confirmação que mostra qual é o processo. O witr não age sobre si mesmo nem sobre o shell em que está rodando.

As teclas, e como cada aba se comporta, estão em [Modo interativo](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Para agentes de IA

Agentes de programação esbarram o dia todo em portas ocupadas e servidores de desenvolvimento esquecidos, e montam a resposta a partir de `lsof`, `ps` e `docker ps`. O witr responde em uma só chamada, com um JSON [descrito campo a campo](#json) e um código de saída que diz o que aconteceu.

Se o witr ainda não está instalado, basta [uma frase](#with-an-ai-coding-agent) para o agente instalá-lo e ler o guia dele. Se já está, escolha o que servir melhor.

<a id="official-agent-skill"></a>

### Uma skill

Ela ensina ao agente qual comando usar em cada caso, como ler a resposta e que ele deve perguntar antes de parar qualquer coisa:

- Claude Code: `/plugin marketplace add pranshuparmar/witr` e depois `/plugin install witr@witr`
- Outros agentes: copie [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) para a pasta de skills do agente
- Em qualquer lugar: `witr skill` imprime o guia da versão do witr que você tem, sem usar a rede. Para guardá-lo: `witr skill > SKILL.md` ou, no Windows PowerShell 5.1, `cmd /c "witr skill > SKILL.md"`

### Servidor MCP

Para aplicativos compatíveis com o [Model Context Protocol](https://modelcontextprotocol.io). Você pergunta com as suas próprias palavras: "o que está na porta 3000?", "por que o nginx parou no web1?". No Claude Code:

```bash
claude mcp add witr -- witr mcp
```

Na maioria dos outros aplicativos, ele é adicionado nas configurações. A segunda entrada consulta outra máquina, pelo acesso SSH que você já usa (com uma chave, porque o aplicativo não consegue digitar uma senha):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Ele oferece três ferramentas, `explain`, `list` e `down`, e as três só leem. Ele não abre nenhuma porta, nunca mostra variáveis de ambiente e tem as permissões do usuário que roda o aplicativo. Já as linhas de comando o aplicativo vê, e elas às vezes contêm senhas ou tokens. [Saiba mais](../docs/reference.md#mcp-server).

### Uma nota para o seu projeto

<details>
<summary>O que colocar no <code>AGENTS.md</code> ou no <code>CLAUDE.md</code> para que os agentes se lembrem do witr</summary>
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

O [llms.txt](../llms.txt) lista a documentação do witr em Markdown puro.

<a id="4-using-witr-in-github-actions"></a>

## No GitHub Actions

O [setup-witr](https://github.com/marketplace/actions/setup-witr) instala o witr em runners Linux, macOS e Windows. Quando um teste falha porque algo já ocupa a porta dele, o log então diz o que é:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` impede que o [código de saída](#códigos-de-saída) do próprio witr faça a etapa falhar. O setup-witr tem [mais receitas](https://github.com/pranshuparmar/setup-witr#recipes), como listar o que um job deixou rodando em um runner auto-hospedado.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Referência rápida

### Opções

```text
witr <name>                  a correspondência mais próxima; com -x, --exact, só o nome inteiro
  -o, --port <number>        quem usa esta porta
  -p, --pid <number>         este processo
  -f, --file <path>          quem está segurando este arquivo
  -c, --container <name>     este contêiner
      --short, --tree, --verbose, --warnings, --env, --json     quanto é mostrado
  -i, --interactive          abre o painel

witr all                     todos os processos, ou os que atendem a todos os filtros que você indicar:
                             um nome, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              agrupados pelo que os iniciou; com --tree, em uma só árvore
      --short, --tree, --verbose, --env, --json     quanto é mostrado

witr down                    o que terminou mal e continua fora do ar
witr down <name>             tudo com esse nome que não está rodando
      --since 1d             só o que terminou nesse período
      --short, --verbose, --json     quanto é mostrado

witr skill, witr mcp         para agentes de IA
witr completion <shell>      para bash, zsh, fish e powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Os alvos podem ser repetidos e combinados. Todos, menos `--file`, também aceitam uma lista: `--port 80,443`.
- As cores são só para terminais. `--no-color` ou `NO_COLOR` as desativa, e `--force-color` as mantém em um pipe, para `less -R` ou [fzf](../docs/reference.md#fzf-and-skim).
- Um processo com o nome de um dos comandos do witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`) precisa de `--` antes: `witr -- down`.

Todas as opções estão na [referência da CLI](../docs/cli/witr.md) e em `man witr`.

<a id="81-exit-codes"></a>

### Códigos de saída

| Código | Significado |
|:----:|---------|
| 0 | Encontrado, e nada parece errado |
| 1 | Encontrado, com avisos |
| 2 | Não encontrado, ou não está rodando, mesmo quando o witr sabe dizer como terminou. Se for possível que só esteja oculto para você, a mensagem diz isso |
| 3 | Está lá, ou pode estar, mas o sistema ou um runtime de contêiner não deixa você ver, como uma porta ocupada pelo processo de outro usuário: tente de novo com `sudo` |
| 4 | Entrada inválida, ou vários programas correspondem igualmente bem |
| 5 | Algo falhou, ou um runtime de contêiner, um disco de rede ou o `lsof` do macOS não respondeu a tempo |
| 6 | Encontrado, mas não é possível rastrear o que o iniciou |

Com vários alvos, vale o resultado mais grave; o 6 fica acima do 1 e abaixo dos demais. `witr all` sai com 0 sempre que roda, a não ser que os alvos que recebeu não correspondam a nada (2, ou 3 quando eles podem estar ocultos). `witr down` sai com 1 quando algo terminou mal e continua fora do ar, com 0 quando não há nada assim, e com 2 quando recebeu um nome a que nada corresponde.

<a id="82-standard-output-sections"></a>

### Avisos e notas

Os **avisos** são sinais de que algo está errado. Eles fazem o código de saída ser 1, ou 6 quando não é possível rastrear o que iniciou o processo:

- um processo zumbi ou parado
- mais de 5 reinicializações automáticas
- nenhum gerenciador de serviços ou supervisor por trás do processo
- o processo que o iniciou já terminou
- um programa que foi excluído depois de iniciado, ou que roda a partir de uma pasta temporária
- `LD_PRELOAD` ou `DYLD_*` definidas, o que pode injetar uma biblioteca

As **notas** são fatos que vale a pena saber, mas normais: rodar como root, escutar em todas as interfaces, um contêiner sem healthcheck, mais de 90 dias rodando e [mais algumas](../docs/reference.md#warnings-and-notes).

[Como ler o relatório](../docs/reference.md#reading-the-report) explica cada linha.

<a id="83-json-output"></a>

### JSON

`--json` funciona com todas as visualizações. Este é o `witr --port 5000 --json`, só com os campos que respondem à maioria das perguntas:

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

`Source` é o que gerencia o processo, e `Ancestry` é a cadeia que o iniciou, do primeiro processo até este.

Uma busca sem uma resposta única também devolve JSON: `{Target, Error}`, com `Matches` quando há vários para escolher, `Suggestions`, com o que você talvez quisesse dizer, e `NotRunning`, que diz como terminou. Cada entrada deste último tem um `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` ou `ended`), uma `Chain` com o que levou a esse fim e o seu `LastOutput`. [Todos os formatos](../docs/reference.md#json-shapes) estão descritos com seus campos.

A saída é um contrato:

- **Os nomes, os tipos e os significados dos campos não mudam.** Novas versões só adicionam campos, então ignore os que você não conhece. Qualquer outra mudança seria destacada nas notas da versão.
- **A redação pode mudar.** Baseie-se nos campos e nos códigos de saída, não no texto de erros, notas, avisos ou descrições.
- **Cada documento informa o seu esquema.** `$schema`, o primeiro campo, é o endereço de um [JSON Schema](https://json-schema.org) que diz o que cada campo significa.
- **Ausente não é zero.** Um número que o witr não conseguiu ler é omitido; um 0 é um 0 de verdade, com uma [exceção](../docs/reference.md#json-shapes). Uma lista sem nada é `[]` ou é omitida, nunca `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Plataformas

**Linux** em x86_64, arm64, loong64, x86 de 32 bits e ARM de 32 bits (ARMv6 e posteriores). **macOS, Windows e FreeBSD** em x86_64 e arm64.

Todos os tipos de busca funcionam nos quatro sistemas, assim como a cadeia, os gerenciadores de serviços e de processos, os contêineres, os logins SSH, os sockets, o Git, os avisos, o JSON e o painel. O resto depende do que cada sistema oferece:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Por que algo não está rodando, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: sem a última saída. FreeBSD: um serviço que termina sozinho, ou que o root para sem `sudo`, não deixa registro |
| Como terminou a execução anterior | ✅ | ✅ | ✅ | ◐ | FreeBSD: só contêineres |
| Tarefas do cron | ✅ | ✅ | – | ✅ | Windows: as tarefas do Agendador de Tarefas não são reconhecidas como tais |
| Agendamentos | ✅ | ✅ | – | – | Timers do systemd, intervalos e calendários do launchd |
| Configuração de reinicialização | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, ações de recuperação. A dos contêineres, em todos os sistemas |
| Contagem de reinicializações | ✅ | ◐ | ◐ | ◐ | Linux: serviços e contêineres. Os demais: contêineres |
| Local dos logs | ✅ | ✅ | ◐ | ✅ | Windows: o Visualizador de Eventos, não os arquivos em que um processo grava |
| Variáveis de ambiente | ✅ | ◐ | ◐ | ✅ | O macOS e o Windows mantêm privadas as dos programas protegidos |
| Bloqueios de arquivo | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 e posteriores |
| Arquivos abertos (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: a contagem e os dez primeiros. Os demais: a contagem |
| De quem era o login que o iniciou, como com `sudo` | ✅ | – | – | ✅ | |
| Qual chave foi usada em um login SSH | ✅ | ◐ | – | ✅ | Com `sudo`; no macOS, também com `--verbose` |
| Sessão do tmux ou do screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capabilities elevadas | ✅ | – | – | – | |
| Pausar, mudar a prioridade (renice) e enviar sinais | ✅ | ✅ | ◐ | ✅ | Windows: não há hang up nem interrupt, e Terminate faz o mesmo que Kill |

✅ sim &nbsp; ◐ em parte &nbsp; – não

Contêineres: Docker, Podman, nerdctl e Kubernetes em todos os sistemas; Colima no Linux e no macOS; Incus, LXC e LXD no Linux; jails no FreeBSD; `container` da Apple no macOS.

<a id="92-permissions-note"></a>

### Permissões

O witr funciona sem root, mas o sistema pode esconder dele os processos de outros usuários. Quando isso afeta a resposta, o witr diz isso, e `sudo` (ou um terminal aberto como Administrador) geralmente mostra o resto.

- **`sudo: witr: command not found`:** o sudo não procura na pasta em que o witr está. Em vez disso, use `sudo "$(command -v witr)"`.
- **Dentro de um contêiner,** pode ser que nem o root veja os processos de outros usuários. Inicie o contêiner com `--cap-add SYS_PTRACE`.
- **Para saber por que algo não está rodando no Linux,** é preciso usar `sudo`, ou fazer parte do grupo `adm` ou `systemd-journal`, para ler o journal do sistema.

O que cada sistema esconde está em [O que o witr consegue ver](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Agora você sabe por que isso está rodando. E por que aquilo não está.**

O witr errou, ou não soube responder? [Abra uma issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Perguntas e ideias são bem-vindas nas [Discussions](https://github.com/pranshuparmar/witr/discussions), e código, nos [pull requests](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Segurança](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/?lang=pt-BR) &nbsp;·&nbsp; [Máquina Linux real](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
