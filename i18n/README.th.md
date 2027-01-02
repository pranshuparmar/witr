<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · **ไทย** · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>นี่คือฉบับแปลของ [README ภาษาอังกฤษ](../README.md) ซึ่งเป็นฉบับอ้างอิงหลักและอาจมีเนื้อหาใหม่กว่า</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### ทำไมสิ่งนี้ถึงทำงานอยู่? แล้วทำไมสิ่งนั้นถึงไม่ทำงาน?

ถามเกี่ยวกับพอร์ต โปรเซส คอนเทนเนอร์ หรือไฟล์ก็ได้<br>
witr จะบอกว่าอะไรเป็นตัวเริ่มมัน อะไรเป็นตัวจัดการมัน และ log ของมันอยู่ที่ไหน<br>
[`witr all`](#ทั้งเครื่องในคราวเดียว) ทำแบบเดียวกันกับทุกอย่างที่กำลังทำงานอยู่ในคราวเดียว<br>
และเมื่อมีบางอย่างไม่ได้ทำงานอยู่ [`witr down`](#เมื่อสิ่งนั้นไม่ได้ทำงานอยู่) จะบอกว่ามันจบลงอย่างไรและมีอะไรขวางมันอยู่

[![รุ่นล่าสุด](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![แอ็กชัน setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![แพลตฟอร์ม](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#แพลตฟอร์ม)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr บน Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="อันดับ 1 repository Go ประจำเดือนบน Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="อันดับ 1 Show HN ประจำเดือนบน Hacker News ธันวาคม 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - ทำไมสิ่งนี้ถึงทำงานอยู่? ติดตามโปรเซส พอร์ต คอนเทนเนอร์ หรือไฟล์ | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[การติดตั้ง](#การติดตั้ง) &nbsp;·&nbsp; [คำถามที่ witr ตอบได้](#ลองถาม-witr) &nbsp;·&nbsp; [แดชบอร์ด](#แดชบอร์ด) &nbsp;·&nbsp; [เอเจนต์ AI](#สำหรับเอเจนต์-ai) &nbsp;·&nbsp; [GitHub Actions](#ใน-github-actions) &nbsp;·&nbsp; [ข้อมูลอ้างอิง](#ข้อมูลอ้างอิง)

<a href="https://pranshuparmar.github.io/witr/?lang=th"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 รายงานโปรเซส node (pid 14233) ซึ่งห่วงโซ่ systemd, PM2, node เริ่มขึ้นเมื่อ 2 วันก่อน แหล่งที่มาคือ pm2 ซึ่ง systemd รันในชื่อ pm2-pranshu.service รายงานยังบอก log, โฟลเดอร์ทำงาน, Git repository และการเชื่อมต่อของมันด้วย">
</picture></a>

**ลองใช้ในเบราว์เซอร์ของคุณ:** [บทช่วยสอนแบบมีคำแนะนำ](https://pranshuparmar.github.io/witr/?lang=th) หรือ [เครื่อง Linux จริง](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## หนึ่งคำถามแทนห้าคำถาม

พอร์ต 5000 ถูกใช้งานอยู่ และคุณอยากรู้ว่าอะไรใช้มัน ปกติมักเป็นแบบนี้:

```bash
sudo lsof -i :5000         # node, PID 14233 แต่เป็น node ตัวไหน?
ps aux | grep 14233        # node /srv/expense-manager/index.js แล้วใครเริ่มมัน?
docker ps                  # ไม่ใช่คอนเทนเนอร์
systemctl status node      # และไม่ใช่เซอร์วิสชื่อนี้ด้วย
sudo kill 14233            # แล้วครู่เดียวมันก็กลับมา พร้อม PID ใหม่
```

`witr --port 5000` ตอบได้ในคราวเดียว ดังภาพด้านบน: PM2 เป็นตัวเริ่มมัน และ systemd รัน PM2 ในชื่อ `pm2-pranshu.service` ดังนั้นคำสั่งที่หยุดมันได้คือ `pm2 stop` ไม่ใช่ `kill` คำสั่ง witr นี้ใช้ได้เหมือนกันทั้งบน Linux, macOS, Windows และ FreeBSD

<details>
<summary>รายงานในภาพ ในรูปแบบข้อความ</summary>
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

witr รู้จัก systemd, launchd, เซอร์วิสของ Windows และ rc.d; Docker, Podman, Kubernetes และคอนเทนเนอร์อื่น ๆ; cron; ตัวจัดการโปรเซส เช่น PM2 และ supervisord; การล็อกอินผ่าน SSH, tmux และเชลล์ธรรมดา

- **อ่านอย่างเดียว** ไม่มีอะไรถูกหยุดหรือเปลี่ยนแปลง เว้นแต่คุณจะสั่งใน [แดชบอร์ด](#แดชบอร์ด)
- **ไม่ส่งข้อมูลออกไปไหน** ไม่มี telemetry และไม่เก็บประวัติของตัวเอง ทุกคำตอบมาจากสิ่งที่ระบบรู้อยู่แล้ว
- **เป็นไฟล์เดียว** ไบนารีแบบ static ที่ไม่มี dependency และใช้งานได้โดยไม่ต้องเป็น root
- **ไม่แต่งเรื่องขึ้นเอง** ถ้าห่วงโซ่ขาดหายไปตรงไหน witr ก็จะบอกตามนั้น

อยากรู้ไหมว่า witr เกิดขึ้นมาได้อย่างไร? [อ่านเรื่องราว](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18)

<a id="2-installation"></a><a id="21-quick-install"></a>

## การติดตั้ง

**Linux, macOS และ FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

บน FreeBSD ต้องรัน `pkg install bash curl` ก่อน หรือจะติดตั้ง witr โดยตรงด้วย `pkg install witr` ก็ได้

**Windows** ใน PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew** บน macOS และ Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian และ Ubuntu** จาก apt repository ของ witr เอง

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>เพิ่มเติมเกี่ยวกับ apt repository</b>: การใช้ใน Dockerfile, รุ่นที่รองรับ, การอัปเดต</summary>
<br>

ใน Dockerfile ให้รันคำสั่งข้างต้นโดยไม่ใส่ `sudo` หลังจาก `apt-get install -y curl ca-certificates` แล้วปิดท้ายด้วย `apt-get install -y witr`

repository นี้รองรับ Debian 11 และ Ubuntu 20.04 ขึ้นไป รวมถึงดิสทริบิวชันที่พัฒนาต่อยอด บนโปรเซสเซอร์ทุกแบบที่ witr รองรับ ส่วน `sudo apt upgrade` จะอัปเดต witr ให้เป็นรุ่นล่าสุดอยู่เสมอ

Debian testing และ Ubuntu 26.04 มี witr ให้ในตัวด้วยเช่นกัน (`sudo apt install witr`) ซึ่งมักเป็นเวอร์ชันที่เก่ากว่า
</details>

<details>
<summary><b>ตัวจัดการแพ็กเกจทั้งหมด</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise และอื่น ๆ</summary>
<br>

| | คำสั่ง | เวอร์ชัน |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · Linux ทุกดิสทริบิวชัน | [ดาวน์โหลดไฟล์](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · ทุกระบบ | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay ของ gentoo-zh](https://github.com/gentoo-zh/overlay) | [สามคำสั่ง](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr` แล้วตามด้วย `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

ส่วนใหญ่ดูแลโดยอาสาสมัคร บางตัวจึงตามหลังอยู่หนึ่งหรือสองรุ่น ดูรุ่นของ witr ในแต่ละดิสทริบิวชันได้ที่ [Repology](https://repology.org/project/witr/versions)
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>รันโดยไม่ต้องติดตั้ง</b>: ด้วย Nix, Pixi หรือ pkgx หรือดาวน์โหลดมาเป็นไฟล์เดียว</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

ถ้าไม่มีเครื่องมือเหล่านี้ ให้ [ดาวน์โหลดตัวโปรแกรม](../docs/install.md#without-installing) ซึ่งเป็นไฟล์เดียว แล้วรันจากที่ที่ไฟล์อยู่ได้เลย เมื่อใช้เสร็จก็ลบไฟล์ทิ้ง เพราะ witr ไม่ทิ้งอะไรอื่นไว้
</details>

<a id="with-an-ai-coding-agent"></a>

**ด้วยเอเจนต์ AI สำหรับเขียนโค้ด** (Claude Code, Codex, Cursor และอื่น ๆ): วางประโยคนี้ แล้วเอเจนต์จะติดตั้ง witr และเรียนรู้วิธีใช้เอง

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

ขั้นตอนการติดตั้งด้วยตนเอง การตรวจสอบลายเซ็นของไฟล์ที่ดาวน์โหลด shell completion และการลบ witr อยู่ใน [การติดตั้ง witr](../docs/install.md)

<a id="6-example-outputs"></a>

## ลองถาม witr

| สิ่งที่คุณสงสัย | สิ่งที่คุณพิมพ์ |
|------------|----------|
| อะไรใช้พอร์ต 8080 อยู่? | `witr --port 8080` |
| ทำไม nginx ถึงทำงานอยู่? | `witr nginx` |
| โปรเซส 14233 คืออะไร? | `witr --pid 14233` |
| โปรเซสไหนถือไฟล์, log หรือ lock นี้อยู่? | `witr --file /var/lib/dpkg/lock` |
| คอนเทนเนอร์นี้คืออะไร และไฟล์ Compose ของมันอยู่ที่ไหน? | `witr --container api` |
| ทำไมเซอร์วิสของฉันถึงหยุดไป? | `witr certbot` |
| มี `certbot` ตัวหนึ่งทำงานอยู่ แล้วตัวที่ล้มเหลวล่ะ? | `witr down certbot` |
| มีอะไรล้มเหลวบ้างตอนที่ฉันไม่อยู่? | `witr down` |
| มีอะไรกำลัง listen อยู่บนเครื่องนี้บ้าง? | `witr all --listening --summary --tree` |
| มีใครเริ่มอะไรไว้ผ่าน SSH บ้าง? | `witr all --source ssh` |
| ในหนึ่งชั่วโมงที่ผ่านมา `deploy` เริ่มอะไรไว้บ้าง? | `witr all --since 1h --user deploy` |
| โปรเซสใดบ้างที่ติดตามที่มาไม่ได้? | `witr all --source unknown` |
| แค่อยากลองสำรวจดูเฉย ๆ ได้ไหม? | `witr` |

ถามหลายอย่างพร้อมกันได้โดยใส่รวมกัน: `witr nginx --port 5432 --pid 8123` จากนั้นเลือกว่าอยากอ่านมากน้อยแค่ไหน:

| เพิ่ม | สิ่งที่คุณได้ |
|-----|---------|
| `--short` | เฉพาะห่วงโซ่ ในบรรทัดเดียว: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | ห่วงโซ่ในรูปแบบต้นไม้ พร้อมโปรเซสที่เป้าหมายเป็นตัวเริ่ม |
| `--verbose` | รายงาน พร้อม CPU, หน่วยความจำ, I/O, เธรด, ไฟล์ที่เปิดอยู่, lock และโปรเซสลูก |
| `--warnings` | เฉพาะคำเตือนและหมายเหตุ |
| `--env` | ตัวแปรสภาพแวดล้อมของมัน ซึ่งอาจมีรหัสผ่านหรือโทเค็นอยู่ |
| `--json` | รายงานในรูปแบบ JSON สำหรับ [สคริปต์](#json) และเอเจนต์ AI ส่วนหน่วยความจำและ I/O จะเพิ่มเข้ามาเมื่อใช้ `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### เมื่อสิ่งนั้นไม่ได้ทำงานอยู่

บางครั้งคำตอบของ "ทำไมสิ่งนี้ถึงทำงานอยู่?" ก็คือมันไม่ได้ทำงานอยู่ ในกรณีนี้ witr จะหาว่ามันจบลงอย่างไร:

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

ถัดลงไปคือเอาต์พุตสุดท้ายของตัวโปรแกรมเอง โดย [exit code](#exit-code) จะเป็น 2 เช่นเดียวกับทุกสิ่งที่ไม่ได้ทำงานอยู่

ถ้ามีตัวอื่นที่ใช้ชื่อนั้นทำงานอยู่ คุณจะได้รายงานของตัวที่ทำงานอยู่ พร้อมอีกหนึ่งบรรทัดเกี่ยวกับตัวที่ล้มเหลว ส่วน `witr down certbot` จะดูเฉพาะสิ่งที่ไม่ได้ทำงานอยู่ และอธิบายรายการที่ตรงกันอย่างครบถ้วนได้สูงสุดสิบรายการ หรือทั้งหมดเมื่อใช้ `--verbose`

`witr down` ที่ไม่ใส่ชื่อจะแสดงทุกอย่างที่ล้มเหลว แครช หรือถูกบังคับปิดตั้งแต่ระบบเริ่มทำงาน และยังไม่กลับมาทำงาน:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr ไม่ได้เก็บประวัติเรื่องนี้ไว้เอง แต่อ่านจากสิ่งที่ระบบมีอยู่แล้ว ได้แก่ ตัวจัดการเซอร์วิส, log ของมัน, ข้อความของเคอร์เนล, รายงานการแครช และรันไทม์ของคอนเทนเนอร์ ถ้าไม่มีตัวไหนรู้ [witr ก็ไม่รู้เช่นกัน](../docs/reference.md#when-it-isnt-running)

<a id="69-every-process-witr-all"></a>

### ทั้งเครื่องในคราวเดียว

`witr all` อธิบายทุกโปรเซส หรือเฉพาะโปรเซสที่ตรงกับชื่อหรือตัวกรอง นี่คือทุกอย่างที่กำลัง listen อยู่บนเว็บเซิร์ฟเวอร์เล็ก ๆ เครื่องหนึ่ง และสิ่งที่เริ่มมัน:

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

มีสองเรื่องที่ควรดูให้ดี: API ของ Docker กำลัง listen บนทุกอินเทอร์เฟซเครือข่าย (`:2375`) และเซสชัน SSH ของใครบางคนยังเปิดโฟลเดอร์หนึ่งให้เข้าถึงผ่านพอร์ต 8000 อยู่ มุมมองนี้มีไว้เพื่อหาเรื่องแบบนี้โดยเฉพาะ หากต้องการเป็น JSON คำสั่ง `witr all --listening --summary --json` ให้ข้อมูลเดียวกัน พร้อม `Ports` ของแต่ละแหล่งที่มา หากต้องการเก็บสแนปช็อตไว้เปรียบเทียบภายหลัง ให้บันทึกผลลัพธ์ของ `witr all --json`

### เมื่อ witr ไม่แน่ใจ

**มีหลายโปรแกรมที่ใช้ชื่อนั้น** witr จะแสดงว่าอะไรเป็นตัวเริ่มแต่ละตัว แล้วให้คุณเลือก:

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

เซิร์ฟเวอร์กับ worker ที่มันเริ่มนับเป็นหนึ่งเดียว: คุณจะได้เซิร์ฟเวอร์ พร้อม PID ของ worker

**ไม่มีอะไรใช้ชื่อนั้น** คุณจะได้คำสั่งที่คุณอาจหมายถึง:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**สิ่งที่เริ่มมันจบการทำงานไปแล้ว** ห่วงโซ่จะแสดง `? (original parent exited)` และ witr จะหาสิ่งที่ยังเหลืออยู่ ได้แก่ เซสชันล็อกอิน เซอร์วิส และสิ่งที่ตัวแปรสภาพแวดล้อมของโปรเซสเองบอกว่ามันถูกเริ่มจากที่ไหน เช่น สคริปต์ npm, เอเจนต์ AI หรือ CI job

วิธีจับคู่ชื่อ และกฎอื่น ๆ ทั้งหมด อยู่ใน [witr โดยละเอียด](../docs/reference.md)

<a id="5-interactive-mode-tui"></a>

## แดชบอร์ด

รัน `witr` เฉย ๆ ก็เปิดแดชบอร์ดได้ เพิ่ม `-i` เพื่อเปิดไปที่เป้าหมายเลย: `witr -i nginx` หรือ `witr -i --port 5432`

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="แดชบอร์ด: แท็บสำหรับโปรเซส พอร์ต คอนเทนเนอร์ lock และสิ่งที่ล่มอยู่ รายการโปรเซสพร้อมการใช้ CPU และหน่วยความจำ และด้านข้างมีแหล่งที่มา บรรพบุรุษ และคำสั่งของโปรเซสที่เลือกอยู่">
</picture></p>

- **ห้าแท็บ:** โปรเซส, พอร์ต, คอนเทนเนอร์, file lock (ไม่มีบน Windows) และสิ่งที่ล่มอยู่ ทุกแท็บรีเฟรชเอง
- **Enter** เปิดรายงานฉบับเต็ม, **/** ค้นหา, **Tab** สลับระหว่างแผง และ **?** แสดงปุ่มทั้งหมดของหน้าจอที่คุณเปิดอยู่ ใช้เมาส์ได้ด้วย
- **a** ใช้หยุด พัก สั่งให้ทำงานต่อ หรือ renice โปรเซส หลังผ่านหน้ายืนยันที่ระบุชื่อโปรเซสนั้น witr จะไม่สั่งงานตัวเอง หรือเชลล์ที่ตัวมันรันอยู่

ปุ่มต่าง ๆ และการทำงานของแต่ละแท็บอยู่ใน [โหมดอินเทอร์แอกทีฟ](../docs/reference.md#interactive-mode)

<a id="3-using-witr-with-ai-coding-agents"></a>

## สำหรับเอเจนต์ AI

เอเจนต์เขียนโค้ดเจอพอร์ตที่ถูกใช้งานอยู่และ dev server ที่ค้างอยู่ตลอดทั้งวัน แล้วต้องปะติดปะต่อคำตอบเอาจาก `lsof`, `ps` และ `docker ps` ส่วน witr ตอบได้ในการเรียกครั้งเดียว เป็น JSON ที่มี [คำอธิบายครบทุกฟิลด์](#json) พร้อม exit code ที่บอกว่าเกิดอะไรขึ้น

ถ้ายังไม่มี witr แค่ [ประโยคเดียว](#with-an-ai-coding-agent) ก็ทำให้เอเจนต์ติดตั้ง witr และอ่านคู่มือของมันได้ ถ้ามีแล้ว ก็เลือกแบบที่เหมาะกับคุณ

<a id="official-agent-skill"></a>

### Skill

skill นี้สอนเอเจนต์ว่าคำสั่งไหนเหมาะกับสถานการณ์ อ่านคำตอบอย่างไร และให้ถามก่อนที่จะหยุดสิ่งใด:

- Claude Code: `/plugin marketplace add pranshuparmar/witr` แล้วตามด้วย `/plugin install witr@witr`
- เอเจนต์อื่น: คัดลอก [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) ไปไว้ในโฟลเดอร์ skills ของเอเจนต์
- ที่ไหนก็ได้: `witr skill` พิมพ์คู่มือสำหรับ witr รุ่นที่คุณมีอยู่ โดยไม่ต้องใช้เครือข่าย หากต้องการเก็บไว้: `witr skill > SKILL.md` หรือใน Windows PowerShell 5.1 ใช้ `cmd /c "witr skill > SKILL.md"`

### เซิร์ฟเวอร์ MCP

สำหรับแอปที่รองรับ [Model Context Protocol](https://modelcontextprotocol.io) คุณถามด้วยภาษาธรรมดาได้เลย: "มีอะไรอยู่บนพอร์ต 3000?", "ทำไม nginx บน web1 ถึงหยุดไป?" ใน Claude Code:

```bash
claude mcp add witr -- witr mcp
```

แอปอื่นส่วนใหญ่ให้ใส่ไว้ในการตั้งค่า รายการที่สองจะถามเครื่องอื่น ผ่านการล็อกอิน SSH ที่คุณใช้อยู่แล้ว (ต้องใช้คีย์ เพราะมันพิมพ์รหัสผ่านไม่ได้):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

เซิร์ฟเวอร์นี้มีเครื่องมือสามตัว คือ `explain`, `list` และ `down` ซึ่งอ่านอย่างเดียวทั้งหมด มันไม่เปิดพอร์ตใด ๆ ไม่แสดงตัวแปรสภาพแวดล้อมเลย และมีสิทธิ์เท่ากับผู้ใช้ที่รันแอป แต่แอปจะเห็นบรรทัดคำสั่ง ซึ่งบางครั้งมีรหัสผ่านหรือโทเค็นอยู่ [รายละเอียดเพิ่มเติม](../docs/reference.md#mcp-server)

### บันทึกสำหรับโปรเจกต์ของคุณ

<details>
<summary>สิ่งที่ควรใส่ไว้ใน <code>AGENTS.md</code> หรือ <code>CLAUDE.md</code> เพื่อให้เอเจนต์นึกถึง witr</summary>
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

[llms.txt](../llms.txt) แสดงรายการเอกสารของ witr ในรูปแบบ Markdown ธรรมดา

<a id="4-using-witr-in-github-actions"></a>

## ใน GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) ติดตั้ง witr บน runner ที่เป็น Linux, macOS และ Windows เมื่อเทสต์ล้มเหลวเพราะมีบางอย่างครองพอร์ตของมันอยู่แล้ว log ก็จะบอกว่าสิ่งนั้นคืออะไร:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` ช่วยไม่ให้ [exit code](#exit-code) ของ witr เองทำให้ step ล้มเหลว ส่วน setup-witr มี [ตัวอย่างการใช้งานเพิ่มเติม](https://github.com/pranshuparmar/setup-witr#recipes) เช่น การแสดงรายการสิ่งที่ job ปล่อยทิ้งไว้ให้ทำงานอยู่บน self-hosted runner

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## ข้อมูลอ้างอิง

### ตัวเลือก

```text
witr <name>                  ตัวที่ตรงที่สุด; ถ้าใช้ -x, --exact จะเอาเฉพาะที่ตรงทั้งชื่อ
  -o, --port <number>        ใครใช้พอร์ตนี้
  -p, --pid <number>         โปรเซสนี้
  -f, --file <path>          ใครถือไฟล์นี้อยู่
  -c, --container <name>     คอนเทนเนอร์นี้
      --short, --tree, --verbose, --warnings, --env, --json     คุณจะได้มากน้อยแค่ไหน
  -i, --interactive          เปิดแดชบอร์ด

witr all                     ทุกโปรเซส หรือเฉพาะที่ผ่านตัวกรองทุกตัวที่คุณระบุ:
                             ชื่อ, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              จัดกลุ่มตามสิ่งที่เริ่มมัน; ถ้าใช้ --tree จะเป็นต้นไม้เดียว
      --short, --tree, --verbose, --env, --json     คุณจะได้มากน้อยแค่ไหน

witr down                    สิ่งที่จบลงไม่ดีและยังล่มอยู่
witr down <name>             ทุกอย่างในชื่อนั้นที่ไม่ได้ทำงานอยู่
      --since 1d             เฉพาะสิ่งที่จบลงภายในช่วงเวลานั้น
      --short, --verbose, --json     คุณจะได้มากน้อยแค่ไหน

witr skill, witr mcp         สำหรับเอเจนต์ AI
witr completion <shell>      สำหรับ bash, zsh, fish และ powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- ระบุเป้าหมายซ้ำและผสมกันได้ ทุกแบบยกเว้น `--file` รับเป็นรายการได้ด้วย: `--port 80,443`
- สีมีไว้สำหรับเทอร์มินัลเท่านั้น `--no-color` หรือ `NO_COLOR` จะปิดสี ส่วน `--force-color` จะคงสีไว้เมื่อส่งผ่าน pipe สำหรับ `less -R` หรือ [fzf](../docs/reference.md#fzf-and-skim)
- โปรเซสที่มีชื่อตรงกับคำสั่งของ witr เอง (`all`, `down`, `skill`, `mcp`, `completion`, `help`) ต้องมี `--` นำหน้า: `witr -- down`

ตัวเลือกทั้งหมดอยู่ใน [เอกสารอ้างอิง CLI](../docs/cli/witr.md) และใน `man witr`

<a id="81-exit-codes"></a>

### Exit code

| รหัส | ความหมาย |
|:----:|---------|
| 0 | พบ และไม่มีอะไรดูผิดปกติ |
| 1 | พบ และมีคำเตือน |
| 2 | ไม่พบ หรือไม่ได้ทำงานอยู่ แม้ witr จะบอกได้ว่ามันจบลงอย่างไร หากสิ่งนั้นอาจเพียงแค่ถูกซ่อนจากคุณ ข้อความจะแจ้งไว้ |
| 3 | มีอยู่หรืออาจมีอยู่ แต่ระบบหรือรันไทม์ของคอนเทนเนอร์ไม่ยอมให้คุณเห็น เช่น พอร์ตที่โปรเซสของผู้ใช้อื่นครองอยู่: ลองใหม่ด้วย `sudo` |
| 4 | อินพุตไม่ถูกต้อง หรือมีหลายโปรแกรมที่ตรงในระดับเดียวกัน |
| 5 | มีบางอย่างล้มเหลว หรือรันไทม์ของคอนเทนเนอร์ ดิสก์เครือข่าย หรือ `lsof` ของ macOS ไม่ตอบกลับภายในเวลาที่กำหนด |
| 6 | พบ แต่ไม่สามารถติดตามได้ว่าอะไรเป็นตัวเริ่มมัน |

เมื่อมีหลายเป้าหมาย จะใช้ผลลัพธ์ที่รุนแรงที่สุด โดย 6 อยู่สูงกว่า 1 แต่ต่ำกว่าค่าอื่นที่เหลือ `witr all` ออกด้วย 0 ทุกครั้งที่ทำงานได้ เว้นแต่เป้าหมายที่ระบุไม่ตรงกับสิ่งใดเลย (2 หรือ 3 เมื่อเป้าหมายอาจถูกซ่อนอยู่) ส่วน `witr down` ออกด้วย 1 เมื่อมีสิ่งใดจบลงไม่ดีและยังล่มอยู่, 0 เมื่อไม่มี และ 2 เมื่อชื่อที่ระบุไม่ใช่ชื่อของสิ่งใดเลย

<a id="82-standard-output-sections"></a>

### คำเตือนและหมายเหตุ

**คำเตือน** คือสัญญาณว่ามีบางอย่างผิดปกติ ซึ่งทำให้ exit code เป็น 1 หรือเป็น 6 เมื่อไม่สามารถติดตามได้ว่าอะไรเป็นตัวเริ่มโปรเซส:

- โปรเซสที่เป็น zombie หรือถูกหยุดไว้ (stopped)
- รีสตาร์ตอัตโนมัติมากกว่า 5 ครั้ง
- ไม่มีตัวจัดการเซอร์วิสหรือ supervisor อยู่เบื้องหลัง
- โปรเซสที่เริ่มมันจบการทำงานไปแล้ว
- โปรแกรมที่ถูกลบไปหลังจากเริ่มทำงาน หรือที่รันจากโฟลเดอร์ชั่วคราว
- มีการตั้งค่า `LD_PRELOAD` หรือ `DYLD_*` ซึ่งใช้แทรกไลบรารีเข้ามาได้

**หมายเหตุ** คือสิ่งที่ควรรู้แต่เป็นเรื่องปกติ: ทำงานในฐานะ root, กำลัง listen บนทุกอินเทอร์เฟซ, คอนเทนเนอร์ที่ไม่มี healthcheck, ทำงานมานานกว่า 90 วัน และ [อื่น ๆ อีกเล็กน้อย](../docs/reference.md#warnings-and-notes)

[การอ่านรายงาน](../docs/reference.md#reading-the-report) อธิบายทีละบรรทัดจนครบ

<a id="83-json-output"></a>

### JSON

`--json` ใช้ได้กับทุกมุมมอง นี่คือ `witr --port 5000 --json` โดยแสดงเฉพาะฟิลด์ที่ตอบคำถามส่วนใหญ่ได้:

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

`Source` คือสิ่งที่จัดการโปรเซส ส่วน `Ancestry` คือห่วงโซ่ที่เริ่มมัน ตั้งแต่โปรเซสแรกจนถึงโปรเซสนี้

การค้นหาที่ไม่ได้คำตอบเดียวที่ชัดเจนก็เป็น JSON เช่นกัน: `{Target, Error}` โดยมี `Matches` เมื่อมีหลายรายการให้เลือก, `Suggestions` สำหรับสิ่งที่คุณอาจหมายถึง และ `NotRunning` สำหรับบอกว่ามันจบลงอย่างไร แต่ละรายการในส่วนสุดท้ายนี้มี `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` หรือ `ended`), `Chain` ที่บอกลำดับเหตุการณ์ที่นำไปสู่จุดนั้น และ `LastOutput` ของมัน ดู [โครงสร้าง JSON ทุกแบบ](../docs/reference.md#json-shapes) พร้อมฟิลด์ของแต่ละแบบได้

ผลลัพธ์นี้ถือเป็นสัญญา (contract):

- **ชื่อ ชนิดข้อมูล และความหมายของฟิลด์จะไม่เปลี่ยน** รุ่นใหม่จะเพิ่มฟิลด์เท่านั้น ดังนั้นให้ข้ามฟิลด์ที่คุณไม่รู้จัก หากมีการเปลี่ยนแปลงอื่นใด จะระบุไว้อย่างชัดเจนใน release notes
- **ถ้อยคำอาจเปลี่ยนได้** ให้ตรวจสอบจากฟิลด์และ exit code ไม่ใช่จากข้อความของข้อผิดพลาด หมายเหตุ คำเตือน หรือคำอธิบาย
- **ทุกเอกสารระบุ schema ของตัวเอง** `$schema` ซึ่งเป็นฟิลด์แรก คือที่อยู่ของ [JSON Schema](https://json-schema.org) ที่บอกความหมายของแต่ละฟิลด์
- **ไม่ปรากฏไม่ได้แปลว่าศูนย์** ตัวเลขที่ witr อ่านไม่ได้จะไม่ปรากฏ ส่วน 0 หมายถึง 0 จริง ๆ โดยมี [ข้อยกเว้น](../docs/reference.md#json-shapes) หนึ่งข้อ รายการที่ว่างจะเป็น `[]` หรือไม่ปรากฏ แต่จะไม่เป็น `null`

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## แพลตฟอร์ม

**Linux** บน x86_64, arm64, loong64, x86 แบบ 32 บิต และ ARM แบบ 32 บิต (ARMv6 ขึ้นไป) ส่วน **macOS, Windows และ FreeBSD** บน x86_64 และ arm64

การค้นหาทุกแบบใช้ได้บนทั้งสี่ระบบ เช่นเดียวกับห่วงโซ่, ตัวจัดการเซอร์วิสและโปรเซส, คอนเทนเนอร์, การล็อกอินผ่าน SSH, ซ็อกเก็ต, Git, คำเตือน, JSON และแดชบอร์ด ส่วนที่เหลือขึ้นอยู่กับสิ่งที่ระบบมีให้:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| ทำไมบางอย่างถึงไม่ได้ทำงานอยู่, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: ไม่มีเอาต์พุตสุดท้าย; FreeBSD: เซอร์วิสที่จบการทำงานเอง หรือที่ root หยุดโดยไม่ใช้ `sudo` จะไม่ทิ้งบันทึกไว้ |
| การทำงานครั้งก่อนจบลงอย่างไร | ✅ | ✅ | ✅ | ◐ | FreeBSD: เฉพาะคอนเทนเนอร์ |
| Cron job | ✅ | ✅ | – | ✅ | Windows: งานของ Task Scheduler จะไม่ถูกระบุว่าเป็นงานตามกำหนดเวลา |
| กำหนดเวลา | ✅ | ✅ | – | – | systemd timer, ช่วงเวลาและปฏิทินของ launchd |
| การตั้งค่าการรีสตาร์ต | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, recovery action; สำหรับคอนเทนเนอร์มีบนทุกระบบ |
| จำนวนครั้งที่รีสตาร์ต | ✅ | ◐ | ◐ | ◐ | Linux: เซอร์วิสและคอนเทนเนอร์; ระบบอื่น: คอนเทนเนอร์ |
| ตำแหน่ง log | ✅ | ✅ | ◐ | ✅ | Windows: Event Viewer แต่ไม่รวมไฟล์ที่โปรเซสเขียนลงไป |
| ตัวแปรสภาพแวดล้อม | ✅ | ◐ | ◐ | ✅ | macOS และ Windows เก็บตัวแปรของโปรแกรมที่ได้รับการป้องกันเป็นความลับ |
| File lock | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 ขึ้นไป |
| ไฟล์ที่เปิดอยู่ (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: จำนวนและสิบรายการแรก; ระบบอื่น: จำนวน |
| เริ่มมาจากการล็อกอินของใคร เช่น เมื่อใช้ `sudo` | ✅ | – | – | ✅ | |
| การล็อกอินผ่าน SSH ใช้คีย์ไหน | ✅ | ◐ | – | ✅ | เมื่อใช้ `sudo`; บน macOS ต้องใช้ `--verbose` ด้วย |
| เซสชัน tmux หรือ screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capability ระดับสูง | ✅ | – | – | – | |
| การพัก, renice และการส่งสัญญาณ | ✅ | ✅ | ◐ | ✅ | Windows: ไม่มี hang up หรือ interrupt และ Terminate ทำงานเหมือนกับ Kill |

✅ ได้ &nbsp; ◐ ได้บางส่วน &nbsp; – ไม่ได้

คอนเทนเนอร์: Docker, Podman, nerdctl และ Kubernetes บนทุกระบบ; Colima บน Linux และ macOS; Incus, LXC และ LXD บน Linux; jail บน FreeBSD; `container` ของ Apple บน macOS

<a id="92-permissions-note"></a>

### สิทธิ์การเข้าถึง

witr ใช้งานได้โดยไม่ต้องเป็น root แต่ระบบอาจซ่อนโปรเซสของผู้ใช้อื่นไว้ เมื่อเรื่องนี้มีผลต่อคำตอบ witr จะแจ้งให้ทราบ และ `sudo` (หรือเทอร์มินัลที่เปิดในฐานะ Administrator) มักแสดงส่วนที่เหลือได้

- **`sudo: witr: command not found`:** sudo ไม่ได้ค้นหาในโฟลเดอร์ที่ witr อยู่ ให้ใช้ `sudo "$(command -v witr)"` แทน
- **ภายในคอนเทนเนอร์** แม้แต่ root ก็อาจมองไม่เห็นโปรเซสของผู้ใช้อื่น ให้เริ่มคอนเทนเนอร์ด้วย `--cap-add SYS_PTRACE`
- **หากต้องการรู้ว่าทำไมบางอย่างถึงไม่ได้ทำงานอยู่บน Linux** การอ่าน journal ของระบบต้องใช้ `sudo` หรือเป็นสมาชิกของกลุ่ม `adm` หรือ `systemd-journal`

ดูสิ่งที่แต่ละระบบซ่อนไว้ได้ที่ [สิ่งที่ witr มองเห็นได้](../docs/reference.md#what-witr-can-see)

---

<div align="center">

**ตอนนี้คุณรู้แล้วว่าทำไมสิ่งนี้ถึงทำงานอยู่ และทำไมสิ่งนั้นถึงไม่ทำงาน**

witr ตอบผิด หรือตอบไม่ได้ใช่ไหม? [เปิด issue](https://github.com/pranshuparmar/witr/issues/new/choose) ได้เลย<br>
ยินดีรับคำถามและไอเดียใน [Discussions](https://github.com/pranshuparmar/witr/discussions) และรับโค้ดผ่าน [pull request](../CONTRIBUTING.md)

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [ความปลอดภัย](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [เพลย์กราวด์](https://pranshuparmar.github.io/witr/?lang=th) &nbsp;·&nbsp; [เครื่อง Linux จริง](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
