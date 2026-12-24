<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · **עברית** · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>זהו תרגום של [קובץ ה-README באנגלית](../README.md), שהוא גרסת המקור ועשוי להיות עדכני יותר.</sub>

# witr

### למה זה רץ?
התחקו אחר כל תהליך, פורט, קונטיינר או קובץ, עד לשרשרת המדויקת שהפעילה אותו.<br>
פקודה אחת, פלט JSON קריא למכונה, או [ממשק TUI אינטראקטיבי](#5-מצב-אינטראקטיבי-tui).

[![הגרסה האחרונה](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![פעולת setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![פלטפורמות](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-תמיכה-בפלטפורמות) <br> [![מנהלי חבילות](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr ב-Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="מקום ראשון בין מאגרי Go של החודש ב-Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="מקום ראשון ב-Show HN של החודש ב-Hacker News, דצמבר 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - למה זה רץ? התחקות אחר תהליך, פורט, קונטיינר או קובץ. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ כל התהליכים בבת אחת עם [**‎`witr all`‎**](#69-כל-התהליכים-witr-all) &nbsp;·&nbsp; 🤖 [**סוכני AI**](#3-שימוש-ב-witr-עם-סוכני-ai-לכתיבת-קוד) עם JSON ומיומנות &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-שימוש-ב-witr-ב-github-actions) עם setup-witr

### 🎮 [**נסו את witr בדפדפן ←**](https://pranshuparmar.github.io/witr/?lang=he)
*חקרו שרת Linux מדומה במדריך צעד אחר צעד או בארגז חול חופשי, בלי צורך בהתקנה.*<br>
*או הריצו את witr האמיתי על [**מכונת Linux אמיתית בתוך לשונית הדפדפן שלכם**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=he"><img width="1232" alt="ממשק ה-TUI האינטראקטיבי של witr; הפקודה witr all --listening --summary --tree, שמראה מה הפעיל כל תהליך מאזין; הפקודה witr --port 5000 --short, שמתחקה אחר פורט עד node דרך PM2; ו-workflow של GitHub Actions שמשתמש ב-setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**מטרה**](#1-מטרה) • [**התקנה**](#2-התקנה) • [**סוכני AI**](#3-שימוש-ב-witr-עם-סוכני-ai-לכתיבת-קוד) • [**GitHub Actions**](#4-שימוש-ב-witr-ב-github-actions) • [**TUI**](#5-מצב-אינטראקטיבי-tui)
<br>
[**דוגמאות**](#6-דוגמאות-פלט) • [**דגלים**](#7-דגלים-ואפשרויות) • [**התנהגות הפלט**](#8-התנהגות-הפלט) • [**פלטפורמות**](#9-תמיכה-בפלטפורמות) • [**נותני חסות**](#10-נותני-חסות)

</div>

---

## 1. מטרה

הכלי **witr** נועד לענות על שאלה אחת:

> **למה זה רץ?**

כשמשהו רץ במערכת, תמיד יש לכך סיבה. לעיתים קרובות היא עקיפה, או מפוזרת על פני מנהלי תהליכים (supervisors), קונטיינרים, שירותים ומעטפות (shells).

הכלים הקיימים (‎`ps`‎, ‎`top`‎, ‎`lsof`‎, ‎`ss`‎, ‎`systemctl`‎, ‎`docker ps`‎) מראים _מה_ רץ, ומשאירים לכם להסיק _למה_ מתוך שילוב הפלטים שלהם.

הכלי **witr** הופך את הסיבה הזו למפורשת. פורטים, שירותים, קונטיינרים וקבצים ממופים כולם בחזרה ל-**PID**, ו-witr עונה על השאלות:

1. מה רץ?
2. מה הפעיל את זה?
3. מה מנהל את זה?
4. לאיזה הקשר זה שייך?
5. מה עוד רץ במערכת הזו, ולמה?

התשובה מגיעה כדוח אחד קריא לבני אדם, כ-JSON עבור סקריפטים וסוכני AI, או ב**לוח בקרה TUI אינטראקטיבי**.

```bash
witr node                 # why is this node process running?
witr --port 8080          # what is holding port 8080, and why?
witr --pid 1234 --tree    # its ancestry and children as a tree
witr --container redis    # a container, across Docker, Podman, Kubernetes and more
witr all --summary --tree # every process on the machine, and why each one runs
witr --port 8080 --json   # the same answer for scripts and AI agents
witr                      # browse everything in the interactive TUI
```

הכלי witr רק קורא מידע, ואין בו טלמטריה. הוא עוצר או משנה תהליך רק כשאתם מורים לו לעשות זאת בתצוגה האינטראקטיבית.

> 📖 סקרנים לדעת איך נולד witr? [קראו את הסיפור](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. התקנה

הכלי witr מופץ כקובץ בינארי סטטי יחיד עבור Linux, macOS, FreeBSD ו-Windows. החל מגרסה 0.4.0, לכל קובץ שגרסה מפרטת בקובץ ה-‎`SHA256SUMS`‎ שלה יש גם [אישור בנייה](https://github.com/pranshuparmar/witr/attestations): רשומה חתומה לכך שתהליך השחרור של witr עצמו בנה אותו. החלק [התקנה ידנית](#23-התקנה-מקוד-מקור-והתקנה-ידנית) מראה כיצד לבדוק אותו.

הוא ארוז גם על ידי הפצות ומנהלי חבילות רבים (המצב העדכני ב-[Repology](https://repology.org/project/witr/versions)); חבילות של הקהילה עשויות לפגר אחרי הגרסאות ב-GitHub.

> [!TIP]
> אם אתם משתמשים במנהל חבילות (Homebrew, Conda, Winget וכו'), מומלץ להתקין דרכו כדי לקבל עדכונים בקלות. אחרת, סקריפט ההתקנה הוא הדרך המהירה ביותר להתחיל.

---

### 2.1 התקנה מהירה

#### Unix (Linux, macOS & FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>פרטי הסקריפט</summary>

הסקריפט יבצע את הפעולות הבאות:
- יזהה את מערכת ההפעלה (‎`linux`‎, ‎`darwin`‎ או ‎`freebsd`‎)
- יזהה את ארכיטקטורת המעבד (‎`amd64`‎ או ‎`arm64`‎; ב-Linux גם ‎`loong64`‎, ‎`386`‎ עבור x86 של 32 סיביות, ו-‎`armv6`‎ עבור ARM של 32 סיביות, כולל ARMv7)
- יוריד את הקובץ הבינארי ואת דפי ה-man מהגרסה האחרונה
- יאמת אותם מול קובץ ה-‎`SHA256SUMS`‎ של הגרסה, ויעצור אם אין התאמה
- יתקין את הקובץ הבינארי ב-‎`/usr/local/bin/witr`‎
- יתקין את דפי ה-man (‎`witr.1`‎ ודף לכל תת-פקודה, כמו ‎`witr-all.1`‎) ב-‎`/usr/local/share/man/man1/`‎

ב-FreeBSD הסקריפט צריך את ‎`bash`‎ ואת ‎`curl`‎, שאינם כלולים במערכת הבסיס: הריצו קודם ‎`pkg install bash curl`‎, או התקינו את witr באמצעות ‎`pkg install witr`‎ (ראו בהמשך).

כדי להתקין במיקום אחר, כמו ‎`~/.local`‎ (בלי צורך ב-sudo), הגדירו את ‎`INSTALL_PREFIX`‎ עבור ‎`bash`‎:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>פרטי הסקריפט</summary>

הסקריפט יבצע את הפעולות הבאות:
- יזהה את ארכיטקטורת המעבד (‎`amd64`‎ או ‎`arm64`‎)
- יוריד את קובץ ה-zip של הגרסה האחרונה
- יאמת אותו מול קובץ ה-‎`SHA256SUMS`‎ של הגרסה, ויעצור אם אין התאמה
- יחלץ את ‎`witr.exe`‎ אל ‎`%LocalAppData%\witr\bin`‎
- יוסיף את התיקייה הזו למשתנה ‎`PATH`‎ של המשתמש

</details>

---

### 2.2 מנהלי חבילות

<details>
<summary><strong>APT (Debian, Ubuntu והפצות נגזרות)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


אפשר להתקין את **witr** ממאגר ה-apt שלו עצמו, שבו כל גרסה חדשה זמינה מיד (Debian 11 ו-Ubuntu 20.04 ואילך, והפצות נגזרות; amd64, arm64, loong64, i386 ו-armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

לאחר מכן, ‎`sudo apt upgrade`‎ שומר אותו מעודכן. המאגר הוא חלק מהגרסאות של witr ב-GitHub, והוא מכיל רק את הגרסה האחרונה. הכלי apt בודק כל הורדה מול רשימת החבילות החתומה של הגרסה.

גם Debian ו-Ubuntu עצמן אורזות את **witr** (Ubuntu 26.04 ומעלה, Debian testing ו-sid), וכך גם הפצות נגזרות כמו Kali Linux, Devuan ו-Raspbian. כל מהדורה של הפצה נשארת עם גרסת witr שאיתה יצאה, ולכן החבילה הזו עשויה לפגר בכמה גרסאות:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS & Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


אפשר להתקין את **witr** באמצעות [Homebrew](https://brew.sh/) ב-macOS או ב-Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


אפשר להתקין את **witr** באמצעות [MacPorts](https://www.macports.org/) ב-macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux & Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


אפשר להתקין את **witr** באמצעות [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) או [pixi](https://pixi.prefix.dev/latest/) ב-macOS, ב-Linux וב-Windows:

```bash
conda install -c conda-forge witr
# alternatively using mamba
mamba install -c conda-forge witr
# alternatively using pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


ב-Arch Linux ובהפצות נגזרות, התקינו מ[חבילת ה-AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# alternatively using paru
paru -S witr-bin
# or use your preferred AUR helper
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


אפשר להתקין את **witr** באמצעות [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (חוצה פלטפורמות)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


אפשר להתקין את **witr** ב-FreeBSD מ[ה-port ב-FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# or
pkg install sysutils/witr
```

או בנו אותו מעץ ה-Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


אפשר להתקין את **witr** באמצעות [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


אפשר להתקין את **witr** באמצעות [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


אפשר להתקין את **witr** מ[מאגר AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


אפשר להתקין את **witr** מ[מאגר GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS & Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

אפשר להתקין את **witr** מ-[nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Try it in a temporary shell
nix-shell -p witr

# Or install it into your profile
nix profile install nixpkgs#witr
```

ב-NixOS, הוסיפו אותו להגדרות המערכת שלכם:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (ה-overlay של gentoo-zh)</strong></summary>
<br>


ב-Gentoo, הכלי **witr** נמצא ב-overlay הקהילתי [gentoo-zh](https://github.com/microcai/gentoo-zh) ([החבילה](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), ונבנה מקוד המקור:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

החבילה מסומנת כגרסת בדיקה (testing); במערכת יציבה, אשרו אותה קודם:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux & Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות [aqua](https://aquaproj.github.io/):

```bash
# Add package
aqua g -i pranshuparmar/witr

# Install the packages aqua.yaml lists
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# on mise older than 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS & Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

אפשר להתקין את **witr** באמצעות ‎`pkgm`‎ של [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>חבילות בנויות מראש (deb, rpm, apk)</strong></summary>
<br>

הכלי **witr** מספק חבילות בפורמטים המקוריים של הפצות Linux המרכזיות: קובצי ‎`.deb`‎, ‎`.rpm`‎ ו-‎`.apk`‎ עבור amd64, arm64, loong64, x86 של 32 סיביות (‎`386`‎) ו-ARM של 32 סיביות (‎`armv6`‎, שרץ גם על ARMv7) ב[דף הגרסאות ב-GitHub](https://github.com/pranshuparmar/witr/releases/latest). שמות הקבצים כוללים את מספר הגרסה, ולכן הפקודות הבאות מאתרות את העדכני ביותר בקובץ ה-‎`SHA256SUMS`‎ של הגרסה ובודקות מולו את הקובץ שהורד:

```bash
FORMAT=deb   # deb, rpm or apk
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

לאחר מכן התקינו אותה:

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

ב-ARM וב-x86 של 32 סיביות:

- מערכת של 32 סיביות יכולה לרוץ על קרנל של 64 סיביות, כמו Raspberry Pi OS של 32 סיביות בדגמים חדשים יותר. במקרה כזה ‎`uname -m`‎ מציג את הארכיטקטורה של הקרנל, ולכן הגדירו בעצמכם ‎`ARCH="armv6"`‎ או ‎`ARCH="386"`‎.
- הפצת Alpine מקבלת רק חבילות שנבנו בדיוק לארכיטקטורה שלה, ולכן מהדורת ה-ARMv7 שלה דוחה את חבילת ה-‎`armv6`‎. השתמשו שם בסקריפט ההתקנה.
</details>

---

### 2.3 התקנה מקוד מקור והתקנה ידנית

<details>
<summary><strong>Go (חוצה פלטפורמות)</strong></summary>
<br>

אפשר להתקין את הגרסה האחרונה ישירות מקוד המקור:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

נדרשת גרסת Go 1.26 ומעלה. הפקודה מתקינה את ‎`witr`‎ ב-‎`$(go env GOBIN)`‎, או ב-‎`$(go env GOPATH)/bin`‎ כשהמשתנה הזה לא מוגדר, והתיקייה הזו צריכה להיות ב-‎`PATH`‎ שלכם.
</details>

<details>
<summary><strong>התקנה ידנית</strong></summary>
<br>

אם אתם מעדיפים התקנה ידנית, בצעו את הצעדים הפשוטים הבאים בהתאם לפלטפורמה שלכם:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Determine OS and Architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Download the binary, under the name SHA256SUMS lists it by, and SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verify checksum (Optional; stop here if it doesn't say OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# With the GitHub CLI, also check that witr's release workflow built it (witr 0.4.0 and later)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Rename and install
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Install the man pages (Optional): witr.1 and one per subcommand, such as witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Cleanup
rm SHA256SUMS
```

אם אתם מפיצים את witr כחלק ממוצר משלכם, צרפו אליו את ‎`witr-licenses.txt`‎ מאותה גרסה: הקובץ מכיל את נוסחי הרישיונות של witr ושל כל מה שמובנה בו. החבילות וקובצי ה-zip של Windows כבר כוללים אותו.

**Windows (PowerShell)**

```powershell
# 1. Determine Architecture
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Download the zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verify checksum (Optional; stop here if it doesn't say OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# With the GitHub CLI, also check that witr's release workflow built it (witr 0.4.0 and later)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Extract the zip into a folder of its own
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Install to local bin directory
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Add to User Path (Persistent)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Cleanup
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 הרצה ללא התקנה

<details>
<summary><strong>Nix</strong></summary>
<br>

אם אתם משתמשים ב-Nix, אפשר להריץ את **witr** בלי להתקין, מהחבילה הבנויה מראש של nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

או לבנות אותו מקוד המקור באמצעות ה-flake של witr עצמו:

```bash
nix run github:pranshuparmar/witr -- --help
```

כדי להתקין במקום זאת את מה שה-flake בונה בפרופיל שלכם, יחד עם דפי ה-man וההשלמה האוטומטית למעטפת:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

אם אתם משתמשים ב-[pixi](https://pixi.prefix.dev/latest/), אפשר להריץ בלי התקנה ב-Linux, ב-macOS או ב-Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

אם אתם משתמשים ב-[pkgx](https://pkgx.sh/), אפשר להריץ בלי התקנה ב-macOS או ב-Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 פעולות נוספות

<details>
<summary><strong>אימות ההתקנה</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS and FreeBSD
```
</details>

<details>
<summary><strong>השלמה אוטומטית במעטפת</strong></summary>
<br>

הכלי ‎`witr`‎ משלים את תתי-הפקודות והדגלים שלו, מזהי PID של תהליכים רצים עבור ‎`--pid`‎ ו-‎`--parent`‎, פורטים מאזינים עבור ‎`--port`‎, וערכים של ‎`witr all --source`‎. חבילות ה-deb, ה-rpm וה-apk, Homebrew וה-flake של Nix מתקינים את הסקריפטים ל-Bash, ל-Zsh ול-Fish; אחרת, הוסיפו את השורה המתאימה למעטפת שלכם:

עבור **Bash** (נדרשת החבילה ‎`bash-completion`‎; ב-macOS השתמשו ב-Zsh, או ב-‎`bash`‎ של Homebrew עם ‎`bash-completion@2`‎)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

עבור **Zsh**

השורה הראשונה מפעילה את ‎`compinit`‎; השמיטו אותה אם קובץ ה-‎`~/.zshrc`‎ שלכם כבר מריץ אותו.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

עבור **Fish**
```fish
witr completion fish | source
# To make it permanent:
witr completion fish > ~/.config/fish/completions/witr.fish
```

עבור **PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# To make it permanent:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

אם לאחר מכן מופיעה בחלונות חדשים הודעה שלפיה הרצת סקריפטים מושבתת, אפשרו את הפרופיל שלכם באמצעות ‎`Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`‎.
</details>

<details>
<summary><strong>הסרת ההתקנה</strong></summary>
<br>

אם התקנתם באמצעות מנהל חבילות (Homebrew, Conda וכו'), השתמשו בפקודת ההסרה שלו (למשל ‎`brew uninstall witr`‎). אם התקנתם ממאגר ה-apt של witr, הסירו גם את שני הקבצים שלו:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

כדי להסיר לחלוטין התקנה של **witr** שבוצעה בסקריפט או ידנית:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

אם התקנתם עם ‎`INSTALL_PREFIX`‎, השתמשו בתיקייה הזו במקום ‎`/usr/local`‎ (בלי ‎`sudo`‎ אם התיקייה שייכת לכם).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Remove the install directory from your User PATH
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. שימוש ב-witr עם סוכני AI לכתיבת קוד

סוכני AI לכתיבת קוד (Claude Code, Codex, Cursor ואחרים) נתקלים שוב ושוב בפורטים תפוסים, בשרתי פיתוח שנשארו רצים ובקונטיינרים מבלבלים, ומשרשרים ‎`lsof`‎, ‎`ps`‎, ‎`netstat`‎ ו-‎`docker ps`‎ כדי להבין מה קורה. הכלי witr עונה בפקודה אחת:

- הדגל **‎`--json`‎** מדפיס את הדוח המלא, וחיפוש שנכשל מודפס כ-‎`{Target, Error}`‎. הפקודה ‎`witr all --json`‎ עושה את אותו הדבר לכל התהליכים, או לכל אלה שתואמים שם או מסנן. ראו [8.3 פלט JSON](#83-פלט-json).
- **קודי היציאה** מראים מה קרה בלי צורך לנתח טקסט. קוד יציאה ‎`1`‎ פירושו שהתהליך נמצא ויש לו אזהרות; זה לא כישלון של witr. ראו [8.1 קודי יציאה](#81-קודי-יציאה).
- **תיעוד לסוכנים:** הקובץ [llms.txt](../llms.txt) מפרט את כל הדפים כ-Markdown פשוט, והדף [witr לעומק](../docs/reference.md) מכיל את הכללים המדויקים, את כל מבני ה-JSON ואת מה שכל מערכת מסתירה.

הוסיפו הערה קצרה כמו זו להנחיות הסוכן בפרויקט שלכם (‎`AGENTS.md`‎, ‎`CLAUDE.md`‎ או קובץ דומה):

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

### מיומנות רשמית לסוכנים

להנחיה מקיפה יותר, התקינו את המיומנות (skill) הרשמית: היא מסבירה לסוכן איזו פקודה מתאימה לכל מצב, איך לקרוא את ה-JSON ואת קודי היציאה, ומורה לו לשאול לפני שהוא עוצר משהו ש-witr מוצא. עדיין צריך להתקין את הקובץ הבינארי ‎`witr`‎.

- **ב-Claude Code:** הריצו ‎`/plugin marketplace add pranshuparmar/witr`‎, ואחר כך ‎`/plugin install witr@witr`‎.
- **בסוכנים אחרים שקוראים Agent Skills, או בהתקנה ידנית:** העתיקו את [‎`plugins/witr/skills/witr`‎](../plugins/witr/skills/witr) לתיקיית המיומנויות (skills) של הסוכן (ב-Claude Code: ‎`~/.claude/skills/`‎).

---

## 4. שימוש ב-witr ב-GitHub Actions&nbsp;[![פעולת setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

משימות CI נכשלות לעיתים קרובות מסיבות ש-witr מסביר בפקודה אחת, כמו פורט ששרת משלב קודם עדיין תופס, או תהליכים שמצטברים על runner באירוח עצמי.

הפעולה [setup-witr](https://github.com/pranshuparmar/setup-witr) מתקינה ומאמתת את witr ב-runners של Linux, macOS ו-Windows. לדוגמה, כדי להסביר פורט תפוס כששלב נכשל:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

התוספת ‎`|| true`‎ מונעת מקוד היציאה של witr עצמו להכשיל את השלב (ראו [8.1 קודי יציאה](#81-קודי-יציאה)).

ב-runner באירוח עצמי, הפקודה ‎`witr all`‎ מציגה אילו תהליכים המשימה השאירה רצים, ומה הפעיל כל אחד מהם. היא מסתיימת בקוד 0 בכל פעם שהיא רצה, ולכן אין צורך ב-‎`|| true`‎:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

ב[קובץ ה-README של setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) יש מתכונים נוספים, כמו שמירת תמונת מצב של כל התהליכים יחד עם תוצאות המשימה.

---

## 5. מצב אינטראקטיבי (TUI)

הרצת ‎`witr`‎ בלי ארגומנטים, או עם ‎`-i`‎, פותחת לוח בקרה חי בטרמינל. הוסיפו יעד כדי לפתוח אותו שם: ‎`witr -i nginx`‎, ‎`witr -i --port 5432`‎, ‎`witr -i --container web`‎ או ‎`witr -i --file <path>`‎.

- **לשונית Processes**: כל התהליכים, עם מיון וחיפוש, ולצידם המקור והשושלת של התהליך המסומן.
- **לשונית Ports**: פורטים מאזינים והתהליכים שמחזיקים בהם; ‎`a`‎ מציג את כל הסוקטים.
- **לשונית Containers**: קונטיינרים רצים מכל סביבות הריצה ש-witr מוצא, ברשימה אחת.
- **לשונית Locks**: נעילות קבצים בכל המערכת; ‎`a`‎ מוסיף את כל הקבצים הפתוחים. לא זמינה ב-Windows.
- **פרטים**: מקש Enter פותח את הדוח המלא, עם תהליכי בן, קבצים פתוחים ומשתני סביבה.
- **פעולות**: הריגה (kill), סיום (terminate), ניתוק (hang up), קטיעה (interrupt), השהיה, חידוש או renice של תהליך, אחרי אישור שמציין את שמו. הכלי witr לא יפעל על עצמו, וגם לא על המעטפת והטרמינל שהוא רץ בהם. ב-Windows אין ניתוק או קטיעה.

כל לשונית מתרעננת מעצמה כל 3 שניות, ולעיתים רחוקות יותר כשהמכונה עמוסה מכדי לעמוד בקצב. הצבעים מתאימים את עצמם לטרמינל בהיר או כהה.

### מקשים

| היכן | מקשים |
|-------|------|
| בכל מקום | ‎`1`‎–‎`4`‎ מעבר בין לשוניות (‎`1`‎–‎`3`‎ ב-Windows); ‎`/`‎ חיפוש בלשונית הנוכחית אחר שורות שמכילות את כל המילים שהוקלדו, בכל סדר (‎`python 8000`‎); ‎`q`‎ או Esc חזרה או יציאה; Ctrl+C תמיד יוצא |
| רשימות | ↑/↓ או ‎`j`‎/‎`k`‎ תזוזה; Enter פותח את השורה; Tab, ←/→ או ‎`h`‎/‎`l`‎ מעבר בין הרשימה לחלונית הצד שלה; ‎`a`‎ פותח את הפעולות (Processes), או מציג את כל הסוקטים (Ports) או את כל הקבצים הפתוחים (Locks) |
| מיון (לחיצה נוספת הופכת את הסדר) | ב-Processes: ‎`p`‎ PID, ‎`n`‎ שם, ‎`u`‎ משתמש, ‎`c`‎ מעבד, ‎`m`‎ זיכרון, ‎`t`‎ זמן התחלה · ב-Ports: ‎`p`‎ פורט, ‎`t`‎ פרוטוקול, ‎`n`‎ כתובת, ‎`s`‎ מצב · ב-Containers: ‎`i`‎ מזהה, ‎`n`‎ שם, ‎`r`‎ סביבת ריצה, ‎`g`‎ אימג', ‎`s`‎ סטטוס · ב-Locks: ‎`p`‎ PID, ‎`n`‎ תהליך, ‎`t`‎ סוג, ‎`m`‎ מצב, ‎`f`‎ נתיב |
| פרטי תהליך | ↑/↓ גלילה; Tab, ←/→ או ‎`h`‎/‎`l`‎ מעבר בין הדוח למשתני הסביבה; ‎`a`‎ פותח את הפעולות |
| פעולות (אחרי ‎`a`‎) | ‎`k`‎ הריגה (kill), ‎`t`‎ סיום (terminate), ‎`h`‎ ניתוק (hang up, SIGHUP), ‎`i`‎ קטיעה (interrupt, SIGINT, כמו Ctrl+C), ‎`p`‎ השהיה, ‎`r`‎ חידוש, ‎`n`‎ renice; ואז ‎`y`‎ מאשר, ו-‎`n`‎ או Esc מבטלים. פעולת renice מבקשת במקום זאת ערך nice (בין −20 ל-19) |

גם העכבר עובד: לחיצה בוחרת, לחיצה כפולה פותחת, ולחיצה על כותרת עמודה ממיינת לפיה.

---

## 6. דוגמאות פלט

> 💡 מעדיפים ללמוד תוך כדי עשייה? הדוגמאות האלה לקוחות מהשרת המדומה ב[מדריך האינטראקטיבי בדפדפן](https://pranshuparmar.github.io/witr/?lang=he), שבו אפשר להריץ אותן בעצמכם. ואם אתם רוצים את witr האמיתי, יש [מכונת Linux אמיתית בלשונית הדפדפן שלכם](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 שאילתה לפי שם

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

### 6.2 פלט מקוצר

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 פלט עץ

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

העץ כולל את תהליכי הבן הישירים של היעד (עד 10).

---

### 6.4 התאמות מרובות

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

הכלי witr שואל רק כשההתאמות הן תוכנות נפרדות. כשאחת מהן הפעילה את האחרות, כמו שרת שמפעיל את תהליכי ה-worker שלו, הוא מסביר אותה ומציין את השאר:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

הדגלים ‎`--port`‎ ו-‎`--file`‎ עושים את אותו הדבר. הפקודה ‎`witr all nginx`‎ מסבירה כל אחד מהתהליכים.

שמות מותאמים כתת-מחרוזות, ולכן ‎`ssh`‎ מוצא גם כל ‎`sshd`‎; הפקודה ‎`witr ssh -x`‎ מתאימה רק לשם המלא. הכללים המדויקים מופיעים בחלק [איתור תהליך](../docs/reference.md#finding-a-process).

---

### 6.5 שאילתה לפי קובץ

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

הדגל ‎`--file`‎ מוצא את התהליכים שמחזיקים קובץ פתוח: קובץ נעילה, קובץ לוג, תוכנה שרצה (זו הסיבה להודעה "Text file busy"), או השרת שמאחורי סוקט Unix.

---

### 6.6 שאילתה לפי קונטיינר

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

הפקודה מחפשת קונטיינר לפי שם, מזהה, אימג', פקודה או פרויקט/שירות של Compose, בכל סביבות הריצה ש-witr מוצא. כשהקונטיינר רץ בתוך מכונה וירטואלית (Docker Desktop, מכונת Podman, ה-‎`container`‎ של Apple), witr מציג במקום זאת את המידע כפי שסביבת הריצה רואה אותו.

---

### 6.7 קלטים מרובים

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

אפשר לחזור על דגלי יעד ולשלב ביניהם, וכל מצבי הפלט עובדים עם כמה יעדים. יעד שנכשל מציג את השגיאה שלו בחלק משלו.

---

### 6.8 אזהרות, פלט מפורט ו-JSON

הדוח הרגיל מסתיים בהערות ובאזהרות, אם יש כאלה. הערות הן עובדות שכדאי לדעת ושהן רגילות בתהליכים רבים, כמו ריצה כ-root (ראו 6.6). אזהרות הן סימנים לכך שמשהו לא תקין, ובגללן witr מסתיים בקוד ‎`1`‎. הדגל ‎`--warnings`‎ מציג רק את ההערות והאזהרות:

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

כאן Node.js עודכן בזמן ש-PM2 המשיך לרוץ, ולכן PM2 עדיין רץ על העותק הישן.

<details>
<summary><strong><code>--verbose</code></strong>: מוסיף לדוח הרגיל נתוני מעבד, זיכרון וקלט/פלט, קבצים פתוחים ונעילות, מתארי קבצים, תהליכונים ותהליכי בן</summary>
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
<summary><strong><code>--json</code></strong>: אותו דוח, עבור סקריפטים וסוכני בינה מלאכותית (מקוצר)</summary>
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

החלק [8.3 פלט JSON](#83-פלט-json) מפרט על מה סקריפטים יכולים להסתמך.
</details>

---

### 6.9 כל התהליכים (`witr all`)

הפקודה ‎`witr all`‎ מסבירה את כל התהליכים שרצים ברגע נתון, או את כל אלה שתואמים שם או מסנן. הדגל ‎`--summary`‎ מציג את כל המכונה במבט אחד, ומקבץ את התהליכים לפי מה שהפעיל כל אחד מהם:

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
<summary><strong><code>--summary --tree</code></strong>: כל התהליכים כעץ אחד, עם ציון של מה שהפעיל אותם</summary>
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

בלי ‎`--summary`‎, כל תהליך מקבל דוח משלו, או ‎`--short`‎, ‎`--tree`‎, ‎`--warnings`‎ (רק תהליכים עם אזהרות) או ‎`--env`‎. כמה שימושים:

```bash
witr all nginx                      # every nginx process, not only the one that started the rest
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

הכלי witr לא שומר היסטוריה: שמירת תמונות מצב והשוואה ביניהן הן באחריותכם. המסננים מפורטים ב-[7.1](#71-witr-all).

---

## 7. דגלים ואפשרויות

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

- **שמות** מותאמים כתת-מחרוזות, קודם בשמות התהליכים, ובשורות הפקודה רק כשאין תהליך בשם הזה.
- **רשימות**: הדגלים ‎`--pid`‎, ‎`--port`‎ ו-‎`--container`‎ מקבלים גם ערכים מופרדים בפסיקים (‎`--pid 1234,5678`‎). הדגל ‎`--file`‎ מקבל נתיב אחד לכל דגל, כי נתיב עשוי להכיל פסיק.
- **בלי יעד** נפתח ה-TUI. בסקריפט, בצינור או ב-CI, או עם מצב פלט כמו ‎`--json`‎, מתקבלת במקום זאת שגיאה (קוד יציאה ‎`4`‎).
- **צבע** משמש רק בטרמינל. הדגל ‎`--no-color`‎ או משתנה הסביבה ‎`NO_COLOR`‎ מכבים אותו. הדגל ‎`--force-color`‎ משאיר אותו גם בצינור, עבור תוכנת דפדוף (‎`witr nginx --force-color | less -R`‎) או עבור התצוגה המקדימה של [fzf או skim](../docs/reference.md#fzf-and-skim).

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

- חזרה על מסנן מתאימה לכל אחד מהערכים שלו (‎`--user root --user www-data`‎); מסננים שונים חייבים להתאים כולם.
- ערך ריק (‎`--pid "$PID"`‎ כש-‎`PID`‎ לא מוגדר) הוא שגיאה, ואף פעם לא מסנן שמתאים בשקט לכל דבר.
- הדגל ‎`--container`‎ דורש שתהליכי הקונטיינר ירוצו על המארח הזה (Linux, FreeBSD). לקונטיינר בתוך מכונה וירטואלית (Docker Desktop, macOS, Windows) השתמשו ב-‎`witr --container <name>`‎.
- הכלי witr עצמו ותהליכוני הקרנל לא נכללים. תהליכים שלא ניתן לקרוא מפורטים בסוף.

---

## 8. התנהגות הפלט

### 8.1 קודי יציאה

| קוד | משמעות |
|------|---------|
| 0 | תקין: התהליך נמצא, ללא אזהרות (ייתכן שיש לו הערות) |
| 1 | אזהרות: התהליך נמצא, אבל יש לו אזהרה אחת או יותר |
| 2 | לא נמצא: אין תהליך, שירות או קונטיינר תואם, או שאין כזה שמותר לכם לראות (במקרה כזה ההודעה מציינת זאת) |
| 3 | הרשאה נדחתה: אין מספיק הרשאות, או שסביבת ריצה של קונטיינרים מסרבת לתת לכם גישה (נסו שוב עם sudo; ראו [9.2](#92-הערה-על-הרשאות)) |
| 4 | קלט לא תקין: ארגומנטים שגויים, או שכמה תוכנות נפרדות תואמות |
| 5 | שגיאה פנימית: אירע כשל לא צפוי, או שסביבת ריצה של קונטיינרים לא ענתה בזמן |
| 6 | הסיבה לא ידועה: התהליך נמצא, אבל אי אפשר להתחקות אחר מה שהפעיל אותו (האזהרות שלו מסבירות למה) |

כשיש כמה יעדים, התוצאה החמורה ביותר קובעת. המצב "הסיבה לא ידועה" מדורג מעל אזהרות, אבל מתחת לכל כישלון (2 עד 5).

הפקודה ‎`witr all`‎ מסתיימת בקוד ‎`0`‎ בכל פעם שהיא רצה, עם אזהרות או בלעדיהן. היא מסתיימת בקוד ‎`2`‎ כשהשמות, ‎`--pid`‎, ‎`--port`‎, ‎`--file`‎ או ‎`--container`‎ שלה לא תואמים שום דבר (‎`3`‎ כשייתכן שמה שביקשתם מוסתר מכם), ‎`4`‎ בקלט שגוי, ו-‎`5`‎ או ‎`3`‎ כשאינה יכולה לקרוא את רשימת התהליכים.

---

### 8.2 חלקי הפלט הרגיל

| חלק | מה הוא מציג |
|---------|---------------|
| **תהליך (Process)** | שם, PID, משתמש, פקודה, זמן התחלה ומצב תקינות (‎`zombie`‎, ‎`stopped`‎, ‎`high-cpu`‎, ‎`high-mem`‎). כשזה רלוונטי: הפעלות מחדש עם מדיניות ההפעלה מחדש, הקונטיינר עם האימג', הפורטים ופרויקט ה-Compose שלו, ואיך התהליך מוגבל (AppArmor, SELinux, App Sandbox, elevated, …) |
| **למה הוא קיים (Why It Exists)** | שרשרת התהליכים שהובילה לתהליך הזה. הסימון ‎`? (original parent exited)`‎ מראה היכן חסרה חוליה, במקום לייחס את ההפעלה לתהליך שאימץ אותו |
| **מקור (Source)** | מה הפעיל או מנהל את התהליך, עם קובץ היחידה, התזמון והגדרת ההפעלה מחדש, אם יש כאלה |
| **לוגים (Logs)** | היכן לקרוא את הלוגים שלו: הקבצים שהפלט שלו נכתב אליהם, או הפקודה שמציגה אותם, כמו ‎`journalctl -u nginx.service`‎ |
| **הקשר** | תיקיית העבודה, מאגר ה-Git והענף, והסוקטים: קודם המאזינים, ואחריהם החיבורים בצורה ‎`local → remote`‎ |
| **הערות (Notes)** | עובדות שהן רגילות בתהליכים רבים |
| **אזהרות (Warnings)** | סימנים לכך שמשהו לא תקין |

#### מקור (Source)

הכלי witr מציין מקור עיקרי אחד:

- יחידת systemd, משימת launchd, שירות של Windows או שירות rc.d של FreeBSD
- קונטיינר (Docker, Podman, Kubernetes ואחרים), או ארגז חול של Snap/Flatpak (Linux)
- מנהל תהליכים (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- משימת cron
- סשן SSH, עם כתובת ה-IP המרוחקת והטרמינל
- מעטפת אינטראקטיבית, עם סשן ה-tmux או ה-screen שלה
- הערך ‎`unknown`‎, כשהתהליך שהפעיל אותו כבר הסתיים ושום דבר אחר לא מסביר אותו

הגדרות ההפעלה מחדש (‎`Restart=`‎ של systemd, ה-KeepAlive של launchd, פעולות השחזור של שירות Windows, המדיניות של קונטיינר) מוצגות כפי שהן שמורות. הן לא מבטיחות שתהליך שנהרג יחזור לפעול.

#### אזהרות (Warnings)

כל אחת מהן גורמת ל-witr להסתיים בקוד ‎`1`‎ (או ‎`6`‎ כשאי אפשר להתחקות אחר מה שהפעיל את התהליך):

- תהליך זומבי (defunct) או תהליך עצור
- שירות או קונטיינר שהופעלו מחדש יותר מ-5 פעמים
- אין מנהל תהליכים או מנהל שירותים מוכר
- תהליך האב המקורי הסתיים
- קובץ ההפעלה נמצא בתיקייה זמנית, או נמחק מאז שהתהליך התחיל
- מוגדר ‎`LD_PRELOAD`‎ (Linux, FreeBSD) או ‎`DYLD_*`‎ (macOS), שיכולים להזריק ספרייה

#### הערות (Notes)

הן לא משנות את קוד היציאה:

- ריצה כ-root, או עם יכולות מוגברות (capabilities) (Linux)
- האזנה בכל הממשקים
- תיקיית עבודה חריגה (‎`/tmp`‎, ‎`/var/tmp`‎, או ‎`/`‎ בלי מנהל שירותים)
- ניצול של יותר משעתיים של זמן מעבד, שימוש ביותר מ-1 GB של זיכרון, או ריצה של יותר מ-90 יום
- לקונטיינר שלו לא מוגדרת בדיקת תקינות (healthcheck)
- תהליך מושהה (Windows)

ב[קריאת הדוח](../docs/reference.md#reading-the-report) מוסבר כל חלק בפירוט.

---

### 8.3 פלט JSON

הדגל ‎`--json`‎ מיועד לסקריפטים ולכלים, והפלט שלו הוא חוזה:

- **יציב:** שמות השדות, המשמעות שלהם והטיפוסים שלהם. גרסאות חדשות עשויות להוסיף שדות, לכן התעלמו משדות שאינכם מכירים.
- **לא חלק מהחוזה:** סדר השדות, רווחים, וניסוח ההודעות (‎`Error`‎, ‎`Note`‎, ‎`Notes`‎, ‎`Description`‎, אזהרות). הסתמכו על שדות ועל קודי יציאה, לא על משפטים.
- **ערכים ריקים** עשויים להופיע כ-‎`null`‎, כרשימה ריקה, או להיות מושמטים. מספר שהושמט הוא מספר ש-witr לא הצליח לקרוא או שהמערכת לא מספקת; 0 הוא 0 אמיתי.
- **שינויים שוברים** נכללים רק בגרסה שהערות השחרור שלה מציינות אותם במפורש.

| פקודה | פלט |
|---------|--------|
| ‎`witr <target> --json`‎ | הדוח המלא: ‎`Target`‎, ‎`Process`‎, ‎`Ancestry`‎, ‎`Source`‎, ‎`Warnings`‎, ‎`Notes`‎ ושאר השדות. משתני הסביבה לא נכללים: השתמשו ב-‎`--env --json`‎ |
| ‎`--short`‎, ‎`--tree`‎, ‎`--warnings`‎ או ‎`--env`‎ עם ‎`--json`‎ | רק החלק הזה של הדוח |
| חיפוש שנכשל | ‎`{Target, Error}`‎, ובנוסף ‎`Matches`‎ כשכמה תוכנות תואמות |
| כמה יעדים | רשימה, רשומה אחת לכל יעד, בסדר שבו ניתנו |
| ‎`witr all --json`‎ | ‎`{CapturedAt, Hostname, …, Processes, Errors, Notes}`‎; עם ‎`--summary`‎ מופיע ‎`Sources`‎ במקום ‎`Processes`‎, ועם ‎`--summary --tree`‎ מופיע ‎`Tree`‎ |

ב[מבני JSON](../docs/reference.md#json-shapes) מפורטים כולם במלואם.

---

## 9. תמיכה בפלטפורמות

- ב-**Linux**: x86_64, arm64, loong64, x86 של 32 סיביות, ARM של 32 סיביות (ARMv6 ואילך)
- ב-**macOS, Windows ו-FreeBSD**: x86_64, arm64

### 9.1 טבלת תאימות תכונות

#### בכל המערכות

| תכונה | Linux | macOS | Windows | FreeBSD | הערות |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| חיפוש לפי שם, PID, פורט, קובץ או קונטיינר | ✅ | ✅ | ✅ | ✅ | כמה בבת אחת, בכל שילוב |
| כל התהליכים בבת אחת (‎`witr all`‎) | ✅ | ✅ | ✅ | ✅ | |
| שושלת, תהליכי אב שהסתיימו | ✅ | ✅ | ✅ | ✅ | |
| שורת פקודה, זמן התחלה, תיקיית עבודה | ✅ | ✅ | ✅ | ✅ | |
| מאגר Git וענף | ✅ | ✅ | ✅ | ✅ | |
| פורטים מאזינים, חיבורים | ✅ | ✅ | ✅ | ✅ | |
| פורטים ממופים של קונטיינרים | ✅ | ✅ | ✅ | ✅ | משויכים לקונטיינר שמאחוריהם |
| מנהל שירותים | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows Services, rc.d; עם קובץ היחידה, קובץ ה-plist, מפתח הרישום (registry) או סקריפט ה-rc |
| מנהלי תהליכים | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM ואחרים |
| קונטיינרים | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl ו-Kubernetes (crictl) באמצעות הפקודות שלהם עצמם; Colima ב-Linux וב-macOS; Incus, LXC ו-LXD ב-Linux; jails ב-FreeBSD; ה-‎`container`‎ של Apple ב-macOS |
| סשני SSH | ✅ | ✅ | ✅ | ✅ | |
| מעבד, זיכרון, מצב תקינות | ✅ | ✅ | ✅ | ✅ | |
| איך התהליך מוגבל | ✅ | ✅ | ✅ | ✅ | AppArmor או SELinux; App Sandbox, hardened runtime; רמת שלמות (integrity level); Capsicum, תווית MAC |
| אזהרות והערות, פלט JSON | ✅ | ✅ | ✅ | ✅ | |
| הלשוניות Processes, Ports ו-Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### תלוי במערכת

| תכונה | Linux | macOS | Windows | FreeBSD | הערות |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| משימות cron | ✅ | ✅ | ❌ | ✅ | |
| תזמונים | ✅ | ✅ | ❌ | ❌ | טיימרים של systemd, מרווחי זמן ולוחות זמנים של launchd |
| הגדרת הפעלה מחדש | ✅ | ✅ | ✅ | ❌ | ההגדרה ‎`Restart=`‎ של systemd, ה-KeepAlive של launchd, פעולות השחזור של Windows. מדיניות ההפעלה מחדש של קונטיינר מוצגת בכל המערכות |
| מספר הפעלות מחדש | ✅ | ⚠️ | ⚠️ | ⚠️ | שירותי systemd ב-Linux, קונטיינרים בכל המערכות. ב-FreeBSD, רק קונטיינרי Podman של root שמחפשים עם ‎`--container`‎ |
| מיקום הלוגים | ✅ | ✅ | ⚠️ | ✅ | ב-Windows: ה-Event Viewer עבור שירותים, אבל לא הקבצים שתהליך כותב אליהם |
| ארגז חול של Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| שם הסשן של tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| משתני סביבה | ✅ | ⚠️ | ⚠️ | ✅ | ב-macOS, המשתנים של התוכנות של המערכת עצמה נשמרים פרטיים, וב-Windows אלה של תהליכים מוגנים |
| יכולות מוגברות (capabilities) | ✅ | ❌ | ❌ | ❌ | |
| קבצים פתוחים (‎`--verbose`‎) | ✅ | ⚠️ | ⚠️ | ⚠️ | ב-macOS: המספר ועשרת הראשונים. ב-Windows וב-FreeBSD: המספר בלבד |
| נעילות קבצים, לשונית Locks | ✅ | ✅ | ❌ | ✅ | ב-macOS: חלק מהתיקיות דורשות גישה מלאה לדיסק (Full Disk Access). ב-FreeBSD: גרסה 13.2 ואילך |
| פעולות על תהליכים (TUI) | ✅ | ✅ | ⚠️ | ✅ | ב-Windows: הפעולה Terminate זהה ל-Kill, ואין ניתוק (hang up) או קטיעה (interrupt) |

✅ תמיכה מלאה | ⚠️ תמיכה חלקית | ❌ לא זמין

### 9.2 הערה על הרשאות

הכלי witr עובד גם בלי root, אבל המערכת עשויה להסתיר ממנו תהליכים של משתמשים אחרים. כשזה משפיע על התשובה, witr מודיע על כך (לעיתים קרובות עם קוד יציאה ‎`3`‎), והרצה שלו עם ‎`sudo`‎, או מטרמינל שפועל **כמנהל מערכת** (Administrator) ב-Windows, מציגה את השאר:

```bash
sudo witr [your arguments]
```

- **השגיאה ‎`witr: command not found`‎ עם sudo:** הפקודה sudo לא מחפשת בתיקייה שבה נמצא witr (לעיתים קרובות ‎`~/go/bin`‎). ציינו את הנתיב המלא: ‎`sudo "$(command -v witr)" [your arguments]`‎.
- **בתוך קונטיינר**, גם root בדרך כלל לא יכול לראות תהליכים של משתמשים אחרים. הפעילו את הקונטיינר עם ‎`--cap-add SYS_PTRACE`‎.
- **ב-macOS**, חלק מתהליכי המערכת נשארים פרטיים גם עם sudo. בנוסף, macOS 27 מסתירה סוקטים של משתמשים אחרים מעותק של witr שנחתם מחדש, או מ-witr שרץ בתוך tmux שנבנה על ידי Homebrew. במקרה כזה witr מודיע על כך, ועם sudo רואים אותם.
- **קונטיינרים תחת sudo**: הכלי witr פונה ל-Podman או ל-nerdctl במצב rootless שלכם, וגם לאלה של root.

> [!WARNING]
> אל תאפשרו לאף אחד להריץ את witr עם ‎`sudo`‎ בלי סיסמה, אלא אם הייתם סומכים עליו עם הרשאות root: המצב האינטראקטיבי שלו יכול לעצור או להשהות כל תהליך.

מה שכל מערכת מסתירה, והאופן שבו witr מריץ תוכנות עזר כ-root, מתוארים בחלק [מה witr יכול לראות](../docs/reference.md#what-witr-can-see).

---

## 10. נותני חסות

תודה מיוחדת לאנשים שתמכו ב-**witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
