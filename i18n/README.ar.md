<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · **العربية**
<!-- i18n-languages:end -->

<sub>هذه ترجمة لملف [README الإنجليزي](../README.md)، وهو المرجع وقد يكون أحدث منها.</sub>

# witr

### لماذا يعمل هذا؟
تتبَّع أي عملية أو منفذ أو حاوية أو ملف وصولًا إلى السلسلة الدقيقة التي شغّلته.<br>
أمر واحد، أو مخرجات JSON قابلة للقراءة آليًا، أو [واجهة TUI تفاعلية](#5-الوضع-التفاعلي-tui).

[![أحدث إصدار](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![إجراء setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![المنصات](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-دعم-المنصات) <br> [![مديرو الحزم](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr على Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="المستودع الأول بلغة Go لهذا الشهر على Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="المركز الأول بين مشاريع Show HN لشهر ديسمبر 2025 على Hacker News" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - لماذا يعمل هذا؟ تتبّع أي عملية أو منفذ أو حاوية أو ملف. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ كل العمليات معًا عبر [**‎`witr all`‎**](#69-كل-العمليات-witr-all) &nbsp;·&nbsp; 🤖 [**وكلاء الذكاء الاصطناعي**](#3-استخدام-witr-مع-وكلاء-البرمجة-بالذكاء-الاصطناعي) مع JSON ومهارة &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-استخدام-witr-في-github-actions) عبر setup-witr

### 🎮 [**جرّب witr في متصفحك ←**](https://pranshuparmar.github.io/witr/?lang=ar)
*حقّق في جهاز Linux مُحاكى من خلال درس تعليمي موجَّه أو في بيئة معزولة للاستكشاف الحر، دون الحاجة إلى أي تثبيت.*

<a href="https://pranshuparmar.github.io/witr/?lang=ar"><img width="1232" alt="واجهة TUI التفاعلية في witr، والأمر witr all --listening --summary --tree يشرح كل عملية مُستمِعة وما يُبقيها قيد التشغيل، والأمر witr --port 5000 --short يتتبّع منفذًا وصولًا إلى node عبر PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**الغرض**](#1-الغرض) • [**التثبيت**](#2-التثبيت) • [**وكلاء الذكاء الاصطناعي**](#3-استخدام-witr-مع-وكلاء-البرمجة-بالذكاء-الاصطناعي) • [**GitHub Actions**](#4-استخدام-witr-في-github-actions) • [**TUI**](#5-الوضع-التفاعلي-tui)
<br>
[**أمثلة**](#6-أمثلة-على-المخرجات) • [**الرايات**](#7-الرايات-والخيارات) • [**سلوك المخرجات**](#8-سلوك-المخرجات) • [**المنصات**](#9-دعم-المنصات) • [**الرعاة**](#10-الرعاة)

</div>

---

## 1. الغرض

صُمّم **witr** للإجابة عن سؤال واحد:

> **لماذا يعمل هذا؟**

عندما يعمل شيء ما على النظام، سواء كان عملية أو خدمة أو شيئًا مرتبطًا بمنفذ، فهناك دائمًا سبب. وكثيرًا ما يكون هذا السبب غير مباشر أو غير واضح، أو موزعًا على عدة طبقات مثل مُشرفي العمليات (supervisors) والحاويات والخدمات والصدفات (shells).

تعرض الأدوات الموجودة (‎`ps`‎ و‎`top`‎ و‎`lsof`‎ و‎`ss`‎ و‎`systemctl`‎ و‎`docker ps`‎) الحالة والبيانات الوصفية. فهي تُظهر _ما_ الذي يعمل، لكنها تترك للمستخدم أن يستنتج _لماذا_ بالربط يدويًا بين مخرجات أدوات مختلفة.

يجعل **witr** هذه العلاقة السببية صريحة. فالمنافذ والخدمات والحاويات والملفات كلها تعود في النهاية إلى **PID**، ويجيب witr عن الأسئلة التالية:

1. ما الذي يعمل؟
2. كيف بدأ؟
3. ما الذي يُبقيه قيد التشغيل؟
4. إلى أي سياق ينتمي؟
5. ما الذي يعمل أيضًا على هذا النظام، ولماذا؟

تأتي الإجابة في تقرير واحد سهل القراءة، أو بصيغة JSON للسكربتات ووكلاء الذكاء الاصطناعي، أو في **لوحة تحكم TUI تفاعلية**.

```bash
witr node                 # why is this node process running?
witr --port 8080          # what is holding port 8080, and why?
witr --pid 1234 --tree    # its ancestry and children as a tree
witr --container redis    # a container, across Docker, Podman, Kubernetes and more
witr all --summary --tree # every process on the machine, and why each one runs
witr --port 8080 --json   # the same answer for scripts and AI agents
witr                      # browse everything in the interactive TUI
```

> 📖 هل تتساءل كيف وُلد witr؟ [اقرأ القصة](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. التثبيت

يُوزَّع witr على شكل ملف ثنائي ثابت (static binary) واحد لأنظمة Linux وmacOS وFreeBSD وWindows. ابتداءً من الإصدار 0.4.0، يحمل كل ملف يدرجه الإصدار في ملف ‎`SHA256SUMS`‎ الخاص به أيضًا [شهادة بناء](https://github.com/pranshuparmar/witr/attestations): سجلًّا موقّعًا يثبت أن سير عمل الإصدار الخاص بـ witr نفسه هو الذي بناه. يوضّح قسم [التثبيت اليدوي](#23-التثبيت-من-المصدر-والتثبيت-اليدوي) كيفية التحقق منها.

كما تحزمه توزيعات ومديرو حزم كثيرون (راجع الحالة على [Repology](https://repology.org/project/witr/versions))؛ وقد تتأخر حزم المجتمع عن إصدارات GitHub.

> [!TIP]
> إذا كنت تستخدم مدير حزم (Homebrew أو Conda أو Winget وغيرها)، فننصحك بالتثبيت من خلاله لتسهيل التحديثات. وإلا فإن سكربت التثبيت هو أسرع طريقة للبدء.

---

### 2.1 التثبيت السريع

#### Unix (Linux, macOS & FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>تفاصيل السكربت</summary>

يقوم السكربت بما يلي:
- يكتشف نظام التشغيل لديك (‎`linux`‎ أو ‎`darwin`‎ أو ‎`freebsd`‎)
- يكتشف معمارية المعالج (‎`amd64`‎ أو ‎`arm64`‎، أو ‎`loong64`‎ على Linux)
- ينزّل أحدث ملف ثنائي صادر وصفحات الدليل (man)
- يتحقق منها مقابل ملف ‎`SHA256SUMS`‎ الخاص بالإصدار، ويتوقف إذا لم تتطابق
- يثبّته في ‎`/usr/local/bin/witr`‎
- يثبّت صفحات الدليل (‎`witr.1`‎ وصفحة لكل أمر فرعي، مثل ‎`witr-all.1`‎) في ‎`/usr/local/share/man/man1/`‎

على FreeBSD يحتاج السكربت إلى ‎`bash`‎ و‎`curl`‎، وهما غير موجودين في النظام الأساسي: نفّذ ‎`pkg install bash curl`‎ أولًا، أو ثبّت witr باستخدام ‎`pkg install witr`‎ (انظر أدناه).

للتثبيت في مكان آخر، مثل ‎`~/.local`‎ (دون الحاجة إلى sudo)، اضبط ‎`INSTALL_PREFIX`‎ للأمر ‎`bash`‎:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>تفاصيل السكربت</summary>

يقوم السكربت بما يلي:
- يكتشف معمارية المعالج (‎`amd64`‎ أو ‎`arm64`‎)
- ينزّل ملف zip لأحدث إصدار
- يتحقق منه مقابل ملف ‎`SHA256SUMS`‎ الخاص بالإصدار، ويتوقف إذا لم يتطابق
- يستخرج ‎`witr.exe`‎ إلى ‎`%LocalAppData%\witr\bin`‎
- يضيف ذلك المجلد إلى متغير ‎`PATH`‎ الخاص بالمستخدم

</details>

---

### 2.2 مديرو الحزم

<details>
<summary><strong>APT (Debian وUbuntu والتوزيعات المشتقة)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


يمكنك تثبيت **witr** من مستودعات Debian وUbuntu الرسمية (Ubuntu 26.04 فما بعده، وDebian sid وما بعده)، وكذلك من التوزيعات المشتقة مثل Kali Linux وDevuan وRaspbian:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS & Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


يمكنك تثبيت **witr** باستخدام [Homebrew](https://brew.sh/) على macOS أو Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


يمكنك تثبيت **witr** باستخدام [MacPorts](https://www.macports.org/) على macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux & Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


يمكنك تثبيت **witr** باستخدام [conda](https://docs.conda.io/en/latest/) أو [mamba](https://mamba.readthedocs.io/en/latest/) أو [pixi](https://pixi.prefix.dev/latest/) على macOS وLinux وWindows:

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


على Arch Linux والتوزيعات المشتقة منه، ثبّته من [حزمة AUR](https://aur.archlinux.org/packages/witr-bin):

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


يمكنك تثبيت **witr** عبر [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (متعدد المنصات)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

يمكنك تثبيت **witr** باستخدام [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


يمكنك تثبيت **witr** على FreeBSD من [حزمته في Ports على FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# or
pkg install sysutils/witr
```

أو ابنِه من Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


يمكنك تثبيت **witr** باستخدام [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


يمكنك تثبيت **witr** باستخدام [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


يمكنك تثبيت **witr** من [مستودع AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


يمكنك تثبيت **witr** من [مستودع GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS & Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

يمكنك تثبيت **witr** من [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Try it in a temporary shell
nix-shell -p witr

# Or install it into your profile
nix profile install nixpkgs#witr
```

على NixOS، أضفه إلى إعدادات نظامك:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (المستودع الإضافي gentoo-zh)</strong></summary>
<br>


على Gentoo، يتوفر **witr** في المستودع الإضافي (overlay) المجتمعي [gentoo-zh](https://github.com/microcai/gentoo-zh) ([الحزمة](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr))، ويُبنى من المصدر:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

الحزمة موسومة للاختبار (testing)؛ وعلى نظام مستقر، اقبلها أولًا:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

يمكنك تثبيت **witr** باستخدام [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux & Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

يمكنك تثبيت **witr** باستخدام [aqua](https://aquaproj.github.io/):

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

يمكنك تثبيت **witr** باستخدام [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

يمكنك تثبيت **witr** باستخدام [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# on mise older than 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS & Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

يمكنك تثبيت **witr** باستخدام ‎`pkgm`‎ من [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>حزم جاهزة (deb, rpm, apk)</strong></summary>
<br>

يوفّر **witr** حزمًا أصلية لتوزيعات Linux الرئيسية: ملفات ‎`.deb`‎ و‎`.rpm`‎ و‎`.apk`‎ لمعماريات amd64 وarm64 وloong64 على [صفحة الإصدارات على GitHub](https://github.com/pranshuparmar/witr/releases/latest). تحمل أسماؤها رقم الإصدار، لذا تبحث الأوامر التالية عن أحدثها في ملف ‎`SHA256SUMS`‎ الخاص بالإصدار وتتحقق من الملف المنزَّل مقابله:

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

ثم ثبّت الحزمة:

- على **Debian/Ubuntu (.deb):**
  ```bash
  sudo apt install "./${PKG}"
  ```
- على **Fedora/RHEL/CentOS (.rpm):**
  ```bash
  sudo dnf install "./${PKG}"
  ```
- على **Alpine Linux (.apk):**
  ```bash
  sudo apk add --allow-untrusted "./${PKG}"
  ```
</details>

---

### 2.3 التثبيت من المصدر والتثبيت اليدوي

<details>
<summary><strong>Go (متعدد المنصات)</strong></summary>
<br>

يمكنك تثبيت أحدث إصدار مباشرة من الشيفرة المصدرية:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

يتطلب ذلك Go 1.26 أو أحدث، ويضع ‎`witr`‎ في ‎`$(go env GOBIN)`‎، أو في ‎`$(go env GOPATH)/bin`‎ إن لم يكن الأول مضبوطًا، ويجب أن يكون هذا المجلد ضمن ‎`PATH`‎ لديك.
</details>

<details>
<summary><strong>التثبيت اليدوي</strong></summary>
<br>

إذا كنت تفضّل التثبيت اليدوي، فاتبع هذه الخطوات البسيطة لمنصتك:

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

### 2.4 التشغيل دون تثبيت

<details>
<summary><strong>Nix</strong></summary>
<br>

إذا كنت تستخدم Nix، فيمكنك تشغيل **witr** دون تثبيت من الحزمة الجاهزة في nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

أو ابنِه من المصدر باستخدام الـ flake الخاص بـ witr نفسه:

```bash
nix run github:pranshuparmar/witr -- --help
```

ولتثبيت ما يبنيه الـ flake في ملفك الشخصي (profile) بدلًا من ذلك، مع صفحات الدليل وملفات الإكمال التلقائي للصدفة:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

إذا كنت تستخدم [pixi](https://pixi.prefix.dev/latest/)، فيمكنك تشغيله دون تثبيت على Linux أو macOS أو Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

إذا كنت تستخدم [pkgx](https://pkgx.sh/)، فيمكنك تشغيله دون تثبيت على macOS أو Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 إجراءات أخرى

<details>
<summary><strong>التحقق من التثبيت</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS and FreeBSD
```
</details>

<details>
<summary><strong>الإكمال التلقائي في الصدفة</strong></summary>
<br>

يُكمل الأمر ‎`witr`‎ تلقائيًا أوامره الفرعية وراياته، ومعرّفات العمليات الجارية (PID) مع ‎`--pid`‎ و‎`--parent`‎، والمنافذ المُستمِعة مع ‎`--port`‎، وقيم ‎`witr all --source`‎. تثبّت حزم deb وrpm وapk وHomebrew وNix flake سكربتات الإكمال لصدفات Bash وZsh وFish؛ وإلا فأضف السطر الخاص بصدفتك:

صدفة **Bash** (تتطلب حزمة ‎`bash-completion`‎؛ وعلى macOS استخدم Zsh أو ‎`bash`‎ من Homebrew مع ‎`bash-completion@2`‎)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

صدفة **Zsh**

يفعّل السطر الأول ‎`compinit`‎؛ احذفه إذا كان ملف ‎`~/.zshrc`‎ لديك يشغّله بالفعل.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

صدفة **Fish**
```fish
witr completion fish | source
# To make it permanent:
witr completion fish > ~/.config/fish/completions/witr.fish
```

صدفة **PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# To make it permanent, add the above line to your $PROFILE
```
</details>

<details>
<summary><strong>إلغاء التثبيت</strong></summary>
<br>

إذا ثبّته عبر مدير حزم (Homebrew أو Conda وغيرهما)، فاستخدم أمر إلغاء التثبيت الخاص به (مثل ‎`brew uninstall witr`‎).

لإزالة تثبيت **witr** الذي تم بالسكربت أو يدويًا إزالةً كاملة:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

إذا ثبّته باستخدام ‎`INSTALL_PREFIX`‎، فاستخدم ذلك المجلد بدلًا من ‎`/usr/local`‎ (ودون ‎`sudo`‎ إذا كان المجلد ملكك).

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

## 3. استخدام witr مع وكلاء البرمجة بالذكاء الاصطناعي

كثيرًا ما يصطدم وكلاء البرمجة بالذكاء الاصطناعي (Claude Code وCodex وCursor وغيرهم) بمنافذ مستخدمة بالفعل، وخوادم تطوير منسية لا تزال تعمل، وحاويات محيّرة، فيلتفّون عليها بسلسلة من أوامر ‎`lsof`‎ و‎`ps`‎ و‎`netstat`‎ و‎`docker ps`‎. يجيب witr عن الأسئلة نفسها بأمر واحد، وهناك ميزتان تسهّلان على الوكيل استخدامه:

- تطبع الراية **‎`--json`‎** التقرير الكامل (العملية، وسلسلة أسلافها، والمصدر الذي شغّلها، وأي تحذيرات)، وتطبع البحث الفاشل على شكل ‎`{Target, Error}`‎. ويفعل ‎`witr all --json`‎ الشيء نفسه لكل العمليات دفعة واحدة، أو لكل عملية تطابق اسمًا أو مُرشِّحًا. كل الأشكال مدرجة في [8.3 مخرجات JSON](#83-مخرجات-json).
- تخبرك **رموز الخروج** بما حدث دون الحاجة إلى تحليل أي نص (انظر [8.1 رموز الخروج](#81-رموز-الخروج)). ويعني رمز الخروج ‎`1`‎ أن العملية وُجدت ولديها تحذيرات؛ فهو لا يعني الفشل.

أضف ملاحظة قصيرة كهذه إلى تعليمات الوكلاء في مشروعك (‎`AGENTS.md`‎ أو ‎`CLAUDE.md`‎ أو ما شابه):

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

### المهارة الرسمية للوكلاء

للحصول على إرشادات أشمل، ثبّت المهارة الرسمية (skill): فهي تخبر الوكيل بالأمر المناسب لكل موقف، وبكيفية قراءة مخرجات JSON ورموز الخروج، وبأن يستأذن قبل إيقاف أي شيء يعثر عليه witr. ولا يزال الملف التنفيذي ‎`witr`‎ نفسه بحاجة إلى التثبيت.

- في **Claude Code:** شغّل ‎`/plugin marketplace add pranshuparmar/witr`‎، ثم ‎`/plugin install witr@witr`‎.
- **الوكلاء الآخرون الذين يقرؤون Agent Skills، أو التثبيت اليدوي:** انسخ [‎`plugins/witr/skills/witr`‎](../plugins/witr/skills/witr) إلى مجلد المهارات الخاص بالوكيل (وهو ‎`~/.claude/skills/`‎ في Claude Code).

---

## 4. استخدام witr في GitHub Actions&nbsp;[![إجراء setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

كثيرًا ما تفشل مهام CI لأسباب يشرحها witr بأمر واحد: منفذ تشغله بالفعل حاوية خدمة أو خادم تركته خطوة سابقة يعمل، أو عمليات تتراكم على مُشغِّل مُستضاف ذاتيًا (self-hosted runner)، أو عملية بناء تشغّل شيئًا غير متوقع.

يثبّت [setup-witr](https://github.com/pranshuparmar/setup-witr) أداة witr على مُشغِّلات Linux وmacOS وWindows، بعد التحقق منها مقابل المجاميع الاختبارية للإصدار، وابتداءً من الإصدار 0.4.0 مقابل شهادات البناء (build attestations) الخاصة به أيضًا. على سبيل المثال، لشرح سبب انشغال منفذ عند فشل إحدى الخطوات:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

يمنع ‎`|| true`‎ رمزَ خروج witr نفسه من إفشال الخطوة (انظر [8.1 رموز الخروج](#81-رموز-الخروج)).

على المُشغِّل المُستضاف ذاتيًا، يسرد ‎`witr all`‎ ما تركته المهمة قيد التشغيل، وسبب بقاء كل عملية. وبما أنه يخرج بالرمز 0 كلما عمل، فلا حاجة إلى ‎`|| true`‎:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

يضم ملف README الخاص بـ setup-witr وصفات أخرى، مثل حفظ لقطة لكل العمليات مع نتائج المهمة.

---

## 5. الوضع التفاعلي (TUI)

يؤدي تشغيل ‎`witr`‎ دون وسائط، أو مع ‎`-i`‎، إلى فتح لوحة تحكم حية في الطرفية، فيها تبويبات للعمليات والمنافذ والحاويات وأقفال الملفات (لا يوجد تبويب Locks على Windows). أضف هدفًا لفتحها مركّزة عليه: يحدد ‎`witr -i -p 1234`‎ العملية ذات هذا المعرّف، ويرشّح ‎`witr -i nginx`‎ قائمة العمليات، وتفتح ‎`-o 5432`‎ أو ‎`-c web`‎ أو ‎`-f /path`‎ تبويب Ports أو Containers أو Locks مُرشَّحًا بحسب الهدف.

### الميزات الرئيسية:
- **تبويب Processes**: قائمة حية بكل العمليات، قابلة للفرز والتصفية، مع أسلاف العملية المحددة في لوحة جانبية.
- **تبويب Ports**: المنافذ المُستمِعة (أو كل المنافذ، مع ‎`a`‎)، مع العمليات المالكة لها في لوحة جانبية. يفتح Enter العملية المالكة، أو الحاوية التي نُشر المنفذ لها.
- **تبويب Containers**: الحاويات العاملة من كل بيئات التشغيل التي يعثر عليها witr (Docker وPodman وnerdctl وKubernetes وIncus وLXC وLXD، وjails في FreeBSD، و‎`container`‎ من Apple) في قائمة واحدة، ولكل منها عرض تفصيلي.
- **تبويب Locks**: أقفال الملفات في النظام كله؛ ويضيف ‎`a`‎ كل الملفات المفتوحة. وتوضح ملاحظة ما لم يستطع الفحص تغطيته، مثل أقفال المستخدمين الآخرين عند العمل دون sudo.
- **تفاصيل العملية**: شجرة الأسلاف الكاملة، والعمليات الفرعية، ومتغيرات البيئة، ومجلد العمل، والمقابس، والملفات المفتوحة، وغير ذلك.
- **إجراءات العمليات**: القتل (kill) أو الإنهاء (terminate) أو الإيقاف المؤقت أو الاستئناف أو تغيير الأولوية (renice) من القائمة أو من التفاصيل (‎`a`‎)؛ وتذكر رسالة التأكيد العملية المقصودة بالتحديد أولًا. ولن يُنفّذ witr أي إجراء على نفسه، ولا في الصدفة أو ‎`sudo`‎ أو tmux أو الطرفية التي يعمل تحتها.
- **سمة متكيّفة**: تتبع الألوان خلفية الطرفية الفاتحة أو الداكنة؛ ويُطفئها ‎`NO_COLOR`‎ أو ‎`--no-color`‎.
- **التحديث التلقائي**: يُحدَّث كل تبويب تلقائيًا كل 3 ثوانٍ، وتقلّ وتيرة التحديث عند ارتفاع الحِمل.

### المفاتيح

| المكان | المفاتيح |
|-------|------|
| في كل مكان | التبديل بين التبويبات بـ ‎`1`‎–‎`4`‎ (‎`1`‎–‎`3`‎ على Windows)؛ البحث في التبويب الحالي بـ ‎`/`‎ (يغادر Enter أو Esc مربع البحث)؛ الخروج بـ ‎`q`‎ أو Esc، ويخرج Ctrl+C دائمًا |
| القوائم | التنقل بـ ↑/↓؛ يفتح Enter العملية المحددة، أو مالك المنفذ، أو الحاوية؛ التنقل بين القائمة ولوحتها الجانبية بـ Tab أو Shift+Tab أو ←/→ أو ‎`h`‎/‎`l`‎ (في تبويبَي Processes وPorts)؛ يفتح ‎`a`‎ الإجراءات (Processes)، أو يبدّل بين LISTEN/ALL (Ports)، أو يعرض كل الملفات المفتوحة (Locks) |
| الفرز (كرّر لعكس الترتيب) | في Processes: ‎`p`‎ المعرّف PID، ‎`n`‎ الاسم، ‎`u`‎ المستخدم، ‎`c`‎ المعالج، ‎`m`‎ الذاكرة، ‎`t`‎ وقت البدء · في Ports: ‎`p`‎ المنفذ، ‎`t`‎ البروتوكول، ‎`n`‎ العنوان، ‎`s`‎ الحالة · في Containers: ‎`i`‎ المعرّف، ‎`n`‎ الاسم، ‎`r`‎ بيئة التشغيل، ‎`g`‎ الصورة، ‎`s`‎ الوضع · في Locks: ‎`p`‎ المعرّف PID، ‎`n`‎ العملية، ‎`t`‎ النوع، ‎`m`‎ النمط، ‎`f`‎ المسار |
| تفاصيل العملية | التمرير بـ ↑/↓؛ التبديل بين التفاصيل ومتغيرات البيئة بـ ←/→ أو ‎`h`‎/‎`l`‎ أو Tab؛ يفتح ‎`a`‎ الإجراءات؛ الرجوع بـ Esc أو ‎`q`‎ أو Backspace |
| الإجراءات (بعد ‎`a`‎) | اضغط ‎`k`‎ للقتل (kill)، و‎`t`‎ للإنهاء (terminate)، و‎`p`‎ للإيقاف المؤقت، و‎`r`‎ للاستئناف، و‎`n`‎ لتغيير الأولوية (renice)؛ ثم يؤكد ‎`y`‎، ويُلغي ‎`n`‎ أو Esc. أما renice فيطلب بدلًا من ذلك قيمة nice (من −20 إلى 19): يطبّقها Enter، ويُلغي Esc |

تعمل الفأرة أيضًا: انقر صفًا لتحديده، وانقر نقرًا مزدوجًا لفتحه، وانقر عنوان عمود للفرز، ومرّر بالعجلة.

---

## 6. أمثلة على المخرجات

> 💡 هل تفضّل التعلّم بالممارسة؟ هذه الأمثلة مأخوذة من الجهاز المُحاكى في [الدرس التعليمي التفاعلي في المتصفح](https://pranshuparmar.github.io/witr/?lang=ar)، حيث يمكنك تشغيلها بنفسك دون الحاجة إلى أي تثبيت.

### 6.1 الاستعلام بالاسم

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

### 6.2 المخرجات المختصرة

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 المخرجات الشجرية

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

ملاحظة: _يتضمن عرض الشجرة العمليات الفرعية المباشرة للهدف (حتى 10 عمليات) ويُبرز العملية الهدف._

---

### 6.4 تطابقات متعددة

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

تُطابَق الأسماء كسلاسل جزئية، لذا يعثر ‎`ssh`‎ أيضًا على كل ‎`sshd`‎. أما ‎`witr ssh -x`‎ فلا يطابق إلا الاسم الكامل (أو وسيطًا كاملًا)، ويشرح ‎`witr all ssh`‎ كل تطابق (انظر [6.9](#69-كل-العمليات-witr-all)).

---

### 6.5 الاستعلام بالملف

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

تعثر الراية ‎`--file`‎ على العمليات التي تُبقي ملفًا مفتوحًا: ملف قفل، أو ملف سجل، أو أنبوب مسمّى (named pipe)، أو الخادم الذي يقف خلف مقبس Unix (الخادم والاتصالات التي قبلها، لا عملاؤه).

---

### 6.6 الاستعلام بالحاوية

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

يبحث witr عن الحاوية بالاسم أو المعرّف أو الصورة أو الأمر أو مشروع/خدمة Compose في كل بيئات التشغيل التي يعثر عليها. وعندما تعمل الحاوية داخل آلة افتراضية (Docker Desktop، أو آلة Podman، أو ‎`container`‎ من Apple)، يعرض witr بدلًا من ذلك ما تراه بيئة التشغيل عنها.

---

### 6.7 مدخلات متعددة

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

يمكن تكرار رايات الأهداف والمزج بينها، وتأتي النتائج بالترتيب الذي كتبتها به، وتعمل كل أوضاع المخرجات مع عدة أهداف. والهدف الذي يفشل يعرض خطأه في قسمه الخاص.

---

### 6.8 التحذيرات والمخرجات المفصّلة وJSON

تأتي التحذيرات في ختام التقرير القياسي (انظر 6.6). وتعرض الراية ‎`--warnings`‎ التحذيرات وحدها:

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
<summary>الراية <strong><code>--verbose</code></strong>: تضيف إلى التقرير القياسي استخدام المعالج والذاكرة والإدخال/الإخراج، والملفات المفتوحة والأقفال، وواصفات الملفات، والخيوط، والعمليات الفرعية</summary>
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
<summary>الراية <strong><code>--json</code></strong>: التقرير نفسه للسكربتات ووكلاء الذكاء الاصطناعي (مختصرًا)</summary>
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

كل أشكال JSON مدرجة في [8.3 مخرجات JSON](#83-مخرجات-json).
</details>

---

### 6.9 كل العمليات (`witr all`)

يشرح ‎`witr all`‎ كل العمليات الجارية في لحظة واحدة، بالإجابة نفسها التي يقدمها witr لعملية واحدة. وتحصره الأسماء والمُرشِّحات في العمليات المطابقة، وتعمل معه كل أوضاع المخرجات. وتعرض ‎`--summary`‎ الجهاز كله في لمحة واحدة، مجمّعًا حسب ما يُبقي كل عملية قيد التشغيل:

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

ترسم ‎`--summary --tree`‎ كل العمليات في شجرة واحدة، مع وسمٍ يبيّن ما شغّل كل عملية حيثما يتغيّر ذلك:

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

ودون ‎`--summary`‎، تحصل كل عملية على مخرجات الأمر الرئيسي تحت فاصل، كما في المدخلات المتعددة: التقرير الكامل، أو ‎`--short`‎ (سطر واحد لكل عملية)، أو ‎`--tree`‎، أو ‎`--warnings`‎ (العمليات التي لها تحذيرات فقط)، أو ‎`--env`‎. بعض الاستخدامات:

```bash
witr all nginx                      # every nginx process, where witr nginx would ask you to pick one
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

لا يحتفظ witr بأي سجل تاريخي: حفظ اللقطات ومقارنتها متروك لك. انظر [7.1](#71-witr-all) لمعرفة المُرشِّحات.

---

## 7. الرايات والخيارات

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

الوسائط الموضعية هي أسماء عمليات، وتُطابَق كسلاسل جزئية. يُبحث عن العملية باسمها أولًا، ولا يُبحث في سطر أوامرها (اسم سكربت، أو وسيط) إلا إذا لم تكن هناك عملية بذلك الاسم. وتطابق ‎`--exact`‎ اسمًا كاملًا، أو وسيطًا كاملًا أو جزءًا كاملًا من مسار (‎`app.py`‎ في ‎`/srv/app.py`‎).

تقبل ‎`--pid`‎ و‎`--port`‎ و‎`--container`‎ أيضًا قوائم مفصولة بفواصل (‎`--pid 1234,5678`‎)؛ أما ‎`--file`‎ فتأخذ مسارًا واحدًا لكل راية، لأن المسار قد يحتوي على فاصلة.

تطابق ‎`--container`‎ اسم الحاوية أو صورتها أو أمرها أو مشروع Compose أو خدمته، أو معرّفها (أو بادئة منه لا تقل عن 4 أحرف). وعندما لا تطابق إلا حاويات متوقفة، يذكرها witr بأسمائها (رمز الخروج ‎`2`‎). تحصل كل بيئة تشغيل على 10 ثوانٍ للرد؛ وإذا لم ترد إحداها ولم يطابق شيء آخر، يقول witr إنه لا يستطيع الجزم (رمز الخروج ‎`5`‎) بدلًا من القول إنه لا توجد حاوية.

دون هدف، يفتح witr واجهة TUI. ودون طرفية (في سكربت أو أنبوب أو CI)، أو مع وضع مخرجات مثل ‎`--json`‎ دون هدف، يخرج بالرمز ‎`4`‎ ويطلب هدفًا بدلًا من ذلك؛ وكذلك يخرج ‎`-i`‎ مع وضع مخرجات بالرمز ‎`4`‎.

لا تُستخدم الألوان إلا عندما تكون المخرجات موجهة إلى طرفية. وتُطفئها ‎`--no-color`‎، أو متغير البيئة ‎`NO_COLOR`‎ بأي قيمة، في واجهة TUI أيضًا.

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

- الوسائط الموضعية هي أسماء عمليات، وتُطابَق كما في الأمر الرئيسي.
- تكرار المُرشِّح يطابق أيًّا من قيمه (‎`--user root --user www-data`‎)؛ أما المُرشِّحات المختلفة فيجب أن تتطابق كلها. والقيمة الفارغة (‎`--pid "$PID"`‎ و‎`PID`‎ غير مضبوط) خطأ (رمز الخروج ‎`4`‎)، ولا تكون أبدًا مُرشِّحًا يطابق كل شيء بصمت.
- تختار الأسماء و‎`--pid`‎ و‎`--port`‎ و‎`--file`‎ و‎`--container`‎ العمليات من البداية، لذا تكون كلفة ‎`witr all nginx`‎ قريبة من كلفة ‎`witr nginx`‎.
- تأخذ ‎`--container`‎ كل العمليات داخل الحاوية. ويتطلب ذلك أن تعمل على هذا المضيف (Linux، أو jails في FreeBSD)؛ أما للحاوية داخل آلة افتراضية (Docker Desktop، macOS، Windows)، فاستخدم ‎`witr --container <name>`‎.
- تعثر ‎`--port`‎ على ما يعثر عليه ‎`witr --port`‎، بما في ذلك الحاوية التي تقف خلف منفذ منشور.
- تحصر ‎`--warnings`‎ النتائج دائمًا في العمليات التي لها تحذيرات، أيًّا كان العرض؛ وترسم ‎`--summary --tree`‎ شجرة واحدة.
- يُستبعد witr نفسه وخيوط النواة. وتُدرج العمليات التي تتعذر قراءتها في النهاية (‎`Not read`‎)، وتوضح ملاحظة ‎`Note`‎ متى قد يُغفل مُرشِّحٌ عمليات بسبب نقص صلاحيات الوصول، أو تذكر قيمة ‎`--user`‎ لمستخدم غير موجود أو قيمة ‎`--parent`‎ لعملية لا تعمل.

---

## 8. سلوك المخرجات

### 8.1 رموز الخروج

يُرجع witr رموز خروج ذات دلالة لاستخدامها في السكربتات وخطوط CI وأدوات المراقبة:

| الرمز | المعنى |
|------|---------|
| 0 | سليم: عُثر على العملية، دون تحذيرات |
| 1 | تحذيرات: عُثر على العملية ولكن لديها تحذير واحد أو أكثر |
| 2 | غير موجود: لا توجد عملية أو خدمة أو حاوية مطابقة |
| 3 | رُفض الإذن: صلاحيات غير كافية (أعد المحاولة باستخدام sudo؛ انظر [9.2](#92-ملاحظة-حول-الأذونات)) |
| 4 | مدخلات غير صالحة: وسائط خاطئة أو تطابق ملتبس |
| 5 | خطأ داخلي: حدث فشل غير متوقع، أو لم تستجب بيئة تشغيل حاويات في الوقت المحدد |
| 6 | السبب مجهول: عُثر على العملية، لكن تعذّر تتبّع ما شغّلها (توضح تحذيراتها السبب). لا يُستخدم على Windows، حيث يُعدّ هذا أمرًا معتادًا |

مع وجود عدة أهداف، تكون الغلبة للنتيجة الأشد. وتأتي حالة «السبب مجهول» في مرتبة أعلى من التحذيرات، لكن أدنى من كل حالات الفشل (من 2 إلى 5).

يخرج ‎`witr all`‎ بالرمز ‎`0`‎ كلما اكتمل تشغيله، لأن كل جهاز تقريبًا فيه عملية لها تحذيرات. ويخرج بالرمز ‎`2`‎ عندما لا تطابق أسماؤه أو ‎`--pid`‎ أو ‎`--port`‎ أو ‎`--file`‎ أو ‎`--container`‎ أي عملية (و‎`3`‎ عندما قد تكون العملية مخفية عنك)، و‎`4`‎ عند المدخلات الخاطئة، و‎`5`‎ (أو ‎`3`‎) عندما يتعذر عليه قراءة قائمة العمليات. ومع ‎`--json`‎، يكون stdout دائمًا مستند اللقطة، مع السبب في ‎`Errors`‎.

#### مثال على الاستخدام:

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

### 8.2 أقسام المخرجات القياسية

#### الهدف (Target)

ما سأل عنه المستخدم.

#### العملية (Process)

الملف التنفيذي، وPID، والمستخدم، والأمر، ووقت البدء، وعدد مرات إعادة التشغيل (من systemd أو من بيئة تشغيل الحاويات، مع سياسة إعادة التشغيل الخاصة بالحاوية)، وللعملية داخل حاوية: حاويتها وصورتها ومنافذها المنشورة ومشروع Compose. على Windows يُظهر حقل المستخدم مستوى التكامل (integrity level) عندما لا يكون هو المستوى العادي (Medium) (‎`(elevated)`‎ للمسؤول)؛ وعلى Linux، يُظهر سطر ‎`Security`‎ ملف تعريف AppArmor أو سياق SELinux للعملية المقيّدة.

تُعرض الأوقات بالمنطقة الزمنية المحلية؛ ويختار ‎`TZ`‎ منطقة أخرى (‎`Europe/Berlin`‎، أو قاعدة POSIX مثل ‎`UTC+3`‎)، إلا على Windows.

#### سبب الوجود (Why It Exists)

سلسلة أسلاف سببية تُظهر كيف نشأت العملية.
وهذا هو جوهر القيمة التي يقدمها witr.

عندما تكون العملية التي شغّلتها قد انتهت، تُعلّم السلسلة موضع الانقطاع بـ ‎`? (original parent exited)`‎ بدلًا من نسبتها إلى أي عملية تبنّتها.

#### المصدر (Source)

النظام الأساسي المسؤول عن تشغيل العملية أو الإشراف عليها (قدر الإمكان).

أمثلة:

- وحدة systemd مع معلومات الجدولة للخدمات التي تُشغّلها المؤقّتات (Linux)
- خدمة launchd مع تفاصيل الجدولة/التشغيل (macOS)
- جلسة SSH (مع عنوان IP البعيد والطرفية)
- حاوية docker
- مدير عمليات (pm2، supervisord، runit، s6، circus، monit، god، nssm)
- مهمة cron
- صدفة تفاعلية (يكتشف جلسات tmux/screen)
- بيئة Snap/Flatpak المعزولة (Linux)

تُنسب مهمة cron، أو البرنامج الذي يُبقيه مدير عمليات قيد التشغيل، إلى cron أو إلى ذلك المدير؛ ويذكر الوصف ما الذي يشغّل المدير (مثل ‎`which systemd runs as cron.service`‎).

يوضح سطر **Logs** أين تُقرأ سجلات المصدر: ‎`journalctl`‎ لـ systemd، وأمر ‎`logs`‎ الخاص ببيئة التشغيل للحاوية، وملفات مخرجات مهمة launchd أو السجل الموحّد (unified log)، وEvent Viewer لخدمات Windows، و‎`/var/log/messages`‎ لـ rc.d، وسجل cron، و‎`pm2 logs <app>`‎ أو ‎`supervisorctl tail <program>`‎.

لا يُختار إلا **مصدر أساسي واحد**. وإذا كانت العملية الأم الأصلية قد انتهت ولم يكن في العملية نفسها ما يفسّرها (حاويتها، أو وحدة الخدمة، أو الجلسة، أو مهمة launchd)، يكون المصدر ‎`unknown`‎ بدلًا من التخمين؛ وحيث يكون init هو المصدر، يبقى ‎`init`‎ مع ملاحظة أن init تبنّاها فقط.

#### السياق (قدر الإمكان)

- مجلد العمل
- اسم مستودع Git والفرع
- المقابس: المُستمِعة أولًا، ولكل منها عدد الاتصالات التي قبلها، ثم المقابس الأخرى؛ ويظهر الاتصال على شكل ‎`local → remote`‎
- الربط العام مقابل الخاص

#### التحذيرات (Warnings)

ملاحظات غير مانعة:

- العملية زومبي (defunct) أو متوقفة (الحالة T؛ أو معلّقة على Windows)
- العملية تستهلك المعالج بكثافة (أكثر من ساعتين من وقت المعالج إجمالًا) أو الذاكرة بكثافة (RSS أكبر من 1GB)
- العملية تستمع على واجهة عامة (0.0.0.0 أو ::)
- العملية تعمل بصلاحيات root
- قدرات Linux خطيرة على عملية ليست root (CAP_SYS_ADMIN، CAP_SYS_PTRACE، إلخ)
- أُعيد تشغيل الخدمة أو الحاوية أكثر من 5 مرات
- لم يُكتشف أي مُشرف أو مدير خدمات معروف
- العملية الأم الأصلية انتهت، لذا يتعذر تتبّع ما شغّل العملية (يظهر بدلًا من التحذير السابق)
- العملية تعمل منذ أكثر من 90 يومًا
- العملية تعمل من مجلد عمل مريب (‎`/tmp`‎ أو ‎`/var/tmp`‎، أو ‎`/`‎ لعملية لم يشغّلها أي مدير خدمات)
- العملية تشغّل ملفًا تنفيذيًا من مجلد مؤقت (‎`/tmp`‎ أو ‎`/var/tmp`‎ أو ‎`/dev/shm`‎)
- الحاوية ليس لها فحص سلامة (healthcheck) مُهيّأ
- اسم الخدمة لا يطابق اسم العملية (لا ينطبق على خدمات Windows، فأسماؤها ليست أسماء برامج)
- العملية تعمل من ملف ثنائي محذوف
- مؤشرات حقن المكتبات (‎`LD_PRELOAD`‎ على Linux وFreeBSD، و‎`DYLD_*`‎ على macOS)

---

### 8.3 مخرجات JSON

صُمّمت ‎`--json`‎ للسكربتات والأدوات، ومخرجاتها بمثابة عقد:

- **ثابت:** أسماء الحقول ومعانيها وأنواعها. قد تضيف الإصدارات حقولًا جديدة، لذا تجاهل أي حقل لا تعرفه.
- **ليس جزءًا من العقد:** ترتيب الحقول، والمسافات البيضاء، وصياغة النصوص المقروءة للبشر (‎`Error`‎ و‎`Note`‎ و‎`Description`‎ ورسائل التحذير). اعتمد في المطابقة على الحقول ورموز الخروج، لا على الجمل.
- **القيم الفارغة** قد تكون ‎`null`‎، أو قائمة فارغة، أو قد تُحذف.
- **التغييرات الكاسرة للتوافق** (إعادة تسمية حقل أو حذفه أو تغيير نوعه) لا تصدر إلا في إصدار تنص ملاحظاته عليها صراحة. ويثبّت اختبارٌ كل حقل في كل شكل، لذا تؤدي إعادة التسمية غير المقصودة إلى فشل البناء.

| الأمر | المخرجات |
|---------|--------|
| `witr <target> --json` | التقرير الكامل: ‎`Target`‎ و‎`Process`‎ و‎`Ancestry`‎ و‎`Source`‎ و‎`Warnings`‎ وغيرها. تُستبعد متغيرات البيئة: استخدم ‎`--env --json`‎ |
| `--short --json` | قائمة من ‎`{PID, Command}`‎ من أعلى السلسلة حتى العملية، مع ‎`PPID`‎ و‎`ParentExited`‎ حيث تكون العملية التي شغّلتها قد انتهت؛ ويذكر مُدخل العملية نفسها أيضًا ‎`Target`‎ الذي يجيب عنه |
| `--tree --json` | كائن ‎`{Target, Ancestry, Children}`‎، وكل قائمة فيه تتكون من المُدخلات نفسها |
| `--warnings --json` | كائن ‎`{Target, PID, Process, Command, Warnings}`‎ |
| `--env --json` | كائن ‎`{Target, PID, Process, Command, Env}`‎ |
| حاوية لا تظهر عملياتها | كائن ‎`{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`‎؛ و‎`Target`‎ هنا وسم نصي (‎`container <name>`‎ أو ‎`port <n>`‎)، وليس ‎`{Type, Value}`‎ |
| بحث فاشل | كائن ‎`{Target, Error}`‎، بالإضافة إلى ‎`Matches`‎ عندما يكون الهدف ملتبسًا |
| عدة أهداف | قائمة مما سبق، مُدخل واحد لكل هدف، بالترتيب المُعطى |
| `witr all --json` | كائن ‎`{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`‎. يحتوي ‎`Processes`‎ على مُدخل واحد لكل عملية، بترتيب PID، بشكل الوضع المستخدم (أشكال ‎`--short`‎ و‎`--tree`‎ و‎`--warnings`‎ و‎`--env`‎ دون ‎`Target`‎؛ و‎`Target`‎ في التقرير الكامل هو PID). يعدّ ‎`Total`‎ كل العمليات قبل التصفية؛ ويسرد ‎`Errors`‎ العمليات التي تعذرت قراءتها (‎`{PID, Command, Error}`‎)، والأهداف التي لم تعثر على شيء (‎`{Target, Error}`‎)، أو سبب تعذّر بدء التشغيل؛ ويذكر ‎`Notes`‎ ما قد تُغفله النتائج بسبب نقص صلاحيات الوصول |
| `witr all --summary --json` | الشكل نفسه، مع ‎`Sources`‎ بدلًا من ‎`Processes`‎: كائن ‎`{Type, Name, Count, PIDs, WarningPIDs, Commands}`‎ واحد لكل مصدر |
| `witr all --summary --tree --json` | الشكل نفسه، مع ‎`Tree`‎ بدلًا من ‎`Processes`‎: كائنات ‎`{PID, Command, Source, Warnings, Children}`‎ متداخلة، مع ‎`PPID`‎ و‎`ParentExited`‎ حيث تكون العملية الأم قد انتهت، و‎`Context`‎ على الأسلاف التي لا تظهر إلا لربط العمليات المطابقة |

---

## 9. دعم المنصات

- نظام **Linux** (x86_64, arm64, loong64) - دعم كامل للميزات (‎`/proc`‎).
- نظام **macOS** (x86_64, arm64) - يستخدم ‎`ps`‎ و‎`lsof`‎ و‎`netstat`‎ و‎`sysctl`‎ و‎`launchctl`‎.
- نظام **Windows** (x86_64, arm64) - واجهات Win32 البرمجية الأصلية (ToolHelp32 وPSAPI وService Control Manager). دون اعتماد على PowerShell أو WMI.
- نظام **FreeBSD** (x86_64, arm64) - يقرأ جداول العمليات في النواة (‎`kern.proc.*`‎ و‎`kern.lockf`‎) ويستخدم ‎`ps`‎ و‎`sockstat`‎ و‎`netstat`‎ و‎`jls`‎ و‎`service`‎.

---

### 9.1 جدول توافق الميزات

| الميزة | Linux | macOS | Windows | FreeBSD | ملاحظات |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **اختيار العملية** |
| حسب الاسم | ✅ | ✅ | ✅ | ✅ | |
| حسب PID | ✅ | ✅ | ✅ | ✅ | |
| حسب المنفذ | ✅ | ✅ | ✅ | ✅ | |
| حسب الملف | ✅ | ✅ | ✅ | ✅ | |
| حسب الحاوية | ✅ | ✅ | ✅ | ✅ | يتطلب وجود أداة CLI الخاصة ببيئة التشغيل في PATH. |
| مدخلات متعددة/مختلطة | ✅ | ✅ | ✅ | ✅ | |
| التطابق التام | ✅ | ✅ | ✅ | ✅ | |
| سطر الأوامر الكامل | ✅ | ✅ | ✅ | ✅ | |
| وقت بدء العملية | ✅ | ✅ | ✅ | ✅ | |
| مجلد العمل | ✅ | ✅ | ✅ | ✅ | |
| متغيرات البيئة | ✅ | ⚠️ | ⚠️ | ✅ | يُبقي macOS متغيرات برامجه الخاصة (‎`/bin/zsh`‎) سرية؛ ويحجب Windows متغيرات العمليات المحمية حتى عن المسؤولين. |
| **الشبكة** |
| المنافذ المُستمِعة | ✅ | ✅ | ✅ | ✅ | |
| الاتصالات (الطرف البعيد) | ✅ | ✅ | ✅ | ✅ | |
| عناوين الربط | ✅ | ✅ | ✅ | ✅ | |
| تحديد PID من المنفذ | ✅ | ✅ | ✅ | ✅ | |
| الاحتياط: من المنفذ إلى الحاوية | ✅ | ✅ | ✅ | ✅ | يُتتبَّع المنفذ الذي يشغله PID 1 (تفعيل المقابس، socket activation)، أو يشغله مُعيد توجيه لمنافذ الحاويات (‎`docker-proxy`‎، Docker Desktop، Podman، RootlessKit)، أو الذي لا تشغله أي عملية، وصولًا إلى الخدمة أو الحاوية التي تقف خلفه. |
| **اكتشاف الخدمات** |
| مدير الخدمات | ✅ | ✅ | ✅ | ✅ | في Linux: systemd، وفي macOS: launchd، وفي Windows: Services، وفي FreeBSD: rc.d |
| وصف الخدمة | ✅ | ✅ | ✅ | ✅ | في Linux: ‎`Description`‎، وفي macOS: ‎`Comment`‎، وفي Windows: ‎`Display Name`‎، وفي FreeBSD: ترويسة ‎`rc`‎ |
| مصدر الإعدادات | ✅ | ✅ | ✅ | ✅ | في Linux: ملف الوحدة (Unit File)، وفي macOS: ملف Plist، وفي Windows: مفتاح السجل (Registry Key)، وفي FreeBSD: سكربت rc |
| موقع السجلات | ✅ | ✅ | ✅ | ✅ | في Linux: journalctl، وفي macOS: ملفات مخرجات launchd أو السجل الموحّد، وفي Windows: Event Viewer، وفي FreeBSD: ‎`/var/log/messages`‎؛ وللحاويات وPM2 في كل المنصات. |
| المُشرف (Supervisor) | ✅ | ✅ | ✅ | ✅ | |
| الحاويات | ✅ | ✅ | ✅ | ✅ | يدعم Docker (مع Compose) وPodman وnerdctl وKubernetes (crictl) وcontainerd؛ وColima على macOS وLinux؛ وIncus وLXC وLXD على Linux؛ وjails على FreeBSD؛ و‎`container`‎ من Apple على macOS. |
| اكتشاف جلسات SSH | ✅ | ✅ | ✅ | ✅ | يكتشف عنوان IP البعيد والطرفية. |
| اكتشاف tmux/screen | ✅ | ✅ | ❌ | ✅ | يُظهر اسم الجلسة في المصدر. |
| اكتشاف الجدولة | ✅ | ✅ | ❌ | ❌ | في Linux: مؤقّتات systemd، وفي macOS: فواصل launchd الزمنية وتقويمه. |
| عدد مرات إعادة التشغيل | ✅ | ⚠️ | ⚠️ | ⚠️ | خدمات systemd على Linux؛ والحاويات أينما يعمل Docker أو Podman أو nerdctl أو Kubernetes. وعلى FreeBSD، حاويات Podman الخاصة بـ root فقط التي يُبحث عنها باستخدام ‎`--container`‎. |
| اكتشاف انتهاء العملية الأم | ✅ | ✅ | ⚠️ | ✅ | يُعلّم Windows موضع الانقطاع دون تحذير، لأن برامج الإطلاق (launchers) فيه تنتهي عادةً. |
| اكتشاف Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **الصحة والتشخيص** |
| اكتشاف استخدام المعالج | ✅ | ✅ | ✅ | ✅ | |
| اكتشاف استخدام الذاكرة | ✅ | ✅ | ✅ | ✅ | |
| اكتشاف الحالة الصحية | ✅ | ✅ | ✅ | ✅ | |
| الملفات المفتوحة / المقابض (Handles) | ✅ | ⚠️ | ⚠️ | ✅ | على macOS وWindows: العدد فقط. |
| أقفال الملفات | ✅ | ✅ | ❌ | ✅ | على macOS: دون صلاحية «الوصول الكامل إلى القرص» (Full Disk Access)، لا تُفحص الملفات الموجودة في المجلدات المحمية بالخصوصية (سطح المكتب والمستندات والتنزيلات وiCloud)، ولا تلك الموجودة على وحدات تخزين أخرى أو أنظمة ملفات شبكية؛ وتذكر ملاحظةٌ عددها. على FreeBSD: الإصدار 13.2 وما بعده. |
| اكتشاف الملف الثنائي المحذوف | ✅ | ✅ | ✅ | ✅ | يحذّر إذا كان الملف التنفيذي مفقودًا. |
| تحذيرات القدرات (capabilities) | ✅ | ❌ | ❌ | ❌ | يحذّر من القدرات الخطيرة على العمليات التي ليست root. |
| سياق الأمان | ✅ | ❌ | ✅ | ❌ | على Linux: ملف تعريف AppArmor أو سياق SELinux؛ وعلى Windows: مستوى التكامل (elevated، system، low). |
| **السياق** |
| اكتشاف مستودع/فرع Git | ✅ | ✅ | ✅ | ✅ | |
| **الوضع التفاعلي (TUI)** |
| تبويب Processes | ✅ | ✅ | ✅ | ✅ | |
| تبويب Ports | ✅ | ✅ | ✅ | ✅ | |
| تبويب Containers | ✅ | ✅ | ✅ | ✅ | |
| تبويب Locks | ✅ | ✅ | ❌ | ✅ | يعرض مفتاح التبديل (‎`a`‎) كل الملفات المفتوحة. |
| تفاصيل العملية | ✅ | ✅ | ✅ | ✅ | |
| إجراءات العمليات | ✅ | ✅ | ✅ | ✅ | على Windows: الإجراء Terminate مماثل لـ Kill؛ ويضبط Renice فئة الأولوية. |

**دليل الرموز:** ✅ دعم كامل | ⚠️ دعم جزئي/محدود | ❌ غير متاح

---

### 9.2 ملاحظة حول الأذونات

#### Linux/FreeBSD

يفحص witr مجلدات النظام، وقد يتطلب ذلك صلاحيات مرتفعة.

إذا لم تظهر لك المعلومات المتوقعة، فجرّب تشغيل witr باستخدام sudo:

```bash
sudo witr [your arguments]
```

على Linux دون صلاحيات root، يُظهر المنفذ الذي تشغله عملية مستخدم آخر المستخدمَ الذي ينتمي إليه، لا العملية نفسها؛ وعندما لا تكون هناك عملية مرئية لك تفتح ملفًا لا تملكه، يقول witr إن عملية لمستخدم آخر قد تكون هي التي تفتحه (رمز الخروج ‎`3`‎). أما FreeBSD فيُظهر مقابس كل المستخدمين دون root، إلا إذا كانت قيمة ‎`security.bsd.see_other_uids`‎ أو ‎`see_other_gids`‎ تساوي 0، أو كانت ‎`see_jail_proc`‎ تساوي 0 أثناء عمل jail: عندها يذكر witr المقابس التي لا يستطيع رؤيتها ويخرج بالرمز ‎`2`‎ (ويمكن التحقق باستخدام sudo). ومع صلاحيات root، يُبلَّغ عن المنفذ الذي لا تشغله أي عملية بأنه غير موجود (رمز الخروج ‎`2`‎): وعلى WSL يكون ذلك عادةً عملية في توزيعة أخرى، لأن كل التوزيعات تتشارك شبكة واحدة. وحاويات Podman وnerdctl التي تعمل دون root (rootless) ملك للمستخدم الذي يشغّلها: تحت ‎`sudo`‎ يسأل witr بيئة تشغيل ذلك المستخدم إلى جانب بيئة تشغيل root، وعند العمل بصلاحيات root دون ‎`sudo`‎ يسأل بيئة تشغيل كل مستخدم لديه حاويات rootless قيد التشغيل. وعلى FreeBSD، حيث لا يوجد في Podman وضع rootless، لا يشغّل witr الأداة Podman إلا بصلاحيات root.

داخل الحاوية، يعمل root عادةً دون ‎`CAP_SYS_PTRACE`‎، لذا يُخفي Linux عنه تفاصيل عمليات المستخدمين الآخرين كما يُخفيها عن أي مستخدم آخر؛ وعندها يذكر witr تلك القدرة بدلًا من sudo (رمز الخروج ‎`3`‎). شغّل الحاوية مع ‎`--cap-add SYS_PTRACE`‎ ليتمكن witr من رؤية كل العمليات.

#### macOS

قد تتطلب بعض الإجراءات صلاحيات مرتفعة:

```bash
sudo witr [your arguments]
```

ملاحظة: بسبب ميزة حماية سلامة النظام (SIP) في macOS، قد يتعذر الوصول إلى بعض تفاصيل عمليات النظام حتى مع sudo.

دون root، يقرأ witr جداول المقابس في macOS بنفسه، فيرى المقابس المُستمِعة لكل المستخدمين. لكن macOS 27 يُخفيها عن نسخة witr الموقّعة توقيعًا مخصصًا (ad-hoc) أو ذاتيًا فقط (نسخة من ‎`go install`‎ أو ‎`go build`‎، أو نسخة أُعيد توقيعها)، وعن النسخة التي تعمل تحت برنامج موقّع توقيعًا مخصصًا (مثل tmux المبني عبر Homebrew)، وعن نسخة Intel التي تعمل تحت Rosetta (استخدم نسخة arm64)؛ وعندها يقول witr إن مقابس المستخدمين الآخرين مخفية (رمز الخروج ‎`3`‎). كما يُبقي macOS بيئات برامجه الخاصة (مثل ‎`/bin/zsh`‎) سرية، وتُشير ‎`--env`‎ إلى ذلك.

#### تشغيل witr بصلاحيات root (Linux, macOS, FreeBSD)

عند العمل بصلاحيات root، لا يشغّل witr البرامج المساعدة مثل ‎`docker`‎ أو ‎`crictl`‎ أو ‎`tmux`‎ بصلاحيات root إلا من مجلدات لا يستطيع تعديلها إلا root، متجاوزًا النسخ الموجودة في مجلد Homebrew أو في مجلدك الرئيسي. وإن لم توجد نسخة كهذه، يشغّلها باسم المستخدم الذي نفّذ ‎`sudo`‎ (ودون ‎`sudo`‎ لا يشغّلها إطلاقًا). وعلى جهاز Mac، يعني ذلك أن ‎`docker`‎ الخاص بـ Docker Desktop يعمل باسمك تحت ‎`sudo`‎، وهو الحساب الذي توجد فيه حاوياتك.

لا تسمح لأي شخص بتشغيل witr باستخدام ‎`sudo`‎ دون كلمة مرور ما لم تكن تأتمنه على صلاحيات root: فوضعه التفاعلي يستطيع إيقاف أي عملية أو إيقافها مؤقتًا.

#### Windows

لرؤية تفاصيل عمليات المستخدمين الآخرين وخدمات النظام، شغّل الطرفية **كمسؤول (Administrator)**.

```powershell
# Run in Administrator PowerShell
.\witr.exe [your arguments]
```

لا يوضح Windows ما إذا كان مقبس UDP متصلًا، لذا لا يُحتسب مقبس UDP على المنفذ 49152 أو ما فوقه، وهو النطاق الذي يخصصه Windows للعملاء، مقبسًا مُستمِعًا (فلا يظهر تحذير الواجهة العامة، ولا يطابقه ‎`witr all --listening`‎).

---

## 10. الرعاة

شكر خاص لكل من دعم **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
