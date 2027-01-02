<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · **Українська** · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Це переклад [англомовного README](../README.md), який є еталонним і може бути новішим.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Чому це запущено? І чому не запущено інше?

Запитайте про порт, процес, контейнер чи файл.<br>
witr розповість, що його запустило, що ним керує і де його журнали.<br>
[`witr all`](#уся-машина-одразу) робить те саме одразу для всього, що запущено.<br>
А коли щось *не* запущено, [`witr down`](#якщо-це-не-запущено) розповість, як воно завершилося і що йому заважає.

[![Останній реліз](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Платформи](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#платформи)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr на Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Go-репозиторій місяця на Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN місяця на Hacker News, грудень 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr — Чому це запущено? Простежте процес, порт, контейнер чи файл. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Встановлення](#встановлення) &nbsp;·&nbsp; [Що можна запитати](#запитайте-witr) &nbsp;·&nbsp; [Панель](#інтерактивна-панель) &nbsp;·&nbsp; [ШІ-агенти](#для-ші-агентів) &nbsp;·&nbsp; [GitHub Actions](#у-github-actions) &nbsp;·&nbsp; [Довідник](#довідник)

<a href="https://pranshuparmar.github.io/witr/?lang=uk"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 показує процес node (pid 14233), запущений 2 дні тому ланцюжком systemd, PM2, node. Його джерело — pm2, який systemd запускає як pm2-pranshu.service. У звіті також указано журнали, робочий каталог, Git-репозиторій і з’єднання процесу.">
</picture></a>

**Спробуйте в браузері:** [покроковий посібник](https://pranshuparmar.github.io/witr/?lang=uk) або [справжня машина з Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Одне запитання замість п’яти

Порт 5000 зайнятий, і треба дізнатися, чим саме. Зазвичай усе відбувається так:

```bash
sudo lsof -i :5000         # node, PID 14233. Який саме node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Хто його запустив?
docker ps                  # не контейнер
systemctl status node      # і не служба з таким іменем
sudo kill 14233            # а за мить він знову працює, уже з новим PID
```

`witr --port 5000` відповідає на все це одразу, як на зображенні вище: процес запустив PM2, а сам PM2 працює під керуванням systemd як `pm2-pranshu.service`. Отже, зупинить його `pm2 stop`, а не `kill`. На Linux, macOS, Windows і FreeBSD команда та сама.

<details>
<summary>Звіт із зображення у вигляді тексту</summary>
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

witr знає systemd, launchd, служби Windows і rc.d; Docker, Podman, Kubernetes та інші контейнери; cron; менеджери процесів, як-от PM2 і supervisord; входи через SSH, tmux і звичайні оболонки.

- **Він лише читає.** Ніщо не зупиняється й не змінюється, поки ви самі не попросите про це в [панелі](#інтерактивна-панель).
- **Він нічого нікуди не надсилає.** Ні телеметрії, ні власних записів: кожна відповідь береться з того, що система вже знає.
- **Це один файл.** Статичний бінарний файл без залежностей, який працює і без root.
- **Він нічого не вигадує.** Якщо ланка ланцюжка зникла, він так і каже.

Цікаво, як він з’явився? [Прочитайте історію](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Встановлення

**Linux, macOS і FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

У FreeBSD спершу виконайте `pkg install bash curl`. Або встановіть сам witr командою `pkg install witr`.

**Windows**, у PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, на macOS і Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian і Ubuntu**, з власного apt-репозиторію witr

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Докладніше про apt-репозиторій</b>: у Dockerfile, підтримувані версії, оновлення</summary>
<br>

У Dockerfile виконуйте команди вище без `sudo`, після `apt-get install -y curl ca-certificates`, а останньою — `apt-get install -y witr`.

Репозиторій підходить для Debian 11, Ubuntu 20.04 і новіших, а також для споріднених дистрибутивів, на всіх процесорах, для яких збирають witr. Надалі witr оновлюється командою `sudo apt upgrade`.

Debian testing та Ubuntu 26.04 мають і власний пакет witr (`sudo apt install witr`), зазвичай старішої версії.
</details>

<details>
<summary><b>Усі менеджери пакетів</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise та інші</summary>
<br>

| | Команда | Версія |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · будь-який Linux | [завантажити файл](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · будь-яка система | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [оверлей gentoo-zh](https://github.com/gentoo-zh/overlay) | [три команди](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, потім `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Більшість цих пакетів підтримують волонтери, тож деякі відстають на реліз чи два. Яка версія witr у якому дистрибутиві, показує [Repology](https://repology.org/project/witr/versions).
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Запуск без встановлення</b>: через Nix, Pixi чи pkgx або одним завантаженим файлом</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Якщо нічого з цього у вас немає, [завантажте саму програму](../docs/install.md#without-installing) — це один файл — і запустіть її просто там, де вона лежить. Коли закінчите, видаліть файл: більше witr нічого після себе не лишає.
</details>

<a id="with-an-ai-coding-agent"></a>

**Із ШІ-агентом для програмування** (Claude Code, Codex, Cursor та інші): вставте цю фразу, і він установить witr та навчиться ним користуватися.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Покрокове встановлення вручну, перевірку підпису завантаженого файлу, автодоповнення для оболонок і видалення witr описано в документі [Встановлення witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Запитайте witr

| Запитання | Команда |
|------------|----------|
| Що займає порт 8080? | `witr --port 8080` |
| Чому запущено nginx? | `witr nginx` |
| Що це за процес 14233? | `witr --pid 14233` |
| Який процес тримає цей файл, журнал чи блокування? | `witr --file /var/lib/dpkg/lock` |
| Що це за контейнер і де його файл Compose? | `witr --container api` |
| Чому зупинилася моя служба? | `witr certbot` |
| Один `certbot` працює, а що з тим, який завершився з помилкою? | `witr down certbot` |
| Що впало, поки мене не було? | `witr down` |
| Що прослуховує порти на цій машині? | `witr all --listening --summary --tree` |
| Що люди запустили через SSH? | `witr all --source ssh` |
| Що користувач `deploy` запустив за останню годину? | `witr all --since 1h --user deploy` |
| Походження яких процесів неможливо простежити? | `witr all --source unknown` |
| Можна просто роззирнутися? | `witr` |

Можна запитати про кілька цілей одразу, у будь-якому поєднанні: `witr nginx --port 5432 --pid 8123`. Потім виберіть, наскільки докладна відповідь вам потрібна:

| Додайте | Отримаєте |
|-----|---------|
| `--short` | Лише ланцюжок, одним рядком: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | Ланцюжок у вигляді дерева разом із процесами, які запустив цей процес |
| `--verbose` | Звіт, а також CPU, пам’ять, введення/виведення, потоки, відкриті файли, блокування й дочірні процеси |
| `--warnings` | Лише попередження та примітки |
| `--env` | Змінні середовища процесу; у них можуть бути паролі чи токени |
| `--json` | Звіт у форматі JSON, для [скриптів](#json) і ШІ-агентів. Пам’ять і ввід-вивід додаються з `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Якщо це не запущено

Іноді на запитання «чому це запущено?» доводиться відповісти: «це не запущено». Тоді witr з’ясовує, як воно завершилося:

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

Нижче йде останній вивід самої програми. [Код завершення](#коди-завершення) — 2, як і для всього, що не запущено.

Якщо щось інше з таким іменем усе ж працює, ви отримаєте звіт про нього і рядок про те, що завершилося з помилкою. `witr down certbot` розглядає лише те, що не запущено, і докладно пояснює до десяти збігів, а з `--verbose` — усі.

`witr down` без імені показує все, що від запуску системи завершилося з помилкою, впало чи було вбите й досі не повернулося:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

Для цього witr не веде жодних записів. Він читає те, що вже є в системі: дані менеджера служб і його журнали, повідомлення ядра, звіти про збої та дані середовищ виконання контейнерів. Якщо ніхто з них не знає відповіді, [не знає її і witr](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Уся машина одразу

`witr all` пояснює всі процеси або ті, що відповідають імені чи фільтру. Ось усе, що прослуховує порти на невеликому вебсервері, і те, що це запустило:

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

Тут варто звернути увагу на дві речі: API Docker прослуховує всі мережеві інтерфейси (`:2375`), а чийсь SSH-сеанс досі роздає теку на порту 8000. Для цього й потрібен цей вигляд. У форматі JSON те саме дає `witr all --listening --summary --json`, з портами (`Ports`) кожного джерела. Щоб зберегти знімок і згодом порівняти з ним, запишіть у файл вивід `witr all --json`.

### Якщо witr не впевнений

**Таке ім’я мають кілька програм.** witr показує, що запустило кожну з них, і дає вибрати:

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

Сервер і запущені ним робочі процеси вважаються одним цілим: ви побачите сервер і PID його робочих процесів.

**Нічого з таким іменем немає.** Ви побачите команду, яку, можливо, мали на увазі:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Те, що запустило процес, уже завершилося.** У ланцюжку стоїть `? (original parent exited)`, а witr шукає, що лишилося: сеанс входу, службу й те, що змінні середовища самого процесу кажуть про місце запуску (скажімо, це був npm-скрипт, ШІ-агент чи завдання CI).

Як зіставляються імена і які ще є правила, розповідає [докладний опис witr](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## Інтерактивна панель

Її відкриває `witr` без аргументів. Додайте `-i`, щоб одразу відкрити її на потрібному об’єкті: `witr -i nginx` або `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Панель: вкладки з процесами, портами, контейнерами, блокуваннями й тим, що мало б працювати, але не працює; список процесів із використанням CPU і пам’яті, а поруч — джерело, предки й команда вибраного процесу.">
</picture></p>

- **П’ять вкладок:** процеси, порти, контейнери, блокування файлів (не на Windows) і те, що мало б працювати, але не працює. Вони оновлюються самі.
- **Enter** відкриває повний звіт. **/** — пошук, **Tab** переходить між частинами екрана, а **?** показує всі клавіші поточного екрана. Миша теж працює.
- **a** зупиняє, призупиняє чи відновлює процес або змінює його пріоритет — після підтвердження, у якому процес названо. Ні з собою, ні з оболонкою, у якій він працює, witr нічого не зробить.

Клавіші та поведінку кожної вкладки описано в розділі [Інтерактивний режим](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Для ШІ-агентів

ШІ-агенти для програмування цілими днями натрапляють на зайняті порти й забуті dev-сервери та збирають відповідь по крихтах із `lsof`, `ps` і `docker ps`. witr відповідає за один виклик — у форматі JSON, у якому [описано кожне поле](#json), і з кодом завершення, який каже, що сталося.

Якщо witr ще не встановлено, досить [однієї фрази](#with-an-ai-coding-agent): агент сам установить його і прочитає інструкцію. Якщо вже встановлено, виберіть, що вам підходить.

<a id="official-agent-skill"></a>

### Навичка (skill)

Вона пояснює агентові, яка команда підходить, як читати відповідь і що треба спитати дозволу, перш ніж щось зупиняти:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, потім `/plugin install witr@witr`
- Інші агенти: скопіюйте [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) у теку навичок агента
- Будь-де: `witr skill` виводить інструкцію для встановленої у вас версії witr, без мережі. Щоб зберегти її: `witr skill > SKILL.md`, а у Windows PowerShell 5.1 — `cmd /c "witr skill > SKILL.md"`

### MCP-сервер

Для застосунків, які підтримують [Model Context Protocol](https://modelcontextprotocol.io). Запитуйте звичайними словами: «що займає порт 3000?», «чому nginx зупинився на web1?» Команда для Claude Code:

```bash
claude mcp add witr -- witr mcp
```

У більшості інших застосунків сервер додають у налаштуваннях. Другий запис звертається до іншої машини через SSH-вхід, яким ви вже користуєтеся (за ключем, бо ввести пароль застосунок не може):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Сервер надає три інструменти: `explain`, `list` і `down`, і всі вони лише читають. Він не відкриває портів, ніколи не показує змінних середовища і має права того користувача, який запустив застосунок. Сам застосунок бачить командні рядки, а в них інколи трапляються паролі чи токени. [Докладніше](../docs/reference.md#mcp-server).

### Нотатка для вашого проєкту

<details>
<summary>Що додати до <code>AGENTS.md</code> або <code>CLAUDE.md</code>, щоб агенти згадували про witr</summary>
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

У [llms.txt](../llms.txt) перелічено документацію witr у вигляді звичайного Markdown.

<a id="4-using-witr-in-github-actions"></a>

## У GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) встановлює witr на ранери Linux, macOS і Windows. Коли тест падає через те, що його порт уже зайнятий, у журналі буде видно, чим саме:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` не дає власному [коду завершення](#коди-завершення) witr позначити крок як невдалий. У setup-witr є [й інші рецепти](https://github.com/pranshuparmar/setup-witr#recipes): наприклад, як показати, що лишилося працювати після завдання на власному (self-hosted) ранері.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Довідник

### Параметри

```text
witr <name>                  найближчий збіг; з -x, --exact — лише повне ім’я
  -o, --port <number>        хто використовує цей порт
  -p, --pid <number>         цей процес
  -f, --file <path>          хто тримає цей файл
  -c, --container <name>     цей контейнер
      --short, --tree, --verbose, --warnings, --env, --json     наскільки докладна відповідь
  -i, --interactive          відкрити панель

witr all                     усі процеси або ті, що проходять усі задані фільтри:
                             ім’я, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              згруповані за тим, що їх запустило; з --tree — одним деревом
      --short, --tree, --verbose, --env, --json     наскільки докладна відповідь

witr down                    що завершилося зі збоєм і досі не працює
witr down <name>             усе з цим іменем, що не запущено
      --since 1d             лише те, що завершилося за цей час
      --short, --verbose, --json     наскільки докладна відповідь

witr skill, witr mcp         для ШІ-агентів
witr completion <shell>      для bash, zsh, fish і powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Цілі можна повторювати й поєднувати. Усі, крім `--file`, приймають і список: `--port 80,443`.
- Кольори бувають лише в терміналі. `--no-color` або `NO_COLOR` вимикає їх, а `--force-color` зберігає в конвеєрі, для `less -R` або [fzf](../docs/reference.md#fzf-and-skim).
- Якщо процес називається так само, як одна з команд witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`), поставте перед іменем `--`: `witr -- down`.

Усі параметри — у [довіднику командного рядка](../docs/cli/witr.md) і в `man witr`.

<a id="81-exit-codes"></a>

### Коди завершення

| Код | Значення |
|:----:|---------|
| 0 | Знайдено, ознак проблем немає |
| 1 | Знайдено, є попередження |
| 2 | Не знайдено або не запущено, навіть якщо witr може сказати, як воно завершилося. Якщо воно може бути просто приховане від вас, про це сказано в повідомленні |
| 3 | Воно є або може бути, але система або середовище виконання контейнерів не дає вам його побачити, наприклад порт, зайнятий процесом іншого користувача: спробуйте ще раз із `sudo` |
| 4 | Некоректні вхідні дані, або однаково добре підходять кілька програм |
| 5 | Стався збій, або середовище виконання контейнерів, мережевий диск чи `lsof` у macOS не відповіли вчасно |
| 6 | Знайдено, але простежити, що його запустило, неможливо |

Якщо цілей кілька, враховується найсерйозніший код; 6 серйозніший за 1, але поступається кодам від 2 до 5. `witr all` завершується з кодом 0, якщо відпрацював, крім випадків, коли заданим цілям нічого не відповідає (тоді 2, а якщо вони можуть бути приховані — 3). `witr down` завершується з кодом 1, якщо щось завершилося зі збоєм і досі не працює, 0 — якщо такого немає, і 2 — якщо нічого із заданим іменем немає.

<a id="82-standard-output-sections"></a>

### Попередження та примітки

**Попередження** — це ознаки того, що щось не так. З ними код завершення дорівнює 1 або 6, якщо простежити, що запустило процес, неможливо:

- зомбі або зупинений процес
- понад 5 автоматичних перезапусків
- за процесом не стоїть ні менеджер служб, ні супервізор
- процес, який його запустив, уже завершився
- програму видалено після запуску, або вона працює з тимчасового каталогу
- задано `LD_PRELOAD` або `DYLD_*`, через яку можна впровадити бібліотеку

**Примітки** варто знати, але це звичайні речі: процес працює від імені root, прослуховує всі інтерфейси, контейнер не має healthcheck, час роботи перевищує 90 днів [та ще кілька](../docs/reference.md#warnings-and-notes).

У розділі [Як читати звіт](../docs/reference.md#reading-the-report) розібрано кожен рядок.

<a id="83-json-output"></a>

### JSON

`--json` працює з будь-яким виглядом. Ось `witr --port 5000 --json`, лише з тими полями, які відповідають на більшість запитань:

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

`Source` — це те, що керує процесом, а `Ancestry` — ланцюжок, який його запустив, від першого процесу до цього.

Пошук без однозначної відповіді — теж JSON: `{Target, Error}`, а також `Matches`, якщо є з чого вибирати, `Suggestions` — що ви могли мати на увазі, і `NotRunning` — як воно завершилося. Кожен запис у цьому полі має `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` або `ended`), `Chain` — ланцюжок того, що до цього призвело, і `LastOutput` — останній вивід. [Усі структури](../docs/reference.md#json-shapes) перелічено разом із їхніми полями.

Цей вивід — контракт:

- **Імена, типи й сенс полів не змінюються.** Релізи лише додають поля, тож незнайомі ігноруйте. Про будь-яку іншу зміну було б прямо сказано в примітках до релізу.
- **Формулювання можуть змінюватися.** Орієнтуйтеся на поля й коди завершення, а не на текст помилок, приміток, попереджень чи описів.
- **Кожен документ називає свою схему.** Перше поле, `$schema`, — це адреса [JSON Schema](https://json-schema.org), де сказано, що означає кожне поле.
- **Відсутність — це не нуль.** Число, яке witr не зміг прочитати, не виводиться; 0 — це справжній 0, за одним [винятком](../docs/reference.md#json-shapes). Порожній список — це `[]`, або його немає взагалі, але ніколи не `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Платформи

**Linux** на x86_64, arm64, loong64, 32-бітних x86 і 32-бітних ARM (ARMv6 і новіших). **macOS, Windows і FreeBSD** на x86_64 та arm64.

Усі види пошуку працюють на всіх чотирьох системах, як і ланцюжок, менеджери служб і процесів, контейнери, входи через SSH, сокети, Git, попередження, JSON і панель. Решта залежить від того, що надає система:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Чому щось не запущено, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: без останнього виводу. FreeBSD: якщо служба завершилася сама або її зупинив root без `sudo`, записів про це немає |
| Як завершився попередній запуск | ✅ | ✅ | ✅ | ◐ | FreeBSD: лише контейнери |
| Завдання cron | ✅ | ✅ | – | ✅ | Windows: завдання Планувальника завдань не розпізнаються як такі |
| Розклади | ✅ | ✅ | – | – | Таймери systemd, інтервали й календар launchd |
| Налаштування перезапуску | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, дії відновлення. У контейнерів — скрізь |
| Кількість перезапусків | ✅ | ◐ | ◐ | ◐ | Linux: служби й контейнери. Інші: контейнери |
| Розташування журналів | ✅ | ✅ | ◐ | ✅ | Windows: Event Viewer, а не файли, у які пише процес |
| Змінні середовища | ✅ | ◐ | ◐ | ✅ | macOS і Windows приховують змінні захищених програм |
| Блокування файлів | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 і новіші |
| Відкриті файли (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: кількість і перші десять. Windows і FreeBSD: лише кількість |
| Чий вхід у систему стоїть за процесом, наприклад у разі `sudo` | ✅ | – | – | ✅ | |
| Який ключ використано для входу через SSH | ✅ | ◐ | – | ✅ | Із `sudo`; у macOS ще й з `--verbose` |
| Сеанс tmux або screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, підвищені привілеї (capabilities) | ✅ | – | – | – | |
| Призупинення, зміна пріоритету й сигнали | ✅ | ✅ | ◐ | ✅ | Windows: немає hang up та interrupt, а Terminate — те саме, що й Kill |

✅ так &nbsp; ◐ частково &nbsp; – ні

Контейнери: Docker, Podman, nerdctl і Kubernetes скрізь; Colima на Linux і macOS; Incus, LXC і LXD на Linux; jails на FreeBSD; `container` від Apple на macOS.

<a id="92-permissions-note"></a>

### Права доступу

witr працює і без root, але система може приховувати від нього процеси інших користувачів. Коли це впливає на відповідь, witr про це каже, а `sudo` (або термінал, запущений від імені адміністратора) зазвичай показує решту.

- **`sudo: witr: command not found`:** sudo не шукає в теці, де лежить witr. Натомість скористайтеся `sudo "$(command -v witr)"`.
- **Усередині контейнера** навіть root може не бачити процесів інших користувачів. Запустіть контейнер із `--cap-add SYS_PTRACE`.
- **Щоб дізнатися, чому щось не запущено на Linux,** потрібен доступ до системного журналу: через `sudo` або через членство в групі `adm` чи `systemd-journal`.

Що приховує кожна система, описано в розділі [Що бачить witr](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Тепер ви знаєте, чому це запущено. І чому не запущено інше.**

witr помилився або не зміг відповісти? [Створіть issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Запитання та ідеї вітаються в [Discussions](https://github.com/pranshuparmar/witr/discussions), а код — через [pull request](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Безпека](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Пісочниця](https://pranshuparmar.github.io/witr/?lang=uk) &nbsp;·&nbsp; [Справжня машина з Linux](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
