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
*חקרו שרת Linux מדומה במדריך צעד אחר צעד או בארגז חול חופשי, בלי צורך בהתקנה.*

<a href="https://pranshuparmar.github.io/witr/?lang=he"><img width="1232" alt="ממשק ה-TUI האינטראקטיבי של witr; הפקודה witr all --listening --summary --tree, שמסבירה כל תהליך מאזין ומה גורם לו להמשיך לרוץ; והפקודה witr --port 5000 --short, שמתחקה אחר פורט עד node דרך PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

כשמשהו רץ במערכת, בין אם זה תהליך, שירות או משהו שתופס פורט, תמיד יש לכך סיבה. לעיתים קרובות הסיבה הזו עקיפה, לא מובנת מאליה, או מפוזרת על פני כמה שכבות, כמו מנהלי תהליכים (supervisors), קונטיינרים, שירותים או מעטפות (shells).

הכלים הקיימים (‎`ps`‎, ‎`top`‎, ‎`lsof`‎, ‎`ss`‎, ‎`systemctl`‎, ‎`docker ps`‎) חושפים מצב ומטא-דאטה. הם מראים _מה_ רץ, אבל משאירים למשתמש להסיק _למה_, על ידי הצלבה ידנית של הפלט מכמה כלים.

הכלי **witr** הופך את הקשר הסיבתי הזה למפורש. פורטים, שירותים, קונטיינרים וקבצים ממופים כולם בחזרה ל-**PID**, ו-witr עונה על השאלות:

1. מה רץ?
2. איך זה הופעל?
3. מה גורם לזה להמשיך לרוץ?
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
- יזהה את ארכיטקטורת המעבד (‎`amd64`‎, ‎`arm64`‎, או ‎`loong64`‎ ב-Linux)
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


אפשר להתקין את **witr** מהמאגרים הרשמיים של Debian ו-Ubuntu (Ubuntu 26.04 ומעלה, Debian sid ואילך), וגם בהפצות נגזרות כמו Kali Linux, Devuan ו-Raspbian:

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

