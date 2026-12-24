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
*حقّق في جهاز Linux مُحاكى من خلال درس تعليمي موجَّه أو في بيئة معزولة للاستكشاف الحر، دون الحاجة إلى أي تثبيت.*<br>
*أو شغّل witr الحقيقي على [**جهاز Linux حقيقي داخل تبويب متصفحك**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=ar"><img width="1232" alt="واجهة TUI التفاعلية في witr، والأمر witr all --listening --summary --tree يُظهر ما شغّل كل عملية مُستمِعة، والأمر witr --port 5000 --short يتتبّع منفذًا وصولًا إلى node عبر PM2، وسير عمل على GitHub Actions يستخدم setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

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

عندما يعمل شيء ما على النظام، فهناك دائمًا سبب. وكثيرًا ما يكون هذا السبب غير مباشر، أو موزعًا بين مُشرفي العمليات (supervisors) والحاويات والخدمات والصدفات (shells).

تُظهر الأدوات الموجودة (‎`ps`‎ و‎`top`‎ و‎`lsof`‎ و‎`ss`‎ و‎`systemctl`‎ و‎`docker ps`‎) _ما_ الذي يعمل، وتترك لك أن تستنتج _لماذا_ بالجمع بين مخرجاتها.

يجعل **witr** هذا السبب صريحًا. فالمنافذ والخدمات والحاويات والملفات كلها تعود في النهاية إلى **PID**، ويجيب witr عن الأسئلة التالية:

1. ما الذي يعمل؟
2. ما الذي شغّله؟
3. ما الذي يديره؟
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

يكتفي witr بالقراءة، ولا يجمع أي بيانات قياس عن بُعد (telemetry). ولا يوقف عملية أو يغيّرها إلا عندما تطلب منه ذلك في العرض التفاعلي.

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
- يكتشف معمارية المعالج (‎`amd64`‎ أو ‎`arm64`‎؛ وعلى Linux أيضًا ‎`loong64`‎، و‎`386`‎ لمعمارية x86 ذات 32 بت، و‎`armv6`‎ لمعمارية ARM ذات 32 بت، بما فيها ARMv7)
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


يمكنك تثبيت **witr** من مستودع apt الخاص به، الذي يتوفر فيه كل إصدار جديد فورًا (Debian 11 وUbuntu 20.04 فما بعدهما، والتوزيعات المشتقة؛ لمعماريات amd64 وarm64 وloong64 وi386 وarmhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

بعد ذلك يُبقيه ‎`sudo apt upgrade`‎ محدّثًا. المستودع جزء من إصدارات witr على GitHub، ولا يحتوي إلا على أحدث إصدار. ويتحقق apt من كل ملف ينزّله مقابل قائمة الحزم الموقّعة الخاصة بالإصدار.

توفّر Debian وUbuntu أيضًا حزمة **witr** خاصة بهما (Ubuntu 26.04 فما بعده، وDebian testing وsid)، وكذلك توزيعات مشتقة مثل Kali Linux وDevuan وRaspbian. ويبقى كل إصدار من التوزيعة على نسخة witr التي صدر بها، لذا قد تكون هذه الحزمة متأخرة بعدة إصدارات:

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

يوفّر **witr** حزمًا أصلية لتوزيعات Linux الرئيسية: ملفات ‎`.deb`‎ و‎`.rpm`‎ و‎`.apk`‎ لمعماريات amd64 وarm64 وloong64 وx86 ذات 32 بت (‎`386`‎) وARM ذات 32 بت (‎`armv6`‎، التي تعمل أيضًا على ARMv7) على [صفحة الإصدارات على GitHub](https://github.com/pranshuparmar/witr/releases/latest). تحمل أسماؤها رقم الإصدار، لذا تبحث الأوامر التالية عن أحدثها في ملف ‎`SHA256SUMS`‎ الخاص بالإصدار وتتحقق من الملف المنزَّل مقابله:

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

على أنظمة ARM وx86 ذات 32 بت:

- يمكن أن يعمل نظام 32 بت على نواة 64 بت، كما يفعل Raspberry Pi OS بنسخة 32 بت على الطرازات الأحدث. عندئذٍ يعرض ‎`uname -m`‎ معمارية النواة، لذا اضبط ‎`ARCH="armv6"`‎ أو ‎`ARCH="386"`‎ بنفسك.
- لا تقبل Alpine إلا الحزم المبنية لمعماريتها بالضبط، لذا ترفض نسختها الخاصة بـ ARMv7 حزمة ‎`armv6`‎. استخدم سكربت التثبيت هناك.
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

إذا كنت توزّع witr ضمن منتج خاص بك، فأرفق معه ‎`witr-licenses.txt`‎ من الإصدار نفسه: فهو يضم نصوص تراخيص witr وكل ما بُني داخله. وتحتوي عليه بالفعل الحزم وملفات zip الخاصة بـ Windows.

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
# To make it permanent:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

إذا ظهرت بعد ذلك في النوافذ الجديدة رسالة تفيد بأن تشغيل السكربتات معطّل، فاسمح بتشغيل ملفك الشخصي (profile) باستخدام ‎`Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`‎.
</details>

<details>
<summary><strong>إلغاء التثبيت</strong></summary>
<br>

إذا ثبّته عبر مدير حزم (Homebrew أو Conda وغيرهما)، فاستخدم أمر إلغاء التثبيت الخاص به (مثل ‎`brew uninstall witr`‎). وإذا ثبّته من مستودع apt الخاص بـ witr، فاحذف ملفَّي المستودع أيضًا:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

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

كثيرًا ما يصطدم وكلاء البرمجة بالذكاء الاصطناعي (Claude Code وCodex وCursor وغيرهم) بمنافذ مشغولة، وخوادم تطوير منسية لا تزال تعمل، وحاويات محيّرة، فيلجؤون إلى سلسلة من أوامر ‎`lsof`‎ و‎`ps`‎ و‎`netstat`‎ و‎`docker ps`‎ لفهم ما يجري. أما witr فيجيب بأمر واحد:

- تطبع الراية **‎`--json`‎** التقرير الكامل، وتطبع البحث الفاشل على شكل ‎`{Target, Error}`‎. ويفعل ‎`witr all --json`‎ الشيء نفسه لكل العمليات، أو لكل عملية تطابق اسمًا أو مُرشِّحًا. انظر [8.3 مخرجات JSON](#83-مخرجات-json).
- تخبرك **رموز الخروج** بما حدث دون الحاجة إلى تحليل أي نص. ويعني رمز الخروج ‎`1`‎ أن العملية وُجدت ولديها تحذيرات؛ فهو لا يعني فشل witr. انظر [8.1 رموز الخروج](#81-رموز-الخروج).
- **مستندات للوكلاء:** يسرد ملف [llms.txt](../llms.txt) كل الصفحات بصيغة Markdown بسيطة، وتضم صفحة [witr بالتفصيل](../docs/reference.md) القواعد الدقيقة، وكل أشكال JSON، وما يُخفيه كل نظام.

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

كثيرًا ما تفشل مهام CI لأسباب يشرحها witr بأمر واحد، مثل منفذ لا يزال يشغله خادم من خطوة سابقة، أو عمليات تتراكم على مُشغِّل مُستضاف ذاتيًا (self-hosted runner).

يثبّت [setup-witr](https://github.com/pranshuparmar/setup-witr) أداة witr ويتحقق منها على مُشغِّلات Linux وmacOS وWindows. على سبيل المثال، لشرح سبب انشغال منفذ عند فشل إحدى الخطوات:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

يمنع ‎`|| true`‎ رمزَ خروج witr نفسه من إفشال الخطوة (انظر [8.1 رموز الخروج](#81-رموز-الخروج)).

على المُشغِّل المُستضاف ذاتيًا، يسرد ‎`witr all`‎ ما تركته المهمة قيد التشغيل، وما شغّل كل عملية. وبما أنه يخرج بالرمز 0 كلما عمل، فلا حاجة إلى ‎`|| true`‎:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

يضم [ملف README الخاص بـ setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) وصفات أخرى، مثل حفظ لقطة لكل العمليات مع نتائج المهمة.

---

## 5. الوضع التفاعلي (TUI)

يؤدي تشغيل ‎`witr`‎ دون وسائط، أو مع ‎`-i`‎، إلى فتح لوحة تحكم حية في الطرفية. أضف هدفًا لفتحه فيها: ‎`witr -i nginx`‎ أو ‎`witr -i --port 5432`‎ أو ‎`witr -i --container web`‎ أو ‎`witr -i --file <path>`‎.

- **تبويب Processes**: كل العمليات، مع إمكانية الفرز والبحث، وإلى جانبها مصدر العملية المحددة وأسلافها.
- **تبويب Ports**: المنافذ المُستمِعة والعمليات التي تملكها؛ ويعرض ‎`a`‎ كل المقابس.
- **تبويب Containers**: الحاويات العاملة من كل بيئات التشغيل التي يعثر عليها witr، في قائمة واحدة.
- **تبويب Locks**: أقفال الملفات في النظام كله؛ ويضيف ‎`a`‎ كل الملفات المفتوحة. غير متاح على Windows.
- **التفاصيل**: يفتح Enter التقرير الكامل، مع العمليات الفرعية والملفات المفتوحة ومتغيرات البيئة.
- **الإجراءات**: القتل (kill) أو الإنهاء (terminate) أو قطع الاتصال (hang up) أو المقاطعة (interrupt) أو الإيقاف المؤقت أو الاستئناف أو تغيير الأولوية (renice)، بعد رسالة تأكيد تذكر العملية بالاسم. ولن يُنفّذ witr أي إجراء على نفسه، ولا على الصدفة والطرفية اللتين يعمل فيهما. ولا يتوفر على Windows قطع الاتصال ولا المقاطعة.

يتحدّث كل تبويب تلقائيًا كل 3 ثوانٍ، وبوتيرة أقل عندما يكون الجهاز مشغولًا إلى حد لا يستطيع معه مجاراة ذلك. وتتكيّف الألوان مع الطرفية، فاتحة كانت أو داكنة.

### المفاتيح

| المكان | المفاتيح |
|-------|------|
| في كل مكان | التبديل بين التبويبات بـ ‎`1`‎–‎`4`‎ (‎`1`‎–‎`3`‎ على Windows)؛ البحث بـ ‎`/`‎ في التبويب الحالي عن الصفوف التي تحتوي على كل الكلمات المكتوبة، بأي ترتيب (‎`python 8000`‎)؛ الرجوع أو الخروج بـ ‎`q`‎ أو Esc؛ ويخرج Ctrl+C دائمًا |
| القوائم | التنقل بـ ↑/↓ أو ‎`j`‎/‎`k`‎؛ يفتح Enter الصف؛ التنقل بين القائمة ولوحتها الجانبية بـ Tab أو ←/→ أو ‎`h`‎/‎`l`‎؛ يفتح ‎`a`‎ الإجراءات (Processes)، أو يعرض كل المقابس (Ports) أو كل الملفات المفتوحة (Locks) |
| الفرز (كرّر لعكس الترتيب) | في Processes: ‎`p`‎ المعرّف PID، ‎`n`‎ الاسم، ‎`u`‎ المستخدم، ‎`c`‎ المعالج، ‎`m`‎ الذاكرة، ‎`t`‎ وقت البدء · في Ports: ‎`p`‎ المنفذ، ‎`t`‎ البروتوكول، ‎`n`‎ العنوان، ‎`s`‎ الحالة · في Containers: ‎`i`‎ المعرّف، ‎`n`‎ الاسم، ‎`r`‎ بيئة التشغيل، ‎`g`‎ الصورة، ‎`s`‎ الوضع · في Locks: ‎`p`‎ المعرّف PID، ‎`n`‎ العملية، ‎`t`‎ النوع، ‎`m`‎ النمط، ‎`f`‎ المسار |
| تفاصيل العملية | التمرير بـ ↑/↓؛ التبديل بين التقرير ومتغيرات البيئة بـ Tab أو ←/→ أو ‎`h`‎/‎`l`‎؛ يفتح ‎`a`‎ الإجراءات |
| الإجراءات (بعد ‎`a`‎) | اضغط ‎`k`‎ للقتل (kill)، و‎`t`‎ للإنهاء (terminate)، و‎`h`‎ لقطع الاتصال (hang up، أي SIGHUP)، و‎`i`‎ للمقاطعة (interrupt، أي SIGINT، مثل Ctrl+C)، و‎`p`‎ للإيقاف المؤقت، و‎`r`‎ للاستئناف، و‎`n`‎ لتغيير الأولوية (renice)؛ ثم يؤكد ‎`y`‎، ويُلغي ‎`n`‎ أو Esc. أما renice فيطلب بدلًا من ذلك قيمة nice (من −20 إلى 19) |

تعمل الفأرة أيضًا: انقر للتحديد، وانقر نقرًا مزدوجًا للفتح، وانقر عنوان عمود للفرز.

---

## 6. أمثلة على المخرجات

> 💡 هل تفضّل التعلّم بالممارسة؟ هذه الأمثلة مأخوذة من الجهاز المُحاكى في [الدرس التعليمي التفاعلي في المتصفح](https://pranshuparmar.github.io/witr/?lang=ar)، حيث يمكنك تشغيلها بنفسك. ولتجربة witr الحقيقي، هناك [جهاز Linux حقيقي في تبويب متصفحك](https://pranshuparmar.github.io/tabserver/?machine=witr).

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
Description : Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

تتضمن الشجرة العمليات الفرعية المباشرة للهدف (حتى 10 عمليات).

---

### 6.4 تطابقات متعددة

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

لا يسأل witr إلا عندما تكون التطابقات برامج منفصلة. وعندما يكون أحدها هو الذي شغّل البقية، كما يشغّل الخادم عملياته العاملة (workers)، يشرح witr ذلك البرنامج ويذكر البقية:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

تعمل ‎`--port`‎ و‎`--file`‎ بالطريقة نفسها. ويشرح ‎`witr all nginx`‎ كل عملية على حدة.

تُطابَق الأسماء كسلاسل جزئية، لذا يعثر ‎`ssh`‎ أيضًا على كل ‎`sshd`‎؛ أما ‎`witr ssh -x`‎ فلا يطابق إلا الاسم الكامل. وتجد القواعد الدقيقة في قسم [العثور على عملية](../docs/reference.md#finding-a-process).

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

Notes       : running as root
```

تعثر الراية ‎`--file`‎ على العمليات التي تُبقي ملفًا مفتوحًا: ملف قفل، أو ملف سجل، أو برنامج قيد التشغيل (وهو سبب رسالة «Text file busy»)، أو الخادم الذي يقف خلف مقبس Unix.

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

Notes       : running as root, no container healthcheck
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

يمكن تكرار رايات الأهداف والمزج بينها، وتعمل كل أوضاع المخرجات مع عدة أهداف. والهدف الذي يفشل يعرض خطأه في قسمه الخاص.

---

### 6.8 التحذيرات والمخرجات المفصّلة وJSON

يُختتم التقرير القياسي بالملاحظات والتحذيرات، إن وُجدت. الملاحظات حقائق تستحق أن تعرفها، وهي طبيعية لدى كثير من العمليات، مثل العمل بصلاحيات root (انظر 6.6). أما التحذيرات فهي علامات على وجود خلل، وتجعل witr يخرج بالرمز ‎`1`‎. وتعرض الراية ‎`--warnings`‎ الملاحظات والتحذيرات وحدها:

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

في هذا المثال، حُدّث Node.js بينما ظل PM2 يعمل، لذا لا يزال PM2 يعمل بالنسخة القديمة.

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
    "Description": "Started by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

يوضح القسم [8.3 مخرجات JSON](#83-مخرجات-json) ما يمكن للسكربتات الاعتماد عليه.
</details>

---

### 6.9 كل العمليات (`witr all`)

يشرح ‎`witr all`‎ كل العمليات الجارية في لحظة واحدة، أو كل عملية تطابق اسمًا أو مُرشِّحًا. وتعرض ‎`--summary`‎ الجهاز كله في لمحة واحدة، مجمّعًا حسب ما شغّل كل عملية:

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
<summary>الرايتان <strong><code>--summary --tree</code></strong>: كل العمليات في شجرة واحدة، مع وسمٍ يبيّن ما شغّلها</summary>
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

ودون ‎`--summary`‎، تحصل كل عملية على تقريرها الخاص، أو على ‎`--short`‎ أو ‎`--tree`‎ أو ‎`--warnings`‎ (العمليات التي لها تحذيرات فقط) أو ‎`--env`‎. بعض الاستخدامات:

```bash
witr all nginx                      # every nginx process, not only the one that started the rest
witr all --source unknown --short   # what nothing explains, one line each
witr all --listening                # everything listening, and why it runs
witr all --user postgres --since 1h # a user's processes started in the last hour
witr all --parent 1234 --tree       # everything a process started, directly or through others
witr all --json | gzip > snapshot.json.gz   # a snapshot to keep and review later
```

لا يحتفظ witr بأي سجل تاريخي: حفظ اللقطات ومقارنتها متروك لك. وتجد المُرشِّحات في [7.1](#71-witr-all).

---

## 7. الرايات والخيارات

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

- **الأسماء** تُطابَق كسلاسل جزئية، في أسماء العمليات أولًا، ولا تُطابَق في أسطر الأوامر إلا إذا لم تكن هناك عملية بذلك الاسم.
- **القوائم**: تقبل ‎`--pid`‎ و‎`--port`‎ و‎`--container`‎ أيضًا قيمًا مفصولة بفواصل (‎`--pid 1234,5678`‎). أما ‎`--file`‎ فتأخذ مسارًا واحدًا لكل راية، لأن المسار قد يحتوي على فاصلة.
- **دون هدف** تُفتح واجهة TUI. أما في سكربت أو أنبوب أو CI، أو مع وضع مخرجات مثل ‎`--json`‎، فيكون ذلك خطأً (رمز الخروج ‎`4`‎).
- **الألوان** لا تُستخدم إلا في الطرفية. وتُطفئها ‎`--no-color`‎ أو متغير البيئة ‎`NO_COLOR`‎. وتُبقيها ‎`--force-color`‎ عبر الأنبوب، من أجل برنامج عرض بالصفحات (‎`witr nginx --force-color | less -R`‎) أو المعاينة في [fzf أو skim](../docs/reference.md#fzf-and-skim).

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

- تكرار المُرشِّح يطابق أيًّا من قيمه (‎`--user root --user www-data`‎)؛ أما المُرشِّحات المختلفة فيجب أن تتطابق كلها.
- القيمة الفارغة (‎`--pid "$PID"`‎ و‎`PID`‎ غير مضبوط) خطأ، ولا تكون أبدًا مُرشِّحًا يطابق كل شيء بصمت.
- تتطلب ‎`--container`‎ أن تعمل عمليات الحاوية على هذا المضيف (Linux، FreeBSD). أما للحاوية داخل آلة افتراضية (Docker Desktop، macOS، Windows)، فاستخدم ‎`witr --container <name>`‎.
- يُستبعد witr نفسه وخيوط النواة. وتُدرج العمليات التي تتعذر قراءتها في النهاية.

---

## 8. سلوك المخرجات

### 8.1 رموز الخروج

| الرمز | المعنى |
|------|---------|
| 0 | سليم: عُثر على العملية، دون تحذيرات (قد تكون لها ملاحظات) |
| 1 | تحذيرات: عُثر على العملية ولكن لديها تحذير واحد أو أكثر |
| 2 | غير موجود: لا توجد عملية أو خدمة أو حاوية مطابقة، أو لا يوجد منها ما يُسمح لك برؤيته (وعندها تذكر الرسالة ذلك) |
| 3 | رُفض الإذن: صلاحيات غير كافية، أو بيئة تشغيل حاويات ترفض وصولك إليها (أعد المحاولة باستخدام sudo؛ انظر [9.2](#92-ملاحظة-حول-الأذونات)) |
| 4 | مدخلات غير صالحة: وسائط خاطئة، أو تطابق عدة برامج منفصلة |
| 5 | خطأ داخلي: حدث فشل غير متوقع، أو لم تستجب بيئة تشغيل حاويات في الوقت المحدد |
| 6 | السبب مجهول: عُثر على العملية، لكن تعذّر تتبّع ما شغّلها (توضح تحذيراتها السبب) |

مع وجود عدة أهداف، تكون الغلبة للنتيجة الأشد. وتأتي حالة «السبب مجهول» في مرتبة أعلى من التحذيرات، لكن أدنى من كل حالات الفشل (من 2 إلى 5).

يخرج ‎`witr all`‎ بالرمز ‎`0`‎ كلما اكتمل تشغيله، سواء وُجدت تحذيرات أم لا. ويخرج بالرمز ‎`2`‎ عندما لا تطابق أسماؤه أو ‎`--pid`‎ أو ‎`--port`‎ أو ‎`--file`‎ أو ‎`--container`‎ أي شيء (و‎`3`‎ عندما قد يكون ما طلبته مخفيًا عنك)، و‎`4`‎ عند المدخلات الخاطئة، و‎`5`‎ أو ‎`3`‎ عندما يتعذر عليه قراءة قائمة العمليات.

---

### 8.2 أقسام المخرجات القياسية

| القسم | ما يعرضه |
|---------|---------------|
| **العملية (Process)** | الاسم، وPID، والمستخدم، والأمر، ووقت البدء، والحالة الصحية (‎`zombie`‎، ‎`stopped`‎، ‎`high-cpu`‎، ‎`high-mem`‎). وحيثما ينطبق ذلك: مرات إعادة التشغيل مع سياسة إعادة التشغيل، والحاوية مع صورتها ومنافذها ومشروع Compose، وكيفية تقييد العملية (AppArmor، SELinux، App Sandbox، elevated، …) |
| **سبب الوجود (Why It Exists)** | سلسلة العمليات التي أدّت إلى هذه العملية. وتشير ‎`? (original parent exited)`‎ إلى موضع الحلقة المفقودة، بدلًا من نسبة تشغيل العملية إلى ما تبنّاها |
| **المصدر (Source)** | ما شغّل العملية أو ما يديرها، مع ملف الوحدة والجدولة وإعداد إعادة التشغيل إن وُجدت |
| **السجلات (Logs)** | أين تُقرأ سجلاتها: الملفات التي تُكتب فيها مخرجاتها، أو الأمر الذي يعرضها، مثل ‎`journalctl -u nginx.service`‎ |
| **السياق** | مجلد العمل، ومستودع Git والفرع، والمقابس: المُستمِعة أولًا، ثم الاتصالات على شكل ‎`local → remote`‎ |
| **الملاحظات (Notes)** | حقائق طبيعية لدى كثير من العمليات |
| **التحذيرات (Warnings)** | علامات على وجود خلل |

#### المصدر (Source)

يذكر witr مصدرًا أساسيًا واحدًا:

- وحدة systemd، أو مهمة launchd، أو خدمة Windows، أو خدمة rc.d في FreeBSD
- حاوية (Docker وPodman وKubernetes وغيرها)، أو بيئة Snap/Flatpak المعزولة (Linux)
- مدير عمليات (pm2، supervisord، runit، s6، circus، monit، god، nssm)
- مهمة cron
- جلسة SSH، مع عنوان IP البعيد والطرفية
- صدفة تفاعلية، مع جلسة tmux أو screen الخاصة بها
- القيمة ‎`unknown`‎، عندما تكون العملية التي شغّلتها قد انتهت ولا يفسّرها شيء آخر

تُعرض إعدادات إعادة التشغيل (‎`Restart=`‎ في systemd، وKeepAlive في launchd، وإجراءات الاسترداد لخدمة Windows، وسياسة الحاوية) كما هي مخزّنة. وهي لا تضمن أن تعود عملية قُتلت إلى العمل.

#### التحذيرات (Warnings)

أيٌّ منها يجعل witr يخرج بالرمز ‎`1`‎ (أو ‎`6`‎ عندما يتعذر تتبّع ما شغّل العملية):

- عملية زومبي (defunct) أو متوقفة
- خدمة أو حاوية أُعيد تشغيلها أكثر من 5 مرات
- لا يوجد مُشرف أو مدير خدمات معروف
- العملية الأم الأصلية انتهت
- الملف التنفيذي موجود في مجلد مؤقت، أو حُذف بعد بدء العملية
- المتغير ‎`LD_PRELOAD`‎ (Linux، FreeBSD) أو ‎`DYLD_*`‎ (macOS) مضبوط، ويمكنه حقن مكتبة

#### الملاحظات (Notes)

لا تغيّر الملاحظات رمز الخروج:

- العمل بصلاحيات root، أو بقدرات مرتفعة (capabilities) (Linux)
- الاستماع على كل الواجهات
- مجلد عمل غير معتاد (‎`/tmp`‎ أو ‎`/var/tmp`‎، أو ‎`/`‎ دون مدير خدمات)
- استهلاك أكثر من ساعتين من وقت المعالج، أو استخدام أكثر من 1 GB من الذاكرة، أو العمل منذ أكثر من 90 يومًا
- عدم وجود فحص سلامة (healthcheck) مُهيّأ لحاويتها
- عملية معلّقة (Windows)

يشرح قسم [قراءة التقرير](../docs/reference.md#reading-the-report) كل جزء بالتفصيل.

---

### 8.3 مخرجات JSON

صُمّمت ‎`--json`‎ للسكربتات والأدوات، ومخرجاتها بمثابة عقد:

- **ثابت:** أسماء الحقول ومعانيها وأنواعها. قد تضيف الإصدارات حقولًا جديدة، لذا تجاهل أي حقل لا تعرفه.
- **ليس جزءًا من العقد:** ترتيب الحقول، والمسافات البيضاء، وصياغة الرسائل (‎`Error`‎ و‎`Note`‎ و‎`Notes`‎ و‎`Description`‎ والتحذيرات). اعتمد في المطابقة على الحقول ورموز الخروج، لا على الجمل.
- **القيم الفارغة** قد تكون ‎`null`‎، أو قائمة فارغة، أو قد تُحذف. والرقم المحذوف هو رقم لم يستطع witr قراءته أو لا يوفّره النظام؛ أما 0 فهو 0 حقيقي.
- **التغييرات الكاسرة للتوافق** لا تصدر إلا في إصدار تنص ملاحظاته عليها صراحة.

| الأمر | المخرجات |
|---------|--------|
| ‎`witr <target> --json`‎ | التقرير الكامل: ‎`Target`‎ و‎`Process`‎ و‎`Ancestry`‎ و‎`Source`‎ و‎`Warnings`‎ و‎`Notes`‎ وغيرها. تُستبعد متغيرات البيئة: استخدم ‎`--env --json`‎ |
| ‎`--short`‎ أو ‎`--tree`‎ أو ‎`--warnings`‎ أو ‎`--env`‎ مع ‎`--json`‎ | ذلك الجزء من التقرير فقط |
| بحث فاشل | كائن ‎`{Target, Error}`‎، بالإضافة إلى ‎`Matches`‎ عندما تتطابق عدة برامج |
| عدة أهداف | قائمة، مُدخل واحد لكل هدف، بالترتيب المُعطى |
| ‎`witr all --json`‎ | كائن ‎`{CapturedAt, Hostname, …, Processes, Errors, Notes}`‎؛ ومع ‎`--summary`‎ يحل ‎`Sources`‎ محل ‎`Processes`‎، ومع ‎`--summary --tree`‎ يحل محله ‎`Tree`‎ |

يسرد قسم [أشكال JSON](../docs/reference.md#json-shapes) كل الأشكال كاملةً.

---

## 9. دعم المنصات

- نظام **Linux**: معماريات x86_64 وarm64 وloong64، وx86 ذات 32 بت، وARM ذات 32 بت (ARMv6 وما بعده)
- أنظمة **macOS وWindows وFreeBSD**: معماريتا x86_64 وarm64

### 9.1 جدول توافق الميزات

#### على كل الأنظمة

| الميزة | Linux | macOS | Windows | FreeBSD | ملاحظات |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| البحث بالاسم أو PID أو المنفذ أو الملف أو الحاوية | ✅ | ✅ | ✅ | ✅ | عدة أهداف معًا، بأي مزيج |
| كل العمليات دفعة واحدة (‎`witr all`‎) | ✅ | ✅ | ✅ | ✅ | |
| سلسلة الأسلاف، والعمليات الأم المنتهية | ✅ | ✅ | ✅ | ✅ | |
| سطر الأوامر، ووقت البدء، ومجلد العمل | ✅ | ✅ | ✅ | ✅ | |
| مستودع Git والفرع | ✅ | ✅ | ✅ | ✅ | |
| المنافذ المُستمِعة، والاتصالات | ✅ | ✅ | ✅ | ✅ | |
| منافذ الحاويات المنشورة | ✅ | ✅ | ✅ | ✅ | يُتتبَّع كل منها إلى الحاوية التي تقف خلفه |
| مدير الخدمات | ✅ | ✅ | ✅ | ✅ | يدعم systemd وlaunchd وWindows Services وrc.d؛ مع ملف الوحدة أو ملف plist أو مفتاح السجل (Registry Key) أو سكربت rc |
| مديرو العمليات | ✅ | ✅ | ✅ | ✅ | يدعم PM2 وsupervisord وrunit وs6 وNSSM وغيرها |
| الحاويات | ✅ | ✅ | ✅ | ✅ | يدعم Docker وPodman وnerdctl وKubernetes (crictl) عبر أوامرها الخاصة؛ وColima على Linux وmacOS؛ وIncus وLXC وLXD على Linux؛ وjails على FreeBSD؛ و‎`container`‎ من Apple على macOS |
| جلسات SSH | ✅ | ✅ | ✅ | ✅ | |
| المعالج والذاكرة والحالة الصحية | ✅ | ✅ | ✅ | ✅ | |
| كيفية تقييد العملية | ✅ | ✅ | ✅ | ✅ | عبر AppArmor أو SELinux؛ وApp Sandbox وhardened runtime؛ ومستوى التكامل (integrity level)؛ وCapsicum ووسم MAC |
| التحذيرات والملاحظات، ومخرجات JSON | ✅ | ✅ | ✅ | ✅ | |
| تبويبات Processes وPorts وContainers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### حسب النظام

| الميزة | Linux | macOS | Windows | FreeBSD | ملاحظات |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| مهام cron | ✅ | ✅ | ❌ | ✅ | |
| الجدولة | ✅ | ✅ | ❌ | ❌ | مؤقّتات systemd، وفواصل launchd الزمنية وتقويماته |
| إعداد إعادة التشغيل | ✅ | ✅ | ✅ | ❌ | يعرض ‎`Restart=`‎ في systemd، وKeepAlive في launchd، وإجراءات الاسترداد في Windows. وتُعرض سياسة إعادة تشغيل الحاوية على كل الأنظمة |
| عدد مرات إعادة التشغيل | ✅ | ⚠️ | ⚠️ | ⚠️ | خدمات systemd على Linux، والحاويات على كل الأنظمة. وعلى FreeBSD، حاويات Podman الخاصة بـ root فقط التي يُبحث عنها باستخدام ‎`--container`‎ |
| موقع السجلات | ✅ | ✅ | ⚠️ | ✅ | على Windows: برنامج Event Viewer للخدمات، لكن دون الملفات التي تكتب فيها العملية |
| بيئة Snap/Flatpak المعزولة | ✅ | ❌ | ❌ | ❌ | |
| اسم جلسة tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| متغيرات البيئة | ✅ | ⚠️ | ⚠️ | ✅ | يُبقي macOS متغيرات برامجه الخاصة سرية، ويفعل Windows ذلك مع متغيرات العمليات المحمية |
| القدرات المرتفعة (capabilities) | ✅ | ❌ | ❌ | ❌ | |
| الملفات المفتوحة (‎`--verbose`‎) | ✅ | ⚠️ | ⚠️ | ⚠️ | على macOS: العدد وأول عشرة ملفات. وعلى Windows وFreeBSD: العدد فقط |
| أقفال الملفات، وتبويب Locks | ✅ | ✅ | ❌ | ✅ | على macOS: تتطلب بعض المجلدات صلاحية «الوصول الكامل إلى القرص» (Full Disk Access). وعلى FreeBSD: الإصدار 13.2 وما بعده |
| إجراءات العمليات (TUI) | ✅ | ✅ | ⚠️ | ✅ | على Windows: الإجراء Terminate مطابق للإجراء Kill، ولا يتوفر قطع الاتصال (hang up) ولا المقاطعة (interrupt) |

✅ دعم كامل | ⚠️ دعم جزئي | ❌ غير متاح

### 9.2 ملاحظة حول الأذونات

يعمل witr دون صلاحيات root، لكن النظام قد يُخفي عنه عمليات المستخدمين الآخرين. وعندما يؤثر ذلك في الإجابة، يصرّح witr به (غالبًا مع رمز الخروج ‎`3`‎)، ويؤدي تشغيله باستخدام ‎`sudo`‎، أو من طرفية تعمل **كمسؤول (Administrator)** على Windows، إلى إظهار البقية:

```bash
sudo witr [your arguments]
```

- **ظهور ‎`witr: command not found`‎ مع sudo:** لا يبحث sudo في المجلد الذي يوجد فيه witr (غالبًا ‎`~/go/bin`‎). اكتب المسار الكامل: ‎`sudo "$(command -v witr)" [your arguments]`‎.
- **داخل الحاوية**، لا يستطيع حتى root عادةً رؤية عمليات المستخدمين الآخرين. شغّل الحاوية مع ‎`--cap-add SYS_PTRACE`‎.
- **على macOS**، تبقى بعض عمليات النظام سرية حتى مع sudo. كما يُخفي macOS 27 مقابس المستخدمين الآخرين عن نسخة witr أُعيد توقيعها، أو عن نسخة تعمل داخل tmux مبني بواسطة Homebrew. وعندئذٍ ينبّه witr إلى ذلك، ويُظهرها sudo.
- **الحاويات مع sudo**: يسأل witr بيئة Podman أو nerdctl الخاصة بك التي تعمل دون root (rootless)، إلى جانب تلك الخاصة بـ root.

> [!WARNING]
> لا تسمح لأي شخص بتشغيل witr باستخدام ‎`sudo`‎ دون كلمة مرور ما لم تكن تأتمنه على صلاحيات root: فوضعه التفاعلي يستطيع إيقاف أي عملية أو إيقافها مؤقتًا.

تجد ما يُخفيه كل نظام، وكيف يشغّل witr البرامج المساعدة بصلاحيات root، في قسم [ما يستطيع witr رؤيته](../docs/reference.md#what-witr-can-see).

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
