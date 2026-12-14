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
*สำรวจเครื่อง Linux จำลองผ่านบทช่วยสอนแบบมีคำแนะนำ หรือแซนด์บ็อกซ์ที่ลองเล่นได้อย่างอิสระ โดยไม่ต้องติดตั้งอะไร*

<a href="https://pranshuparmar.github.io/witr/?lang=th"><img width="1232" alt="TUI แบบอินเทอร์แอกทีฟของ witr, คำสั่ง witr all --listening --summary --tree ที่อธิบายทุกโปรเซสที่กำลัง listen และสิ่งที่ทำให้มันยังทำงานอยู่ และคำสั่ง witr --port 5000 --short ที่ติดตามพอร์ตไปจนถึง node ผ่าน PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

เมื่อมีบางอย่างทำงานอยู่บนระบบ ไม่ว่าจะเป็นโปรเซส เซอร์วิส หรือสิ่งที่ผูกอยู่กับพอร์ต ย่อมมีสาเหตุเสมอ สาเหตุนั้นมักเป็นทางอ้อม มองเห็นได้ไม่ชัด หรือกระจายอยู่หลายชั้น เช่น supervisor คอนเทนเนอร์ เซอร์วิส หรือเชลล์

เครื่องมือที่มีอยู่ (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) แสดงสถานะและเมทาดาทา บอกได้ว่า _อะไร_ กำลังทำงานอยู่ แต่ปล่อยให้ผู้ใช้อนุมานเอาเองว่า _ทำไม_ ด้วยการนำผลลัพธ์จากหลายเครื่องมือมาเทียบเคียงกันเอง

**witr** ทำให้ความเป็นเหตุเป็นผลนั้นชัดเจน พอร์ต เซอร์วิส คอนเทนเนอร์ และไฟล์ ล้วนโยงกลับไปหา **PID** ได้ทั้งหมด และ witr จะตอบว่า:

1. อะไรกำลังทำงานอยู่?
2. มันเริ่มทำงานได้อย่างไร?
3. อะไรทำให้มันยังทำงานอยู่?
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
- ตรวจหาสถาปัตยกรรม CPU ของคุณ (`amd64`, `arm64` หรือ `loong64` บน Linux)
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


คุณสามารถติดตั้ง **witr** จาก repository ทางการของ Debian และ Ubuntu (Ubuntu 26.04 ขึ้นไป, Debian sid และใหม่กว่า) รวมถึงดิสทริบิวชันที่พัฒนาต่อยอด เช่น Kali Linux, Devuan และ Raspbian:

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

