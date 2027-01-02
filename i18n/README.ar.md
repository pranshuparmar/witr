<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · **العربية**
<!-- i18n-languages:end -->

<sub>هذه ترجمة لملف [README الإنجليزي](../README.md)، وهو المرجع وقد يكون أحدث منها.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### لماذا يعمل هذا؟ ولماذا لا يعمل ذاك؟

اسأل عن منفذ أو عملية أو حاوية أو ملف.<br>
يخبرك witr بما شغّله، وما يديره، وأين توجد سجلاته.<br>
ويفعل الأمر [`witr all`](#الجهاز-كله-دفعة-واحدة) الشيء نفسه لكل ما يعمل، دفعة واحدة.<br>
وعندما *لا* يعمل شيء ما، يخبرك الأمر [`witr down`](#عندما-لا-يعمل) كيف انتهى وما الذي يعترض طريقه.

[![أحدث إصدار](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![إجراء setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![المنصات](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#المنصات)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr على Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="المستودع الأول بلغة Go لهذا الشهر على Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="المركز الأول بين مشاريع Show HN لشهر ديسمبر 2025 على Hacker News" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - لماذا يعمل هذا؟ تتبّع أي عملية أو منفذ أو حاوية أو ملف. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[التثبيت](#التثبيت) &nbsp;·&nbsp; [أسئلة يجيب عنها](#اسأل-witr) &nbsp;·&nbsp; [لوحة التحكم](#لوحة-التحكم) &nbsp;·&nbsp; [وكلاء الذكاء الاصطناعي](#لوكلاء-الذكاء-الاصطناعي) &nbsp;·&nbsp; [GitHub Actions](#في-github-actions) &nbsp;·&nbsp; [مرجع سريع](#مرجع-سريع)

<a href="https://pranshuparmar.github.io/witr/?lang=ar"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="يعرض الأمر witr --port 5000 العملية node (pid 14233)، التي شُغّلت قبل يومين عبر السلسلة systemd ثم PM2 ثم node. مصدرها هو pm2، الذي يشغّله systemd باسم pm2-pranshu.service. ويذكر التقرير أيضًا سجلاتها ومجلد عملها ومستودع Git الخاص بها واتصالاتها.">
</picture></a>

**جرّبه في متصفحك:** [جولة موجَّهة](https://pranshuparmar.github.io/witr/?lang=ar) أو [جهاز Linux حقيقي](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## سؤال واحد بدلًا من خمسة

المنفذ 5000 مشغول، وتريد أن تعرف ما الذي يستخدمه. عادةً ما يسير الأمر هكذا:

```bash
sudo lsof -i :5000         # node, PID 14233. أي node هذا؟
ps aux | grep 14233        # node /srv/expense-manager/index.js. من شغّله؟
docker ps                  # ليس حاوية
systemctl status node      # ولا خدمة بهذا الاسم أيضًا
sudo kill 14233            # وبعد لحظة يعود، بمعرّف عملية جديد
```

يجيب الأمر `witr --port 5000` عن ذلك كله دفعة واحدة، كما في الصورة أعلاه: شغّل PM2 هذه العملية، ويشغّل systemd بدوره PM2 باسم `pm2-pranshu.service`. لذا فإن ما ينهيها هو `pm2 stop`، لا `kill`. وهو الأمر نفسه على Linux وmacOS وWindows وFreeBSD.

<details>
<summary dir="rtl">التقرير الظاهر في الصورة، كنص</summary>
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

يعرف witr كلًّا من systemd وlaunchd وخدمات Windows وrc.d؛ وDocker وPodman وKubernetes وغيرها من الحاويات؛ وcron؛ ومديري العمليات مثل PM2 وsupervisord؛ وتسجيلات الدخول عبر SSH وtmux والصدفات (shells) العادية.

- **يكتفي بالقراءة.** لا يوقف شيئًا ولا يغيّره إلا إذا طلبت ذلك في [لوحة التحكم](#لوحة-التحكم).
- **لا يرسل شيئًا إلى أي مكان.** لا قياس عن بُعد (telemetry)، ولا سجل خاص به: كل إجابة تأتي مما يعرفه النظام بالفعل.
- **ملف واحد فحسب.** ملف ثنائي ثابت (static binary) بلا اعتماديات، ويعمل دون صلاحيات root.
- **لا يختلق شيئًا.** عندما تختفي حلقة من السلسلة، يقول ذلك.

هل تتساءل كيف وُلد؟ [اقرأ القصة](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## التثبيت

**على Linux وmacOS وFreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

على FreeBSD، شغّل أولًا `pkg install bash curl`. أو ثبّت witr نفسه بالأمر `pkg install witr`.

**على Windows**، في PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**عبر Homebrew**، على macOS وLinux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**على Debian وUbuntu**، من مستودع apt الخاص بـ witr نفسه

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary dir="rtl"><b>المزيد عن مستودع apt</b>: في ملف Dockerfile، والإصدارات المدعومة، والتحديثات</summary>
<br>

في ملف Dockerfile، شغّل الأوامر أعلاه دون `sudo`، بعد `apt-get install -y curl ca-certificates`، واختمها بالأمر `apt-get install -y witr`.

يدعم المستودع Debian 11 وUbuntu 20.04 وما بعدهما والتوزيعات القريبة منهما، على كل معالج يُبنى witr له. ويُبقي الأمر `sudo apt upgrade` أداة witr محدّثة.

ويتوفر witr أيضًا في Debian testing وUbuntu 26.04 نفسيهما (`sudo apt install witr`)، وعادةً بإصدار أقدم.
</details>

<details>
<summary dir="rtl"><b>كل مديري الحزم</b>: Homebrew وAUR وNix وWinget وScoop وChocolatey وConda وnpm وmise وغيرها</summary>
<br>

<div dir="rtl">

| | الأمر | الإصدار |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · أي توزيعة Linux | [تنزيل الملف](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26 أو أحدث · أي نظام | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay](https://github.com/gentoo-zh/overlay) | [ثلاثة أوامر](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`، ثم `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

</div>

يتولى متطوعون صيانة معظم هذه الحزم، لذا يتأخر بعضها إصدارًا أو إصدارين. ويعرض موقع [Repology](https://repology.org/project/witr/versions) إصدار witr في كل توزيعة.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary dir="rtl"><b>التشغيل دون تثبيت</b>: عبر Nix أو Pixi أو pkgx، أو كملف واحد تنزّله</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

إن لم يكن لديك أي منها، فيمكنك [تنزيل البرنامج نفسه](../docs/install.md#without-installing)، وهو ملف واحد، وتشغيله من مكانه. احذف الملف عندما تنتهي: لا يترك witr وراءه أي شيء آخر.
</details>

<a id="with-an-ai-coding-agent"></a>

**مع وكيل برمجة بالذكاء الاصطناعي** (Claude Code أو Codex أو Cursor أو غيرها): ألصق له هذه الجملة، فيثبّت witr ويتعلّم استخدامه.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

خطوات التثبيت اليدوي، والتحقق من توقيع ما تنزّله، والإكمال التلقائي في الصدفة، وإزالة witr، كلها في [تثبيت witr](../docs/install.md).

<a id="6-example-outputs"></a>

## اسأل witr

<div dir="rtl">

| ما تريد معرفته | ما تكتبه |
|------------|----------|
| ما الذي يستخدم المنفذ 8080؟ | `witr --port 8080` |
| لماذا يعمل nginx؟ | `witr nginx` |
| ما هي العملية 14233؟ | `witr --pid 14233` |
| أي عملية تحتجز هذا الملف أو السجل أو القفل؟ | `witr --file /var/lib/dpkg/lock` |
| ما هذه الحاوية، وأين ملف Compose الخاص بها؟ | `witr --container api` |
| لماذا توقفت خدمتي؟ | `witr certbot` |
| هناك `certbot` يعمل، لكن ماذا عن الذي فشل؟ | `witr down certbot` |
| ما الذي فشل أثناء غيابي؟ | `witr down` |
| ما الذي يستمع على هذا الجهاز؟ | `witr all --listening --summary --tree` |
| ما الذي شغّله الناس عبر SSH؟ | `witr all --source ssh` |
| ما الذي شغّله المستخدم `deploy` خلال الساعة الأخيرة؟ | `witr all --since 1h --user deploy` |
| ما العمليات التي يتعذر تتبّع مصدرها؟ | `witr all --source unknown` |
| هل يمكنني أن ألقي نظرة فحسب؟ | `witr` |

</div>

اسأل عن عدة أشياء معًا بالمزج بينها: `witr nginx --port 5432 --pid 8123`. ثم اختر مقدار ما تريد قراءته:

<div dir="rtl">

| ما تضيفه | ما تحصل عليه |
|-----|---------|
| <code dir="ltr">--short</code> | السلسلة فقط، في سطر واحد: <code dir="ltr">systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)</code> |
| <code dir="ltr">--tree</code> | السلسلة على شكل شجرة، مع العمليات التي شغّلتها العملية نفسها |
| <code dir="ltr">--verbose</code> | التقرير، إضافةً إلى المعالج والذاكرة والإدخال/الإخراج والخيوط والملفات المفتوحة والأقفال والعمليات الفرعية |
| <code dir="ltr">--warnings</code> | تحذيراتها وملاحظاتها فقط |
| <code dir="ltr">--env</code> | متغيرات بيئتها، وقد تحتوي على كلمات مرور أو رموز وصول (tokens) |
| <code dir="ltr">--json</code> | التقرير بصيغة JSON، من أجل [السكربتات](#json) ووكلاء الذكاء الاصطناعي. وتُضاف الذاكرة والإدخال/الإخراج مع <code dir="ltr">--verbose</code> |

</div>

<a id="610-what-isnt-running-witr-down"></a>

### عندما لا يعمل

أحيانًا يكون جواب السؤال «لماذا يعمل هذا؟» أنه لا يعمل. عندئذٍ يبحث witr عن كيفية انتهائه:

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

وتحت ذلك تأتي آخر مخرجات البرنامج نفسه. و[رمز الخروج](#رموز-الخروج) هو 2، كما في كل ما لا يعمل.

إذا كان شيء آخر يحمل الاسم نفسه ويعمل، فستحصل عليه، مع سطر عن الذي فشل. أما الأمر `witr down certbot` فلا ينظر إلا فيما لا يعمل، ويشرح بالكامل ما يصل إلى عشرة تطابقات، أو كلها مع <code dir="ltr">--verbose</code>.

يسرد الأمر `witr down` دون اسم كل ما فشل أو انهار أو أُنهي قسرًا منذ بدء تشغيل النظام ولم يعد إلى العمل:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

لا يحتفظ witr بأي سجلات لهذا الغرض، بل يقرأ ما لدى النظام بالفعل: مدير الخدمات، وسجلاته، ورسائل النواة، وتقارير الانهيار، وبيئات تشغيل الحاويات. وعندما لا يعرف أي منها، [لا يعرف witr أيضًا](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### الجهاز كله دفعة واحدة

يشرح الأمر `witr all` كل العمليات، أو ما يطابق منها اسمًا أو مُرشِّحًا. إليك كل ما يستمع على خادم ويب صغير، وما شغّله:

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

هنا أمران يستحقان الانتباه: واجهة API الخاصة بـ Docker تستمع على كل واجهات الشبكة (<code dir="ltr">:2375</code>)، ولا تزال جلسة SSH لشخص ما تتيح محتوى مجلد على المنفذ 8000. ولهذا وُجد هذا العرض. وبصيغة JSON، يعطي الأمر `witr all --listening --summary --json` المعلومات نفسها، مع منافذ كل مصدر في `Ports`. وللاحتفاظ بلقطة ومقارنتها لاحقًا، احفظ مخرجات `witr all --json`.

### عندما لا يكون witr متأكدًا

**عدة برامج تحمل هذا الاسم.** يعرض witr ما شغّل كلًّا منها، ويتيح لك الاختيار:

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

يُعدّ الخادم والعمليات العاملة (workers) التي شغّلها شيئًا واحدًا: تحصل على الخادم، ومعه معرّفات PID لعملياته العاملة.

**لا شيء يحمل هذا الاسم.** تحصل على الأمر الذي ربما قصدته:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**ما شغّل العملية قد انتهى.** تقول السلسلة <code dir="ltr">? (original parent exited)</code>، ويبحث witr عما بقي: جلسة تسجيل الدخول، والخدمة، وما تقوله بيئة العملية نفسها عن المكان الذي شُغّلت منه، مثل سكربت npm أو وكيل ذكاء اصطناعي أو مهمة CI.

تجد كيفية مطابقة الأسماء، وكل القواعد الأخرى، في [witr بالتفصيل](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## لوحة التحكم

يفتحها الأمر `witr` وحده. أضف <code dir="ltr">-i</code> لفتحها على شيء محدد: `witr -i nginx`، أو `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="لوحة التحكم: تبويبات للعمليات والمنافذ والحاويات والأقفال وما تعطّل، وقائمة بالعمليات مع استخدامها للمعالج والذاكرة، وبجانبها مصدر العملية المحددة وأسلافها وأمرها.">
</picture></p>

- **خمسة تبويبات:** العمليات، والمنافذ، والحاويات، وأقفال الملفات (ليس على Windows)، وما تعطّل ولم يعد إلى العمل. وهي تتحدّث من تلقاء نفسها.
- المفتاح **Enter** يفتح التقرير الكامل. والمفتاح **/** للبحث، و**Tab** للتنقل بين اللوحات، والمفتاح **?** يعرض كل مفاتيح الشاشة التي أنت فيها. وتعمل الفأرة أيضًا.
- المفتاح **a** يوقف عملية، أو يوقفها مؤقتًا، أو يستأنفها، أو يغيّر أولويتها (renice)، بعد رسالة تأكيد تذكرها بالاسم. ولن يُنفّذ witr أي إجراء على نفسه ولا على الصدفة التي يعمل فيها.

تجد المفاتيح، وسلوك كل تبويب، في [الوضع التفاعلي](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## لوكلاء الذكاء الاصطناعي

يصطدم وكلاء البرمجة طوال اليوم بمنافذ مشغولة وخوادم تطوير منسية، فيجمّعون الإجابة من `lsof` و`ps` و`docker ps`. أما witr فيجيب باستدعاء واحد، بصيغة JSON [موصوفة حقلًا حقلًا](#json)، مع رمز خروج يبيّن ما حدث.

إذا لم يكن witr موجودًا بعد، فتكفي [جملة واحدة](#with-an-ai-coding-agent) ليثبّته الوكيل ويقرأ دليله. وإلا فاختر ما يناسبك.

<a id="official-agent-skill"></a>

### مهارة (skill)

تعلّم المهارةُ الوكيلَ أي أمر هو المناسب، وكيف يقرأ الإجابة، وأن يستأذن قبل أن يوقف أي شيء:

- في Claude Code: <code dir="ltr">/plugin marketplace add pranshuparmar/witr</code>، ثم <code dir="ltr">/plugin install witr@witr</code>
- في الوكلاء الآخرين: انسخ [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) إلى مجلد المهارات (skills) الخاص بالوكيل
- في أي مكان: يطبع الأمر `witr skill` الدليل الخاص بنسخة witr التي لديك، دون شبكة. وللاحتفاظ به: `witr skill > SKILL.md`، أو في Windows PowerShell 5.1 هكذا: <code dir="ltr">cmd /c "witr skill &gt; SKILL.md"</code>

### خادم MCP

للتطبيقات التي تدعم [Model Context Protocol](https://modelcontextprotocol.io). تسأل بكلمات عادية: «ما الذي يعمل على المنفذ 3000؟»، «لماذا توقف nginx على web1؟». ولإضافته في Claude Code:

```bash
claude mcp add witr -- witr mcp
```

في معظم التطبيقات الأخرى يُضاف الخادم من الإعدادات. والمُدخل الثاني يسأل جهازًا آخر، عبر تسجيل الدخول بـ SSH الذي تستخدمه بالفعل (بمفتاح، لأن التطبيق لا يستطيع كتابة كلمة مرور):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

يقدّم الخادم ثلاث أدوات، `explain` و`list` و`down`، وكلها تكتفي بالقراءة. وهو لا يفتح أي منفذ، ولا يعرض متغيرات البيئة أبدًا، وله صلاحيات المستخدم الذي يشغّل التطبيق. لكن التطبيق يرى أسطر الأوامر، وهي تحتوي أحيانًا على كلمات مرور أو رموز وصول. [المزيد عن الخادم](../docs/reference.md#mcp-server).

### ملاحظة لمشروعك

<details>
<summary dir="rtl">ما تضعه في <code>AGENTS.md</code> أو <code>CLAUDE.md</code>، حتى يفكّر الوكلاء في witr</summary>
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

يسرد الملف [llms.txt](../llms.txt) وثائق witr بصيغة Markdown بسيطة.

<a id="4-using-witr-in-github-actions"></a>

## في GitHub Actions

يثبّت إجراء [setup-witr](https://github.com/marketplace/actions/setup-witr) أداة witr على مُشغِّلات Linux وmacOS وWindows. وعندما يفشل اختبار لأن شيئًا ما يستخدم منفذه بالفعل، يبيّن السجل ما هو:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

تمنع الإضافة <code dir="ltr">|| true</code> [رمز الخروج](#رموز-الخروج) الخاص بـ witr نفسه من إفشال الخطوة. ولدى setup-witr [وصفات أخرى](https://github.com/pranshuparmar/setup-witr#recipes)، مثل سرد ما تركته مهمة قيد التشغيل على مُشغِّل مُستضاف ذاتيًا (self-hosted runner).

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## مرجع سريع

### الخيارات

```text
witr <name>                  أقرب تطابق؛ ومع -x, --exact الاسم الكامل فقط
  -o, --port <number>        من يستخدم هذا المنفذ
  -p, --pid <number>         هذه العملية
  -f, --file <path>          من يحتجز هذا الملف
  -c, --container <name>     هذه الحاوية
      --short, --tree, --verbose, --warnings, --env, --json     مقدار ما تحصل عليه
  -i, --interactive          فتح لوحة التحكم

witr all                     كل العمليات، أو ما يجتاز منها كل المُرشِّحات التي تعطيها:
                             اسم، --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              مجمّعة حسب ما شغّلها؛ ومع --tree في شجرة واحدة
      --short, --tree, --verbose, --env, --json     مقدار ما تحصل عليه

witr down                    ما انتهى بشكل غير طبيعي ولا يزال متعطّلًا
witr down <name>             كل ما يحمل هذا الاسم ولا يعمل
      --since 1d             ما انتهى خلال تلك المدة فقط
      --short, --verbose, --json     مقدار ما تحصل عليه

witr skill, witr mcp         لوكلاء الذكاء الاصطناعي
witr completion <shell>      لصدفات bash وzsh وfish وpowershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- يمكن تكرار الأهداف والمزج بينها. وكلها ما عدا <code dir="ltr">--file</code> تقبل أيضًا قائمة: <code dir="ltr">--port 80,443</code>.
- الألوان للطرفية فقط. يُطفئها <code dir="ltr">--no-color</code> أو `NO_COLOR`، ويُبقيها <code dir="ltr">--force-color</code> عبر الأنبوب (pipe)، من أجل `less -R` أو [fzf](../docs/reference.md#fzf-and-skim).
- العملية التي تحمل اسم أحد أوامر witr (`all` أو `down` أو `skill` أو `mcp` أو `completion` أو `help`) تحتاج إلى <code dir="ltr">--</code> قبلها: `witr -- down`.

تجد كل الخيارات في [مرجع سطر الأوامر](../docs/cli/witr.md) وفي `man witr`.

<a id="81-exit-codes"></a>

### رموز الخروج

<div dir="rtl">

| الرمز | المعنى |
|:----:|---------|
| 0 | موجود، ولا يبدو فيه أي خلل |
| 1 | موجود، مع تحذيرات |
| 2 | غير موجود، أو لا يعمل، حتى عندما يستطيع witr أن يقول كيف انتهى. وإذا كان يُحتمل أنه مخفي عنك فحسب، فستقول الرسالة ذلك |
| 3 | موجود، أو قد يكون موجودًا، لكن النظام أو بيئة تشغيل حاويات لا تسمح لك برؤيته، مثل منفذ تحتجزه عملية لمستخدم آخر: أعد المحاولة باستخدام `sudo` |
| 4 | مدخلات غير صالحة، أو تطابقت عدة برامج بالقدر نفسه |
| 5 | فشل شيء ما، أو لم تستجب في الوقت المحدد بيئة تشغيل حاويات أو قرص شبكة أو `lsof` في macOS |
| 6 | موجود، لكن يتعذر تتبّع ما شغّله |

</div>

مع وجود عدة أهداف، تكون الغلبة للرمز الأشد؛ ومرتبة 6 أعلى من 1 وأدنى من البقية. يخرج الأمر `witr all` بالرمز 0 كلما عمل، إلا إذا كانت الأهداف المعطاة له لا تطابق شيئًا (2، أو 3 عندما يُحتمل أن تكون مخفية). ويخرج الأمر `witr down` بالرمز 1 عندما يكون شيء ما قد انتهى بشكل غير طبيعي ولا يزال متعطّلًا، وبالرمز 0 عندما لا يوجد شيء كهذا، وبالرمز 2 عندما يُعطى اسمًا لا يحمله شيء.

<a id="82-standard-output-sections"></a>

### التحذيرات والملاحظات

**التحذيرات** علامات على وجود خلل. وهي تجعل رمز الخروج 1، أو 6 عندما يتعذر تتبّع ما شغّل العملية:

- عملية زومبي أو عملية متوقفة
- إعادة تشغيل تلقائية أكثر من 5 مرات
- لا يقف خلفها مدير خدمات ولا مُشرف (supervisor)
- العملية التي شغّلتها قد انتهت
- برنامج حُذف بعد أن بدأ، أو يعمل من مجلد مؤقت
- المتغير `LD_PRELOAD` أو <code dir="ltr">DYLD_*</code> مضبوط، ويمكنه حقن مكتبة

**الملاحظات** أمور تستحق المعرفة لكنها طبيعية: العمل بصلاحيات root، والاستماع على كل الواجهات، وحاوية دون فحص سلامة (healthcheck)، والعمل منذ أكثر من 90 يومًا، و[أمور أخرى قليلة](../docs/reference.md#warnings-and-notes).

يشرح قسم [قراءة التقرير](../docs/reference.md#reading-the-report) التقرير سطرًا سطرًا.

<a id="83-json-output"></a>

### JSON

يعمل الخيار <code dir="ltr">--json</code> مع كل طرق العرض. هذه مخرجات `witr --port 5000 --json`، مع الحقول التي تجيب عن معظم الأسئلة فقط:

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

الحقل `Source` هو ما يدير العملية، و`Ancestry` هو السلسلة التي شغّلتها، من أول عملية حتى هذه العملية.

والبحث الذي ليس له جواب واحد واضح يُرجع JSON أيضًا: <code dir="ltr">{Target, Error}</code>، مع `Matches` عندما تكون هناك عدة تطابقات تختار منها، و`Suggestions` لما ربما قصدته، و`NotRunning` لكيفية انتهائه. ولكل مُدخل في هذا الأخير `State` (`failed` أو `crashed` أو `killed` أو `stopped` أو `exited` أو `not started` أو `disabled` أو `restarting` أو `ended`)، و`Chain` لما أدى إلى ذلك، و`LastOutput` لآخر مخرجاته. وتجد [كل الأشكال](../docs/reference.md#json-shapes) مسرودة مع حقولها.

المخرجات بمثابة عقد:

- **لا تتغير أسماء الحقول ولا أنواعها ولا معانيها.** لا تفعل الإصدارات سوى إضافة حقول، لذا تجاهل ما لا تعرفه منها. وأي تغيير غير ذلك سيُذكر صراحةً في ملاحظات الإصدار.
- **قد تتغير الصياغة.** اعتمد في المطابقة على الحقول ورموز الخروج، لا على نص الأخطاء أو الملاحظات أو التحذيرات أو الأوصاف.
- **كل مستند يذكر مخططه.** الحقل الأول، <code dir="ltr">$schema</code>، هو عنوان [JSON Schema](https://json-schema.org) الذي يوضح معنى كل حقل.
- **المفقود ليس صفرًا.** الرقم الذي لم يستطع witr قراءته يُحذف؛ أما 0 فهو 0 حقيقي، مع [استثناء](../docs/reference.md#json-shapes) واحد. والقائمة التي لا شيء فيها تكون <code dir="ltr">[]</code> أو تُحذف، ولا تكون `null` أبدًا.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## المنصات

على **Linux** بمعماريات x86_64 وarm64 وloong64 وx86 ذات 32 بت وARM ذات 32 بت (ARMv6 وما بعدها). وعلى **macOS وWindows وFreeBSD** بمعماريتي x86_64 وarm64.

تعمل كل أنواع البحث على الأنظمة الأربعة، وكذلك السلسلة، ومديرو الخدمات والعمليات، والحاويات، وتسجيلات الدخول عبر SSH، والمقابس، وGit، والتحذيرات، وJSON، ولوحة التحكم. أما الباقي فيتوقف على ما يوفّره النظام:

<div dir="rtl">

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| سبب عدم عمل شيء ما، `witr down` | ✅ | ✅ | ◐ | ◐ | على Windows: دون آخر المخرجات. على FreeBSD: الخدمة التي تنتهي من تلقاء نفسها، أو التي يوقفها root دون `sudo`، لا تترك أثرًا مسجّلًا |
| كيف انتهى التشغيل السابق | ✅ | ✅ | ✅ | ◐ | على FreeBSD: الحاويات فقط |
| مهام cron | ✅ | ✅ | – | ✅ | Windows: لا يتعرّف witr على مهام «برنامج جدولة المهام» بصفتها مهامًا مجدولة |
| الجدولة | ✅ | ✅ | – | – | مؤقّتات systemd، وفواصل launchd الزمنية وتقويماته |
| إعداد إعادة التشغيل | ✅ | ✅ | ✅ | – | الإعداد <code dir="ltr">Restart=</code>، وKeepAlive، وإجراءات الاسترداد. وإعداد الحاويات على كل الأنظمة |
| عدد مرات إعادة التشغيل | ✅ | ◐ | ◐ | ◐ | على Linux: الخدمات والحاويات. على البقية: الحاويات |
| موقع السجلات | ✅ | ✅ | ◐ | ✅ | على Windows: برنامج Event Viewer، لا الملفات التي تكتب فيها العملية |
| متغيرات البيئة | ✅ | ◐ | ◐ | ✅ | يُبقي macOS وWindows متغيرات البرامج المحمية سرية |
| أقفال الملفات | ✅ | ✅ | – | ✅ | على FreeBSD: الإصدار 13.2 وما بعده |
| الملفات المفتوحة (<code dir="ltr">--verbose</code>) | ✅ | ◐ | ◐ | ◐ | على macOS: العدد وأول عشرة ملفات. على البقية: العدد |
| من سجّل الدخول وشغّلها، كما مع `sudo` | ✅ | – | – | ✅ | |
| المفتاح المستخدم في تسجيل دخول عبر SSH | ✅ | ◐ | – | ✅ | باستخدام `sudo`؛ وعلى macOS أيضًا مع <code dir="ltr">--verbose</code> |
| جلسة tmux أو screen | ✅ | ✅ | – | ✅ | |
| بيئتا Snap وFlatpak، والقدرات المرتفعة (capabilities) | ✅ | – | – | – | |
| الإيقاف المؤقت وتغيير الأولوية (renice) والإشارات | ✅ | ✅ | ◐ | ✅ | على Windows: لا يتوفر قطع الاتصال (hang up) ولا المقاطعة (interrupt)، والإجراء Terminate مطابق للإجراء Kill |

</div>

✅ نعم &nbsp; ◐ جزئيًا &nbsp; – لا

الحاويات: Docker وPodman وnerdctl وKubernetes على كل الأنظمة؛ وColima على Linux وmacOS؛ وIncus وLXC وLXD على Linux؛ وjails على FreeBSD؛ و`container` من Apple على macOS.

<a id="92-permissions-note"></a>

### الأذونات

يعمل witr دون صلاحيات root، لكن النظام قد يُخفي عنه عمليات المستخدمين الآخرين. وعندما يؤثر ذلك في الإجابة، يقول witr ذلك، وعادةً ما يُظهر `sudo` (أو طرفية تعمل كمسؤول، Administrator) البقية.

- **ظهور `sudo: witr: command not found`:** لا يبحث sudo في المجلد الذي يوجد فيه witr. استخدم بدلًا من ذلك <code dir="ltr">sudo "$(command -v witr)"</code>.
- **داخل الحاوية،** قد لا يرى حتى root عمليات المستخدمين الآخرين. شغّل الحاوية مع <code dir="ltr">--cap-add SYS_PTRACE</code>.
- **لمعرفة سبب عدم عمل شيء ما على Linux،** يلزم لقراءة سجل النظام (journal) استخدام `sudo`، أو عضوية المجموعة `adm` أو `systemd-journal`.

تجد ما يُخفيه كل نظام في [ما يستطيع witr رؤيته](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**الآن تعرف لماذا يعمل هذا. ولماذا لا يعمل ذاك.**

هل أخطأ witr، أو لم يستطع الإجابة؟ [افتح issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
نرحّب بالأسئلة والأفكار في [Discussions](https://github.com/pranshuparmar/witr/discussions)، وبالشيفرة في [طلبات السحب](../CONTRIBUTING.md).

&rlm;[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [الأمان](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [ساحة التجربة](https://pranshuparmar.github.io/witr/?lang=ar) &nbsp;·&nbsp; [جهاز Linux حقيقي](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
