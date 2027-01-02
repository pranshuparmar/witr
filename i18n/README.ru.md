<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · **Русский** · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Это перевод [README на английском языке](../README.md) — эталонной версии, которая может быть новее.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Почему это запущено? И почему не запущено другое?

Спросите про порт, процесс, контейнер или файл.<br>
witr расскажет, что его запустило, что им управляет и где его логи.<br>
[`witr all`](#вся-машина-сразу) делает то же самое сразу для всего, что запущено.<br>
А если что-то *не* запущено, [`witr down`](#если-это-не-запущено) расскажет, как оно завершилось и что ему мешает.

[![Последний релиз](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Платформы](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#платформы)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr на Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-репозиторий месяца на Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN месяца на Hacker News, декабрь 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr — Почему это запущено? Отслеживание процессов, портов, контейнеров и файлов. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Установка](#установка) &nbsp;·&nbsp; [Что можно спросить](#спросите-witr) &nbsp;·&nbsp; [Панель](#интерактивная-панель) &nbsp;·&nbsp; [ИИ-агенты](#для-ии-агентов) &nbsp;·&nbsp; [GitHub Actions](#в-github-actions) &nbsp;·&nbsp; [Справочник](#справочник)

<a href="https://pranshuparmar.github.io/witr/?lang=ru"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 показывает процесс node (pid 14233), запущенный 2 дня назад цепочкой systemd, PM2, node. Его источник — pm2, который systemd запускает как pm2-pranshu.service. В отчёте также указаны логи, рабочий каталог, Git-репозиторий и соединения процесса.">
</picture></a>

**Попробуйте в браузере:** [пошаговое обучение](https://pranshuparmar.github.io/witr/?lang=ru) или [настоящая машина с Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Один вопрос вместо пяти

Порт 5000 занят, и нужно узнать, чем именно. Обычно всё происходит так:

```bash
sudo lsof -i :5000         # node, PID 14233. Какой именно node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Кто его запустил?
docker ps                  # не контейнер
systemctl status node      # и не служба с таким именем
sudo kill 14233            # а через мгновение он снова работает, уже с новым PID
```

`witr --port 5000` отвечает на всё это сразу, как на картинке выше: процесс запустил PM2, а сам PM2 работает под управлением systemd как `pm2-pranshu.service`. Значит, остановит его `pm2 stop`, а не `kill`. На Linux, macOS, Windows и FreeBSD команда одна и та же.

<details>
<summary>Отчёт с картинки в виде текста</summary>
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

witr знает systemd, launchd, службы Windows и rc.d; Docker, Podman, Kubernetes и другие контейнеры; cron; менеджеры процессов, такие как PM2 и supervisord; входы по SSH, tmux и обычные оболочки.

- **Он только читает.** Ничего не останавливается и не меняется, пока вы сами не попросите об этом в [панели](#интерактивная-панель).
- **Он ничего никуда не отправляет.** Ни телеметрии, ни собственных записей: каждый ответ берётся из того, что система уже знает.
- **Это один файл.** Статический бинарный файл без зависимостей, который работает и без root.
- **Он ничего не выдумывает.** Если звено цепочки пропало, он так и говорит.

Интересно, как он появился? [Прочитайте историю](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Установка

**Linux, macOS и FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

Во FreeBSD сначала выполните `pkg install bash curl`. Или установите сам witr командой `pkg install witr`.

**Windows**, в PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, на macOS и Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian и Ubuntu**, из собственного apt-репозитория witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Подробнее об apt-репозитории</b>: в Dockerfile, поддерживаемые версии, обновления</summary>
<br>

В Dockerfile выполняйте команды выше без `sudo`, после `apt-get install -y curl ca-certificates`, а последней — `apt-get install -y witr`.

Репозиторий подходит для Debian 11, Ubuntu 20.04 и новее, а также для родственных дистрибутивов, на всех процессорах, для которых собирается witr. Дальше witr обновляется командой `sudo apt upgrade`.

В Debian testing и Ubuntu 26.04 есть и собственный пакет witr (`sudo apt install witr`), обычно более старой версии.
</details>

<details>
<summary><b>Все менеджеры пакетов</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise и другие</summary>
<br>

| | Команда | Версия |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · любой Linux | [скачать файл](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · любая система | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [оверлей gentoo-zh](https://github.com/gentoo-zh/overlay) | [три команды](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, затем `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Большинство этих пакетов поддерживают добровольцы, поэтому некоторые отстают на релиз-другой. Какая версия witr в каком дистрибутиве, показывает [Repology](https://repology.org/project/witr/versions).
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Запуск без установки</b>: через Nix, Pixi или pkgx либо одним скачанным файлом</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Если ничего из этого у вас нет, [скачайте саму программу](../docs/install.md#without-installing) — это один файл — и запустите её прямо оттуда, где она лежит. Закончив, удалите файл: больше witr ничего после себя не оставляет.
</details>

<a id="with-an-ai-coding-agent"></a>

**С ИИ-агентом для программирования** (Claude Code, Codex, Cursor и другие): вставьте эту фразу, и он установит witr и научится им пользоваться.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Установка вручную по шагам, проверка подписи скачанного файла, автодополнение для оболочек и удаление witr описаны в документе [Установка witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Спросите witr

| Вопрос | Команда |
|------------|----------|
| Что занимает порт 8080? | `witr --port 8080` |
| Почему запущен nginx? | `witr nginx` |
| Что это за процесс 14233? | `witr --pid 14233` |
| Какой процесс держит этот файл, лог или блокировку? | `witr --file /var/lib/dpkg/lock` |
| Что это за контейнер и где его файл Compose? | `witr --container api` |
| Почему остановилась моя служба? | `witr certbot` |
| Один `certbot` работает, а что с тем, который завершился с ошибкой? | `witr down certbot` |
| Что упало, пока меня не было? | `witr down` |
| Что слушает порты на этой машине? | `witr all --listening --summary --tree` |
| Что люди запустили по SSH? | `witr all --source ssh` |
| Что пользователь `deploy` запустил за последний час? | `witr all --since 1h --user deploy` |
| Происхождение каких процессов нельзя проследить? | `witr all --source unknown` |
| Можно просто осмотреться? | `witr` |

Можно спросить о нескольких целях сразу, в любом сочетании: `witr nginx --port 5432 --pid 8123`. Затем выберите, насколько подробный ответ вам нужен:

| Добавьте | Получите |
|-----|---------|
| `--short` | Только цепочку, одной строкой: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | Цепочку в виде дерева вместе с процессами, которые запустил этот процесс |
| `--verbose` | Отчёт, а также CPU, память, ввод-вывод, потоки, открытые файлы, блокировки и дочерние процессы |
| `--warnings` | Только предупреждения и примечания |
| `--env` | Переменные окружения процесса; в них могут быть пароли или токены |
| `--json` | Отчёт в формате JSON, для [скриптов](#json) и ИИ-агентов. Память и ввод-вывод добавляются с `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Если это не запущено

Иногда на вопрос «почему это запущено?» приходится ответить: «это не запущено». Тогда witr выясняет, как оно завершилось:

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

Ниже идёт последний вывод самой программы. [Код завершения](#коды-завершения) — 2, как и для всего, что не запущено.

Если что-то другое с таким именем всё же работает, вы получите отчёт о нём и строку о том, что завершилось с ошибкой. `witr down certbot` рассматривает только то, что не запущено, и подробно объясняет до десяти совпадений, а с `--verbose` — все.

`witr down` без имени показывает всё, что с запуска системы завершилось с ошибкой, упало или было убито и до сих пор не вернулось:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

Для этого witr не ведёт никаких записей. Он читает то, что уже есть в системе: данные менеджера служб и его логи, сообщения ядра, отчёты о сбоях и данные сред выполнения контейнеров. Если никто из них не знает ответа, [не знает его и witr](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Вся машина сразу

`witr all` объясняет все процессы или те, что подходят под имя или фильтр. Вот всё, что слушает порты на небольшом веб-сервере, и то, что это запустило:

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

Здесь стоит обратить внимание на две вещи: API Docker слушает все сетевые интерфейсы (`:2375`), а чья-то SSH-сессия до сих пор раздаёт папку на порту 8000. Для этого и нужен этот вид. В формате JSON то же самое даёт `witr all --listening --summary --json`, с портами (`Ports`) каждого источника. Чтобы сохранить снимок и позже сравнить с ним, запишите в файл вывод `witr all --json`.

### Если witr не уверен

**Такое имя есть у нескольких программ.** witr показывает, что запустило каждую из них, и даёт выбрать:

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

Сервер и запущенные им рабочие процессы считаются за одно целое: вы увидите сервер и PID его рабочих процессов.

**Ничего с таким именем нет.** Вы увидите команду, которую, возможно, имели в виду:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**То, что запустило процесс, уже завершилось.** В цепочке стоит `? (original parent exited)`, а witr ищет, что осталось: сессию входа, службу и то, что переменные окружения самого процесса говорят о месте запуска (скажем, это был npm-скрипт, ИИ-агент или задание CI).

Как сопоставляются имена и каковы остальные правила, рассказано в [подробном описании witr](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## Интерактивная панель

Её открывает `witr` без аргументов. Добавьте `-i`, чтобы сразу открыть её на нужном объекте: `witr -i nginx` или `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Панель: вкладки с процессами, портами, контейнерами, блокировками и тем, что должно работать, но не работает; список процессов с загрузкой CPU и объёмом памяти, а рядом — источник, предки и команда выбранного процесса.">
</picture></p>

- **Пять вкладок:** процессы, порты, контейнеры, блокировки файлов (не на Windows) и то, что должно работать, но не работает. Они обновляются сами.
- **Enter** открывает полный отчёт. **/** — поиск, **Tab** переходит между частями экрана, а **?** показывает все клавиши текущего экрана. Мышь тоже работает.
- **a** останавливает, приостанавливает или возобновляет процесс либо меняет его приоритет — после подтверждения, в котором процесс назван. Ни с собой, ни с оболочкой, в которой он запущен, witr ничего не сделает.

Клавиши и поведение каждой вкладки описаны в разделе [Интерактивный режим](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Для ИИ-агентов

ИИ-агенты для программирования целыми днями натыкаются на занятые порты и забытые dev-серверы и собирают ответ по кусочкам из `lsof`, `ps` и `docker ps`. witr отвечает за один вызов — в формате JSON, в котором [описано каждое поле](#json), и с кодом завершения, который говорит, что произошло.

Если witr ещё не установлен, хватит [одной фразы](#with-an-ai-coding-agent): агент сам установит его и прочитает руководство. Если уже установлен, выберите, что вам подходит.

<a id="official-agent-skill"></a>

### Навык (skill)

Он объясняет агенту, какая команда подходит, как читать ответ и что нужно спросить разрешения, прежде чем что-либо останавливать:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, затем `/plugin install witr@witr`
- Другие агенты: скопируйте [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) в папку навыков агента
- Где угодно: `witr skill` выводит руководство для установленной у вас версии witr, без сети. Чтобы сохранить его: `witr skill > SKILL.md`, а в Windows PowerShell 5.1 — `cmd /c "witr skill > SKILL.md"`

### MCP-сервер

Для приложений, которые поддерживают [Model Context Protocol](https://modelcontextprotocol.io). Спрашивайте обычными словами: «что занимает порт 3000?», «почему nginx остановился на web1?» Команда для Claude Code:

```bash
claude mcp add witr -- witr mcp
```

В большинстве других приложений сервер добавляется в настройках. Вторая запись обращается к другой машине через вход по SSH, которым вы уже пользуетесь (по ключу, так как ввести пароль приложение не может):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Сервер даёт три инструмента: `explain`, `list` и `down`, и все они только читают. Он не открывает портов, никогда не показывает переменные окружения и имеет права того пользователя, который запустил приложение. Само приложение видит командные строки, а в них иногда бывают пароли или токены. [Подробнее](../docs/reference.md#mcp-server).

### Заметка для вашего проекта

<details>
<summary>Что добавить в <code>AGENTS.md</code> или <code>CLAUDE.md</code>, чтобы агенты вспоминали о witr</summary>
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

В [llms.txt](../llms.txt) перечислена документация witr в виде обычного Markdown.

<a id="4-using-witr-in-github-actions"></a>

## В GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) устанавливает witr на раннеры Linux, macOS и Windows. Если тест падает из-за того, что его порт уже занят, в логе будет видно, чем именно:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не даёт [коду завершения](#коды-завершения) самого witr провалить шаг. У setup-witr есть [и другие рецепты](https://github.com/pranshuparmar/setup-witr#recipes): например, как показать, что задание оставило запущенным на self-hosted раннере.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Справочник

### Параметры

```text
witr <name>                  самое близкое совпадение; с -x, --exact — только имя целиком
  -o, --port <number>        кто использует этот порт
  -p, --pid <number>         этот процесс
  -f, --file <path>          кто держит этот файл
  -c, --container <name>     этот контейнер
      --short, --tree, --verbose, --warnings, --env, --json     насколько подробный ответ
  -i, --interactive          открыть панель

witr all                     все процессы или те, что проходят все заданные фильтры:
                             имя, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              сгруппированы по тому, что их запустило; с --tree — одним деревом
      --short, --tree, --verbose, --env, --json     насколько подробный ответ

witr down                    что завершилось со сбоем и до сих пор не работает
witr down <name>             всё с этим именем, что не запущено
      --since 1d             только то, что завершилось за это время
      --short, --verbose, --json     насколько подробный ответ

witr skill, witr mcp         для ИИ-агентов
witr completion <shell>      для bash, zsh, fish и powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Цели можно повторять и сочетать. Все, кроме `--file`, принимают и список: `--port 80,443`.
- Цвет бывает только в терминале. `--no-color` или `NO_COLOR` отключает его, а `--force-color` сохраняет в конвейере, для `less -R` или [fzf](../docs/reference.md#fzf-and-skim).
- Если процесс называется так же, как одна из команд witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`), поставьте перед именем `--`: `witr -- down`.

Все параметры — в [справочнике по командной строке](../docs/cli/witr.md) и в `man witr`.

<a id="81-exit-codes"></a>

### Коды завершения

| Код | Значение |
|:----:|---------|
| 0 | Найдено, признаков проблем нет |
| 1 | Найдено, есть предупреждения |
| 2 | Не найдено или не запущено, даже если witr может сказать, как оно завершилось. Если оно может быть просто скрыто от вас, об этом сказано в сообщении |
| 3 | Оно есть или может быть, но система или среда выполнения контейнеров не даёт вам его увидеть, например порт, занятый процессом другого пользователя: попробуйте ещё раз с `sudo` |
| 4 | Неверный ввод, или одинаково хорошо подходят несколько программ |
| 5 | Произошёл сбой, или среда выполнения контейнеров, сетевой диск либо `lsof` в macOS не ответили вовремя |
| 6 | Найдено, но проследить, что его запустило, нельзя |

При нескольких целях учитывается самый серьёзный код; 6 серьёзнее, чем 1, но уступает кодам от 2 до 5. `witr all` завершается с кодом 0, если отработал, кроме случаев, когда заданным целям ничего не соответствует (тогда 2, а если они могут быть скрыты — 3). `witr down` завершается с кодом 1, если что-то завершилось со сбоем и до сих пор не работает, 0 — если такого нет, и 2 — если ничего с заданным именем нет.

<a id="82-standard-output-sections"></a>

### Предупреждения и примечания

**Предупреждения** — это признаки того, что что-то не так. С ними код завершения равен 1 или 6, если проследить, что запустило процесс, нельзя:

- зомби или остановленный процесс
- более 5 автоматических перезапусков
- за процессом не стоит ни менеджер служб, ни супервизор
- процесс, который его запустил, уже завершился
- программа удалена после запуска или работает из временного каталога
- задана `LD_PRELOAD` или `DYLD_*`, через которую можно внедрить библиотеку

**Примечания** полезно знать, но это обычные вещи: процесс работает от root, слушает все интерфейсы, у контейнера нет healthcheck, время работы больше 90 дней [и ещё несколько](../docs/reference.md#warnings-and-notes).

В разделе [Как читать отчёт](../docs/reference.md#reading-the-report) разобрана каждая строка.

<a id="83-json-output"></a>

### JSON

`--json` работает с любым видом. Вот `witr --port 5000 --json`, только с теми полями, которые отвечают на большинство вопросов:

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

`Source` — это то, что управляет процессом, а `Ancestry` — цепочка, которая его запустила, от первого процесса до этого.

Поиск без однозначного ответа — тоже JSON: `{Target, Error}`, а также `Matches`, если есть из чего выбирать, `Suggestions` — что вы могли иметь в виду, и `NotRunning` — как оно завершилось. В каждой записи этого поля есть `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` или `ended`), `Chain` — цепочка того, что к этому привело, и `LastOutput` — последний вывод. [Все форматы](../docs/reference.md#json-shapes) перечислены вместе с их полями.

Этот вывод — контракт:

- **Имена, типы и смысл полей не меняются.** Релизы только добавляют поля, поэтому незнакомые игнорируйте. О любом другом изменении было бы прямо сказано в примечаниях к релизу.
- **Формулировки могут меняться.** Ориентируйтесь на поля и коды завершения, а не на текст ошибок, примечаний, предупреждений или описаний.
- **Каждый документ называет свою схему.** Первое поле, `$schema`, — это адрес [JSON Schema](https://json-schema.org), где сказано, что означает каждое поле.
- **Отсутствие — это не ноль.** Число, которое witr не смог прочитать, не выводится; 0 — это настоящий 0, за одним [исключением](../docs/reference.md#json-shapes). Пустой список — это `[]`, или его нет вовсе, но никогда не `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Платформы

**Linux** на x86_64, arm64, loong64, 32-битных x86 и 32-битных ARM (ARMv6 и новее). **macOS, Windows и FreeBSD** на x86_64 и arm64.

Все виды поиска работают на всех четырёх системах, как и цепочка, менеджеры служб и процессов, контейнеры, входы по SSH, сокеты, Git, предупреждения, JSON и панель. Остальное зависит от того, что предоставляет система:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Почему что-то не запущено, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: без последнего вывода. FreeBSD: если служба завершилась сама или её остановил root без `sudo`, записей об этом нет |
| Как завершился предыдущий запуск | ✅ | ✅ | ✅ | ◐ | FreeBSD: только контейнеры |
| Задания cron | ✅ | ✅ | – | ✅ | Windows: задания Планировщика заданий не распознаются как таковые |
| Расписания | ✅ | ✅ | – | – | Таймеры systemd, интервалы и календарь launchd |
| Настройка перезапуска | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, действия восстановления. У контейнеров — везде |
| Число перезапусков | ✅ | ◐ | ◐ | ◐ | Linux: службы и контейнеры. Остальные: контейнеры |
| Расположение логов | ✅ | ✅ | ◐ | ✅ | Windows: «Просмотр событий» (Event Viewer), а не файлы, в которые пишет процесс |
| Переменные окружения | ✅ | ◐ | ◐ | ✅ | macOS и Windows скрывают переменные защищённых программ |
| Блокировки файлов | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 и новее |
| Открытые файлы (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: количество и первые десять. Windows и FreeBSD: только количество |
| Чей вход в систему стоит за процессом, например при `sudo` | ✅ | – | – | ✅ | |
| Какой ключ использовался при входе по SSH | ✅ | ◐ | – | ✅ | С `sudo`; в macOS ещё и с `--verbose` |
| Сессия tmux или screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, повышенные привилегии (capabilities) | ✅ | – | – | – | |
| Приостановка, смена приоритета и сигналы | ✅ | ✅ | ◐ | ✅ | Windows: нет hang up и interrupt, а Terminate — то же самое, что Kill |

✅ да &nbsp; ◐ частично &nbsp; – нет

Контейнеры: Docker, Podman, nerdctl и Kubernetes везде; Colima на Linux и macOS; Incus, LXC и LXD на Linux; jails на FreeBSD; `container` от Apple на macOS.

<a id="92-permissions-note"></a>

### Права доступа

witr работает и без root, но система может скрывать от него процессы других пользователей. Если это влияет на ответ, witr об этом говорит, а `sudo` (или терминал, запущенный от имени администратора) обычно показывает остальное.

- **`sudo: witr: command not found`:** sudo не ищет в папке, где лежит witr. Вместо этого используйте `sudo "$(command -v witr)"`.
- **Внутри контейнера** даже root может не видеть процессы других пользователей. Запустите контейнер с `--cap-add SYS_PTRACE`.
- **Чтобы узнать, почему что-то не запущено на Linux,** нужен доступ к системному журналу: через `sudo` либо через членство в группе `adm` или `systemd-journal`.

Что скрывает каждая система, описано в разделе [Что видит witr](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Теперь вы знаете, почему это запущено. И почему не запущено другое.**

witr ошибся или не смог ответить? [Создайте issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Вопросы и идеи приветствуются в [Discussions](https://github.com/pranshuparmar/witr/discussions), а код — через [pull request](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Безопасность](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Песочница](https://pranshuparmar.github.io/witr/?lang=ru) &nbsp;·&nbsp; [Настоящая машина с Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