**witr** มีแพ็กเกจแบบเนทีฟสำหรับดิสทริบิวชัน Linux หลัก ๆ ได้แก่ไฟล์ `.deb`, `.rpm` และ `.apk` สำหรับ amd64, arm64 และ loong64 บน [หน้า GitHub releases](https://github.com/pranshuparmar/witr/releases/latest) ชื่อไฟล์มีเวอร์ชันกำกับอยู่ คำสั่งด้านล่างจึงค้นหาไฟล์ล่าสุดจาก `SHA256SUMS` ของรุ่นนั้น แล้วตรวจสอบไฟล์ที่ดาวน์โหลดมากับ `SHA256SUMS` นั้น:

```bash
FORMAT=deb   # deb, rpm หรือ apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# หากต้องการให้มีผลถาวร ให้เพิ่มบรรทัดข้างบนลงใน $PROFILE ของคุณ
```
</details>

<details>
<summary><strong>การถอนการติดตั้ง</strong></summary>
<br>

หากคุณติดตั้งผ่านตัวจัดการแพ็กเกจ (Homebrew, Conda ฯลฯ) โปรดใช้คำสั่งถอนการติดตั้งของตัวจัดการนั้น (เช่น `brew uninstall witr`)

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

AI coding agent (Claude Code, Codex, Cursor และอื่น ๆ) เจอพอร์ตที่ถูกใช้งานอยู่แล้ว dev server ที่ค้างอยู่ และคอนเทนเนอร์ที่ชวนสับสนอยู่เป็นประจำ แล้วหาทางแก้ด้วยการเรียก `lsof`, `ps`, `netstat` และ `docker ps` ต่อกันหลายคำสั่ง witr ตอบคำถามเดียวกันได้ในคำสั่งเดียว และมีสองอย่างที่ทำให้เอเจนต์ใช้งานได้ง่าย:

- **`--json`** พิมพ์รายงานฉบับเต็ม (โปรเซส ห่วงโซ่บรรพบุรุษของมัน แหล่งที่เริ่มมันขึ้นมา และคำเตือนทั้งหมด) และพิมพ์การค้นหาที่ล้มเหลวเป็น `{Target, Error}` ส่วน `witr all --json` ทำแบบเดียวกันกับทุกโปรเซสในครั้งเดียว หรือกับทุกโปรเซสที่ตรงกับชื่อหรือตัวกรอง โครงสร้าง JSON ทุกแบบแสดงไว้ใน [8.3 ผลลัพธ์ JSON](#83-ผลลัพธ์-json)
- **Exit code** บอกได้ว่าเกิดอะไรขึ้นโดยไม่ต้องแยกวิเคราะห์ข้อความใด ๆ (ดู [8.1 ค่า Exit Code](#81-ค่า-exit-code)) exit code `1` หมายถึงพบโปรเซสและมีคำเตือน ซึ่งไม่ใช่ความล้มเหลว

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

CI job มักล้มเหลวด้วยสาเหตุที่ witr อธิบายได้ในคำสั่งเดียว: พอร์ตถูกใช้ไปแล้วโดย service container หรือโดยเซิร์ฟเวอร์ที่ step ก่อนหน้าปล่อยทิ้งไว้ให้ทำงานอยู่ โปรเซสที่สะสมพอกพูนบน self-hosted runner หรือการบิลด์ที่ไปเริ่มบางอย่างที่ไม่คาดคิด

[setup-witr](https://github.com/pranshuparmar/setup-witr) ติดตั้ง witr บน runner ที่เป็น Linux, macOS และ Windows โดยตรวจสอบกับ checksum ของรุ่นนั้น และตั้งแต่ 0.4.0 เป็นต้นไปจะตรวจสอบกับ build attestation ด้วย ตัวอย่างเช่น หากต้องการอธิบายพอร์ตที่ถูกใช้งานอยู่เมื่อ step ล้มเหลว:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` ช่วยไม่ให้ exit code ของ witr เองทำให้ step ล้มเหลว (ดู [8.1 ค่า Exit Code](#81-ค่า-exit-code))

บน self-hosted runner คำสั่ง `witr all` จะแสดงรายการสิ่งที่ job ปล่อยทิ้งไว้ให้ทำงานอยู่ และเหตุผลที่แต่ละโปรเซสยังคงอยู่ คำสั่งนี้ออกด้วย exit code 0 ทุกครั้งที่ทำงาน จึงไม่ต้องใช้ `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

README ของ setup-witr มีตัวอย่างการใช้งานเพิ่มเติม เช่น การเก็บสแนปช็อตของทุกโปรเซสไว้พร้อมกับผลลัพธ์ของ job

---

## 5. โหมดอินเทอร์แอกทีฟ (TUI)

การรัน `witr` โดยไม่ใส่อาร์กิวเมนต์ หรือใส่ `-i` จะเปิดแดชบอร์ดแบบเรียลไทม์ในเทอร์มินัล ซึ่งมีแท็บสำหรับโปรเซส พอร์ต คอนเทนเนอร์ และ file lock (บน Windows ไม่มีแท็บ Locks) ใส่เป้าหมายเพิ่มเพื่อเปิดโดยโฟกัสที่เป้าหมายนั้น: `witr -i -p 1234` จะเลือก PID นั้น, `witr -i nginx` จะกรองรายการโปรเซส ส่วน `-o 5432`, `-c web` หรือ `-f /path` จะเปิดแท็บ Ports, Containers หรือ Locks โดยกรองตามค่านั้น

### ฟีเจอร์หลัก:
- **แท็บ Processes**: รายการทุกโปรเซสแบบเรียลไทม์ที่เรียงลำดับและกรองได้ พร้อมแสดงบรรพบุรุษของโปรเซสที่ไฮไลต์อยู่ในแผงด้านข้าง
- **แท็บ Ports**: พอร์ตที่กำลัง listen (หรือทุกพอร์ตเมื่อกด `a`) พร้อมโปรเซสเจ้าของในแผงด้านข้าง กด Enter เพื่อเปิดโปรเซสเจ้าของ หรือคอนเทนเนอร์ที่พอร์ตนั้นถูก publish ไว้ให้
- **แท็บ Containers**: คอนเทนเนอร์ที่กำลังทำงานจากทุกรันไทม์ที่ witr พบ (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, FreeBSD jails, `container` ของ Apple) รวมไว้ในรายการเดียว แต่ละรายการมีมุมมองรายละเอียด
- **แท็บ Locks**: file lock ทั่วทั้งระบบ กด `a` เพื่อเพิ่มไฟล์ที่เปิดอยู่ทั้งหมด มีหมายเหตุบอกว่าการสแกนครอบคลุมส่วนใดไม่ได้ เช่น lock ของผู้ใช้อื่นเมื่อไม่ได้ใช้ sudo
- **รายละเอียดโปรเซส**: ต้นไม้บรรพบุรุษแบบเต็ม โปรเซสลูก ตัวแปรสภาพแวดล้อม ไดเรกทอรีทำงาน ซ็อกเก็ต ไฟล์ที่เปิดอยู่ และอื่น ๆ
- **การสั่งงานโปรเซส**: kill, terminate, pause, resume หรือ renice ได้จากรายการหรือหน้ารายละเอียด (`a`) โดยหน้ายืนยันจะระบุโปรเซสที่จะถูกสั่งงานอย่างชัดเจนก่อน witr จะไม่สั่งงานตัวเอง หรือเชลล์, `sudo`, tmux หรือเทอร์มินัลที่ตัวมันรันอยู่ภายใต้
- **ธีมปรับอัตโนมัติ**: สีจะปรับตามพื้นหลังเทอร์มินัลแบบสว่างหรือมืด ใช้ `NO_COLOR` หรือ `--no-color` เพื่อปิดสี
- **รีเฟรชอัตโนมัติ**: ทุกแท็บรีเฟรชเองทุก 3 วินาที และจะลดความถี่ลงเมื่อระบบมีโหลดสูง

### ปุ่มลัด

| ตำแหน่ง | ปุ่ม |
|-------|------|
| ทุกที่ | `1`–`4` สลับแท็บ (`1`–`3` บน Windows); `/` ค้นหาในแท็บปัจจุบัน (Enter หรือ Esc เพื่อออกจากช่องค้นหา); `q` หรือ Esc เพื่อออกจากโปรแกรม และ Ctrl+C ออกได้เสมอ |
| รายการ | ↑/↓ เลื่อน; Enter เปิดโปรเซสที่ไฮไลต์อยู่ เจ้าของพอร์ต หรือคอนเทนเนอร์; Tab, Shift+Tab, ←/→ หรือ `h`/`l` สลับไปมาระหว่างรายการกับแผงด้านข้าง (แท็บ Processes และ Ports); `a` เปิดเมนูการสั่งงาน (Processes) สลับ LISTEN/ALL (Ports) หรือสลับการแสดงไฟล์ที่เปิดอยู่ทั้งหมด (Locks) |
| การเรียงลำดับ (กดซ้ำเพื่อกลับลำดับ) | Processes: `p` PID, `n` ชื่อ, `u` ผู้ใช้, `c` CPU, `m` หน่วยความจำ, `t` เวลาเริ่ม · Ports: `p` พอร์ต, `t` โปรโตคอล, `n` แอดเดรส, `s` สถานะ · Containers: `i` ID, `n` ชื่อ, `r` รันไทม์, `g` อิมเมจ, `s` สถานะ · Locks: `p` PID, `n` โปรเซส, `t` ประเภท, `m` โหมด, `f` พาธ |
| รายละเอียดโปรเซส | ↑/↓ เลื่อน; ←/→, `h`/`l` หรือ Tab สลับระหว่างรายละเอียดกับตัวแปรสภาพแวดล้อม; `a` เปิดเมนูการสั่งงาน; Esc, `q` หรือ Backspace เพื่อย้อนกลับ |
| การสั่งงาน (หลังกด `a`) | `k` kill, `t` terminate, `p` pause, `r` resume, `n` renice; จากนั้น `y` เพื่อยืนยัน และ `n` หรือ Esc เพื่อยกเลิก ส่วน renice จะถามค่า nice แทน (−20 ถึง 19): Enter เพื่อใช้ค่า, Esc เพื่อยกเลิก |

ใช้เมาส์ได้ด้วย: คลิกที่แถวเพื่อเลือก ดับเบิลคลิกเพื่อเปิด คลิกหัวคอลัมน์เพื่อเรียงลำดับ และหมุนล้อเมาส์เพื่อเลื่อน

---

## 6. ตัวอย่างผลลัพธ์

> 💡 ชอบเรียนรู้จากการลงมือทำ? ตัวอย่างเหล่านี้มาจากเครื่องจำลองใน [บทช่วยสอนแบบอินเทอร์แอกทีฟบนเบราว์เซอร์](https://pranshuparmar.github.io/witr/?lang=th) ซึ่งคุณสามารถลองรันเองได้โดยไม่ต้องติดตั้งอะไร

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

หมายเหตุ: _มุมมองแบบต้นไม้จะรวมโปรเซสลูกโดยตรงของเป้าหมาย (สูงสุด 10 ตัว) และไฮไลต์โปรเซสเป้าหมาย_

---

### 6.4 พบหลายรายการที่ตรงกัน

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

ชื่อจะจับคู่แบบ substring ดังนั้น `ssh` จะพบ `sshd` ทุกตัวด้วย ส่วน `witr ssh -x` จะจับคู่เฉพาะชื่อทั้งชื่อ (หรืออาร์กิวเมนต์ทั้งตัว) และ `witr all ssh` จะอธิบายทุกรายการที่ตรงกัน (ดู [6.9](#69-ทุกโปรเซส-witr-all))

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
```

`--file` ค้นหาโปรเซสที่เปิดไฟล์ค้างไว้: lock file, ไฟล์ log, named pipe หรือเซิร์ฟเวอร์ที่อยู่เบื้องหลัง Unix socket (ตัวเซิร์ฟเวอร์และการเชื่อมต่อที่มันรับไว้ ไม่ใช่ไคลเอนต์ของมัน)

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

แฟล็กเป้าหมายใช้ซ้ำและผสมกันได้ ผลลัพธ์จะเรียงตามลำดับที่คุณพิมพ์ และโหมดผลลัพธ์ทุกแบบใช้กับหลายเป้าหมายได้ เป้าหมายที่ล้มเหลวจะแสดงข้อผิดพลาดในส่วนของตัวเอง

---

### 6.8 คำเตือน, Verbose และ JSON

คำเตือนจะอยู่ท้ายรายงานมาตรฐาน (ดู 6.6) ส่วน `--warnings` จะแสดงเฉพาะคำเตือน:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

โครงสร้าง JSON ทุกแบบแสดงไว้ใน [8.3 ผลลัพธ์ JSON](#83-ผลลัพธ์-json)
</details>

---

### 6.9 ทุกโปรเซส (`witr all`)

`witr all` อธิบายทุกโปรเซสที่กำลังทำงาน ณ ขณะหนึ่ง โดยให้คำตอบแบบเดียวกับที่ witr ให้สำหรับโปรเซสเดียว ชื่อและตัวกรองช่วยจำกัดให้เหลือเฉพาะโปรเซสที่ตรงกัน และโหมดผลลัพธ์ทุกแบบใช้ร่วมกับคำสั่งนี้ได้ `--summary` แสดงภาพรวมของทั้งเครื่องในแวบเดียว โดยจัดกลุ่มตามสิ่งที่ทำให้แต่ละโปรเซสยังทำงานอยู่:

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

`--summary --tree` วาดทุกโปรเซสเป็นต้นไม้เดียว พร้อมป้ายกำกับว่าอะไรเป็นตัวเริ่มแต่ละโปรเซส ณ จุดที่สิ่งนั้นเปลี่ยนไป:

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

หากไม่ใช้ `--summary` แต่ละโปรเซสจะได้ผลลัพธ์แบบเดียวกับคำสั่งหลักใต้เส้นคั่น เหมือนกรณีระบุหลายเป้าหมาย: รายงานฉบับเต็ม หรือ `--short` (บรรทัดเดียวต่อโปรเซส), `--tree`, `--warnings` (เฉพาะโปรเซสที่มีคำเตือน) หรือ `--env` ตัวอย่างการใช้งาน:

```bash
witr all nginx                      # ทุกโปรเซส nginx ในกรณีที่ witr nginx จะถามให้คุณเลือกเพียงตัวเดียว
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

อาร์กิวเมนต์ตามตำแหน่ง (positional argument) คือชื่อโปรเซส ซึ่งจับคู่แบบ substring witr จะค้นหาโปรเซสจากชื่อของโปรเซสเองก่อน และจะค้นจากบรรทัดคำสั่ง (ชื่อสคริปต์ อาร์กิวเมนต์) ก็ต่อเมื่อไม่มีโปรเซสใดมีชื่อนั้น `--exact` จะจับคู่ทั้งชื่อ หรือทั้งอาร์กิวเมนต์ หรือทั้งส่วนของพาธ (`app.py` ใน `/srv/app.py`)

`--pid`, `--port` และ `--container` รับรายการที่คั่นด้วยจุลภาคได้ด้วย (`--pid 1234,5678`) ส่วน `--file` รับหนึ่งพาธต่อหนึ่งแฟล็ก เพราะพาธอาจมีจุลภาคอยู่ในชื่อ

`--container` จับคู่กับชื่อ อิมเมจ คำสั่ง โปรเจกต์หรือเซอร์วิสของ Compose หรือ ID ของคอนเทนเนอร์ (หรือส่วนต้นของ ID ที่ยาวอย่างน้อย 4 ตัวอักษร) เมื่อมีเพียงคอนเทนเนอร์ที่หยุดทำงานแล้วที่ตรงกัน witr จะระบุชื่อคอนเทนเนอร์เหล่านั้น (exit `2`) แต่ละรันไทม์มีเวลาตอบกลับ 10 วินาที หากมีรันไทม์ใดไม่ตอบและไม่มีอะไรอื่นตรงกัน witr จะแจ้งว่าไม่สามารถบอกได้ (exit `5`) แทนที่จะบอกว่าไม่มีคอนเทนเนอร์อยู่

หากไม่ระบุเป้าหมาย witr จะเปิด TUI หากไม่มีเทอร์มินัล (สคริปต์ ไปป์ หรือ CI) หรือระบุโหมดผลลัพธ์อย่าง `--json` แต่ไม่ระบุเป้าหมาย witr จะออกด้วย exit `4` และขอให้ระบุเป้าหมายแทน การใช้ `-i` ร่วมกับโหมดผลลัพธ์ก็ออกด้วย exit `4` เช่นกัน

witr จะใช้สีเฉพาะเมื่อผลลัพธ์แสดงบนเทอร์มินัลเท่านั้น `--no-color` หรือตัวแปรสภาพแวดล้อม `NO_COLOR` ที่มีค่าใดก็ได้ จะปิดสี รวมถึงใน TUI ด้วย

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

- อาร์กิวเมนต์ตามตำแหน่งคือชื่อโปรเซส ซึ่งจับคู่แบบเดียวกับในคำสั่งหลัก
- การใช้ตัวกรองเดียวกันซ้ำจะจับคู่ค่าใดค่าหนึ่งของตัวกรองนั้น (`--user root --user www-data`) ส่วนตัวกรองที่ต่างกันต้องตรงทั้งหมด ค่าว่าง (`--pid "$PID"` ขณะที่ไม่ได้ตั้งค่า `PID`) ถือเป็นข้อผิดพลาด (exit `4`) และจะไม่กลายเป็นตัวกรองที่จับคู่ทุกอย่างแบบเงียบ ๆ
- ชื่อ, `--pid`, `--port`, `--file` และ `--container` จะเลือกโปรเซสตั้งแต่ต้น ดังนั้น `witr all nginx` จึงใช้ทรัพยากรพอ ๆ กับ `witr nginx`
- `--container` จะเลือกทุกโปรเซสในคอนเทนเนอร์ ซึ่งโปรเซสเหล่านั้นต้องทำงานบนโฮสต์นี้ (Linux, FreeBSD jails) สำหรับคอนเทนเนอร์ใน VM (Docker Desktop, macOS, Windows) ให้ใช้ `witr --container <name>`
- `--port` พบสิ่งเดียวกับที่ `witr --port` พบ รวมถึงคอนเทนเนอร์ที่อยู่เบื้องหลังพอร์ตที่ publish ไว้
- `--warnings` จะจำกัดให้เหลือเฉพาะโปรเซสที่มีคำเตือนเสมอ ไม่ว่าจะเป็นมุมมองใด ส่วน `--summary --tree` จะวาดเป็นต้นไม้เดียว
- ตัว witr เองและเคอร์เนลเธรดจะไม่ถูกนับรวม โปรเซสที่อ่านไม่ได้จะแสดงไว้ท้ายสุด (`Not read`) และ `Note` จะแจ้งเมื่อตัวกรองอาจตกหล่นบางโปรเซสเพราะไม่มีสิทธิ์เข้าถึง หรือแจ้งชื่อ `--user` ที่ไม่มีอยู่ หรือ `--parent` ที่ไม่ได้ทำงานอยู่

---

## 8. พฤติกรรมของผลลัพธ์

### 8.1 ค่า Exit Code

witr คืนค่า exit code ที่มีความหมาย เพื่อใช้ในสคริปต์, CI pipeline และการมอนิเตอร์:

| รหัส | ความหมาย |
|------|---------|
| 0 | ปกติ: พบโปรเซส ไม่มีคำเตือน |
| 1 | มีคำเตือน: พบโปรเซส แต่มีคำเตือนอย่างน้อยหนึ่งรายการ |
| 2 | ไม่พบ: ไม่มีโปรเซส เซอร์วิส หรือคอนเทนเนอร์ที่ตรงกัน |
| 3 | ไม่มีสิทธิ์: สิทธิ์ไม่เพียงพอ (ลองใหม่ด้วย sudo; ดู [9.2](#92-หมายเหตุเรื่องสิทธิ์)) |
| 4 | อินพุตไม่ถูกต้อง: อาร์กิวเมนต์ไม่ถูกต้อง หรือจับคู่ได้กำกวม |
| 5 | ข้อผิดพลาดภายใน: เกิดความล้มเหลวที่ไม่คาดคิด หรือรันไทม์ของคอนเทนเนอร์ไม่ตอบกลับภายในเวลาที่กำหนด |
| 6 | ไม่ทราบสาเหตุ: พบโปรเซส แต่ไม่สามารถติดตามได้ว่าอะไรเริ่มมันขึ้นมา (คำเตือนจะบอกเหตุผล) ไม่ใช้บน Windows เพราะกรณีนี้เกิดขึ้นเป็นปกติ |

เมื่อมีหลายเป้าหมาย จะใช้ผลลัพธ์ที่รุนแรงที่สุด "ไม่ทราบสาเหตุ" อยู่ในลำดับที่สูงกว่าคำเตือน แต่ต่ำกว่าความล้มเหลวทุกแบบ (2 ถึง 5)

`witr all` จะออกด้วย `0` ทุกครั้งที่ทำงานได้ เพราะแทบทุกเครื่องมีโปรเซสที่มีคำเตือน คำสั่งนี้จะออกด้วย `2` เมื่อชื่อ, `--pid`, `--port`, `--file` หรือ `--container` ไม่ตรงกับโปรเซสใดเลย (`3` เมื่อโปรเซสอาจถูกซ่อนจากคุณ), `4` เมื่ออินพุตไม่ถูกต้อง และ `5` (หรือ `3`) เมื่ออ่านรายการโปรเซสไม่ได้ เมื่อใช้ `--json` stdout จะเป็นเอกสารสแนปช็อตเสมอ โดยมีเหตุผลอยู่ใน `Errors`

#### ตัวอย่างการใช้งาน:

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

### 8.2 ส่วนต่าง ๆ ของผลลัพธ์มาตรฐาน

#### เป้าหมาย (Target)

สิ่งที่ผู้ใช้ถามถึง

#### โปรเซส (Process)

ไฟล์ปฏิบัติการ, PID, ผู้ใช้, คำสั่ง, เวลาเริ่มทำงาน และจำนวนครั้งที่รีสตาร์ต (จาก systemd หรือรันไทม์ของคอนเทนเนอร์ พร้อม restart policy ของคอนเทนเนอร์) และสำหรับโปรเซสในคอนเทนเนอร์ จะแสดงคอนเทนเนอร์ อิมเมจ พอร์ตที่ publish ไว้ และโปรเจกต์ Compose ของมันด้วย บน Windows ช่องผู้ใช้จะแสดง integrity level เมื่อไม่ใช่ระดับ Medium ตามปกติ (`(elevated)` สำหรับผู้ดูแลระบบ) ส่วนบน Linux บรรทัด `Security` จะแสดงโปรไฟล์ AppArmor หรือ SELinux context ของโปรเซสที่ถูกจำกัดสิทธิ์ (confined)

เวลาจะแสดงตามเขตเวลาท้องถิ่น ใช้ `TZ` เพื่อเลือกเขตเวลาอื่น (`Europe/Berlin` หรือกฎแบบ POSIX เช่น `UTC+3`) ยกเว้นบน Windows

#### เหตุที่มีอยู่ (Why It Exists)

ห่วงโซ่บรรพบุรุษเชิงเหตุและผลที่แสดงว่าโปรเซสเกิดขึ้นมาได้อย่างไร
นี่คือคุณค่าหลักของ witr

เมื่อโปรเซสที่เริ่มมันขึ้นมาจบการทำงานไปแล้ว ห่วงโซ่จะทำเครื่องหมายจุดที่ขาดด้วย `? (original parent exited)` แทนที่จะยกเครดิตให้โปรเซสใดก็ตามที่รับมันไปดูแลต่อ (adopt)

#### แหล่งที่มา (Source)

ระบบหลักที่รับผิดชอบการเริ่มหรือดูแลโปรเซส (เท่าที่ทำได้)

ตัวอย่าง:

- systemd unit พร้อมข้อมูลกำหนดเวลาสำหรับเซอร์วิสที่ถูกเรียกโดย timer (Linux)
- เซอร์วิส launchd พร้อมรายละเอียดกำหนดเวลา/ทริกเกอร์ (macOS)
- เซสชัน SSH (พร้อม IP ฝั่งรีโมตและเทอร์มินัล)
- คอนเทนเนอร์ docker
- ตัวจัดการโปรเซส (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- เชลล์แบบอินเทอร์แอกทีฟ (ตรวจจับเซสชัน tmux/screen ได้)
- แซนด์บ็อกซ์ Snap/Flatpak (Linux)

cron job หรือโปรแกรมที่ตัวจัดการโปรเซสคอยดูแลให้ทำงานอยู่ จะถูกระบุว่ามาจาก cron หรือตัวจัดการนั้น โดยคำอธิบายจะบอกว่าอะไรเป็นตัวรันตัวจัดการนั้น (ตัวอย่างเช่น `which systemd runs as cron.service`)

บรรทัด **Logs** บอกว่าจะอ่าน log ของแหล่งที่มาได้จากที่ใด: `journalctl` สำหรับ systemd, คำสั่ง `logs` ของรันไทม์สำหรับคอนเทนเนอร์, ไฟล์เอาต์พุตของ launchd job หรือ unified log, Event Viewer สำหรับเซอร์วิสของ Windows, `/var/log/messages` สำหรับ rc.d, log ของ cron, `pm2 logs <app>` หรือ `supervisorctl tail <program>`

witr จะเลือก **แหล่งที่มาหลักเพียงหนึ่งเดียว** เท่านั้น หากโปรเซสแม่ดั้งเดิมจบการทำงานไปแล้ว และไม่มีสิ่งใดเกี่ยวกับตัวโปรเซสเอง (คอนเทนเนอร์ service unit เซสชัน หรือ launchd job ของมัน) ที่อธิบายได้ แหล่งที่มาจะเป็น `unknown` แทนการเดา ส่วนกรณีที่ init เป็นแหล่งที่มา จะยังคงเป็น `init` โดยระบุว่า init เพียงแค่รับโปรเซสนั้นมาดูแลต่อเท่านั้น

#### บริบท (Context, เท่าที่ทำได้)

- ไดเรกทอรีทำงาน (working directory)
- ชื่อ Git repository และ branch
- ซ็อกเก็ต: แสดงตัวที่ listen ก่อน แต่ละตัวพร้อมจำนวนการเชื่อมต่อที่รับไว้ แล้วตามด้วยซ็อกเก็ตอื่น ๆ โดยการเชื่อมต่อจะแสดงเป็น `local → remote`
- การ bind แบบสาธารณะหรือแบบส่วนตัว

#### คำเตือน (Warnings)

ข้อสังเกตที่ไม่ขัดขวางการทำงาน:

- โปรเซสเป็น zombie (defunct) หรือถูกหยุด (สถานะ T; ถูก suspend บน Windows)
- โปรเซสใช้ CPU สูง (เวลา CPU รวมมากกว่า 2 ชั่วโมง) หรือใช้หน่วยความจำสูง (RSS >1GB)
- โปรเซสกำลัง listen บนอินเทอร์เฟซสาธารณะ (0.0.0.0 หรือ ::)
- โปรเซสทำงานในฐานะ root
- โปรเซสที่ไม่ใช่ root มี Linux capability ที่อันตราย (CAP_SYS_ADMIN, CAP_SYS_PTRACE ฯลฯ)
- เซอร์วิสหรือคอนเทนเนอร์รีสตาร์ตมากกว่า 5 ครั้ง
- ตรวจไม่พบ supervisor หรือตัวจัดการเซอร์วิสที่รู้จัก
- โปรเซสแม่ดั้งเดิมจบการทำงานไปแล้ว จึงไม่สามารถติดตามได้ว่าอะไรเริ่มโปรเซสนี้ (แสดงแทนคำเตือนข้อก่อนหน้า)
- โปรเซสทำงานมานานกว่า 90 วัน
- โปรเซสทำงานจาก working directory ที่น่าสงสัย (`/tmp` หรือ `/var/tmp` หรือ `/` สำหรับโปรเซสที่ไม่ได้ถูกเริ่มโดยตัวจัดการเซอร์วิส)
- โปรเซสรันไฟล์ปฏิบัติการจากไดเรกทอรีชั่วคราว (`/tmp`, `/var/tmp` หรือ `/dev/shm`)
- คอนเทนเนอร์ไม่ได้กำหนด healthcheck ไว้
- ชื่อเซอร์วิสและชื่อโปรเซสไม่ตรงกัน (ยกเว้นเซอร์วิสของ Windows ซึ่งชื่อเซอร์วิสไม่ใช่ชื่อโปรแกรม)
- โปรเซสทำงานจากไบนารีที่ถูกลบไปแล้ว
- สัญญาณบ่งชี้ library injection (`LD_PRELOAD` บน Linux และ FreeBSD, `DYLD_*` บน macOS)

---

### 8.3 ผลลัพธ์ JSON

`--json` มีไว้สำหรับสคริปต์และเครื่องมือ และผลลัพธ์ของมันถือเป็นสัญญา (contract):

- **คงที่:** ชื่อฟิลด์ ความหมาย และชนิดข้อมูลของฟิลด์ รุ่นใหม่อาจเพิ่มฟิลด์ได้ ดังนั้นให้ข้ามฟิลด์ที่คุณไม่รู้จัก
- **ไม่ใช่ส่วนหนึ่งของสัญญา:** ลำดับฟิลด์ ช่องว่าง และถ้อยคำของข้อความที่มนุษย์อ่าน (`Error`, `Note`, `Description` และข้อความคำเตือน) ให้ตรวจสอบจากฟิลด์และ exit code ไม่ใช่จากประโยค
- **ค่าว่าง** อาจเป็น `null` รายการว่าง หรือไม่ปรากฏเลย
- **การเปลี่ยนแปลงที่ไม่เข้ากันกับของเดิม (breaking change)** (การเปลี่ยนชื่อ ลบ หรือเปลี่ยนชนิดของฟิลด์) จะออกเฉพาะในรุ่นที่ release notes ระบุไว้อย่างชัดเจนเท่านั้น มีเทสต์ที่ตรึงทุกฟิลด์ของทุกโครงสร้างไว้ ดังนั้นการเปลี่ยนชื่อโดยไม่ตั้งใจจะทำให้บิลด์ล้มเหลว

| คำสั่ง | ผลลัพธ์ |
|---------|--------|
| `witr <target> --json` | รายงานฉบับเต็ม: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` และฟิลด์อื่น ๆ โดยไม่รวมตัวแปรสภาพแวดล้อม: ให้ใช้ `--env --json` |
| `--short --json` | รายการของ `{PID, Command}` ตั้งแต่ต้นห่วงโซ่จนถึงโปรเซส พร้อม `PPID` และ `ParentExited` ในจุดที่โปรเซสที่เริ่มมันขึ้นมาจบการทำงานไปแล้ว ส่วน entry ของตัวโปรเซสเองยังระบุ `Target` ที่มันเป็นคำตอบให้ด้วย |
| `--tree --json` | `{Target, Ancestry, Children}` แต่ละตัวเป็นรายการของ entry แบบเดียวกัน |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| คอนเทนเนอร์ที่มองไม่เห็นโปรเซสภายใน | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}` ในกรณีนี้ `Target` เป็นป้ายข้อความ (`container <name>` หรือ `port <n>`) ไม่ใช่ `{Type, Value}` |
| การค้นหาที่ล้มเหลว | `{Target, Error}` และมี `Matches` เพิ่มเมื่อเป้าหมายกำกวม |
| หลายเป้าหมาย | รายการของแบบข้างต้น หนึ่ง entry ต่อหนึ่งเป้าหมาย เรียงตามลำดับที่ระบุ |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}` โดย `Processes` มีหนึ่ง entry ต่อหนึ่งโปรเซส เรียงตาม PID ในโครงสร้างของโหมดที่ใช้ (โครงสร้างของ `--short`, `--tree`, `--warnings` และ `--env` จะไม่มี `Target` ส่วน `Target` ของรายงานฉบับเต็มคือ PID) `Total` นับทุกโปรเซสก่อนกรอง `Errors` แสดงรายการโปรเซสที่อ่านไม่ได้ (`{PID, Command, Error}`) เป้าหมายที่ไม่พบอะไรเลย (`{Target, Error}`) หรือเหตุผลที่การรันเริ่มต้นไม่ได้ และ `Notes` บอกว่าผลลัพธ์อาจตกหล่นอะไรไปเพราะไม่มีสิทธิ์เข้าถึง |
| `witr all --summary --json` | เหมือนข้างต้น แต่มี `Sources` แทน `Processes`: หนึ่ง `{Type, Name, Count, PIDs, WarningPIDs, Commands}` ต่อหนึ่งแหล่งที่มา |
| `witr all --summary --tree --json` | เหมือนข้างต้น แต่มี `Tree` แทน `Processes`: เป็น `{PID, Command, Source, Warnings, Children}` ที่ซ้อนกัน พร้อม `PPID` และ `ParentExited` ในจุดที่โปรเซสแม่จบการทำงานไปแล้ว และมี `Context` บนโปรเซสบรรพบุรุษที่แสดงไว้เพียงเพื่อเชื่อมโยงโปรเซสที่ตรงกันเท่านั้น |

---

## 9. แพลตฟอร์มที่รองรับ

- **Linux** (x86_64, arm64, loong64) - รองรับฟีเจอร์ครบถ้วน (`/proc`)
- **macOS** (x86_64, arm64) - ใช้ `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`
- **Windows** (x86_64, arm64) - ใช้ Win32 API แบบเนทีฟ (ToolHelp32, PSAPI, Service Control Manager) ไม่ต้องพึ่ง PowerShell หรือ WMI
- **FreeBSD** (x86_64, arm64) - อ่านตารางโปรเซสของเคอร์เนล (`kern.proc.*`, `kern.lockf`) และใช้ `ps`, `sockstat`, `netstat`, `jls`, `service`

---

### 9.1 ตารางความเข้ากันได้ของฟีเจอร์

| ฟีเจอร์ | Linux | macOS | Windows | FreeBSD | หมายเหตุ |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **การเลือกโปรเซส** |
| ตามชื่อ | ✅ | ✅ | ✅ | ✅ | |
| ตาม PID | ✅ | ✅ | ✅ | ✅ | |
| ตามพอร์ต | ✅ | ✅ | ✅ | ✅ | |
| ตามไฟล์ | ✅ | ✅ | ✅ | ✅ | |
| ตามคอนเทนเนอร์ | ✅ | ✅ | ✅ | ✅ | ต้องมี CLI ของรันไทม์อยู่ใน PATH |
| หลายเป้าหมาย/ผสมกัน | ✅ | ✅ | ✅ | ✅ | |
| จับคู่แบบตรงทั้งหมด | ✅ | ✅ | ✅ | ✅ | |
| บรรทัดคำสั่งแบบเต็ม | ✅ | ✅ | ✅ | ✅ | |
| เวลาเริ่มของโปรเซส | ✅ | ✅ | ✅ | ✅ | |
| ไดเรกทอรีทำงาน | ✅ | ✅ | ✅ | ✅ | |
| ตัวแปรสภาพแวดล้อม | ✅ | ⚠️ | ⚠️ | ✅ | macOS เก็บตัวแปรของโปรแกรมของตัวเอง (`/bin/zsh`) เป็นความลับ ส่วน Windows เก็บตัวแปรของ protected process เป็นความลับแม้กระทั่งจากผู้ดูแลระบบ |
| **เครือข่าย** |
| พอร์ตที่กำลัง listen | ✅ | ✅ | ✅ | ✅ | |
| การเชื่อมต่อ (ปลายทางฝั่งรีโมต) | ✅ | ✅ | ✅ | ✅ | |
| แอดเดรสที่ bind | ✅ | ✅ | ✅ | ✅ | |
| การระบุ PID จากพอร์ต (พอร์ต → PID) | ✅ | ✅ | ✅ | ✅ | |
| ทางเลือกสำรองจากพอร์ตไปยังคอนเทนเนอร์ (พอร์ต → คอนเทนเนอร์) | ✅ | ✅ | ✅ | ✅ | พอร์ตที่ถูกครองโดย PID 1 (socket activation), โดยตัวส่งต่อพอร์ตของคอนเทนเนอร์ (`docker-proxy`, Docker Desktop, Podman, RootlessKit) หรือไม่มีโปรเซสใดครองอยู่ จะถูกติดตามไปยังเซอร์วิสหรือคอนเทนเนอร์ที่อยู่เบื้องหลัง |
| **การตรวจจับเซอร์วิส** |
| ตัวจัดการเซอร์วิส | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| คำอธิบายเซอร์วิส | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: ส่วนหัวของ `rc` |
| แหล่งการกำหนดค่า | ✅ | ✅ | ✅ | ✅ | Linux: unit file, macOS: Plist, Windows: คีย์ใน Registry, FreeBSD: สคริปต์ rc |
| ตำแหน่ง log | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: ไฟล์เอาต์พุตของ launchd หรือ unified log, Windows: Event Viewer, FreeBSD: `/var/log/messages` ส่วนคอนเทนเนอร์และ PM2 รองรับทุกแพลตฟอร์ม |
| ตัวดูแลโปรเซส (supervisor) | ✅ | ✅ | ✅ | ✅ | |
| คอนเทนเนอร์ | ✅ | ✅ | ✅ | ✅ | Docker (รวม Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima บน macOS และ Linux; Incus, LXC และ LXD บน Linux; jails บน FreeBSD; `container` ของ Apple บน macOS |
| การตรวจจับเซสชัน SSH | ✅ | ✅ | ✅ | ✅ | ตรวจจับ IP ฝั่งรีโมตและเทอร์มินัล |
| การตรวจจับ tmux/screen | ✅ | ✅ | ❌ | ✅ | แสดงชื่อเซสชันในแหล่งที่มา |
| การตรวจจับกำหนดเวลา | ✅ | ✅ | ❌ | ❌ | Linux: systemd timer, macOS: ช่วงเวลา/ปฏิทินของ launchd |
| จำนวนครั้งที่รีสตาร์ต | ✅ | ⚠️ | ⚠️ | ⚠️ | เซอร์วิส systemd บน Linux และคอนเทนเนอร์ในทุกที่ที่ Docker, Podman, nerdctl หรือ Kubernetes ทำงาน บน FreeBSD รองรับเฉพาะคอนเทนเนอร์ Podman ของ root ที่ค้นหาด้วย `--container` |
| การตรวจจับโปรเซสแม่ที่จบการทำงานแล้ว | ✅ | ✅ | ⚠️ | ✅ | Windows ทำเครื่องหมายจุดที่ขาดแต่ไม่แสดงคำเตือน เพราะ launcher บน Windows จบการทำงานไปเป็นปกติ |
| การตรวจจับ Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **สุขภาพและการวินิจฉัย** |
| การตรวจจับการใช้ CPU | ✅ | ✅ | ✅ | ✅ | |
| การตรวจจับการใช้หน่วยความจำ | ✅ | ✅ | ✅ | ✅ | |
| การตรวจจับสถานะสุขภาพ (health status) | ✅ | ✅ | ✅ | ✅ | |
| ไฟล์ / แฮนเดิลที่เปิดอยู่ | ✅ | ⚠️ | ⚠️ | ✅ | macOS และ Windows: แสดงเฉพาะจำนวน |
| File lock | ✅ | ✅ | ❌ | ✅ | macOS: หากไม่มีสิทธิ์ Full Disk Access ไฟล์ในโฟลเดอร์ที่ได้รับการปกป้องความเป็นส่วนตัว (Desktop, Documents, Downloads, iCloud) ไฟล์บนวอลุ่มอื่น หรือบนระบบไฟล์เครือข่าย จะไม่ถูกตรวจสอบ โดยมีหมายเหตุบอกจำนวนไว้ FreeBSD: 13.2 ขึ้นไป |
| การตรวจจับไบนารีที่ถูกลบ | ✅ | ✅ | ✅ | ✅ | เตือนหากไม่พบไฟล์ปฏิบัติการ |
| คำเตือนเรื่อง capability | ✅ | ❌ | ❌ | ❌ | เตือนเกี่ยวกับ capability ที่อันตรายบนโปรเซสที่ไม่ใช่ root |
| บริบทความปลอดภัย | ✅ | ❌ | ✅ | ❌ | Linux: โปรไฟล์ AppArmor หรือ SELinux context; Windows: integrity level (elevated, system, low) |
| **บริบท** |
| การตรวจจับ Git repo/branch | ✅ | ✅ | ✅ | ✅ | |
| **โหมดอินเทอร์แอกทีฟ (TUI)** |
| แท็บ Processes | ✅ | ✅ | ✅ | ✅ | |
| แท็บ Ports | ✅ | ✅ | ✅ | ✅ | |
| แท็บ Containers | ✅ | ✅ | ✅ | ✅ | |
| แท็บ Locks | ✅ | ✅ | ❌ | ✅ | ปุ่มสลับ (`a`) แสดงไฟล์ที่เปิดอยู่ทั้งหมด |
| รายละเอียดโปรเซส | ✅ | ✅ | ✅ | ✅ | |
| การสั่งงานโปรเซส | ✅ | ✅ | ✅ | ✅ | Windows: Terminate ทำงานเหมือนกับ Kill ส่วน Renice จะตั้งค่า priority class |

**คำอธิบายสัญลักษณ์:** ✅ รองรับเต็มรูปแบบ | ⚠️ รองรับบางส่วน/จำกัด | ❌ ไม่รองรับ

---

### 9.2 หมายเหตุเรื่องสิทธิ์

#### Linux/FreeBSD

witr ตรวจสอบไดเรกทอรีของระบบ ซึ่งอาจต้องใช้สิทธิ์ระดับสูง

หากคุณไม่เห็นข้อมูลที่คาดไว้ ให้ลองรัน witr ด้วย sudo:

```bash
sudo witr [your arguments]
```

บน Linux เมื่อไม่ได้เป็น root พอร์ตที่ถูกครองโดยโปรเซสของผู้ใช้อื่นจะแสดงว่าเป็นของผู้ใช้คนใด แต่ไม่แสดงโปรเซส และเมื่อไม่มีโปรเซสที่คุณมองเห็นได้ครองไฟล์ที่คุณไม่ได้เป็นเจ้าของ witr จะแจ้งว่าโปรเซสของผู้ใช้อื่นอาจครองไฟล์นั้นอยู่ (exit `3`) FreeBSD แสดงซ็อกเก็ตของผู้ใช้ทุกคนได้โดยไม่ต้องเป็น root เว้นแต่ `security.bsd.see_other_uids` หรือ `see_other_gids` จะเป็น 0 หรือ `see_jail_proc` เป็น 0 ขณะที่มี jail ทำงานอยู่: ในกรณีนั้น witr จะแจ้งว่ามองไม่เห็นซ็อกเก็ตใดบ้างและออกด้วย exit `2` (ใช้ sudo ตรวจสอบได้) เมื่อเป็น root พอร์ตที่ไม่มีโปรเซสใดครองอยู่จะถูกรายงานว่าไม่พบ (exit `2`): บน WSL กรณีนี้มักเป็นโปรเซสในดิสโทรอื่น เพราะทุกดิสโทรใช้เครือข่ายเดียวกัน คอนเทนเนอร์ Podman และ nerdctl แบบ rootless เป็นของผู้ใช้ที่รันมัน: เมื่อใช้ `sudo` witr จะสอบถามรันไทม์ของผู้ใช้นั้นนอกเหนือจากของ root และเมื่อเป็น root โดยไม่ผ่าน `sudo` จะสอบถามรันไทม์ของผู้ใช้ทุกคนที่มีคอนเทนเนอร์แบบ rootless ทำงานอยู่ บน FreeBSD ซึ่ง Podman ไม่มีโหมด rootless witr จะรัน Podman ในฐานะ root เท่านั้น

ภายในคอนเทนเนอร์ root มักทำงานโดยไม่มี `CAP_SYS_PTRACE` ดังนั้น Linux จะซ่อนรายละเอียดโปรเซสของผู้ใช้อื่นจาก root เช่นเดียวกับผู้ใช้คนอื่น ๆ ในกรณีนี้ witr จะระบุชื่อ capability นั้นแทนการแนะนำให้ใช้ sudo (exit `3`) ให้เริ่มคอนเทนเนอร์ด้วย `--cap-add SYS_PTRACE` เพื่อให้ witr มองเห็นทุกโปรเซส

#### macOS

การทำงานบางอย่างอาจต้องใช้สิทธิ์ระดับสูง:

```bash
sudo witr [your arguments]
```

หมายเหตุ: เนื่องจาก System Integrity Protection (SIP) ของ macOS รายละเอียดของโปรเซสระบบบางตัวอาจเข้าถึงไม่ได้แม้จะใช้ sudo

เมื่อไม่ได้เป็น root witr จะอ่านตารางซ็อกเก็ตของ macOS เอง จึงมองเห็นตัวที่ listen อยู่ของผู้ใช้ทุกคน แต่ macOS 27 จะซ่อนข้อมูลเหล่านี้จาก witr ที่เซ็นแบบ ad-hoc หรือ self-signed เท่านั้น (ตัวที่ได้จาก `go install` หรือ `go build` หรือตัวที่ถูกเซ็นใหม่) จาก witr ที่รันภายใต้โปรแกรมที่เซ็นแบบ ad-hoc (เช่น tmux ที่บิลด์โดย Homebrew) และจากบิลด์ Intel ที่รันผ่าน Rosetta (ให้ใช้บิลด์ arm64 แทน) ในกรณีเหล่านี้ witr จะแจ้งว่าซ็อกเก็ตของผู้ใช้อื่นถูกซ่อนไว้ (exit `3`) นอกจากนี้ macOS ยังเก็บตัวแปรสภาพแวดล้อมของโปรแกรมของตัวเอง (เช่น `/bin/zsh`) เป็นความลับ และ `--env` จะแจ้งให้ทราบ

#### การรัน witr ในฐานะ root (Linux, macOS, FreeBSD)

เมื่อเป็น root witr จะรันโปรแกรมตัวช่วย เช่น `docker`, `crictl` หรือ `tmux` ในฐานะ root เฉพาะจากโฟลเดอร์ที่มีแต่ root เท่านั้นที่แก้ไขได้ และจะข้ามสำเนาที่อยู่ในโฟลเดอร์ของ Homebrew หรือในโฮมไดเรกทอรีของคุณ หากไม่มีสำเนาดังกล่าว witr จะรันโปรแกรมเหล่านั้นในฐานะผู้ใช้ที่รัน `sudo` (และหากไม่ได้ใช้ `sudo` ก็จะไม่รันเลย) บน Mac หมายความว่า `docker` ของ Docker Desktop จะรันในฐานะตัวคุณเมื่อใช้ `sudo` ซึ่งเป็นที่ที่คอนเทนเนอร์ของคุณอยู่

อย่าอนุญาตให้ใครรัน witr ด้วย `sudo` โดยไม่ต้องใส่รหัสผ่าน เว้นแต่คุณจะไว้ใจให้เขามีสิทธิ์ root: เพราะโหมดอินเทอร์แอกทีฟของ witr สามารถหยุดหรือพักโปรเซสใดก็ได้

#### Windows

หากต้องการดูรายละเอียดโปรเซสของผู้ใช้อื่นและเซอร์วิสของระบบ ให้รันเทอร์มินัลในฐานะ **Administrator**

```powershell
# รันใน PowerShell ที่เปิดในฐานะ Administrator
.\witr.exe [your arguments]
```

Windows ไม่ได้บอกว่าซ็อกเก็ต UDP เชื่อมต่ออยู่หรือไม่ ดังนั้นซ็อกเก็ต UDP บนพอร์ต 49152 ขึ้นไป ซึ่งเป็นช่วงที่ Windows จัดสรรให้ไคลเอนต์ จะไม่ถูกนับว่ากำลัง listen (ไม่มีคำเตือนเรื่องอินเทอร์เฟซสาธารณะ และไม่ตรงกับ `witr all --listening`)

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
