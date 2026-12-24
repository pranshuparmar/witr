<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · **ไทย** · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>นี่คือฉบับแปลของ [README ภาษาอังกฤษ](../README.md) ซึ่งเป็นฉบับอ้างอิงหลักและอาจมีเนื้อหาใหม่กว่า</sub>

# witr

### ทำไมสิ่งนี้ถึงทำงานอยู่?
ติดตามโปรเซส พอร์ต คอนเทนเนอร์ หรือไฟล์ใดก็ได้ ย้อนกลับไปจนถึงห่วงโซ่ที่เริ่มมันขึ้นมาได้อย่างแม่นยำ<br>
ด้วยคำสั่งเดียว เป็น JSON ที่โปรแกรมอ่านได้ หรือผ่าน [TUI แบบอินเทอร์แอกทีฟ](#5-โหมดอินเทอร์แอกทีฟ-tui)

[![รุ่นล่าสุด](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![แอ็กชัน setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![แพลตฟอร์ม](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-แพลตฟอร์มที่รองรับ) <br> [![ตัวจัดการแพ็กเกจ](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr บน Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="อันดับ 1 repository Go ประจำเดือนบน Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="อันดับ 1 Show HN ประจำเดือนบน Hacker News ธันวาคม 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - ทำไมสิ่งนี้ถึงทำงานอยู่? ติดตามโปรเซส พอร์ต คอนเทนเนอร์ หรือไฟล์ | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-ทุกโปรเซส-witr-all) ทุกโปรเซสในคราวเดียว &nbsp;·&nbsp; 🤖 [**เอเจนต์ AI**](#3-ใช้-witr-กับ-ai-coding-agent) พร้อม JSON และ skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-ใช้-witr-ใน-github-actions) พร้อม setup-witr

### 🎮 [**ลองใช้ witr บนเบราว์เซอร์ของคุณ →**](https://pranshuparmar.github.io/witr/?lang=th)
*สำรวจเครื่อง Linux จำลองผ่านบทช่วยสอนแบบมีคำแนะนำ หรือแซนด์บ็อกซ์ที่ลองเล่นได้อย่างอิสระ โดยไม่ต้องติดตั้งอะไร*<br>
*หรือรัน witr ตัวจริงบน [**เครื่อง Linux จริงในแท็บเบราว์เซอร์ของคุณ**](https://pranshuparmar.github.io/tabserver/?machine=witr)*

<a href="https://pranshuparmar.github.io/witr/?lang=th"><img width="1232" alt="TUI แบบอินเทอร์แอกทีฟของ witr, คำสั่ง witr all --listening --summary --tree ที่แสดงว่าอะไรเป็นตัวเริ่มแต่ละโปรเซสที่กำลัง listen, คำสั่ง witr --port 5000 --short ที่ติดตามพอร์ตไปจนถึง node ผ่าน PM2 และ workflow ของ GitHub Actions ที่ใช้ setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**วัตถุประสงค์**](#1-วัตถุประสงค์) • [**การติดตั้ง**](#2-การติดตั้ง) • [**AI Agent**](#3-ใช้-witr-กับ-ai-coding-agent) • [**GitHub Actions**](#4-ใช้-witr-ใน-github-actions) • [**TUI**](#5-โหมดอินเทอร์แอกทีฟ-tui)
<br>
[**ตัวอย่าง**](#6-ตัวอย่างผลลัพธ์) • [**แฟล็ก**](#7-แฟล็กและตัวเลือก) • [**พฤติกรรมของผลลัพธ์**](#8-พฤติกรรมของผลลัพธ์) • [**แพลตฟอร์ม**](#9-แพลตฟอร์มที่รองรับ) • [**ผู้สนับสนุน**](#10-ผู้สนับสนุน)

</div>

---

## 1. วัตถุประสงค์

**witr** มีขึ้นเพื่อตอบคำถามเพียงข้อเดียว:

> **ทำไมสิ่งนี้ถึงทำงานอยู่?**

เมื่อมีบางอย่างทำงานอยู่บนระบบ ย่อมมีสาเหตุเสมอ สาเหตุนั้นมักเป็นทางอ้อม หรือกระจายอยู่ตาม supervisor คอนเทนเนอร์ เซอร์วิส และเชลล์

เครื่องมือที่มีอยู่ (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) บอกได้ว่า _อะไร_ กำลังทำงานอยู่ แต่ปล่อยให้คุณหาเอาเองว่า _ทำไม_ ด้วยการนำผลลัพธ์ของเครื่องมือเหล่านั้นมาประกอบกัน

**witr** ทำให้สาเหตุนั้นชัดเจน พอร์ต เซอร์วิส คอนเทนเนอร์ และไฟล์ ล้วนโยงกลับไปหา **PID** ได้ทั้งหมด และ witr จะตอบว่า:

1. อะไรกำลังทำงานอยู่?
2. อะไรเป็นตัวเริ่มมัน?
3. อะไรเป็นตัวจัดการมัน?
4. มันอยู่ในบริบทใด?
5. มีอะไรอีกบ้างที่ทำงานอยู่บนระบบนี้ และทำไม?

คำตอบจะออกมาเป็นรายงานเดียวที่คนอ่านเข้าใจได้ง่าย เป็น JSON สำหรับสคริปต์และ AI agent หรือแสดงใน **แดชบอร์ด TUI แบบอินเทอร์แอกทีฟ**

```bash
witr node                 # ทำไมโปรเซส node นี้ถึงทำงานอยู่?
witr --port 8080          # อะไรครองพอร์ต 8080 อยู่ และทำไม?
witr --pid 1234 --tree    # บรรพบุรุษและโปรเซสลูกของมันในรูปแบบต้นไม้
witr --container redis    # คอนเทนเนอร์ ครอบคลุม Docker, Podman, Kubernetes และอื่น ๆ
witr all --summary --tree # ทุกโปรเซสบนเครื่อง และเหตุผลที่แต่ละตัวทำงานอยู่
witr --port 8080 --json   # คำตอบเดียวกันสำหรับสคริปต์และ AI agent
witr                      # เรียกดูทุกอย่างใน TUI แบบอินเทอร์แอกทีฟ
```

witr อ่านข้อมูลเพียงอย่างเดียว และไม่มีการเก็บข้อมูลการใช้งาน (telemetry) witr จะหยุดหรือเปลี่ยนแปลงโปรเซสก็ต่อเมื่อคุณสั่งในมุมมองแบบอินเทอร์แอกทีฟเท่านั้น

> 📖 อยากรู้ไหมว่า witr เกิดขึ้นมาได้อย่างไร? [อ่านเรื่องราว](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)

---

## 2. การติดตั้ง

witr แจกจ่ายในรูปแบบไบนารีแบบ static ไฟล์เดียว สำหรับ Linux, macOS, FreeBSD และ Windows ตั้งแต่ 0.4.0 เป็นต้นไป ทุกไฟล์ที่รุ่นนั้นระบุไว้ใน `SHA256SUMS` จะมี [build attestation](https://github.com/pranshuparmar/witr/attestations) ด้วย ซึ่งเป็นบันทึกที่ลงลายมือชื่อว่า workflow สำหรับออกรุ่นของ witr เองเป็นผู้สร้างไฟล์นั้น ดูวิธีตรวจสอบได้ที่ [ติดตั้งด้วยตนเอง](#23-ติดตั้งจากซอร์สโค้ดและติดตั้งด้วยตนเอง)

นอกจากนี้ยังมีแพ็กเกจให้ในหลายดิสทริบิวชันและตัวจัดการแพ็กเกจ (ดูสถานะได้ที่ [Repology](https://repology.org/project/witr/versions)) ทั้งนี้แพ็กเกจที่ชุมชนดูแลอาจออกตามหลังรุ่นที่เผยแพร่บน GitHub

> [!TIP]
> หากคุณใช้ตัวจัดการแพ็กเกจ (Homebrew, Conda, Winget ฯลฯ) เราแนะนำให้ติดตั้งผ่านตัวนั้นเพื่อให้อัปเดตได้ง่ายขึ้น มิฉะนั้น สคริปต์ติดตั้งคือวิธีที่เร็วที่สุดในการเริ่มต้นใช้งาน

---

### 2.1 ติดตั้งแบบรวดเร็ว

#### Unix (Linux, macOS และ FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>รายละเอียดสคริปต์</summary>

สคริปต์จะ:
- ตรวจหาระบบปฏิบัติการของคุณ (`linux`, `darwin` หรือ `freebsd`)
- ตรวจหาสถาปัตยกรรม CPU ของคุณ (`amd64` หรือ `arm64`; บน Linux ยังมี `loong64`, `386` สำหรับ x86 แบบ 32 บิต และ `armv6` สำหรับ ARM แบบ 32 บิต รวมถึง ARMv7)
- ดาวน์โหลดไบนารีและ man page จากรุ่นล่าสุดที่เผยแพร่
- ตรวจสอบไฟล์เหล่านั้นกับ `SHA256SUMS` ของรุ่นนั้น และหยุดหากไม่ตรงกัน
- ติดตั้งไบนารีไปที่ `/usr/local/bin/witr`
- ติดตั้ง man page (`witr.1` และอีกหนึ่งไฟล์ต่อหนึ่งคำสั่งย่อย เช่น `witr-all.1`) ไปที่ `/usr/local/share/man/man1/`

บน FreeBSD สคริปต์ต้องใช้ `bash` และ `curl` ซึ่งไม่มีมาในระบบพื้นฐาน (base system): ให้รัน `pkg install bash curl` ก่อน หรือติดตั้ง witr ด้วย `pkg install witr` (ดูด้านล่าง)

หากต้องการติดตั้งไว้ที่อื่น เช่น `~/.local` (ไม่ต้องใช้ sudo) ให้ตั้งค่า `INSTALL_PREFIX` ให้กับ `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>รายละเอียดสคริปต์</summary>

สคริปต์จะ:
- ตรวจหาสถาปัตยกรรม CPU ของคุณ (`amd64` หรือ `arm64`)
- ดาวน์โหลดไฟล์ zip ของรุ่นล่าสุด
- ตรวจสอบไฟล์นั้นกับ `SHA256SUMS` ของรุ่นนั้น และหยุดหากไม่ตรงกัน
- แตกไฟล์ `witr.exe` ไปที่ `%LocalAppData%\witr\bin`
- เพิ่มโฟลเดอร์นั้นลงใน `PATH` ระดับผู้ใช้ของคุณ

</details>

---

### 2.2 ตัวจัดการแพ็กเกจ

<details>
<summary><strong>APT (Debian, Ubuntu และดิสทริบิวชันที่พัฒนาต่อยอด)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


ติดตั้ง **witr** จาก apt repository ของ witr เอง ซึ่งมีรุ่นใหม่ทุกรุ่นให้ทันที (Debian 11 และ Ubuntu 20.04 ขึ้นไป รวมถึงดิสทริบิวชันที่พัฒนาต่อยอด; amd64, arm64, loong64, i386 และ armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

หลังจากนั้น `sudo apt upgrade` จะอัปเดตให้เป็นรุ่นล่าสุดอยู่เสมอ repository นี้เป็นส่วนหนึ่งของ GitHub releases ของ witr และมีเฉพาะเวอร์ชันล่าสุด โดย apt จะตรวจสอบทุกไฟล์ที่ดาวน์โหลดกับรายการแพ็กเกจของรุ่นนั้นที่ลงลายมือชื่อไว้

Debian และ Ubuntu ก็มีแพ็กเกจ **witr** ของตัวเองเช่นกัน (Ubuntu 26.04 ขึ้นไป, Debian testing และ sid) รวมถึงดิสทริบิวชันที่พัฒนาต่อยอด เช่น Kali Linux, Devuan และ Raspbian แต่ดิสทริบิวชันแต่ละรุ่นจะคงเวอร์ชันที่มีอยู่ตอนออกรุ่นนั้นไว้ แพ็กเกจนี้จึงอาจตามหลังอยู่หลายเวอร์ชัน:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS และ Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** ด้วย [Homebrew](https://brew.sh/) บน macOS หรือ Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** ด้วย [MacPorts](https://www.macports.org/) บน macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux และ Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** ด้วย [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) หรือ [pixi](https://pixi.prefix.dev/latest/) บน macOS, Linux และ Windows:

```bash
conda install -c conda-forge witr
# หรือใช้ mamba
mamba install -c conda-forge witr
# หรือใช้ pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


บน Arch Linux และดิสทริบิวชันที่พัฒนาต่อยอด ให้ติดตั้งจาก [แพ็กเกจ AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# หรือใช้ paru
paru -S witr-bin
# หรือใช้ AUR helper ที่คุณถนัด
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** ผ่าน [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (ข้ามแพลตฟอร์ม)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** บน FreeBSD จาก [port บน FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# หรือ
pkg install sysutils/witr
```

หรือบิลด์จาก Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


คุณสามารถติดตั้ง **witr** ด้วย [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** ด้วย [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** จาก [repository ของ AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


คุณสามารถติดตั้ง **witr** จาก [repository ของ GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS และ Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** จาก [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# ลองใช้ในเชลล์ชั่วคราว
nix-shell -p witr

# หรือติดตั้งลงในโปรไฟล์ของคุณ
nix profile install nixpkgs#witr
```

บน NixOS ให้เพิ่มลงในการกำหนดค่าระบบของคุณ:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (overlay gentoo-zh)</strong></summary>
<br>


บน Gentoo **witr** อยู่ใน overlay ของชุมชน [gentoo-zh](https://github.com/microcai/gentoo-zh) ([แพ็กเกจ](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) และบิลด์จากซอร์สโค้ด:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

แพ็กเกจนี้ยังมี keyword สำหรับการทดสอบ (testing) อยู่ บนระบบ stable ให้ยอมรับแพ็กเกจนี้ก่อน:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux และ Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย [aqua](https://aquaproj.github.io/):

```bash
# เพิ่มแพ็กเกจ
aqua g -i pranshuparmar/witr

# ติดตั้งแพ็กเกจที่ระบุไว้ใน aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux และ Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# สำหรับ mise ที่เก่ากว่า 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS และ Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

คุณสามารถติดตั้ง **witr** ด้วย `pkgm` ของ [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>แพ็กเกจสำเร็จรูป (deb, rpm, apk)</strong></summary>
<br>

**witr** มีแพ็กเกจแบบเนทีฟสำหรับดิสทริบิวชัน Linux หลัก ๆ ได้แก่ไฟล์ `.deb`, `.rpm` และ `.apk` สำหรับ amd64, arm64, loong64, x86 แบบ 32 บิต (`386`) และ ARM แบบ 32 บิต (`armv6` ซึ่งทำงานบน ARMv7 ได้ด้วย) บน [หน้า GitHub releases](https://github.com/pranshuparmar/witr/releases/latest) ชื่อไฟล์มีเวอร์ชันกำกับอยู่ คำสั่งด้านล่างจึงค้นหาไฟล์ล่าสุดจาก `SHA256SUMS` ของรุ่นนั้น แล้วตรวจสอบไฟล์ที่ดาวน์โหลดมากับค่าในไฟล์เดียวกันนั้น:

```bash
FORMAT=deb   # deb, rpm หรือ apk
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

จากนั้นติดตั้งแพ็กเกจ:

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

บน ARM และ x86 แบบ 32 บิต:

- ระบบ 32 บิตสามารถทำงานบนเคอร์เนล 64 บิตได้ เช่น Raspberry Pi OS แบบ 32 บิตบนเครื่องรุ่นใหม่ ๆ ในกรณีนี้ `uname -m` จะแสดงสถาปัตยกรรมของเคอร์เนล จึงต้องตั้งค่า `ARCH="armv6"` หรือ `ARCH="386"` เอง
- Alpine รับเฉพาะแพ็กเกจที่สร้างมาสำหรับสถาปัตยกรรมที่ตรงกันพอดี ดังนั้น Alpine รุ่น ARMv7 จึงไม่ยอมรับแพ็กเกจ `armv6` ในกรณีนี้ให้ใช้สคริปต์ติดตั้งแทน
</details>

---

### 2.3 ติดตั้งจากซอร์สโค้ดและติดตั้งด้วยตนเอง

<details>
<summary><strong>Go (ข้ามแพลตฟอร์ม)</strong></summary>
<br>

คุณสามารถติดตั้งเวอร์ชันล่าสุดได้โดยตรงจากซอร์สโค้ด:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

ต้องใช้ Go 1.26 ขึ้นไป และคำสั่งนี้จะวาง `witr` ไว้ใน `$(go env GOBIN)` หรือใน `$(go env GOPATH)/bin` หากไม่ได้ตั้งค่า GOBIN ไว้ ซึ่งไดเรกทอรีนั้นต้องอยู่ใน `PATH` ของคุณ
</details>

<details>
<summary><strong>ติดตั้งด้วยตนเอง</strong></summary>
<br>

หากคุณต้องการติดตั้งด้วยตนเอง ให้ทำตามขั้นตอนง่าย ๆ ต่อไปนี้สำหรับแพลตฟอร์มของคุณ:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. ระบุระบบปฏิบัติการและสถาปัตยกรรม
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. ดาวน์โหลดไบนารีโดยใช้ชื่อเดียวกับที่ระบุไว้ใน SHA256SUMS และดาวน์โหลด SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. ตรวจสอบ checksum (ไม่บังคับ; หยุดตรงนี้หากผลลัพธ์ไม่ขึ้นว่า OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# ด้วย GitHub CLI ตรวจสอบด้วยว่า workflow สำหรับออกรุ่นของ witr เป็นผู้สร้างไฟล์นี้ (witr 0.4.0 ขึ้นไป)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. เปลี่ยนชื่อและติดตั้ง
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. ติดตั้ง man page (ไม่บังคับ): witr.1 และอีกหนึ่งไฟล์ต่อหนึ่งคำสั่งย่อย เช่น witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. ลบไฟล์ที่ไม่ใช้แล้ว
rm SHA256SUMS
```

หากคุณเผยแพร่ witr ไปพร้อมกับผลงานของคุณเอง ให้แนบ `witr-licenses.txt` จากรุ่นเดียวกันไปด้วย ไฟล์นี้มีข้อความสัญญาอนุญาตของ witr และของทุกส่วนประกอบที่รวมอยู่ใน witr ทั้งนี้แพ็กเกจต่าง ๆ และไฟล์ zip สำหรับ Windows มีไฟล์นี้อยู่แล้ว

**Windows (PowerShell)**

```powershell
# 1. ระบุสถาปัตยกรรม
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. ดาวน์โหลดไฟล์ zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. ตรวจสอบ checksum (ไม่บังคับ; หยุดตรงนี้หากผลลัพธ์ไม่ขึ้นว่า OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# ด้วย GitHub CLI ตรวจสอบด้วยว่า workflow สำหรับออกรุ่นของ witr เป็นผู้สร้างไฟล์นี้ (witr 0.4.0 ขึ้นไป)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. แตกไฟล์ zip ลงในโฟลเดอร์แยกของมันเอง
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. ติดตั้งลงในไดเรกทอรี bin ภายในเครื่อง
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. เพิ่มลงใน Path ของผู้ใช้ (ถาวร)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. ลบไฟล์ที่ไม่ใช้แล้ว
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 รันโดยไม่ต้องติดตั้ง

<details>
<summary><strong>Nix</strong></summary>
<br>

หากคุณใช้ Nix คุณสามารถรัน **witr** ได้โดยไม่ต้องติดตั้ง จากแพ็กเกจสำเร็จรูปของ nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

หรือบิลด์จากซอร์สโค้ดด้วย flake ของ witr เอง:

```bash
nix run github:pranshuparmar/witr -- --help
```

หากต้องการติดตั้งตัวที่บิลด์จาก flake ลงในโปรไฟล์ของคุณแทน พร้อม man page และ shell completion:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

หากคุณใช้ [pixi](https://pixi.prefix.dev/latest/) คุณสามารถรันได้โดยไม่ต้องติดตั้งบน Linux, macOS หรือ Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

หากคุณใช้ [pkgx](https://pkgx.sh/) คุณสามารถรันได้โดยไม่ต้องติดตั้งบน macOS หรือ Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 การดำเนินการอื่น ๆ

<details>
<summary><strong>ตรวจสอบการติดตั้ง</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS และ FreeBSD
```
</details>

<details>
<summary><strong>การเติมคำสั่งอัตโนมัติในเชลล์ (Shell Completion)</strong></summary>
<br>

`witr` เติมคำสั่งย่อยและแฟล็กให้อัตโนมัติ รวมถึง PID ที่กำลังทำงานสำหรับ `--pid` และ `--parent`, พอร์ตที่กำลัง listen สำหรับ `--port` และค่าของ `witr all --source` แพ็กเกจ deb, rpm และ apk รวมถึง Homebrew และ Nix flake จะติดตั้งสคริปต์สำหรับ Bash, Zsh และ Fish ไว้ให้ มิฉะนั้นให้เพิ่มบรรทัดสำหรับเชลล์ของคุณ:

**Bash** (ต้องมีแพ็กเกจ `bash-completion`; บน macOS ให้ใช้ Zsh หรือ `bash` จาก Homebrew ร่วมกับ `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

บรรทัดแรกเปิดใช้ `compinit` ให้ข้ามบรรทัดนี้ไปหาก `~/.zshrc` ของคุณเรียกใช้อยู่แล้ว

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# หากต้องการให้มีผลถาวร:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# หากต้องการให้มีผลถาวร:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

หากหลังจากนั้นหน้าต่างใหม่แจ้งว่าการรันสคริปต์ถูกปิดใช้งาน ให้อนุญาตโปรไฟล์ของคุณเองด้วย `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`
</details>

<details>
<summary><strong>การถอนการติดตั้ง</strong></summary>
<br>

หากคุณติดตั้งผ่านตัวจัดการแพ็กเกจ (Homebrew, Conda ฯลฯ) โปรดใช้คำสั่งถอนการติดตั้งของตัวจัดการนั้น (เช่น `brew uninstall witr`) หากใช้ apt repository ของ witr ให้ลบไฟล์ทั้งสองของ repository นั้นด้วย:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

หากต้องการลบ **witr** ที่ติดตั้งด้วยสคริปต์หรือติดตั้งด้วยตนเองออกทั้งหมด:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

หากคุณติดตั้งโดยกำหนด `INSTALL_PREFIX` ให้ใช้โฟลเดอร์นั้นแทน `/usr/local` (ไม่ต้องใช้ `sudo` หากโฟลเดอร์นั้นเป็นของคุณ)

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# ลบไดเรกทอรีที่ติดตั้งออกจาก PATH ระดับผู้ใช้ของคุณ
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. ใช้ witr กับ AI Coding Agent

AI coding agent (Claude Code, Codex, Cursor และอื่น ๆ) เจอพอร์ตที่ถูกใช้งานอยู่ dev server ที่ค้างอยู่ และคอนเทนเนอร์ที่ชวนสับสนอยู่เป็นประจำ แล้วต้องเรียก `lsof`, `ps`, `netstat` และ `docker ps` ต่อกันหลายคำสั่งเพื่อหาคำตอบ แต่ witr ตอบได้ในคำสั่งเดียว:

- **`--json`** พิมพ์รายงานฉบับเต็ม และพิมพ์การค้นหาที่ล้มเหลวเป็น `{Target, Error}` ส่วน `witr all --json` ทำแบบเดียวกันกับทุกโปรเซส หรือกับทุกโปรเซสที่ตรงกับชื่อหรือตัวกรอง ดู [8.3 ผลลัพธ์ JSON](#83-ผลลัพธ์-json)
- **Exit code** บอกได้ว่าเกิดอะไรขึ้นโดยไม่ต้องแยกวิเคราะห์ข้อความใด ๆ exit code `1` หมายถึงพบโปรเซสและมีคำเตือน ซึ่งไม่ใช่ความล้มเหลวของ witr ดู [8.1 ค่า Exit Code](#81-ค่า-exit-code)
- **เอกสารสำหรับเอเจนต์:** [llms.txt](../llms.txt) แสดงรายการทุกหน้าในรูปแบบ Markdown ธรรมดา ส่วน [witr โดยละเอียด](../docs/reference.md) มีกฎที่แน่ชัด โครงสร้าง JSON ทุกแบบ และสิ่งที่แต่ละระบบซ่อนไว้

เพิ่มบันทึกสั้น ๆ แบบนี้ลงในคำสั่งสำหรับเอเจนต์ของโปรเจกต์คุณ (`AGENTS.md`, `CLAUDE.md` หรือไฟล์ที่คล้ายกัน):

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

### Agent Skill อย่างเป็นทางการ

หากต้องการคำแนะนำที่ครบถ้วนกว่านี้ ให้ติดตั้ง skill อย่างเป็นทางการ ซึ่งจะบอกเอเจนต์ว่าคำสั่งใดเหมาะกับสถานการณ์ อ่าน JSON และ exit code อย่างไร และให้ถามก่อนหยุดสิ่งใดก็ตามที่ witr พบ ทั้งนี้ยังต้องติดตั้งไบนารี `witr` ไว้ด้วย

- **Claude Code:** รัน `/plugin marketplace add pranshuparmar/witr` แล้วตามด้วย `/plugin install witr@witr`
- **เอเจนต์อื่นที่อ่าน Agent Skills ได้ หรือการติดตั้งด้วยตนเอง:** คัดลอก [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) ไปไว้ในโฟลเดอร์ skills ของเอเจนต์ (สำหรับ Claude Code คือ `~/.claude/skills/`)

---

## 4. ใช้ witr ใน GitHub Actions&nbsp;[![แอ็กชัน setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI job มักล้มเหลวด้วยสาเหตุที่ witr อธิบายได้ในคำสั่งเดียว เช่น พอร์ตที่เซิร์ฟเวอร์จาก step ก่อนหน้ายังครองอยู่ หรือโปรเซสที่สะสมพอกพูนบน self-hosted runner

[setup-witr](https://github.com/pranshuparmar/setup-witr) ติดตั้ง witr และตรวจสอบความถูกต้องให้บน runner ที่เป็น Linux, macOS และ Windows ตัวอย่างเช่น หากต้องการอธิบายพอร์ตที่ถูกใช้งานอยู่เมื่อ step ล้มเหลว:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` ช่วยไม่ให้ exit code ของ witr เองทำให้ step ล้มเหลว (ดู [8.1 ค่า Exit Code](#81-ค่า-exit-code))

บน self-hosted runner คำสั่ง `witr all` จะแสดงรายการสิ่งที่ job ปล่อยทิ้งไว้ให้ทำงานอยู่ และบอกว่าอะไรเป็นตัวเริ่มแต่ละโปรเซส คำสั่งนี้ออกด้วย exit code 0 ทุกครั้งที่ทำงาน จึงไม่ต้องใช้ `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[README ของ setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) มีตัวอย่างการใช้งานเพิ่มเติม เช่น การเก็บสแนปช็อตของทุกโปรเซสไว้พร้อมกับผลลัพธ์ของ job

---

## 5. โหมดอินเทอร์แอกทีฟ (TUI)

การรัน `witr` โดยไม่ใส่อาร์กิวเมนต์ หรือใส่ `-i` จะเปิดแดชบอร์ดแบบเรียลไทม์ในเทอร์มินัล ใส่เป้าหมายเพิ่มเพื่อเปิดเป้าหมายนั้นในแดชบอร์ด: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web` หรือ `witr -i --file <path>`

- **Processes:** ทุกโปรเซส เรียงลำดับและค้นหาได้ พร้อมแสดงแหล่งที่มาและบรรพบุรุษของโปรเซสที่ไฮไลต์อยู่ไว้ด้านข้าง
- **Ports:** พอร์ตที่กำลัง listen และโปรเซสที่เป็นเจ้าของ กด `a` เพื่อแสดงซ็อกเก็ตทั้งหมด
- **Containers:** คอนเทนเนอร์ที่กำลังทำงานจากทุกรันไทม์ที่ witr พบ รวมไว้ในรายการเดียว
- **Locks:** file lock ทั่วทั้งระบบ กด `a` เพื่อเพิ่มไฟล์ที่เปิดอยู่ทั้งหมด (ไม่มีบน Windows)
- **รายละเอียด:** กด Enter เพื่อเปิดรายงานฉบับเต็ม พร้อมโปรเซสลูก ไฟล์ที่เปิดอยู่ และตัวแปรสภาพแวดล้อม
- **การสั่งงาน:** kill, terminate, hang up, interrupt, pause, resume หรือ renice โปรเซส หลังผ่านหน้ายืนยันที่ระบุโปรเซสนั้น witr จะไม่สั่งงานตัวเอง หรือเชลล์และเทอร์มินัลที่ตัวมันรันอยู่ บน Windows ไม่มี hang up และ interrupt

ทุกแท็บรีเฟรชเองทุก 3 วินาที และจะรีเฟรชถี่น้อยลงเมื่อเครื่องทำงานหนักจนตามไม่ทัน สีจะปรับตามเทอร์มินัลแบบสว่างหรือมืด

### ปุ่มลัด

| ตำแหน่ง | ปุ่ม |
|-------|------|
| ทุกที่ | `1`–`4` สลับแท็บ (`1`–`3` บน Windows); `/` ค้นหาแถวในแท็บปัจจุบันที่มีครบทุกคำที่พิมพ์ โดยไม่สนลำดับ (`python 8000`); `q` หรือ Esc เพื่อย้อนกลับหรือออกจากโปรแกรม; Ctrl+C ออกจากโปรแกรมได้เสมอ |
| รายการ | ↑/↓ หรือ `j`/`k` เลื่อน; Enter เปิดแถวนั้น; Tab, ←/→ หรือ `h`/`l` สลับไปมาระหว่างรายการกับแผงด้านข้าง; `a` เปิดเมนูการสั่งงาน (Processes) หรือแสดงซ็อกเก็ตทั้งหมด (Ports) หรือไฟล์ที่เปิดอยู่ทั้งหมด (Locks) |
| การเรียงลำดับ (กดซ้ำเพื่อกลับลำดับ) | Processes: `p` PID, `n` ชื่อ, `u` ผู้ใช้, `c` CPU, `m` หน่วยความจำ, `t` เวลาเริ่ม · Ports: `p` พอร์ต, `t` โปรโตคอล, `n` แอดเดรส, `s` สถานะ · Containers: `i` ID, `n` ชื่อ, `r` รันไทม์, `g` อิมเมจ, `s` สถานะ · Locks: `p` PID, `n` โปรเซส, `t` ประเภท, `m` โหมด, `f` พาธ |
| รายละเอียดโปรเซส | ↑/↓ เลื่อน; Tab, ←/→ หรือ `h`/`l` สลับระหว่างรายงานกับตัวแปรสภาพแวดล้อม; `a` เปิดเมนูการสั่งงาน |
| การสั่งงาน (หลังกด `a`) | `k` kill, `t` terminate, `h` hang up (SIGHUP), `i` interrupt (SIGINT แบบเดียวกับ Ctrl+C), `p` pause, `r` resume, `n` renice; จากนั้น `y` เพื่อยืนยัน และ `n` หรือ Esc เพื่อยกเลิก ส่วน renice จะถามค่า nice (−20 ถึง 19) แทน |

ใช้เมาส์ได้ด้วย: คลิกเพื่อเลือก ดับเบิลคลิกเพื่อเปิด และคลิกหัวคอลัมน์เพื่อเรียงลำดับ

---

## 6. ตัวอย่างผลลัพธ์

> 💡 ชอบเรียนรู้จากการลงมือทำ? ตัวอย่างเหล่านี้มาจากเครื่องจำลองใน [บทช่วยสอนแบบอินเทอร์แอกทีฟบนเบราว์เซอร์](https://pranshuparmar.github.io/witr/?lang=th) ซึ่งคุณสามารถลองรันเองได้ หากอยากใช้ witr ตัวจริง ก็มี [เครื่อง Linux จริงในแท็บเบราว์เซอร์ของคุณ](https://pranshuparmar.github.io/tabserver/?machine=witr) ให้ลอง

### 6.1 ค้นหาด้วยชื่อ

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

### 6.2 ผลลัพธ์แบบสั้น

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 ผลลัพธ์แบบต้นไม้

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

ต้นไม้นี้รวมโปรเซสลูกโดยตรงของเป้าหมายไว้ด้วย (สูงสุด 10 ตัว)

---

### 6.4 พบหลายรายการที่ตรงกัน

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

witr จะให้คุณเลือกก็ต่อเมื่อรายการที่ตรงกันเป็นคนละโปรแกรมกันเท่านั้น หากหนึ่งในนั้นเป็นตัวเริ่มโปรเซสอื่น ๆ เช่น เซิร์ฟเวอร์ที่เริ่ม worker ของตัวเอง witr จะอธิบายโปรเซสนั้นและระบุโปรเซสที่เหลือ:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` และ `--file` ก็ทำแบบเดียวกัน ส่วน `witr all nginx` จะอธิบายทีละโปรเซสจนครบ

ชื่อจะจับคู่แบบ substring ดังนั้น `ssh` จะพบ `sshd` ทุกตัวด้วย ส่วน `witr ssh -x` จะจับคู่เฉพาะชื่อทั้งชื่อ ดูกฎที่แน่ชัดได้ที่ [การค้นหาโปรเซส](../docs/reference.md#finding-a-process)

---

### 6.5 ค้นหาด้วยไฟล์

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

`--file` ค้นหาโปรเซสที่เปิดไฟล์ค้างไว้: lock file, ไฟล์ log, โปรแกรมที่กำลังทำงานอยู่ (ที่มาของข้อความ "Text file busy") หรือเซิร์ฟเวอร์ที่อยู่เบื้องหลัง Unix socket

---

### 6.6 ค้นหาด้วยคอนเทนเนอร์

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

ค้นหาคอนเทนเนอร์ด้วยชื่อ ID อิมเมจ คำสั่ง หรือโปรเจกต์/เซอร์วิสของ Compose ในทุกรันไทม์ที่ witr พบ เมื่อคอนเทนเนอร์ทำงานอยู่ภายใน VM (Docker Desktop, Podman machine, `container` ของ Apple) witr จะแสดงข้อมูลตามมุมมองของรันไทม์แทน

---

### 6.7 ระบุหลายเป้าหมาย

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

แฟล็กเป้าหมายใช้ซ้ำและผสมกันได้ และโหมดผลลัพธ์ทุกแบบใช้กับหลายเป้าหมายได้ เป้าหมายที่ล้มเหลวจะแสดงข้อผิดพลาดในส่วนของตัวเอง

---

### 6.8 คำเตือน, Verbose และ JSON

รายงานมาตรฐานจะแสดงหมายเหตุและคำเตือน (หากมี) ไว้ท้ายสุด หมายเหตุคือข้อเท็จจริงที่ควรรู้แต่เป็นเรื่องปกติของโปรเซสจำนวนมาก เช่น การทำงานในฐานะ root (ดู 6.6) ส่วนคำเตือนคือสัญญาณว่ามีบางอย่างผิดปกติ และทำให้ witr ออกด้วย exit `1` สำหรับแฟล็ก `--warnings` จะแสดงเฉพาะหมายเหตุและคำเตือน:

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

ในที่นี้ Node.js ถูกอัปเดตขณะที่ PM2 ยังทำงานอยู่ PM2 จึงยังคงรันสำเนาเก่า

<details>
<summary><strong><code>--verbose</code></strong>: เพิ่มข้อมูล CPU, หน่วยความจำ, I/O, ไฟล์ที่เปิดอยู่และ lock, file descriptor, เธรด และโปรเซสลูก ลงในรายงานมาตรฐาน</summary>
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
<summary><strong><code>--json</code></strong>: รายงานเดียวกันสำหรับสคริปต์และ AI agent (ตัดทอนบางส่วน)</summary>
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

[8.3 ผลลัพธ์ JSON](#83-ผลลัพธ์-json) อธิบายว่าสคริปต์พึ่งพาสิ่งใดได้บ้าง
</details>

---

### 6.9 ทุกโปรเซส (`witr all`)

`witr all` อธิบายทุกโปรเซสที่กำลังทำงาน ณ ขณะหนึ่ง หรือทุกโปรเซสที่ตรงกับชื่อหรือตัวกรอง ส่วน `--summary` แสดงภาพรวมของทั้งเครื่องในแวบเดียว โดยจัดกลุ่มตามสิ่งที่เริ่มแต่ละโปรเซส:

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
<summary><strong><code>--summary --tree</code></strong>: ทุกโปรเซสเป็นต้นไม้เดียว พร้อมป้ายกำกับว่าอะไรเป็นตัวเริ่ม</summary>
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

หากไม่ใช้ `--summary` แต่ละโปรเซสจะมีรายงานของตัวเอง หรือผลลัพธ์แบบ `--short`, `--tree`, `--warnings` (เฉพาะโปรเซสที่มีคำเตือน) หรือ `--env` ตัวอย่างการใช้งาน:

```bash
witr all nginx                      # ทุกโปรเซส nginx ไม่ใช่เฉพาะตัวที่เริ่มตัวอื่น ๆ
witr all --source unknown --short   # สิ่งที่ไม่มีอะไรอธิบายได้ บรรทัดเดียวต่อโปรเซส
witr all --listening                # ทุกอย่างที่กำลัง listen และเหตุผลที่มันทำงานอยู่
witr all --user postgres --since 1h # โปรเซสของผู้ใช้ที่เริ่มทำงานภายในชั่วโมงที่ผ่านมา
witr all --parent 1234 --tree       # ทุกอย่างที่โปรเซสหนึ่งเริ่มขึ้น ทั้งโดยตรงและผ่านโปรเซสอื่น
witr all --json | gzip > snapshot.json.gz   # สแนปช็อตสำหรับเก็บไว้และตรวจดูภายหลัง
```

witr ไม่เก็บประวัติ: การจัดเก็บและเปรียบเทียบสแนปช็อตเป็นหน้าที่ของคุณ ดูตัวกรองต่าง ๆ ได้ที่ [7.1](#71-witr-all)

---

## 7. แฟล็กและตัวเลือก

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

- **ชื่อ** จะจับคู่แบบ substring โดยค้นจากชื่อโปรเซสก่อน และจะค้นจากบรรทัดคำสั่งก็ต่อเมื่อไม่มีโปรเซสใดมีชื่อนั้น
- **รายการ:** `--pid`, `--port` และ `--container` รับค่าที่คั่นด้วยจุลภาคได้ด้วย (`--pid 1234,5678`) ส่วน `--file` รับหนึ่งพาธต่อหนึ่งแฟล็ก เพราะพาธอาจมีจุลภาคอยู่ในชื่อ
- **หากไม่ระบุเป้าหมาย** witr จะเปิด TUI แต่ในสคริปต์ ไปป์ หรือ CI หรือเมื่อใช้โหมดผลลัพธ์อย่าง `--json` จะถือเป็นข้อผิดพลาดแทน (exit `4`)
- **สี** จะใช้เฉพาะบนเทอร์มินัลเท่านั้น `--no-color` หรือตัวแปรสภาพแวดล้อม `NO_COLOR` จะปิดสี ส่วน `--force-color` จะคงสีไว้เมื่อส่งผ่านไปป์ เพื่อใช้กับ pager (`witr nginx --force-color | less -R`) หรือหน้าต่างพรีวิวของ [fzf หรือ skim](../docs/reference.md#fzf-and-skim)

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

- การใช้ตัวกรองเดียวกันซ้ำจะจับคู่ค่าใดค่าหนึ่งของตัวกรองนั้น (`--user root --user www-data`) ส่วนตัวกรองที่ต่างกันต้องตรงทั้งหมด
- ค่าว่าง (`--pid "$PID"` ขณะที่ไม่ได้ตั้งค่า `PID`) ถือเป็นข้อผิดพลาด และจะไม่กลายเป็นตัวกรองที่จับคู่ทุกอย่างแบบเงียบ ๆ
- `--container` ใช้ได้เมื่อโปรเซสของคอนเทนเนอร์ทำงานอยู่บนโฮสต์นี้เท่านั้น (Linux, FreeBSD) สำหรับคอนเทนเนอร์ใน VM (Docker Desktop, macOS, Windows) ให้ใช้ `witr --container <name>`
- ตัว witr เองและเคอร์เนลเธรดจะไม่ถูกนับรวม โปรเซสที่อ่านไม่ได้จะแสดงไว้ท้ายสุด

---

## 8. พฤติกรรมของผลลัพธ์

### 8.1 ค่า Exit Code

| รหัส | ความหมาย |
|------|---------|
| 0 | ปกติ: พบโปรเซส ไม่มีคำเตือน (อาจมีหมายเหตุ) |
| 1 | มีคำเตือน: พบโปรเซส แต่มีคำเตือนอย่างน้อยหนึ่งรายการ |
| 2 | ไม่พบ: ไม่มีโปรเซส เซอร์วิส หรือคอนเทนเนอร์ที่ตรงกัน หรือไม่มีรายการที่คุณมีสิทธิ์มองเห็น (ในกรณีนี้ข้อความจะแจ้งไว้) |
| 3 | ไม่มีสิทธิ์: สิทธิ์ไม่เพียงพอ หรือรันไทม์ของคอนเทนเนอร์ปฏิเสธคุณ (ลองใหม่ด้วย sudo; ดู [9.2](#92-หมายเหตุเรื่องสิทธิ์)) |
| 4 | อินพุตไม่ถูกต้อง: อาร์กิวเมนต์ไม่ถูกต้อง หรือมีหลายโปรแกรมที่แยกจากกันตรงกับที่ค้นหา |
| 5 | ข้อผิดพลาดภายใน: เกิดความล้มเหลวที่ไม่คาดคิด หรือรันไทม์ของคอนเทนเนอร์ไม่ตอบกลับภายในเวลาที่กำหนด |
| 6 | ไม่ทราบสาเหตุ: พบโปรเซส แต่ไม่สามารถติดตามได้ว่าอะไรเริ่มมันขึ้นมา (คำเตือนจะบอกเหตุผล) |

เมื่อมีหลายเป้าหมาย จะใช้ผลลัพธ์ที่รุนแรงที่สุด "ไม่ทราบสาเหตุ" อยู่ในลำดับที่สูงกว่าคำเตือน แต่ต่ำกว่าความล้มเหลวทุกแบบ (2 ถึง 5)

`witr all` จะออกด้วย `0` ทุกครั้งที่ทำงานได้ ไม่ว่าจะมีคำเตือนหรือไม่ คำสั่งนี้จะออกด้วย `2` เมื่อชื่อ, `--pid`, `--port`, `--file` หรือ `--container` ไม่ตรงกับสิ่งใดเลย (`3` เมื่อสิ่งที่คุณค้นหาอาจถูกซ่อนจากคุณ), `4` เมื่ออินพุตไม่ถูกต้อง และ `5` หรือ `3` เมื่ออ่านรายการโปรเซสไม่ได้

---

### 8.2 ส่วนต่าง ๆ ของผลลัพธ์มาตรฐาน

| ส่วน | สิ่งที่แสดง |
|---------|---------------|
| **Process** | ชื่อ, PID, ผู้ใช้, คำสั่ง, เวลาเริ่ม และสถานะสุขภาพ (`zombie`, `stopped`, `high-cpu`, `high-mem`) และจะแสดงข้อมูลต่อไปนี้ด้วยหากมี: จำนวนครั้งที่รีสตาร์ตพร้อม restart policy, คอนเทนเนอร์พร้อมอิมเมจ พอร์ต และโปรเจกต์ Compose และลักษณะที่โปรเซสถูกจำกัดสิทธิ์ (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | ห่วงโซ่โปรเซสที่นำมาสู่โปรเซสนี้ โดย `? (original parent exited)` จะระบุจุดที่ห่วงโซ่ขาดหายไป แทนที่จะยกเครดิตให้โปรเซสใดก็ตามที่รับมันไปดูแลต่อ (adopt) |
| **Source** | สิ่งที่เริ่มหรือจัดการโปรเซส พร้อม unit file กำหนดเวลา และการตั้งค่าการรีสตาร์ต (หากมี) |
| **Logs** | ที่ที่อ่าน log ของโปรเซสได้: ไฟล์ที่เก็บเอาต์พุตของมัน หรือคำสั่งที่แสดง log เช่น `journalctl -u nginx.service` |
| **บริบท (Context)** | ไดเรกทอรีทำงาน, Git repository กับ branch และซ็อกเก็ต: แสดงตัวที่ listen ก่อน แล้วตามด้วยการเชื่อมต่อในรูปแบบ `local → remote` |
| **Notes** | ข้อเท็จจริงที่เป็นเรื่องปกติของโปรเซสจำนวนมาก |
| **Warnings** | สัญญาณว่ามีบางอย่างผิดปกติ |

#### แหล่งที่มา (Source)

witr จะระบุแหล่งที่มาหลักเพียงหนึ่งเดียว:

- systemd unit, launchd job, เซอร์วิสของ Windows หรือเซอร์วิส rc.d ของ FreeBSD
- คอนเทนเนอร์ (Docker, Podman, Kubernetes และอื่น ๆ) หรือแซนด์บ็อกซ์ Snap/Flatpak (Linux)
- ตัวจัดการโปรเซส (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- เซสชัน SSH พร้อม IP ฝั่งรีโมตและเทอร์มินัล
- เชลล์แบบอินเทอร์แอกทีฟ พร้อมเซสชัน tmux หรือ screen ของมัน
- `unknown` เมื่อโปรเซสที่เริ่มมันขึ้นมาจบการทำงานไปแล้ว และไม่มีสิ่งอื่นใดที่อธิบายได้

การตั้งค่าการรีสตาร์ต (`Restart=` ของ systemd, KeepAlive ของ launchd, recovery action ของเซอร์วิส Windows, policy ของคอนเทนเนอร์) จะแสดงตามค่าที่บันทึกไว้ แต่ไม่ได้รับประกันว่าโปรเซสที่ถูก kill จะกลับมาทำงานอีก

#### คำเตือน (Warnings)

คำเตือนข้อใดข้อหนึ่งต่อไปนี้จะทำให้ witr ออกด้วย exit `1` (หรือ `6` เมื่อไม่สามารถติดตามได้ว่าอะไรเริ่มโปรเซสขึ้นมา):

- โปรเซสเป็น zombie (defunct) หรือถูกหยุด (stopped)
- เซอร์วิสหรือคอนเทนเนอร์รีสตาร์ตมากกว่า 5 ครั้ง
- ไม่มี supervisor หรือตัวจัดการเซอร์วิสที่รู้จัก
- โปรเซสแม่ดั้งเดิมจบการทำงานไปแล้ว
- ไฟล์ปฏิบัติการอยู่ในไดเรกทอรีชั่วคราว หรือถูกลบไปหลังจากโปรเซสเริ่มทำงาน
- มีการตั้งค่า `LD_PRELOAD` (Linux, FreeBSD) หรือ `DYLD_*` (macOS) ซึ่งใช้แทรกไลบรารีเข้ามาในโปรเซสได้ (library injection)

#### หมายเหตุ (Notes)

หมายเหตุไม่ทำให้ exit code เปลี่ยนไป:

- ทำงานในฐานะ root หรือมี capability ระดับสูง (Linux)
- กำลัง listen บนทุกอินเทอร์เฟซ
- ไดเรกทอรีทำงานที่พบไม่บ่อย (`/tmp`, `/var/tmp` หรือ `/` โดยไม่มีตัวจัดการเซอร์วิส)
- ใช้เวลา CPU ไปแล้วเกิน 2 ชั่วโมง ใช้หน่วยความจำอยู่เกิน 1 GB หรือทำงานมานานกว่า 90 วัน
- คอนเทนเนอร์ของโปรเซสไม่ได้กำหนด healthcheck ไว้
- ถูก suspend (Windows)

[การอ่านรายงาน](../docs/reference.md#reading-the-report) อธิบายแต่ละส่วนอย่างละเอียด

---

### 8.3 ผลลัพธ์ JSON

`--json` มีไว้สำหรับสคริปต์และเครื่องมือ และผลลัพธ์ของมันถือเป็นสัญญา (contract):

- **คงที่:** ชื่อฟิลด์ ความหมาย และชนิดข้อมูลของฟิลด์ รุ่นใหม่อาจเพิ่มฟิลด์ได้ ดังนั้นให้ข้ามฟิลด์ที่คุณไม่รู้จัก
- **ไม่ใช่ส่วนหนึ่งของสัญญา:** ลำดับฟิลด์ ช่องว่าง และถ้อยคำของข้อความ (`Error`, `Note`, `Notes`, `Description`, คำเตือน) ให้ตรวจสอบจากฟิลด์และ exit code ไม่ใช่จากประโยค
- **ค่าว่าง** อาจเป็น `null` รายการว่าง หรือไม่ปรากฏเลย ตัวเลขที่ไม่ปรากฏคือค่าที่ witr อ่านไม่ได้หรือระบบไม่ได้ให้มา ส่วน 0 หมายถึง 0 จริง ๆ
- **การเปลี่ยนแปลงที่ไม่เข้ากันกับของเดิม (breaking change)** จะออกเฉพาะในรุ่นที่ release notes ระบุไว้อย่างชัดเจนเท่านั้น

| คำสั่ง | ผลลัพธ์ |
|---------|--------|
| `witr <target> --json` | รายงานฉบับเต็ม: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes` และฟิลด์อื่น ๆ โดยไม่รวมตัวแปรสภาพแวดล้อม: ให้ใช้ `--env --json` |
| `--short`, `--tree`, `--warnings` หรือ `--env` ร่วมกับ `--json` | เฉพาะส่วนนั้นของรายงาน |
| การค้นหาที่ล้มเหลว | `{Target, Error}` และมี `Matches` เพิ่มเมื่อมีหลายโปรแกรมที่ตรงกัน |
| หลายเป้าหมาย | เป็นรายการ หนึ่ง entry ต่อหนึ่งเป้าหมาย เรียงตามลำดับที่ระบุ |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}` เมื่อใช้ `--summary` จะมี `Sources` แทน `Processes` และเมื่อใช้ `--summary --tree` จะมี `Tree` แทน |

[โครงสร้าง JSON](../docs/reference.md#json-shapes) แสดงทุกแบบไว้อย่างครบถ้วน

---

## 9. แพลตฟอร์มที่รองรับ

- **Linux:** x86_64, arm64, loong64, x86 แบบ 32 บิต, ARM แบบ 32 บิต (ARMv6 ขึ้นไป)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 ตารางความเข้ากันได้ของฟีเจอร์

#### บนทุกระบบ

| ฟีเจอร์ | Linux | macOS | Windows | FreeBSD | หมายเหตุ |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| ค้นหาด้วยชื่อ, PID, พอร์ต, ไฟล์ หรือคอนเทนเนอร์ | ✅ | ✅ | ✅ | ✅ | ค้นหลายรายการพร้อมกันได้ และผสมกันแบบใดก็ได้ |
| ทุกโปรเซสในครั้งเดียว (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| บรรพบุรุษ, โปรเซสแม่ที่จบการทำงานแล้ว | ✅ | ✅ | ✅ | ✅ | |
| บรรทัดคำสั่ง, เวลาเริ่ม, ไดเรกทอรีทำงาน | ✅ | ✅ | ✅ | ✅ | |
| Git repository และ branch | ✅ | ✅ | ✅ | ✅ | |
| พอร์ตที่กำลัง listen, การเชื่อมต่อ | ✅ | ✅ | ✅ | ✅ | |
| พอร์ตของคอนเทนเนอร์ที่ publish ไว้ | ✅ | ✅ | ✅ | ✅ | ติดตามไปถึงคอนเทนเนอร์ที่อยู่เบื้องหลัง |
| ตัวจัดการเซอร์วิส | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows Services, rc.d; พร้อม unit file, plist, คีย์ใน Registry หรือสคริปต์ rc |
| ตัวจัดการโปรเซส | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM และอื่น ๆ |
| คอนเทนเนอร์ | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl และ Kubernetes (crictl) ผ่านคำสั่งของแต่ละตัว; Colima บน Linux และ macOS; Incus, LXC และ LXD บน Linux; jails บน FreeBSD; `container` ของ Apple บน macOS |
| เซสชัน SSH | ✅ | ✅ | ✅ | ✅ | |
| CPU, หน่วยความจำ, สถานะสุขภาพ | ✅ | ✅ | ✅ | ✅ | |
| ลักษณะที่โปรเซสถูกจำกัดสิทธิ์ | ✅ | ✅ | ✅ | ✅ | AppArmor หรือ SELinux; App Sandbox, hardened runtime; integrity level; Capsicum, MAC label |
| คำเตือนและหมายเหตุ, ผลลัพธ์ JSON | ✅ | ✅ | ✅ | ✅ | |
| แท็บ Processes, Ports และ Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### ขึ้นอยู่กับระบบ

| ฟีเจอร์ | Linux | macOS | Windows | FreeBSD | หมายเหตุ |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Cron job | ✅ | ✅ | ❌ | ✅ | |
| กำหนดเวลา | ✅ | ✅ | ❌ | ❌ | systemd timer, ช่วงเวลาและปฏิทินของ launchd |
| การตั้งค่าการรีสตาร์ต | ✅ | ✅ | ✅ | ❌ | `Restart=` ของ systemd, KeepAlive ของ launchd, recovery action ของ Windows ส่วน restart policy ของคอนเทนเนอร์รองรับบนทุกระบบ |
| จำนวนครั้งที่รีสตาร์ต | ✅ | ⚠️ | ⚠️ | ⚠️ | เซอร์วิส systemd บน Linux และคอนเทนเนอร์บนทุกระบบ; บน FreeBSD รองรับเฉพาะคอนเทนเนอร์ Podman ของ root ที่ค้นหาด้วย `--container` |
| ตำแหน่ง log | ✅ | ✅ | ⚠️ | ✅ | Windows: Event Viewer สำหรับเซอร์วิส แต่ไม่รวมไฟล์ที่โปรเซสเขียนลงไป |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| ชื่อเซสชัน tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| ตัวแปรสภาพแวดล้อม | ✅ | ⚠️ | ⚠️ | ✅ | macOS เก็บตัวแปรของโปรแกรมของตัวเองเป็นความลับ ส่วน Windows เก็บตัวแปรของ protected process เป็นความลับ |
| capability ระดับสูง | ✅ | ❌ | ❌ | ❌ | |
| ไฟล์ที่เปิดอยู่ (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: แสดงจำนวนและสิบรายการแรก; Windows และ FreeBSD: แสดงเฉพาะจำนวน |
| File lock, แท็บ Locks | ✅ | ✅ | ❌ | ✅ | macOS: บางโฟลเดอร์ต้องมีสิทธิ์ Full Disk Access; FreeBSD: 13.2 ขึ้นไป |
| การสั่งงานโปรเซส (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate ทำงานเหมือนกับ Kill และไม่มี hang up หรือ interrupt |

✅ รองรับเต็มรูปแบบ | ⚠️ รองรับบางส่วน | ❌ ไม่รองรับ

### 9.2 หมายเหตุเรื่องสิทธิ์

witr ทำงานได้โดยไม่ต้องเป็น root แต่ระบบอาจซ่อนโปรเซสของผู้ใช้อื่นไว้ เมื่อเรื่องนี้มีผลต่อคำตอบ witr จะแจ้งให้ทราบ (มักออกด้วย exit `3`) และการรันด้วย `sudo` หรือจากเทอร์มินัลที่เปิดในฐานะ **Administrator** บน Windows จะแสดงส่วนที่เหลือ:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` เมื่อใช้ sudo:** sudo ไม่ได้ค้นหาในโฟลเดอร์ที่ witr อยู่ (มักเป็น `~/go/bin`) ให้ระบุพาธแบบเต็ม: `sudo "$(command -v witr)" [your arguments]`
- **ภายในคอนเทนเนอร์** โดยปกติ root ก็มองไม่เห็นโปรเซสของผู้ใช้อื่นเช่นกัน ให้เริ่มคอนเทนเนอร์ด้วย `--cap-add SYS_PTRACE`
- **บน macOS** โปรเซสของระบบบางตัวยังคงเข้าถึงไม่ได้แม้จะใช้ sudo นอกจากนี้ macOS 27 ยังซ่อนซ็อกเก็ตของผู้ใช้อื่นจากสำเนาของ witr ที่ถูกเซ็นใหม่ หรือที่รันภายใน tmux ที่บิลด์โดย Homebrew ในกรณีนี้ witr จะแจ้งให้ทราบ และเมื่อใช้ sudo ก็จะมองเห็นได้
- **คอนเทนเนอร์เมื่อใช้ sudo:** witr จะสอบถาม Podman หรือ nerdctl แบบ rootless ของคุณเอง นอกเหนือจากของ root

> [!WARNING]
> อย่าอนุญาตให้ใครรัน witr ด้วย `sudo` โดยไม่ต้องใส่รหัสผ่าน เว้นแต่คุณจะไว้ใจให้เขามีสิทธิ์ root: เพราะโหมดอินเทอร์แอกทีฟของ witr สามารถหยุดหรือพักโปรเซสใดก็ได้

ดูว่าแต่ละระบบซ่อนอะไรไว้ และ witr รันโปรแกรมตัวช่วยในฐานะ root อย่างไร ได้ที่ [สิ่งที่ witr มองเห็นได้](../docs/reference.md#what-witr-can-see)

---

## 10. ผู้สนับสนุน

ขอขอบคุณเป็นพิเศษแก่ทุกคนที่สนับสนุน **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