הכלי **witr** מספק חבילות בפורמטים המקוריים של הפצות Linux המרכזיות: קובצי ‎`.deb`‎, ‎`.rpm`‎ ו-‎`.apk`‎ עבור amd64, arm64 ו-loong64 ב[דף הגרסאות ב-GitHub](https://github.com/pranshuparmar/witr/releases/latest). שמות הקבצים כוללים את מספר הגרסה, ולכן הפקודות הבאות מאתרות את העדכני ביותר בקובץ ה-‎`SHA256SUMS`‎ של הגרסה ובודקות מולו את הקובץ שהורד:

```bash
FORMAT=deb   # deb, rpm or apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# To make it permanent, add the above line to your $PROFILE
```
</details>

<details>
<summary><strong>הסרת ההתקנה</strong></summary>
<br>

אם התקנתם באמצעות מנהל חבילות (Homebrew, Conda וכו'), השתמשו בפקודת ההסרה שלו (למשל ‎`brew uninstall witr`‎).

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

סוכני AI לכתיבת קוד (Claude Code, Codex, Cursor ואחרים) נתקלים שוב ושוב בפורטים שכבר תפוסים, בשרתי פיתוח שנשארו רצים ובקונטיינרים מבלבלים, ועוקפים אותם בשרשור של ‎`lsof`‎, ‎`ps`‎, ‎`netstat`‎ ו-‎`docker ps`‎. הכלי witr עונה על אותן שאלות בפקודה אחת, ושני דברים הופכים אותו לנוח לשימוש עבור סוכן:

- הדגל **‎`--json`‎** מדפיס את הדוח המלא (התהליך, שרשרת השושלת שלו, המקור שהפעיל אותו וכל האזהרות), וחיפוש שנכשל מודפס כ-‎`{Target, Error}`‎. הפקודה ‎`witr all --json`‎ עושה את אותו הדבר לכל התהליכים בבת אחת, או לכל אלה שתואמים שם או מסנן. כל מבני הפלט מפורטים ב-[8.3 פלט JSON](#83-פלט-json).
- **קודי היציאה** מראים מה קרה בלי צורך לנתח טקסט (ראו [8.1 קודי יציאה](#81-קודי-יציאה)). קוד יציאה ‎`1`‎ פירושו שהתהליך נמצא ויש לו אזהרות; זה לא כישלון.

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

משימות CI נכשלות לעיתים קרובות מסיבות ש-witr מסביר בפקודה אחת: פורט שכבר תפוס על ידי קונטיינר שירות (service container) או על ידי שרת ששלב קודם השאיר רץ, תהליכים שמצטברים על runner באירוח עצמי, או תהליך בנייה שמפעיל משהו לא צפוי.

הפעולה [setup-witr](https://github.com/pranshuparmar/setup-witr) מתקינה את witr ב-runners של Linux, macOS ו-Windows, ומאמתת אותו מול סכומי הביקורת של הגרסה, ומגרסה 0.4.0 ואילך גם מול אישורי הבנייה החתומים שלה. לדוגמה, כדי להסביר פורט תפוס כששלב נכשל:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

התוספת ‎`|| true`‎ מונעת מקוד היציאה של witr עצמו להכשיל את השלב (ראו [8.1 קודי יציאה](#81-קודי-יציאה)).

ב-runner באירוח עצמי, הפקודה ‎`witr all`‎ מציגה אילו תהליכים המשימה השאירה רצים, ולמה כל אחד מהם עדיין שם. היא מסתיימת בקוד 0 בכל פעם שהיא רצה, ולכן אין צורך ב-‎`|| true`‎:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

בקובץ ה-README של setup-witr יש מתכונים נוספים, כמו שמירת תמונת מצב של כל התהליכים יחד עם תוצאות המשימה.

---

## 5. מצב אינטראקטיבי (TUI)

הרצת ‎`witr`‎ בלי ארגומנטים, או עם ‎`-i`‎, פותחת לוח בקרה חי בטרמינל, עם לשוניות לתהליכים, לפורטים, לקונטיינרים ולנעילות קבצים (ב-Windows אין לשונית Locks). הוסיפו יעד כדי לפתוח אותו ממוקד ביעד הזה: ‎`witr -i -p 1234`‎ בוחר את ה-PID הזה, ‎`witr -i nginx`‎ מסנן את רשימת התהליכים, והדגלים ‎`-o 5432`‎, ‎`-c web`‎ או ‎`-f /path`‎ פותחים את הלשונית Ports, Containers או Locks, מסוננת לפי היעד.

### תכונות עיקריות:
- **לשונית Processes**: רשימה חיה של כל התהליכים, עם מיון וסינון, והשושלת של התהליך המסומן בחלונית צד.
- **לשונית Ports**: הפורטים המאזינים (או, עם ‎`a`‎, כל הפורטים), והתהליכים שמחזיקים בהם בחלונית צד. מקש Enter פותח את התהליך הבעלים, או את הקונטיינר שהפורט ממופה אליו.
- **לשונית Containers**: קונטיינרים רצים מכל סביבות הריצה ש-witr מוצא (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, ה-jails של FreeBSD, ה-‎`container`‎ של Apple) ברשימה אחת, ולכל אחד תצוגת פרטים.
- **לשונית Locks**: נעילות קבצים בכל המערכת; ‎`a`‎ מוסיף את כל הקבצים הפתוחים. הערה מציינת מה הסריקה לא הצליחה לכסות, כמו נעילות של משתמשים אחרים כשאין sudo.
- **פרטי תהליך**: עץ השושלת המלא, תהליכי בן, משתני סביבה, תיקיית עבודה, סוקטים, קבצים פתוחים ועוד.
- **פעולות על תהליכים**: הריגה (kill), סיום (terminate), השהיה, חידוש או renice, מהרשימה או ממסך הפרטים (‎`a`‎); חלון האישור מציין קודם את התהליך המדויק. הכלי witr לא יפעל על עצמו, וגם לא על המעטפת, ה-‎`sudo`‎, ה-tmux או הטרמינל שהוא רץ תחתם.
- **ערכת צבעים מסתגלת**: הצבעים מותאמים לרקע בהיר או כהה של הטרמינל; ‎`NO_COLOR`‎ או ‎`--no-color`‎ מכבים אותם.
- **רענון אוטומטי**: כל לשונית מתרעננת מעצמה כל 3 שניות, ובתדירות נמוכה יותר כשהמערכת בעומס.

### מקשים

| היכן | מקשים |
|-------|------|
| בכל מקום | `1`–`4` מעבר בין לשוניות (‎`1`‎–‎`3`‎ ב-Windows); ‎`/`‎ חיפוש בלשונית הנוכחית (Enter או Esc יוצאים מתיבת החיפוש); ‎`q`‎ או Esc ליציאה, ו-Ctrl+C תמיד יוצא |
| רשימות | ↑/↓ תזוזה; Enter פותח את התהליך המסומן, את התהליך שמחזיק בפורט, או את הקונטיינר; Tab, Shift+Tab, ←/→ או ‎`h`‎/‎`l`‎ מעבר בין הרשימה לחלונית הצד שלה (בלשוניות Processes ו-Ports); ‎`a`‎ פותח את הפעולות (Processes), מחליף בין LISTEN ל-ALL (Ports) או מציג את כל הקבצים הפתוחים (Locks) |
| מיון (לחיצה נוספת הופכת את הסדר) | ב-Processes: ‎`p`‎ PID, ‎`n`‎ שם, ‎`u`‎ משתמש, ‎`c`‎ מעבד, ‎`m`‎ זיכרון, ‎`t`‎ זמן התחלה · ב-Ports: ‎`p`‎ פורט, ‎`t`‎ פרוטוקול, ‎`n`‎ כתובת, ‎`s`‎ מצב · ב-Containers: ‎`i`‎ מזהה, ‎`n`‎ שם, ‎`r`‎ סביבת ריצה, ‎`g`‎ אימג', ‎`s`‎ סטטוס · ב-Locks: ‎`p`‎ PID, ‎`n`‎ תהליך, ‎`t`‎ סוג, ‎`m`‎ מצב, ‎`f`‎ נתיב |
| פרטי תהליך | ↑/↓ גלילה; ←/→, ‎`h`‎/‎`l`‎ או Tab מעבר בין הפרטים למשתני הסביבה; ‎`a`‎ פותח את הפעולות; Esc, ‎`q`‎ או Backspace חזרה |
| פעולות (אחרי ‎`a`‎) | `k` הריגה (kill), ‎`t`‎ סיום (terminate), ‎`p`‎ השהיה, ‎`r`‎ חידוש, ‎`n`‎ renice; ואז ‎`y`‎ מאשר, ו-‎`n`‎ או Esc מבטלים. פעולת renice מבקשת במקום זאת ערך nice (בין −20 ל-19): Enter מחיל אותו, Esc מבטל |

גם העכבר עובד: לחיצה על שורה בוחרת אותה, לחיצה כפולה פותחת אותה, לחיצה על כותרת עמודה ממיינת לפיה, וגלגלת העכבר גוללת.

---

## 6. דוגמאות פלט

> 💡 מעדיפים ללמוד תוך כדי עשייה? הדוגמאות האלה לקוחות מהשרת המדומה ב[מדריך האינטראקטיבי בדפדפן](https://pranshuparmar.github.io/witr/?lang=he), שבו אפשר להריץ אותן בעצמכם, בלי צורך בהתקנה.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

הערה: _תצוגת העץ כוללת את תהליכי הבן הישירים של היעד (עד 10) ומדגישה את תהליך היעד._

---

### 6.4 התאמות מרובות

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

שמות מותאמים כתת-מחרוזות, ולכן ‎`ssh`‎ מוצא גם כל ‎`sshd`‎. הפקודה ‎`witr ssh -x`‎ מתאימה רק לשם המלא (או לארגומנט שלם), ו-‎`witr all ssh`‎ מסבירה כל התאמה (ראו [6.9](#69-כל-התהליכים-witr-all)).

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
```

הדגל ‎`--file`‎ מוצא את התהליכים שמחזיקים קובץ פתוח: קובץ נעילה, קובץ לוג, צינור בעל שם (named pipe), או השרת שמאחורי סוקט Unix (השרת והחיבורים שהוא קיבל, לא הלקוחות שלו).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

אפשר לחזור על דגלי יעד ולשלב ביניהם, התוצאות מוצגות בסדר שבו הקלדתם אותם, וכל מצבי הפלט עובדים עם כמה יעדים. יעד שנכשל מציג את השגיאה שלו בחלק משלו.

---

### 6.8 אזהרות, פלט מפורט ו-JSON

האזהרות מופיעות בסוף הדוח הרגיל (ראו 6.6). הדגל ‎`--warnings`‎ מציג רק אותן:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

כל מבני ה-JSON מפורטים ב-[8.3 פלט JSON](#83-פלט-json).
</details>

---

### 6.9 כל התהליכים (`witr all`)

הפקודה ‎`witr all`‎ מסבירה את כל התהליכים שרצים ברגע נתון, עם אותה תשובה ש-witr נותן לתהליך יחיד. שמות ומסננים מצמצמים אותה לתהליכים התואמים, וכל מצבי הפלט עובדים איתה. הדגל ‎`--summary`‎ מציג את כל המכונה במבט אחד, ומקבץ את התהליכים לפי מה שגורם לכל אחד מהם להמשיך לרוץ:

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

השילוב ‎`--summary --tree`‎ משרטט את כל התהליכים כעץ אחד, ומציין מה הפעיל כל תהליך בכל מקום שבו זה משתנה:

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

בלי ‎`--summary`‎, כל תהליך מקבל את הפלט של הפקודה הראשית מתחת לקו מפריד, כמו בקלטים מרובים: הדוח המלא, או ‎`--short`‎ (שורה אחת לכל תהליך), ‎`--tree`‎, ‎`--warnings`‎ (רק תהליכים עם אזהרות) או ‎`--env`‎. כמה שימושים:

```bash
witr all nginx                      # every nginx process, where witr nginx would ask you to pick one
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

ארגומנטים מיקומיים הם שמות של תהליכים, שמותאמים כתת-מחרוזות. תהליך נמצא קודם לפי השם שלו, ולפי שורת הפקודה שלו (שם של סקריפט, ארגומנט) רק כשאין תהליך בשם הזה. הדגל ‎`--exact`‎ מתאים לשם שלם, או לארגומנט שלם או לרכיב שלם בנתיב (‎`app.py`‎ ב-‎`/srv/app.py`‎).

הדגלים ‎`--pid`‎, ‎`--port`‎ ו-‎`--container`‎ מקבלים גם רשימות מופרדות בפסיקים (‎`--pid 1234,5678`‎); הדגל ‎`--file`‎ מקבל נתיב אחד לכל דגל, כי נתיב עשוי להכיל פסיק.

הדגל ‎`--container`‎ מתאים לשם של קונטיינר, לאימג', לפקודה, לפרויקט או לשירות של Compose, או למזהה שלו (או לתחילית של 4 תווים לפחות). כשרק קונטיינרים עצורים תואמים, witr מציין את שמותיהם (קוד יציאה ‎`2`‎). כל סביבת ריצה מקבלת 10 שניות לענות; כשאחת מהן לא עונה ושום דבר אחר לא תואם, witr מודיע שאינו יכול לקבוע (קוד יציאה ‎`5`‎), ולא שאין קונטיינר כזה.

בלי יעד, witr פותח את ה-TUI. בלי טרמינל (סקריפט, צינור, CI), או עם מצב פלט כמו ‎`--json`‎ אבל בלי יעד, הוא מסתיים בקוד ‎`4`‎ ומבקש יעד במקום זאת; גם ‎`-i`‎ יחד עם מצב פלט מסתיים בקוד ‎`4`‎.

צבע משמש רק כשהפלט הוא טרמינל. הדגל ‎`--no-color`‎, או משתנה סביבה ‎`NO_COLOR`‎ עם ערך כלשהו, מכבים אותו, גם ב-TUI.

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

- ארגומנטים מיקומיים הם שמות של תהליכים, ומותאמים כמו בפקודה הראשית.
- חזרה על מסנן מתאימה לכל אחד מהערכים שלו (‎`--user root --user www-data`‎); מסננים שונים חייבים להתאים כולם. ערך ריק (‎`--pid "$PID"`‎ כש-‎`PID`‎ לא מוגדר) הוא שגיאה (קוד יציאה ‎`4`‎), ואף פעם לא מסנן שמתאים בשקט לכל דבר.
- שמות, ‎`--pid`‎, ‎`--port`‎, ‎`--file`‎ ו-‎`--container`‎ בוחרים את התהליכים מראש, כך ש-‎`witr all nginx`‎ עולה בערך כמו ‎`witr nginx`‎.
- הדגל ‎`--container`‎ לוקח את כל התהליכים בקונטיינר. הוא דורש שהם ירוצו על המארח הזה (Linux, jails של FreeBSD); לקונטיינר בתוך מכונה וירטואלית (Docker Desktop, macOS, Windows) השתמשו ב-‎`witr --container <name>`‎.
- הדגל ‎`--port`‎ מוצא את מה ש-‎`witr --port`‎ מוצא, כולל הקונטיינר שמאחורי פורט ממופה.
- הדגל ‎`--warnings`‎ תמיד מצמצם לתהליכים עם אזהרות, בכל תצוגה; ‎`--summary --tree`‎ משרטט עץ אחד.
- הכלי witr עצמו ותהליכוני הקרנל לא נכללים. תהליכים שלא ניתן לקרוא מפורטים בסוף (‎`Not read`‎), והערת ‎`Note`‎ מציינת מתי מסנן עשוי לפספס תהליכים בגלל היעדר הרשאות גישה, או מציינת ‎`--user`‎ שלא קיים או ‎`--parent`‎ שלא רץ.

---

## 8. התנהגות הפלט

### 8.1 קודי יציאה

הכלי witr מחזיר קודי יציאה בעלי משמעות לשימוש בסקריפטים, בצינורות CI ובניטור:

| קוד | משמעות |
|------|---------|
| 0 | תקין: התהליך נמצא, ללא אזהרות |
| 1 | אזהרות: התהליך נמצא, אבל יש לו אזהרה אחת או יותר |
| 2 | לא נמצא: אין תהליך, שירות או קונטיינר תואם |
| 3 | הרשאה נדחתה: אין מספיק הרשאות (נסו שוב עם sudo; ראו [9.2](#92-הערה-על-הרשאות)) |
| 4 | קלט לא תקין: ארגומנטים שגויים או התאמה לא חד-משמעית |
| 5 | שגיאה פנימית: אירע כשל לא צפוי, או שסביבת ריצה של קונטיינרים לא ענתה בזמן |
| 6 | הסיבה לא ידועה: התהליך נמצא, אבל אי אפשר להתחקות אחר מה שהפעיל אותו (האזהרות שלו מסבירות למה). לא בשימוש ב-Windows, שבה זה מצב שגרתי |

כשיש כמה יעדים, התוצאה החמורה ביותר קובעת. המצב "הסיבה לא ידועה" מדורג מעל אזהרות, אבל מתחת לכל כישלון (2 עד 5).

הפקודה ‎`witr all`‎ מסתיימת בקוד ‎`0`‎ בכל פעם שהיא רצה, כי כמעט בכל מכונה יש תהליך עם אזהרות. היא מסתיימת בקוד ‎`2`‎ כשהשמות, ‎`--pid`‎, ‎`--port`‎, ‎`--file`‎ או ‎`--container`‎ שלה לא תואמים אף תהליך (‎`3`‎ כשייתכן שהתהליך מוסתר מכם), ‎`4`‎ בקלט שגוי, ו-‎`5`‎ (או ‎`3`‎) כשאינה יכולה לקרוא את רשימת התהליכים. עם ‎`--json`‎, הפלט הסטנדרטי (stdout) הוא תמיד מסמך תמונת המצב, והסיבה מופיעה ב-‎`Errors`‎.

#### דוגמת שימוש:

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

### 8.2 חלקי הפלט הרגיל

#### יעד (Target)

מה שהמשתמש שאל עליו.

#### תהליך (Process)

קובץ ההפעלה, PID, משתמש, פקודה, זמן התחלה ומספר ההפעלות מחדש (מ-systemd או מסביבת הריצה של הקונטיינר, יחד עם מדיניות ההפעלה מחדש של הקונטיינר), ולתהליך שרץ בקונטיינר גם הקונטיינר, האימג', הפורטים הממופים ופרויקט ה-Compose שלו. ב-Windows, לצד המשתמש מוצגת רמת השלמות (integrity level) כשהיא אינה הרמה הרגילה, Medium (‎`(elevated)`‎ עבור מנהל מערכת); ב-Linux, שורת ‎`Security`‎ מציגה את פרופיל ה-AppArmor או את הקשר ה-SELinux של תהליך מוגבל.

הזמנים מוצגים באזור הזמן המקומי; המשתנה ‎`TZ`‎ בוחר אזור אחר (‎`Europe/Berlin`‎, או כלל POSIX כמו ‎`UTC+3`‎), למעט ב-Windows.

#### למה הוא קיים (Why It Exists)

שרשרת שושלת סיבתית שמראה איך התהליך נוצר.
זה הערך המרכזי של witr.

כשהתהליך שהפעיל אותו כבר הסתיים, השרשרת מסמנת את השבר ב-‎`? (original parent exited)`‎, במקום לייחס את הפעלתו לתהליך שאימץ אותו.

#### מקור (Source)

המערכת העיקרית שאחראית להפעלת התהליך או לפיקוח עליו (במידת האפשר).

דוגמאות:

- יחידת systemd, עם פרטי תזמון לשירותים שמופעלים על ידי טיימר (Linux)
- שירות launchd, עם פרטי תזמון/טריגר (macOS)
- סשן SSH (עם כתובת ה-IP המרוחקת והטרמינל)
- קונטיינר docker
- מנהל תהליכים (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- משימת cron
- מעטפת אינטראקטיבית (מזהה סשנים של tmux/screen)
- ארגז חול של Snap/Flatpak (Linux)

משימת cron, או תוכנה שמנהל תהליכים דואג שתמשיך לרוץ, מיוחסת ל-cron או לאותו מנהל; התיאור מציין מה מריץ את המנהל (למשל ‎`which systemd runs as cron.service`‎).

שורת **Logs** מציינת היכן לקרוא את הלוגים של המקור: ‎`journalctl`‎ עבור systemd, פקודת ‎`logs`‎ של סביבת הריצה עבור קונטיינר, קובצי הפלט של משימת launchd או ה-unified log, Event Viewer עבור שירותי Windows, ‎`/var/log/messages`‎ עבור rc.d, הלוג של cron, ‎`pm2 logs <app>`‎ או ‎`supervisorctl tail <program>`‎.

נבחר **מקור עיקרי אחד** בלבד. אם תהליך האב המקורי כבר הסתיים ושום דבר בתהליך עצמו (הקונטיינר שלו, יחידת השירות, הסשן או משימת ה-launchd) לא מסביר אותו, המקור הוא ‎`unknown`‎ ולא ניחוש; כשה-init הוא המקור, הוא נשאר ‎`init`‎, עם ציון שה-init רק אימץ את התהליך.

#### הקשר (במידת האפשר)

- תיקיית העבודה
- שם מאגר ה-Git והענף
- סוקטים: קודם המאזינים, כל אחד עם מספר החיבורים שקיבל, ואחריהם שאר הסוקטים; חיבור מוצג כ-‎`local → remote`‎
- האזנה בכתובת ציבורית לעומת פרטית

#### אזהרות (Warnings)

ממצאים שאינם חוסמים:

- התהליך הוא זומבי (defunct) או עצור (מצב T; מושהה ב-Windows)
- התהליך צורך הרבה מעבד (יותר משעתיים של זמן CPU בסך הכול) או הרבה זיכרון (מעל 1GB של RSS)
- התהליך מאזין בממשק ציבורי (0.0.0.0 או ::)
- התהליך רץ כ-root
- יכולות (capabilities) מסוכנות של Linux בתהליך שאינו root (CAP_SYS_ADMIN, CAP_SYS_PTRACE וכו')
- השירות או הקונטיינר הופעלו מחדש יותר מ-5 פעמים
- לא זוהה מנהל תהליכים או מנהל שירותים מוכר
- תהליך האב המקורי הסתיים, ולכן אי אפשר להתחקות אחר מה שהפעיל את התהליך (מוצגת במקום האזהרה הקודמת)
- התהליך רץ כבר יותר מ-90 יום
- התהליך רץ מתיקיית עבודה חשודה (‎`/tmp`‎ או ‎`/var/tmp`‎, או ‎`/`‎ לתהליך שלא הופעל על ידי מנהל שירותים)
- התהליך מריץ קובץ הפעלה מתיקייה זמנית (‎`/tmp`‎, ‎`/var/tmp`‎ או ‎`/dev/shm`‎)
- לקונטיינר לא מוגדרת בדיקת תקינות (healthcheck)
- שם השירות ושם התהליך אינם תואמים (לא חל על שירותי Windows, ששמותיהם אינם שמות של תוכנות)
- התהליך רץ מקובץ בינארי שנמחק
- סימנים להזרקת ספריות (‎`LD_PRELOAD`‎ ב-Linux וב-FreeBSD, ‎`DYLD_*`‎ ב-macOS)

---

### 8.3 פלט JSON

הדגל ‎`--json`‎ מיועד לסקריפטים ולכלים, והפלט שלו הוא חוזה:

- **יציב:** שמות השדות, המשמעות שלהם והטיפוסים שלהם. גרסאות חדשות עשויות להוסיף שדות, לכן התעלמו משדות שאינכם מכירים.
- **לא חלק מהחוזה:** סדר השדות, רווחים, והניסוח של טקסט המיועד לבני אדם (‎`Error`‎, ‎`Note`‎, ‎`Description`‎ והודעות אזהרה). הסתמכו על שדות ועל קודי יציאה, לא על משפטים.
- **ערכים ריקים** עשויים להופיע כ-‎`null`‎, כרשימה ריקה, או להיות מושמטים.
- **שינויים שוברים** (שינוי שם, הסרה או שינוי טיפוס של שדה) נכללים רק בגרסה שהערות השחרור שלה מציינות אותם במפורש. בדיקה מקבעת כל שדה בכל מבנה, כך ששינוי שם בטעות מכשיל את ה-build.

| פקודה | פלט |
|---------|--------|
| `witr <target> --json` | הדוח המלא: ‎`Target`‎, ‎`Process`‎, ‎`Ancestry`‎, ‎`Source`‎, ‎`Warnings`‎ ושאר השדות. משתני הסביבה לא נכללים: השתמשו ב-‎`--env --json`‎ |
| `--short --json` | רשימה של ‎`{PID, Command}`‎ מראש השרשרת ועד התהליך, עם ‎`PPID`‎ ו-‎`ParentExited`‎ במקומות שבהם התהליך שהפעיל אותו כבר הסתיים; הרשומה של התהליך עצמו מציינת גם את ה-‎`Target`‎ שהיא עונה עליו |
| `--tree --json` | `{Target, Ancestry, Children}`, כל אחד מהם רשימה של אותן רשומות |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| קונטיינר שהתהליכים שלו אינם גלויים | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; כאן ‎`Target`‎ הוא תווית טקסט (‎`container <name>`‎ או ‎`port <n>`‎), ולא ‎`{Type, Value}`‎ |
| חיפוש שנכשל | `{Target, Error}`, ובנוסף ‎`Matches`‎ כשהיעד היה לא חד-משמעי |
| כמה יעדים | רשימה של המבנים שלעיל, רשומה אחת לכל יעד, בסדר שבו ניתנו |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. השדה ‎`Processes`‎ מכיל רשומה אחת לכל תהליך, לפי סדר ה-PID, במבנה של המצב שבו השתמשתם (המבנים של ‎`--short`‎, ‎`--tree`‎, ‎`--warnings`‎ ו-‎`--env`‎ בלי ‎`Target`‎; ה-‎`Target`‎ של הדוח המלא הוא ה-PID). השדה ‎`Total`‎ סופר את כל התהליכים לפני הסינון; ‎`Errors`‎ מפרט תהליכים שלא ניתן היה לקרוא (‎`{PID, Command, Error}`‎), יעדים שלא נמצא להם דבר (‎`{Target, Error}`‎), או למה ההרצה לא הצליחה להתחיל; ‎`Notes`‎ מציין מה התוצאות עלולות לפספס בגלל היעדר הרשאות גישה |
| `witr all --summary --json` | אותו מבנה, עם ‎`Sources`‎ במקום ‎`Processes`‎: אובייקט ‎`{Type, Name, Count, PIDs, WarningPIDs, Commands}`‎ אחד לכל מקור |
| `witr all --summary --tree --json` | אותו מבנה, עם ‎`Tree`‎ במקום ‎`Processes`‎: אובייקטים מקוננים מסוג ‎`{PID, Command, Source, Warnings, Children}`‎, עם ‎`PPID`‎ ו-‎`ParentExited`‎ כשתהליך האב הסתיים, ועם ‎`Context`‎ בתהליכי אב שמוצגים רק כדי לחבר בין התהליכים שתאמו |

---

## 9. תמיכה בפלטפורמות

- ב-**Linux** (x86_64, arm64, loong64) - תמיכה מלאה בכל התכונות (‎`/proc`‎).
- ב-**macOS** (x86_64, arm64) - שימוש ב-‎`ps`‎, ‎`lsof`‎, ‎`netstat`‎, ‎`sysctl`‎ ו-‎`launchctl`‎.
- ב-**Windows** (x86_64, arm64) - ממשקי Win32 API מקוריים (ToolHelp32, PSAPI, Service Control Manager). ללא תלות ב-PowerShell או ב-WMI.
- ב-**FreeBSD** (x86_64, arm64) - קריאה של טבלאות התהליכים של הקרנל (‎`kern.proc.*`‎, ‎`kern.lockf`‎) ושימוש ב-‎`ps`‎, ‎`sockstat`‎, ‎`netstat`‎, ‎`jls`‎ ו-‎`service`‎.

---

### 9.1 טבלת תאימות תכונות

| תכונה | Linux | macOS | Windows | FreeBSD | הערות |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **בחירת תהליך** |
| לפי שם | ✅ | ✅ | ✅ | ✅ | |
| לפי PID | ✅ | ✅ | ✅ | ✅ | |
| לפי פורט | ✅ | ✅ | ✅ | ✅ | |
| לפי קובץ | ✅ | ✅ | ✅ | ✅ | |
| לפי קונטיינר | ✅ | ✅ | ✅ | ✅ | נדרש ה-CLI של סביבת הריצה ב-PATH. |
| קלטים מרובים/משולבים | ✅ | ✅ | ✅ | ✅ | |
| התאמה מדויקת | ✅ | ✅ | ✅ | ✅ | |
| שורת פקודה מלאה | ✅ | ✅ | ✅ | ✅ | |
| זמן התחלת התהליך | ✅ | ✅ | ✅ | ✅ | |
| תיקיית עבודה | ✅ | ✅ | ✅ | ✅ | |
| משתני סביבה | ✅ | ⚠️ | ⚠️ | ✅ | ב-macOS, המשתנים של התוכנות של המערכת עצמה (‎`/bin/zsh`‎) נשמרים פרטיים; ב-Windows, המשתנים של תהליכים מוגנים חסומים גם בפני מנהלי מערכת. |
| **רשת** |
| פורטים מאזינים | ✅ | ✅ | ✅ | ✅ | |
| חיבורים (הצד המרוחק) | ✅ | ✅ | ✅ | ✅ | |
| כתובות האזנה | ✅ | ✅ | ✅ | ✅ | |
| מיפוי פורט ל-PID | ✅ | ✅ | ✅ | ✅ | |
| חלופה: מיפוי פורט לקונטיינר | ✅ | ✅ | ✅ | ✅ | פורט שמוחזק על ידי PID 1 (socket activation), על ידי מעביר פורטים של קונטיינרים (‎`docker-proxy`‎, Docker Desktop, Podman, RootlessKit), או שאף תהליך לא מחזיק בו, witr מתחקה אחריו עד לשירות או לקונטיינר שמאחוריו. |
| **זיהוי שירותים** |
| מנהל שירותים | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| תיאור השירות | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: כותרת ה-‎`rc`‎ |
| מקור התצורה | ✅ | ✅ | ✅ | ✅ | Linux: קובץ יחידה (Unit File), macOS: Plist, Windows: מפתח רישום (Registry Key), FreeBSD: סקריפט rc |
| מיקום הלוגים | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: קובצי הפלט של launchd או ה-unified log, Windows: Event Viewer, FreeBSD: ‎`/var/log/messages`‎; קונטיינרים ו-PM2 בכל הפלטפורמות. |
| מנהל תהליכים (supervisor) | ✅ | ✅ | ✅ | ✅ | |
| קונטיינרים | ✅ | ✅ | ✅ | ✅ | Docker (עם Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima ב-macOS וב-Linux; Incus, LXC ו-LXD ב-Linux; jails ב-FreeBSD; ה-‎`container`‎ של Apple ב-macOS. |
| זיהוי סשן SSH | ✅ | ✅ | ✅ | ✅ | מזהה את כתובת ה-IP המרוחקת ואת הטרמינל. |
| זיהוי tmux/screen | ✅ | ✅ | ❌ | ✅ | מציג את שם הסשן במקור. |
| זיהוי תזמון | ✅ | ✅ | ❌ | ❌ | Linux: טיימרים של systemd, macOS: מרווחי זמן ולוח זמנים של launchd. |
| מספר הפעלות מחדש | ✅ | ⚠️ | ⚠️ | ⚠️ | שירותי systemd ב-Linux; קונטיינרים בכל מקום שבו רצים Docker, Podman, nerdctl או Kubernetes. ב-FreeBSD, רק קונטיינרי Podman של root שמחפשים עם ‎`--container`‎. |
| זיהוי תהליך אב שהסתיים | ✅ | ✅ | ⚠️ | ✅ | ב-Windows השבר מסומן אבל בלי אזהרה, כי תוכנות ההפעלה (launchers) שם מסתיימות באופן שגרתי. |
| זיהוי Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **בריאות ואבחון** |
| זיהוי שימוש במעבד | ✅ | ✅ | ✅ | ✅ | |
| זיהוי שימוש בזיכרון | ✅ | ✅ | ✅ | ✅ | |
| זיהוי מצב תקינות | ✅ | ✅ | ✅ | ✅ | |
| קבצים פתוחים / handles | ✅ | ⚠️ | ⚠️ | ✅ | macOS ו-Windows: ספירה בלבד. |
| נעילות קבצים | ✅ | ✅ | ❌ | ✅ | macOS: ללא גישה מלאה לדיסק (Full Disk Access), קבצים בתיקיות שמוגנות מטעמי פרטיות (Desktop, Documents, Downloads, iCloud), בכרכים אחרים או במערכות קבצים ברשת לא נבדקים; הערה מציינת כמה כאלה יש. FreeBSD: גרסה 13.2 ואילך. |
| זיהוי קובץ בינארי שנמחק | ✅ | ✅ | ✅ | ✅ | מזהיר אם קובץ ההפעלה חסר. |
| אזהרות על יכולות (capabilities) | ✅ | ❌ | ❌ | ❌ | מזהיר על יכולות מסוכנות בתהליכים שאינם root. |
| הקשר אבטחה | ✅ | ❌ | ✅ | ❌ | Linux: פרופיל AppArmor או הקשר SELinux; Windows: רמת שלמות (elevated, system, low). |
| **הקשר** |
| זיהוי מאגר/ענף Git | ✅ | ✅ | ✅ | ✅ | |
| **מצב אינטראקטיבי (TUI)** |
| לשונית Processes | ✅ | ✅ | ✅ | ✅ | |
| לשונית Ports | ✅ | ✅ | ✅ | ✅ | |
| לשונית Containers | ✅ | ✅ | ✅ | ✅ | |
| לשונית Locks | ✅ | ✅ | ❌ | ✅ | המקש ‎`a`‎ מחליף לתצוגה של כל הקבצים הפתוחים. |
| פרטי תהליך | ✅ | ✅ | ✅ | ✅ | |
| פעולות על תהליכים | ✅ | ✅ | ✅ | ✅ | Windows: Terminate פועל כמו Kill; Renice קובע את מחלקת העדיפות (priority class). |

**מקרא:** ✅ תמיכה מלאה | ⚠️ תמיכה חלקית/מוגבלת | ❌ לא זמין

---

### 9.2 הערה על הרשאות

#### Linux/FreeBSD

הכלי witr בודק תיקיות מערכת שהגישה אליהן עשויה לדרוש הרשאות מוגברות.

אם אינכם רואים את המידע הצפוי, נסו להריץ את witr עם sudo:

```bash
sudo witr [your arguments]
```

ב-Linux ללא root, עבור פורט שמוחזק על ידי תהליך של משתמש אחר מוצג לאיזה משתמש הוא שייך, אבל לא התהליך עצמו; וכשאף תהליך שאתם יכולים לראות לא מחזיק קובץ שאינו בבעלותכם, witr מודיע שייתכן שתהליך של משתמש אחר מחזיק בו (קוד יציאה ‎`3`‎). ב-FreeBSD הסוקטים של כל המשתמשים גלויים גם ללא root, אלא אם ‎`security.bsd.see_other_uids`‎ או ‎`see_other_gids`‎ מוגדרים ל-0, או ש-‎`see_jail_proc`‎ מוגדר ל-0 בזמן ש-jail פועל: במקרה כזה witr מודיע אילו סוקטים אינו יכול לראות ומסתיים בקוד ‎`2`‎ (עם sudo אפשר לבדוק). עם root, פורט שאף תהליך לא מחזיק מדווח כלא נמצא (קוד יציאה ‎`2`‎): ב-WSL זה בדרך כלל תהליך בהפצה אחרת, כי כל ההפצות חולקות רשת אחת. קונטיינרים של Podman ו-nerdctl במצב rootless שייכים למשתמש שמריץ אותם: תחת ‎`sudo`‎ הכלי witr פונה לסביבת הריצה של אותו משתמש וגם לזו של root, וכ-root ללא ‎`sudo`‎, לסביבת הריצה של כל משתמש שיש לו קונטיינרים rootless רצים. ב-FreeBSD, שבה ל-Podman אין מצב rootless, witr מריץ את Podman רק כ-root.

בתוך קונטיינר, root רץ בדרך כלל ללא ‎`CAP_SYS_PTRACE`‎, ולכן Linux מסתירה ממנו את פרטי התהליכים של משתמשים אחרים, כמו מכל משתמש אחר; במקרה כזה witr מציין את היכולת הזו במקום להציע sudo (קוד יציאה ‎`3`‎). הפעילו את הקונטיינר עם ‎`--cap-add SYS_PTRACE`‎ כדי לאפשר ל-witr לראות את כל התהליכים.

#### macOS

חלק מהפעולות עשויות לדרוש הרשאות מוגברות:

```bash
sudo witr [your arguments]
```

הערה: בגלל מנגנון System Integrity Protection (SIP) של macOS, ייתכן שחלק מהפרטים של תהליכי מערכת לא יהיו נגישים גם עם sudo.

ללא root, הכלי witr קורא בעצמו את טבלאות הסוקטים של macOS, ולכן הוא רואה את המאזינים של כל המשתמשים. גרסה 27 של macOS מסתירה אותם מעותק של witr שחתום רק בחתימת ad-hoc או בחתימה עצמית (עותק שנוצר ב-‎`go install`‎ או ב-‎`go build`‎, או עותק שנחתם מחדש), מעותק שרץ תחת תוכנה בחתימת ad-hoc (כמו tmux שנבנה ב-Homebrew), ומגרסת ה-Intel שרצה תחת Rosetta (השתמשו בגרסת ה-arm64); במקרה כזה witr מודיע שהסוקטים של משתמשים אחרים מוסתרים (קוד יציאה ‎`3`‎). בנוסף, macOS שומרת את משתני הסביבה של התוכנות שלה (כמו ‎`/bin/zsh`‎) פרטיים, ו-‎`--env`‎ מציין זאת.

#### הרצת witr כ-root (Linux, macOS, FreeBSD)

כ-root, הכלי witr מריץ תוכנות עזר כמו ‎`docker`‎, ‎`crictl`‎ או ‎`tmux`‎ כ-root רק מתיקיות שרק root יכול לשנות, ומדלג על עותקים בתיקייה של Homebrew או בתיקיית הבית שלכם. אם אין עותק כזה, הוא מריץ אותן כמשתמש שהריץ את ‎`sudo`‎ (וללא ‎`sudo`‎, לא מריץ אותן כלל). ב-Mac, המשמעות היא שה-‎`docker`‎ של Docker Desktop רץ תחת ‎`sudo`‎ כמשתמש שלכם, ושם בדיוק נמצאים הקונטיינרים שלכם.

אל תאפשרו לאף אחד להריץ את witr עם ‎`sudo`‎ בלי סיסמה, אלא אם הייתם סומכים עליו עם הרשאות root: המצב האינטראקטיבי שלו יכול לעצור או להשהות כל תהליך.

#### Windows

כדי לראות פרטים של תהליכים של משתמשים אחרים ושל שירותי מערכת, הריצו את הטרמינל **כמנהל מערכת** (Administrator).

```powershell
# Run in Administrator PowerShell
.\witr.exe [your arguments]
```

מערכת Windows לא מציינת אם סוקט UDP מחובר, ולכן סוקט UDP בפורט 49152 ומעלה, הטווח ש-Windows מקצה ללקוחות, לא נחשב כמאזין (אין אזהרה על ממשק ציבורי, ואין התאמה ב-‎`witr all --listening`‎).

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
