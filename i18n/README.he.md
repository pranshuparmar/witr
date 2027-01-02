<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · **עברית** · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>זהו תרגום של [קובץ ה-README באנגלית](../README.md), שהוא גרסת המקור ועשוי להיות עדכני יותר.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### למה זה רץ? ולמה ההוא לא?

שאלו על פורט, תהליך, קונטיינר או קובץ.<br>
הכלי witr אומר לכם מה הפעיל אותו, מה מנהל אותו והיכן הלוגים שלו.<br>
הפקודה [`witr all`](#כל-המכונה-בבת-אחת) עושה את אותו הדבר לכל מה שרץ, בבת אחת.<br>
וכשמשהו *לא* רץ, הפקודה [`witr down`](#כשזה-לא-רץ) אומרת איך הוא הסתיים ומה עומד בדרכו.

[![הגרסה האחרונה](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![פעולת setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![פלטפורמות](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#פלטפורמות)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr ב-Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="מקום ראשון בין מאגרי Go של החודש ב-Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="מקום ראשון ב-Show HN של החודש ב-Hacker News, דצמבר 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - למה זה רץ? התחקות אחר תהליך, פורט, קונטיינר או קובץ. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[התקנה](#התקנה) &nbsp;·&nbsp; [מה אפשר לשאול](#מה-אפשר-לשאול-את-witr) &nbsp;·&nbsp; [לוח הבקרה](#לוח-הבקרה) &nbsp;·&nbsp; [סוכני AI](#לסוכני-ai) &nbsp;·&nbsp; [GitHub Actions](#ב-github-actions) &nbsp;·&nbsp; [לעיון מהיר](#לעיון-מהיר)

<a href="https://pranshuparmar.github.io/witr/?lang=he"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="הפקודה witr --port 5000 מדווחת על התהליך node (pid 14233), שהופעל לפני יומיים דרך השרשרת systemd, PM2, node. המקור שלו הוא pm2, ש-systemd מריץ כ-pm2-pranshu.service. הדוח מציין גם את הלוגים שלו, את תיקיית העבודה, את מאגר ה-Git ואת החיבורים שלו.">
</picture></a>

**נסו אותו בדפדפן:** [סיור מודרך](https://pranshuparmar.github.io/witr/?lang=he) או [מכונת Linux אמיתית](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## שאלה אחת במקום חמש

פורט 5000 תפוס, ואתם רוצים לדעת מה תופס אותו. בדרך כלל זה הולך כך:

```bash
sudo lsof -i :5000         # node, PID 14233. איזה node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. מי הפעיל אותו?
docker ps                  # לא קונטיינר
systemctl status node      # גם לא שירות בשם הזה
sudo kill 14233            # ורגע אחר כך הוא חוזר, עם מזהה תהליך חדש
```

הפקודה `witr --port 5000` עונה על הכול בבת אחת, כמו בתמונה שלמעלה: PM2 הפעיל אותו, ו-systemd מריץ את PM2 כ-`pm2-pranshu.service`. לכן מה שעוצר אותו הוא `pm2 stop`, ולא `kill`. זו אותה פקודה ב-Linux, ב-macOS, ב-Windows וב-FreeBSD.

<details>
<summary dir="rtl">הדוח שבתמונה, כטקסט</summary>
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

הכלי witr מכיר את systemd, את launchd, את שירותי Windows ואת rc.d; את Docker, Podman, Kubernetes וקונטיינרים אחרים; את cron; מנהלי תהליכים כמו PM2 ו-supervisord; והתחברויות SSH, tmux ומעטפות (shells) רגילות.

- **הוא רק קורא.** שום דבר לא נעצר ולא משתנה, אלא אם ביקשתם זאת ב[לוח הבקרה](#לוח-הבקרה).
- **הוא לא שולח דבר לשום מקום.** אין טלמטריה, ואין לו רישום משלו: כל תשובה מגיעה ממה שהמערכת כבר יודעת.
- **הוא קובץ אחד.** קובץ בינארי סטטי בלי תלויות, שעובד גם בלי root.
- **הוא לא ממציא דברים.** כשחוליה בשרשרת כבר לא קיימת, הוא אומר זאת.

סקרנים לדעת איך הוא נולד? [קראו את הסיפור](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## התקנה

**ב-Linux, ב-macOS וב-FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

ב-FreeBSD צריך קודם `pkg install bash curl`. אפשר גם להתקין את witr עצמו עם `pkg install witr`.

**ב-Windows**, בתוך PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**עם Homebrew**, ב-macOS וב-Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**ב-Debian וב-Ubuntu**, ממאגר ה-apt של witr עצמו

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary dir="rtl"><b>עוד על מאגר ה-apt</b>: ב-Dockerfile, גרסאות נתמכות, עדכונים</summary>
<br>

ב-Dockerfile, הריצו את הפקודות שלמעלה בלי `sudo`, אחרי `apt-get install -y curl ca-certificates`, וסיימו ב-`apt-get install -y witr`.

המאגר מתאים ל-Debian 11 ול-Ubuntu 20.04 ואילך ולהפצות הקרובות אליהן, בכל מעבד ש-witr נבנה עבורו. הפקודה `sudo apt upgrade` שומרת את witr מעודכן.

גם Debian testing ו-Ubuntu 26.04 עצמן כוללות את witr (`sudo apt install witr`), בדרך כלל בגרסה ישנה יותר.
</details>

<details>
<summary dir="rtl"><b>כל מנהלי החבילות</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise ועוד</summary>
<br>

<div dir="rtl">

| | פקודה | גרסה |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · כל הפצת Linux | [הורדת הקובץ](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26 ומעלה · כל מערכת | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay](https://github.com/gentoo-zh/overlay) | [שלוש פקודות](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, ואז `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

</div>

רוב החבילות האלה מתוחזקות בידי מתנדבים, ולכן חלקן מפגרות בגרסה או שתיים. באתר [Repology](https://repology.org/project/witr/versions) אפשר לראות איזו גרסה של witr יש בכל הפצה.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary dir="rtl"><b>הרצה בלי התקנה</b>: עם Nix, Pixi או pkgx, או כקובץ אחד שמורידים</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

אם אין לכם אף אחד מאלה, [הורידו את התוכנה עצמה](../docs/install.md#without-installing), קובץ יחיד, והריצו אותה מהמקום שבו היא נמצאת. כשתסיימו, מחקו את הקובץ: witr לא משאיר אחריו שום דבר אחר.
</details>

<a id="with-an-ai-coding-agent"></a>

**עם סוכן AI לכתיבת קוד** (Claude Code, Codex, Cursor ואחרים): הדביקו לו את זה, והוא יתקין את witr וילמד להשתמש בו.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

ההתקנה הידנית צעד אחר צעד, בדיקת החתימה של הורדה, ההשלמה האוטומטית במעטפת והסרת witr מתוארות ב[התקנת witr](../docs/install.md).

<a id="6-example-outputs"></a>

## מה אפשר לשאול את witr

<div dir="rtl">

| מה רוצים לדעת | מה מקלידים |
|------------|----------|
| מה משתמש בפורט 8080? | `witr --port 8080` |
| למה nginx רץ? | `witr nginx` |
| מהו תהליך 14233? | `witr --pid 14233` |
| איזה תהליך מחזיק את הקובץ, הלוג או הנעילה האלה? | `witr --file /var/lib/dpkg/lock` |
| מהו הקונטיינר הזה, והיכן קובץ ה-Compose שלו? | `witr --container api` |
| למה השירות שלי נעצר? | `witr certbot` |
| תהליך `certbot` אחד רץ, אבל מה עם זה שנכשל? | `witr down certbot` |
| מה נכשל בזמן שלא הייתי כאן? | `witr down` |
| מה מאזין במכונה הזו? | `witr all --listening --summary --tree` |
| מה אנשים הפעילו דרך SSH? | `witr all --source ssh` |
| מה הפעיל המשתמש `deploy` בשעה האחרונה? | `witr all --since 1h --user deploy` |
| באילו תהליכים אי אפשר לדעת מה הפעיל אותם? | `witr all --source unknown` |
| אפשר פשוט להסתכל מסביב? | `witr` |

</div>

אפשר לשאול על כמה דברים בבת אחת ולשלב ביניהם: `witr nginx --port 5432 --pid 8123`. אחר כך בחרו כמה אתם רוצים לקרוא:

<div dir="rtl">

| מה מוסיפים | מה מקבלים |
|-----|---------|
| <code dir="ltr">--short</code> | רק השרשרת, בשורה אחת: <code dir="ltr">systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)</code> |
| <code dir="ltr">--tree</code> | השרשרת כעץ, עם התהליכים שהתהליך עצמו הפעיל |
| <code dir="ltr">--verbose</code> | הדוח, ובנוסף מעבד, זיכרון, קלט/פלט, תהליכונים, קבצים פתוחים, נעילות ותהליכי בן |
| <code dir="ltr">--warnings</code> | רק האזהרות וההערות שלו |
| <code dir="ltr">--env</code> | משתני הסביבה שלו, שעשויים להכיל סיסמאות או טוקנים |
| <code dir="ltr">--json</code> | הדוח כ-JSON, עבור [סקריפטים](#json) וסוכני AI. זיכרון וקלט/פלט מתווספים עם <code dir="ltr">--verbose</code> |

</div>

<a id="610-what-isnt-running-witr-down"></a>

### כשזה לא רץ

לפעמים התשובה לשאלה "למה זה רץ?" היא שזה לא רץ. במקרה כזה witr מחפש איך זה הסתיים:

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

מתחת לזה מופיע הפלט האחרון של התוכנה עצמה. [קוד היציאה](#קודי-יציאה) הוא 2, כמו לכל דבר שלא רץ.

אם משהו אחר בשם הזה כן רץ, תקבלו אותו, עם שורה על זה שנכשל. הפקודה `witr down certbot` מסתכלת רק על מה שלא רץ, ומסבירה במלואן עד עשר התאמות, או את כולן עם <code dir="ltr">--verbose</code>.

הפקודה `witr down` בלי שם מציגה את כל מה שנכשל, קרס או חוסל מאז שהמערכת עלתה ולא חזר לפעול:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

הכלי witr לא מנהל רישומים בשביל זה. הוא קורא את מה שכבר יש במערכת: מנהל השירותים, הלוגים שלו, הודעות הקרנל, דוחות קריסה וסביבות הריצה של הקונטיינרים. כשאף אחד מהם לא יודע, [גם witr לא יודע](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### כל המכונה בבת אחת

הפקודה `witr all` מסבירה את כל התהליכים, או את אלה שמתאימים לשם או למסנן. הנה כל מה שמאזין בשרת אינטרנט קטן, ומה הפעיל אותו:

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

שני דברים כאן ראויים לתשומת לב: ה-API של Docker מאזין בכל ממשקי הרשת (<code dir="ltr">:2375</code>), וסשן SSH של מישהו עדיין מגיש תיקייה בפורט 8000. בדיוק בשביל זה נועדה התצוגה הזו. ב-JSON, הפקודה `witr all --listening --summary --json` נותנת את אותו המידע, עם ה-`Ports` של כל מקור. כדי לשמור תמונת מצב ולהשוות אליה אחר כך, שמרו את הפלט של `witr all --json`.

### כש-witr לא בטוח

**יש כמה תוכנות בשם הזה.** witr מראה מה הפעיל כל אחת מהן, ומאפשר לכם לבחור:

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

שרת ותהליכי ה-worker שהוא הפעיל נחשבים לאחד: תקבלו את השרת, ואת מזהי ה-PID של תהליכי ה-worker.

**אין שום דבר בשם הזה.** תקבלו את הפקודה שאולי התכוונתם אליה:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**מה שהפעיל את התהליך כבר הסתיים.** בשרשרת כתוב <code dir="ltr">? (original parent exited)</code>, ו-witr מחפש את מה שנשאר: סשן ההתחברות, השירות, ומה שהסביבה של התהליך עצמו אומרת על המקום שבו הופעל, כמו סקריפט npm, סוכן AI או משימת CI.

הכללים להתאמת שמות, וכל שאר הכללים, נמצאים ב[witr לעומק](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## לוח הבקרה

הפקודה `witr` לבדה פותחת אותו. הוסיפו <code dir="ltr">-i</code> כדי לפתוח אותו על משהו מסוים: `witr -i nginx`, או `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="לוח הבקרה: לשוניות לתהליכים, לפורטים, לקונטיינרים, לנעילות ולמה שנפל ולא חזר לפעול, רשימת תהליכים עם השימוש שלהם במעבד ובזיכרון, ולצידה המקור, השושלת והפקודה של התהליך שנבחר.">
</picture></p>

- **חמש לשוניות:** תהליכים, פורטים, קונטיינרים, נעילות קבצים (לא ב-Windows), ומה שנפל ולא חזר לפעול. הן מתרעננות מעצמן.
- המקש **Enter** פותח את הדוח המלא. המקש **/** מחפש, **Tab** עובר בין החלוניות, והמקש **?** מציג את כל המקשים של המסך הנוכחי. גם העכבר עובד.
- המקש **a** עוצר, משהה או מחדש תהליך, או משנה את העדיפות שלו (renice), אחרי אישור שמציין את שמו. הכלי witr לא יפעל על עצמו, וגם לא על המעטפת שבה הוא רץ.

המקשים, והתנהגות כל לשונית, מתוארים ב[מצב אינטראקטיבי](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## לסוכני AI

סוכנים שכותבים קוד נתקלים כל היום בפורטים תפוסים ובשרתי פיתוח שנשארו רצים, ומרכיבים את התשובה מתוך `lsof`, `ps` ו-`docker ps`. הכלי witr עונה בקריאה אחת, ב-JSON ש[מתואר שדה אחר שדה](#json), עם קוד יציאה שאומר מה קרה.

אם witr עדיין לא מותקן, מספיק [משפט אחד](#with-an-ai-coding-agent) כדי שהסוכן יתקין אותו ויקרא את המדריך שלו. אחרת, בחרו מה שמתאים לכם.

<a id="official-agent-skill"></a>

### מיומנות (skill)

המיומנות מלמדת את הסוכן איזו פקודה מתאימה, איך לקרוא את התשובה, ולשאול לפני שהוא עוצר משהו:

- ב-Claude Code: <code dir="ltr">/plugin marketplace add pranshuparmar/witr</code>, ואחר כך <code dir="ltr">/plugin install witr@witr</code>
- בסוכנים אחרים: העתיקו את [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) לתיקיית המיומנויות (skills) של הסוכן
- בכל מקום: הפקודה `witr skill` מדפיסה את המדריך לגרסת witr שיש לכם, בלי רשת. כדי לשמור אותו: `witr skill > SKILL.md`, או ב-Windows PowerShell 5.1, כך: <code dir="ltr">cmd /c "witr skill &gt; SKILL.md"</code>

### שרת MCP

לאפליקציות שתומכות ב-[Model Context Protocol](https://modelcontextprotocol.io). שואלים במילים רגילות: "מה יושב על פורט 3000?", "למה nginx נעצר ב-web1?". ב-Claude Code מוסיפים אותו כך:

```bash
claude mcp add witr -- witr mcp
```

ברוב האפליקציות האחרות מוסיפים אותו בהגדרות. הרשומה השנייה שואלת מכונה אחרת, דרך התחברות ה-SSH שכבר משמשת אתכם (עם מפתח, כי האפליקציה לא יכולה להקליד סיסמה):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

השרת מציע שלושה כלים, `explain`, `list` ו-`down`, וכולם רק קוראים. הוא לא פותח שום פורט, אף פעם לא מציג משתני סביבה, ויש לו ההרשאות של המשתמש שמריץ את האפליקציה. האפליקציה כן רואה שורות פקודה, ואלה מכילות לפעמים סיסמאות או טוקנים. [עוד על השרת](../docs/reference.md#mcp-server).

### הערה לפרויקט שלכם

<details>
<summary dir="rtl">מה לכתוב ב-<code>AGENTS.md</code> או ב-<code>CLAUDE.md</code>, כדי שסוכנים יחשבו על witr</summary>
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

הקובץ [llms.txt](../llms.txt) מפרט את התיעוד של witr כ-Markdown פשוט.

<a id="4-using-witr-in-github-actions"></a>

## ב-GitHub Actions

הפעולה [setup-witr](https://github.com/marketplace/actions/setup-witr) מתקינה את witr ב-runners של Linux, macOS ו-Windows. כשבדיקה נכשלת כי משהו כבר תופס את הפורט שלה, הלוג אומר מה זה:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

התוספת <code dir="ltr">|| true</code> מונעת מ[קוד היציאה](#קודי-יציאה) של witr עצמו להכשיל את השלב. ל-setup-witr יש [מתכונים נוספים](https://github.com/pranshuparmar/setup-witr#recipes), כמו הצגת מה שמשימה השאירה רץ ב-runner באירוח עצמי.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## לעיון מהיר

### אפשרויות

```text
witr <name>                  ההתאמה הקרובה ביותר; עם -x, --exact רק השם המלא
  -o, --port <number>        מי משתמש בפורט הזה
  -p, --pid <number>         התהליך הזה
  -f, --file <path>          מי מחזיק את הקובץ הזה
  -c, --container <name>     הקונטיינר הזה
      --short, --tree, --verbose, --warnings, --env, --json     כמה מידע מקבלים
  -i, --interactive          פתיחת לוח הבקרה

witr all                     כל התהליכים, או אלה שעומדים בכל המסננים שנתתם:
                             שם, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              מקובצים לפי מה שהפעיל אותם; עם --tree, כעץ אחד
      --short, --tree, --verbose, --env, --json     כמה מידע מקבלים

witr down                    מה שהסתיים באופן לא תקין ועדיין לא חזר לפעול
witr down <name>             כל מה שבשם הזה ואינו רץ
      --since 1d             רק מה שהסתיים בפרק הזמן הזה
      --short, --verbose, --json     כמה מידע מקבלים

witr skill, witr mcp         לסוכני AI
witr completion <shell>      עבור bash, zsh, fish ו-powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- אפשר לחזור על יעדים ולשלב ביניהם. כולם חוץ מ-<code dir="ltr">--file</code> מקבלים גם רשימה: <code dir="ltr">--port 80,443</code>.
- צבע מופיע רק בטרמינל. הדגל <code dir="ltr">--no-color</code> או המשתנה `NO_COLOR` מכבים אותו, והדגל <code dir="ltr">--force-color</code> משאיר אותו גם בצינור (pipe), עבור `less -R` או [fzf](../docs/reference.md#fzf-and-skim).
- תהליך ששמו כשם אחת הפקודות של witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`) דורש <code dir="ltr">--</code> לפניו: `witr -- down`.

כל האפשרויות מפורטות ב[תיעוד שורת הפקודה](../docs/cli/witr.md) וב-`man witr`.

<a id="81-exit-codes"></a>

### קודי יציאה

<div dir="rtl">

| קוד | משמעות |
|:----:|---------|
| 0 | נמצא, ושום דבר לא נראה חריג |
| 1 | נמצא, עם אזהרות |
| 2 | לא נמצא, או לא רץ, גם כש-witr יודע לומר איך הוא הסתיים. אם ייתכן שהוא רק מוסתר מכם, ההודעה אומרת זאת |
| 3 | הוא קיים, או שייתכן שהוא קיים, אבל המערכת או סביבת ריצה של קונטיינרים לא נותנת לכם לראות אותו, כמו פורט שתהליך של משתמש אחר מחזיק: נסו שוב עם `sudo` |
| 4 | קלט לא תקין, או שכמה תוכנות מתאימות באותה מידה |
| 5 | משהו נכשל, או שסביבת ריצה של קונטיינרים, דיסק רשת או `lsof` של macOS לא ענו בזמן |
| 6 | נמצא, אבל אי אפשר להתחקות אחר מה שהפעיל אותו |

</div>

כשיש כמה יעדים, הקוד החמור ביותר קובע; 6 מדורג מעל 1 ומתחת לכל השאר. הפקודה `witr all` מסתיימת בקוד 0 בכל פעם שהיא רצה, אלא אם היעדים שקיבלה לא מתאימים לשום דבר (2, או 3 כשייתכן שהם מוסתרים). הפקודה `witr down` מסתיימת בקוד 1 כשמשהו הסתיים באופן לא תקין ועדיין לא חזר לפעול, בקוד 0 כשאין דבר כזה, ובקוד 2 כשאין שום דבר בשם שניתן לה.

<a id="82-standard-output-sections"></a>

### אזהרות והערות

**אזהרות** הן סימנים לכך שמשהו לא תקין. בגללן קוד היציאה הוא 1, או 6 כשאי אפשר להתחקות אחר מה שהפעיל את התהליך:

- תהליך זומבי או תהליך עצור
- יותר מ-5 הפעלות מחדש אוטומטיות
- אין מאחוריו מנהל שירותים או מנהל תהליכים
- התהליך שהפעיל אותו כבר הסתיים
- תוכנה שנמחקה מאז שהתחילה לרוץ, או שרצה מתיקייה זמנית
- המשתנה `LD_PRELOAD` או <code dir="ltr">DYLD_*</code> מוגדר, והוא יכול להזריק ספרייה

**הערות** הן דברים שכדאי לדעת אבל הם רגילים: ריצה כ-root, האזנה בכל הממשקים, קונטיינר בלי בדיקת תקינות (healthcheck), ריצה של יותר מ-90 יום, ו[עוד כמה](../docs/reference.md#warnings-and-notes).

החלק [קריאת הדוח](../docs/reference.md#reading-the-report) עובר על כל שורה.

<a id="83-json-output"></a>

### JSON

הדגל <code dir="ltr">--json</code> עובד עם כל תצוגה. זה הפלט של `witr --port 5000 --json`, רק עם השדות שעונים על רוב השאלות:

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

השדה `Source` הוא מה שמנהל את התהליך, ו-`Ancestry` הוא השרשרת שהפעילה אותו, מהתהליך הראשון ועד לתהליך הזה.

גם חיפוש שאין לו תשובה אחת ברורה מחזיר JSON: <code dir="ltr">{Target, Error}</code>, עם `Matches` כשיש כמה אפשרויות לבחור מהן, `Suggestions` למה שאולי התכוונתם אליו, ו-`NotRunning` לאופן שבו זה הסתיים. לכל רשומה ברשימה הזו יש `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` או `ended`), `Chain` של מה שהוביל לכך, ו-`LastOutput` משלה. [כל המבנים](../docs/reference.md#json-shapes) מפורטים עם השדות שלהם.

הפלט הוא חוזה:

- **השמות, הטיפוסים והמשמעויות של השדות לא משתנים.** גרסאות חדשות רק מוסיפות שדות, לכן התעלמו מאלה שאינכם מכירים. כל שינוי אחר יצוין במפורש בהערות השחרור.
- **הניסוח יכול להשתנות.** הסתמכו על שדות ועל קודי יציאה, לא על הטקסט של שגיאות, הערות, אזהרות או תיאורים.
- **כל מסמך מציין את הסכמה שלו.** השדה הראשון, <code dir="ltr">$schema</code>, הוא הכתובת של [JSON Schema](https://json-schema.org) שאומרת מה המשמעות של כל שדה.
- **חסר זה לא אפס.** מספר ש-witr לא הצליח לקרוא מושמט; 0 הוא 0 אמיתי, עם [יוצא מן הכלל](../docs/reference.md#json-shapes) אחד. רשימה שאין בה דבר היא <code dir="ltr">[]</code> או מושמטת, אף פעם לא `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## פלטפורמות

ב-**Linux**, על מעבדי x86_64, arm64, loong64, x86 של 32 סיביות ו-ARM של 32 סיביות (ARMv6 ואילך). ב-**macOS, Windows ו-FreeBSD**, על x86_64 ו-arm64.

כל סוגי החיפוש עובדים בארבע המערכות, וכך גם השרשרת, מנהלי השירותים והתהליכים, הקונטיינרים, התחברויות SSH, הסוקטים, Git, האזהרות, JSON ולוח הבקרה. השאר תלוי במה שהמערכת מציעה:

<div dir="rtl">

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| למה משהו לא רץ, `witr down` | ✅ | ✅ | ◐ | ◐ | ב-Windows: בלי הפלט האחרון. ב-FreeBSD: שירות שמסתיים מעצמו, או ש-root עוצר אותו בלי `sudo`, לא משאיר רישום |
| איך הסתיימה הריצה הקודמת | ✅ | ✅ | ✅ | ◐ | ב-FreeBSD: קונטיינרים בלבד |
| משימות cron | ✅ | ✅ | – | ✅ | Windows: משימות של מתזמן המשימות אינן מזוהות ככאלה |
| תזמונים | ✅ | ✅ | – | – | טיימרים של systemd, מרווחי זמן ולוחות זמנים של launchd |
| הגדרת הפעלה מחדש | ✅ | ✅ | ✅ | – | ההגדרה <code dir="ltr">Restart=</code>, KeepAlive, פעולות השחזור. של קונטיינרים: בכל המערכות |
| מספר ההפעלות מחדש | ✅ | ◐ | ◐ | ◐ | ב-Linux: שירותים וקונטיינרים. בשאר: קונטיינרים |
| מיקום הלוגים | ✅ | ✅ | ◐ | ✅ | ב-Windows: ה-Event Viewer, לא הקבצים שהתהליך כותב אליהם |
| משתני סביבה | ✅ | ◐ | ◐ | ✅ | ב-macOS וב-Windows, אלה של תוכנות מוגנות נשמרים פרטיים |
| נעילות קבצים | ✅ | ✅ | – | ✅ | ב-FreeBSD: גרסה 13.2 ואילך |
| קבצים פתוחים (<code dir="ltr">--verbose</code>) | ✅ | ◐ | ◐ | ◐ | ב-macOS: המספר ועשרת הראשונים. בשאר: המספר |
| מי התחבר והפעיל אותו, כמו עם `sudo` | ✅ | – | – | ✅ | |
| באיזה מפתח השתמשו בהתחברות SSH | ✅ | ◐ | – | ✅ | עם `sudo`; ב-macOS גם עם <code dir="ltr">--verbose</code> |
| סשן של tmux או screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, יכולות מוגברות (capabilities) | ✅ | – | – | – | |
| השהיה, שינוי עדיפות (renice) וסיגנלים | ✅ | ✅ | ◐ | ✅ | ב-Windows: אין ניתוק (hang up) או קטיעה (interrupt), והפעולה Terminate זהה ל-Kill |

</div>

✅ כן &nbsp; ◐ חלקית &nbsp; – לא

קונטיינרים: Docker, Podman, nerdctl ו-Kubernetes בכל המערכות; Colima ב-Linux וב-macOS; Incus, LXC ו-LXD ב-Linux; jails ב-FreeBSD; ה-`container` של Apple ב-macOS.

<a id="92-permissions-note"></a>

### הרשאות

הכלי witr עובד בלי root, אבל המערכת עשויה להסתיר ממנו תהליכים של משתמשים אחרים. כשזה משפיע על התשובה, witr אומר זאת, ו-`sudo` (או טרמינל שהופעל כמנהל מערכת, Administrator) מראה בדרך כלל את השאר.

- **השגיאה `sudo: witr: command not found`:** הפקודה sudo לא מחפשת בתיקייה שבה witr נמצא. השתמשו במקום זאת ב-<code dir="ltr">sudo "$(command -v witr)"</code>.
- **בתוך קונטיינר,** ייתכן שגם root לא יראה תהליכים של משתמשים אחרים. הפעילו את הקונטיינר עם <code dir="ltr">--cap-add SYS_PTRACE</code>.
- **כדי לדעת למה משהו לא רץ ב-Linux,** צריך לקרוא את יומן המערכת (journal), וזה דורש `sudo`, או חברות בקבוצה `adm` או `systemd-journal`.

מה שכל מערכת מסתירה מתואר ב[מה witr יכול לראות](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**עכשיו אתם יודעים למה זה רץ. ולמה ההוא לא.**

האם witr טעה, או לא ידע לענות? [פתחו issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
שאלות ורעיונות יתקבלו בברכה ב-[Discussions](https://github.com/pranshuparmar/witr/discussions), וקוד ב-[pull requests](../CONTRIBUTING.md).

&rlm;[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [אבטחה](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [סביבת התנסות](https://pranshuparmar.github.io/witr/?lang=he) &nbsp;·&nbsp; [מכונת Linux אמיתית](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
