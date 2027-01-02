<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · **Bahasa Indonesia** · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Ini adalah terjemahan dari [README bahasa Inggris](../README.md), yang menjadi acuan dan mungkin lebih baru.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Mengapa ini berjalan? Dan mengapa yang itu tidak?

Tanyakan tentang sebuah port, proses, container, atau file.<br>
witr memberi tahu apa yang memulainya, apa yang mengelolanya, dan di mana log-nya.<br>
[`witr all`](#seluruh-mesin-sekaligus) melakukan hal yang sama untuk semua yang berjalan, sekaligus.<br>
Dan jika sesuatu *tidak* berjalan, [`witr down`](#jika-tidak-berjalan) menjelaskan bagaimana ia berakhir dan apa yang menghalanginya.

[![Rilis terbaru](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Platform](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#platform)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr di Trendshift" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Repositori Go Bulanan di Trendshift" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN Bulanan di Hacker News, Desember 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Mengapa ini berjalan? Lacak proses, port, container, atau file. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Instalasi](#instalasi) &nbsp;·&nbsp; [Pertanyaan yang dijawab](#ajukan-pertanyaan) &nbsp;·&nbsp; [Dasbor](#dasbor) &nbsp;·&nbsp; [Agen AI](#untuk-agen-ai) &nbsp;·&nbsp; [GitHub Actions](#di-github-actions) &nbsp;·&nbsp; [Referensi](#referensi)

<a href="https://pranshuparmar.github.io/witr/?lang=id"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000 melaporkan proses node (pid 14233), yang dimulai 2 hari lalu oleh rantai systemd, PM2, node. Sumbernya adalah pm2, yang dijalankan systemd sebagai pm2-pranshu.service. Laporan ini juga menyebutkan log, folder kerja, repositori Git, dan koneksinya.">
</picture></a>

**Coba di browser Anda:** [tutorial terpandu](https://pranshuparmar.github.io/witr/?lang=id) atau [mesin Linux sungguhan](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Satu pertanyaan, bukan lima

Port 5000 sudah terpakai, dan Anda ingin tahu oleh apa. Biasanya jalannya seperti ini:

```bash
sudo lsof -i :5000         # node, PID 14233. Node yang mana?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Siapa yang memulainya?
docker ps                  # bukan container
systemctl status node      # juga bukan layanan dengan nama itu
sudo kill 14233            # dan sesaat kemudian ia muncul lagi, dengan PID baru
```

`witr --port 5000` menjawab semuanya sekaligus, seperti pada gambar di atas: PM2 yang memulainya, dan systemd menjalankan PM2 sebagai `pm2-pranshu.service`. Jadi, yang menghentikannya adalah `pm2 stop`, bukan `kill`. Perintahnya sama di Linux, macOS, Windows, dan FreeBSD.

<details>
<summary>Laporan pada gambar, dalam bentuk teks</summary>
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

witr mengenal systemd, launchd, layanan Windows, dan rc.d; Docker, Podman, Kubernetes, dan container lainnya; cron; manajer proses seperti PM2 dan supervisord; login SSH, tmux, dan shell biasa.

- **Hanya membaca.** Tidak ada yang dihentikan atau diubah kecuali Anda memintanya di [dasbor](#dasbor).
- **Tidak mengirim apa pun ke mana pun.** Tanpa telemetri, dan tanpa riwayat yang disimpan sendiri: setiap jawaban berasal dari apa yang sudah diketahui sistem.
- **Hanya satu file.** Biner statis tanpa dependensi, yang dapat digunakan tanpa root.
- **Tidak mengarang.** Jika ada mata rantai yang hilang, witr mengatakannya.

Penasaran bagaimana witr tercipta? [Baca kisahnya](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Instalasi

**Linux, macOS, dan FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

Di FreeBSD, jalankan dulu `pkg install bash curl`. Atau instal witr langsung dengan `pkg install witr`.

**Windows**, di PowerShell

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, di macOS dan Linux

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian dan Ubuntu**, dari repositori apt milik witr sendiri

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>Selengkapnya tentang repositori apt</b>: di dalam Dockerfile, versi yang didukung, pembaruan</summary>
<br>

Di dalam Dockerfile, jalankan perintah-perintah di atas tanpa `sudo`, setelah `apt-get install -y curl ca-certificates`, dan akhiri dengan `apt-get install -y witr`.

Repositori ini melayani Debian 11, Ubuntu 20.04, dan versi yang lebih baru, serta turunannya, di semua prosesor yang didukung witr. `sudo apt upgrade` menjaga witr tetap terbaru.

Debian testing dan Ubuntu 26.04 juga punya paket witr sendiri (`sudo apt install witr`), biasanya dalam versi yang lebih lama.
</details>

<details>
<summary><b>Semua manajer paket</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise, dan lainnya</summary>
<br>

| | Perintah | Versi |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · semua Linux | [unduh file-nya](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · semua sistem | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [overlay gentoo-zh](https://github.com/gentoo-zh/overlay) | [tiga perintah](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, lalu `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Sebagian besar dikelola oleh sukarelawan, jadi ada yang tertinggal satu atau dua rilis. [Repology](https://repology.org/project/witr/versions) menampilkan versi witr di berbagai distribusi.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Jalankan tanpa menginstal</b>: dengan Nix, Pixi, atau pkgx, atau sebagai satu file yang diunduh</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Tanpa ketiganya, [unduh programnya langsung](../docs/install.md#without-installing), yang hanya berupa satu file, lalu jalankan dari tempatnya. Hapus file itu setelah selesai: witr tidak meninggalkan apa pun selain itu.
</details>

<a id="with-an-ai-coding-agent"></a>

**Dengan agen coding AI** (Claude Code, Codex, Cursor, dan lainnya): tempelkan kalimat ini, dan agen akan menginstal witr serta mempelajari cara memakainya.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Langkah-langkah manual, pemeriksaan tanda tangan unduhan, pelengkapan otomatis shell, dan cara menghapus witr ada di [Menginstal witr](../docs/install.md).

<a id="6-example-outputs"></a>

## Ajukan pertanyaan

| Yang ingin Anda tahu | Yang Anda ketik |
|------------|----------|
| Apa yang memakai port 8080? | `witr --port 8080` |
| Mengapa nginx berjalan? | `witr nginx` |
| Proses 14233 itu apa? | `witr --pid 14233` |
| Proses mana yang memegang file, log, atau kunci ini? | `witr --file /var/lib/dpkg/lock` |
| Container apa ini, dan di mana file Compose-nya? | `witr --container api` |
| Mengapa layanan saya berhenti? | `witr certbot` |
| Satu `certbot` berjalan, tetapi bagaimana dengan yang gagal? | `witr down certbot` |
| Apa saja yang gagal selama saya tidak ada? | `witr down` |
| Apa saja yang listening di mesin ini? | `witr all --listening --summary --tree` |
| Apa saja yang dimulai orang lewat SSH? | `witr all --source ssh` |
| Apa saja yang dimulai oleh `deploy` dalam satu jam terakhir? | `witr all --since 1h --user deploy` |
| Proses mana yang asalnya tidak dapat dilacak? | `witr all --source unknown` |
| Bisakah saya sekadar melihat-lihat? | `witr` |

Ajukan beberapa pertanyaan sekaligus dengan mencampurnya: `witr nginx --port 5432 --pid 8123`. Lalu pilih seberapa banyak yang ingin Anda baca:

| Tambahkan | Yang Anda dapat |
|-----|---------|
| `--short` | Hanya rantainya, dalam satu baris: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | Rantainya dalam bentuk pohon, beserta proses-proses yang dimulai oleh target |
| `--verbose` | Laporannya, ditambah CPU, memori, I/O, thread, file yang terbuka, kunci, dan proses anak |
| `--warnings` | Hanya peringatan dan catatannya |
| `--env` | Variabel lingkungannya, yang mungkin berisi kata sandi atau token |
| `--json` | Laporan dalam bentuk JSON, untuk [skrip](#json) dan agen AI. Memori dan I/O disertakan dengan `--verbose` |

<a id="610-what-isnt-running-witr-down"></a>

### Jika tidak berjalan

Kadang-kadang jawaban atas "mengapa ini berjalan?" adalah bahwa ia tidak berjalan. witr lalu mencari tahu bagaimana ia berakhir:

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

Di bawahnya ditampilkan output terakhir dari program itu sendiri. [Exit code](#exit-code)-nya adalah 2, seperti untuk apa pun yang tidak berjalan.

Jika ada yang lain dengan nama itu yang sedang berjalan, Anda mendapat laporan tentang yang berjalan itu, ditambah satu baris tentang yang gagal. `witr down certbot` hanya melihat yang tidak berjalan, dan menjelaskan hingga sepuluh kecocokan secara lengkap, atau semuanya dengan `--verbose`.

`witr down` tanpa nama menampilkan semua yang gagal, crash, atau dihentikan paksa sejak sistem dinyalakan dan belum kembali berjalan:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr tidak menyimpan riwayat untuk ini. witr membaca apa yang sudah dimiliki sistem: manajer layanan, log-nya, pesan kernel, laporan crash, dan runtime container. Jika tidak satu pun dari semua itu tahu, [witr juga tidak tahu](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Seluruh mesin sekaligus

`witr all` menjelaskan semua proses, atau yang cocok dengan sebuah nama atau filter. Berikut semua yang listening di sebuah server web kecil, dan apa yang memulainya:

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

Ada dua hal yang patut diperhatikan di sini: API Docker listening di semua interface jaringan (`:2375`), dan sesi SSH seseorang masih menyajikan sebuah folder di port 8000. Untuk itulah tampilan ini dibuat. Dalam bentuk JSON, `witr all --listening --summary --json` berisi hal yang sama, dengan `Ports` dari setiap sumber. Untuk menyimpan snapshot dan membandingkannya nanti, simpan hasil `witr all --json`.

### Jika witr tidak yakin

**Beberapa program memiliki nama itu.** witr menunjukkan apa yang memulai masing-masing, dan Anda tinggal memilih:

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

Sebuah server dan worker yang dimulainya dihitung sebagai satu: Anda mendapat servernya, beserta PID para worker.

**Tidak ada yang memiliki nama itu.** Anda mendapat perintah yang mungkin Anda maksud:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Yang memulainya sudah keluar.** Rantainya menampilkan `? (original parent exited)`, dan witr mencari apa yang masih tersisa: sesi login, layanan, dan petunjuk dalam variabel lingkungan proses itu sendiri tentang tempat ia dimulai, misalnya skrip npm, agen AI, atau job CI.

Cara nama dicocokkan, dan semua aturan lainnya, ada di [witr secara rinci](../docs/reference.md).

<a id="5-interactive-mode-tui"></a>

## Dasbor

Cukup jalankan `witr` untuk membukanya. Tambahkan `-i` untuk langsung membukanya pada sesuatu: `witr -i nginx`, atau `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Dasbor: tab untuk proses, port, container, kunci, dan yang mati, sebuah daftar proses dengan pemakaian CPU dan memorinya, dan di sampingnya sumber, silsilah, dan perintah dari proses yang dipilih.">
</picture></p>

- **Lima tab:** proses, port, container, kunci file (tidak ada di Windows), dan yang mati. Semuanya diperbarui sendiri.
- **Enter** membuka laporan lengkap. **/** mencari, **Tab** berpindah antarpanel, dan **?** menampilkan semua tombol di layar yang sedang Anda buka. Mouse juga dapat digunakan.
- **a** menghentikan, menjeda, melanjutkan, atau me-renice sebuah proses, setelah konfirmasi yang menyebutkan nama proses itu. witr tidak akan bertindak terhadap dirinya sendiri atau shell tempat ia berjalan.

Tombol-tombolnya, dan cara kerja setiap tab, ada di [Mode interaktif](../docs/reference.md#interactive-mode).

<a id="3-using-witr-with-ai-coding-agents"></a>

## Untuk agen AI

Sepanjang hari, agen coding berhadapan dengan port yang sedang dipakai dan dev server yang tertinggal, lalu merangkai jawabannya dari `lsof`, `ps`, dan `docker ps`. witr menjawab dalam satu panggilan, sebagai JSON yang [dijelaskan field demi field](#json), dengan exit code yang memberi tahu apa yang terjadi.

Jika witr belum terpasang, [satu kalimat](#with-an-ai-coding-agent) cukup untuk membuat agen menginstalnya dan membaca panduannya. Jika sudah, pilih yang sesuai.

<a id="official-agent-skill"></a>

### Skill

Skill ini mengajari agen perintah mana yang sesuai, cara membaca jawabannya, dan agar bertanya dulu sebelum menghentikan apa pun:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, lalu `/plugin install witr@witr`
- Agen lain: salin [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) ke folder skill milik agen
- Di mana saja: `witr skill` mencetak panduan untuk witr yang Anda miliki, tanpa jaringan. Untuk menyimpannya: `witr skill > SKILL.md`, atau di Windows PowerShell 5.1 `cmd /c "witr skill > SKILL.md"`

### Server MCP

Untuk aplikasi yang mendukung [Model Context Protocol](https://modelcontextprotocol.io). Anda bertanya dengan bahasa sehari-hari: "apa yang ada di port 3000?", "mengapa nginx berhenti di web1?" Di Claude Code:

```bash
claude mcp add witr -- witr mcp
```

Di sebagian besar aplikasi lain, tambahkan ini ke pengaturannya. Entri kedua bertanya ke mesin lain, melalui login SSH yang sudah Anda gunakan (dengan kunci SSH, karena ia tidak dapat mengetikkan kata sandi):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Server ini menawarkan tiga tool, `explain`, `list`, dan `down`, dan ketiganya hanya membaca. Server ini tidak membuka port, tidak pernah menampilkan variabel lingkungan, dan memiliki hak akses user yang menjalankan aplikasinya. Namun, aplikasi itu melihat baris perintah, yang kadang-kadang berisi kata sandi atau token. [Selengkapnya](../docs/reference.md#mcp-server).

### Catatan untuk proyek Anda

<details>
<summary>Yang perlu ditulis di <code>AGENTS.md</code> atau <code>CLAUDE.md</code>, agar agen ingat pada witr</summary>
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

[llms.txt](../llms.txt) mencantumkan dokumentasi witr sebagai Markdown biasa.

<a id="4-using-witr-in-github-actions"></a>

## Di GitHub Actions

[setup-witr](https://github.com/marketplace/actions/setup-witr) menginstal witr di runner Linux, macOS, dan Windows. Jika sebuah pengujian gagal karena port-nya sudah dipegang sesuatu, log akan menyebutkan oleh apa:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` mencegah [exit code](#exit-code) witr sendiri menggagalkan step tersebut. setup-witr memiliki [resep lainnya](https://github.com/pranshuparmar/setup-witr#recipes), misalnya menampilkan apa yang dibiarkan berjalan oleh sebuah job di self-hosted runner.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Referensi

### Opsi

```text
witr <name>                  yang paling cocok; dengan -x, --exact hanya nama utuh
  -o, --port <number>        siapa yang memakai port ini
  -p, --pid <number>         proses ini
  -f, --file <path>          siapa yang memegang file ini
  -c, --container <name>     container ini
      --short, --tree, --verbose, --warnings, --env, --json     seberapa banyak yang Anda dapat
  -i, --interactive          buka dasbor

witr all                     semua proses, atau yang lolos semua filter yang Anda berikan:
                             nama, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              dikelompokkan menurut yang memulainya; dengan --tree, sebagai satu pohon
      --short, --tree, --verbose, --env, --json     seberapa banyak yang Anda dapat

witr down                    yang berakhir buruk dan masih mati
witr down <name>             semua dengan nama itu yang tidak berjalan
      --since 1d             hanya yang berakhir dalam rentang waktu itu
      --short, --verbose, --json     seberapa banyak yang Anda dapat

witr skill, witr mcp         untuk agen AI
witr completion <shell>      untuk bash, zsh, fish, dan powershell
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Target dapat diulang dan dicampur. Semua kecuali `--file` juga menerima daftar: `--port 80,443`.
- Warna hanya untuk terminal. `--no-color` atau `NO_COLOR` mematikannya, dan `--force-color` mempertahankannya di dalam pipe, untuk `less -R` atau [fzf](../docs/reference.md#fzf-and-skim).
- Proses yang namanya sama dengan salah satu perintah witr (`all`, `down`, `skill`, `mcp`, `completion`, `help`) memerlukan `--` di depannya: `witr -- down`.

Semua opsi ada di [referensi CLI](../docs/cli/witr.md) dan di `man witr`.

<a id="81-exit-codes"></a>

### Exit code

| Kode | Arti |
|:----:|---------|
| 0 | Ditemukan, dan tidak ada yang tampak bermasalah |
| 1 | Ditemukan, dengan peringatan |
| 2 | Tidak ditemukan, atau tidak berjalan, meskipun witr dapat mengatakan bagaimana ia berakhir. Jika mungkin hanya tersembunyi dari Anda, pesannya menyebutkan hal itu |
| 3 | Ada, atau mungkin ada, tetapi sistem atau runtime container tidak mengizinkan Anda melihatnya, misalnya port yang dipegang proses milik user lain: coba lagi dengan `sudo` |
| 4 | Input tidak valid, atau beberapa program sama-sama cocok |
| 5 | Ada yang gagal, atau runtime container, disk jaringan, atau `lsof` milik macOS tidak menjawab tepat waktu |
| 6 | Ditemukan, tetapi apa yang memulainya tidak dapat dilacak |

Dengan beberapa target, yang paling parah yang menentukan; 6 berada di atas 1 dan di bawah yang lainnya. `witr all` keluar dengan 0 setiap kali ia berhasil berjalan, kecuali jika target yang diberikan tidak cocok dengan apa pun (2, atau 3 jika mungkin tersembunyi). `witr down` keluar dengan 1 jika ada yang berakhir buruk dan masih mati, 0 jika tidak ada, dan 2 jika diberi nama yang tidak dimiliki apa pun.

<a id="82-standard-output-sections"></a>

### Peringatan dan catatan

**Peringatan** adalah tanda bahwa ada yang tidak beres. Exit code menjadi 1, atau 6 jika apa yang memulai proses itu tidak dapat dilacak:

- proses berstatus zombie atau stopped
- lebih dari 5 kali restart otomatis
- tidak ada manajer layanan atau supervisor di baliknya
- proses yang memulainya sudah keluar
- program yang sudah dihapus sejak dimulai, atau yang berjalan dari folder sementara
- `LD_PRELOAD` atau `DYLD_*` diatur, yang dapat menyuntikkan library

**Catatan** perlu diketahui tetapi normal: berjalan sebagai root, listening di semua interface, container tanpa healthcheck, sudah berjalan lebih dari 90 hari, dan [beberapa lainnya](../docs/reference.md#warnings-and-notes).

[Membaca laporan](../docs/reference.md#reading-the-report) membahas setiap barisnya.

<a id="83-json-output"></a>

### JSON

`--json` dapat digunakan dengan semua tampilan. Ini `witr --port 5000 --json`, hanya dengan field yang menjawab sebagian besar pertanyaan:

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

`Source` adalah yang mengelola proses, dan `Ancestry` adalah rantai yang memulainya, dari proses pertama sampai proses ini.

Pencarian tanpa satu jawaban yang jelas juga berupa JSON: `{Target, Error}`, dengan `Matches` jika ada beberapa yang dapat dipilih, `Suggestions` untuk yang mungkin Anda maksud, dan `NotRunning` untuk bagaimana ia berakhir. Setiap entri di bagian terakhir itu memiliki `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting`, atau `ended`), `Chain` berisi rangkaian penyebabnya, dan `LastOutput`. [Semua bentuk JSON](../docs/reference.md#json-shapes) tercantum beserta field-nya.

Output-nya adalah sebuah kontrak:

- **Nama, tipe, dan arti field tidak berubah.** Rilis baru hanya menambahkan field, jadi abaikan field yang tidak Anda kenali. Perubahan lain apa pun akan disebutkan secara eksplisit di catatan rilis.
- **Susunan katanya dapat berubah.** Cocokkan berdasarkan field dan exit code, bukan berdasarkan teks error, catatan, peringatan, atau deskripsi.
- **Setiap dokumen menyebutkan skemanya.** `$schema`, field pertama, adalah alamat [JSON Schema](https://json-schema.org) yang menjelaskan arti setiap field.
- **Tidak ada bukan berarti nol.** Angka yang tidak dapat dibaca witr tidak disertakan; 0 benar-benar berarti 0, dengan satu [pengecualian](../docs/reference.md#json-shapes). Daftar yang kosong berupa `[]` atau tidak disertakan, tidak pernah `null`.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Platform

**Linux** di x86_64, arm64, loong64, x86 32-bit, dan ARM 32-bit (ARMv6 dan yang lebih baru). **macOS, Windows, dan FreeBSD** di x86_64 dan arm64.

Semua jenis pencarian berfungsi di keempatnya, begitu pula rantai, manajer layanan dan proses, container, login SSH, socket, Git, peringatan, JSON, dan dasbor. Sisanya bergantung pada apa yang disediakan sistem:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Mengapa sesuatu tidak berjalan, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: tanpa output terakhir. FreeBSD: layanan yang keluar sendiri, atau yang dihentikan root tanpa `sudo`, tidak meninggalkan jejak |
| Bagaimana proses sebelumnya berakhir | ✅ | ✅ | ✅ | ◐ | FreeBSD: hanya container |
| Cron job | ✅ | ✅ | – | ✅ | Windows: tugas dari Penjadwal Tugas tidak dikenali sebagai tugas terjadwal |
| Jadwal | ✅ | ✅ | – | – | timer systemd, interval dan kalender launchd |
| Pengaturan restart | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, recovery action. Untuk container, di semua sistem |
| Jumlah restart | ✅ | ◐ | ◐ | ◐ | Linux: layanan dan container. Yang lain: container |
| Lokasi log | ✅ | ✅ | ◐ | ✅ | Windows: Event Viewer, bukan file yang ditulis oleh proses |
| Variabel lingkungan | ✅ | ◐ | ◐ | ✅ | macOS dan Windows merahasiakan variabel milik program yang dilindungi |
| Kunci file | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 dan yang lebih baru |
| File yang terbuka (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: jumlahnya dan sepuluh yang pertama. Yang lain: jumlahnya |
| Login siapa yang memulainya, misalnya lewat `sudo` | ✅ | – | – | ✅ | |
| Kunci SSH mana yang dipakai sebuah login | ✅ | ◐ | – | ✅ | Dengan `sudo`; di macOS juga dengan `--verbose` |
| Sesi tmux atau screen | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, capability istimewa | ✅ | – | – | – | |
| Jeda, renice, dan sinyal | ✅ | ✅ | ◐ | ✅ | Windows: tanpa hang up atau interrupt, dan Terminate sama dengan Kill |

✅ ya &nbsp; ◐ sebagian &nbsp; – tidak

Container: Docker, Podman, nerdctl, dan Kubernetes di semua sistem; Colima di Linux dan macOS; Incus, LXC, dan LXD di Linux; jail di FreeBSD; `container` milik Apple di macOS.

<a id="92-permissions-note"></a>

### Izin akses

witr dapat digunakan tanpa root, tetapi sistem mungkin menyembunyikan proses milik user lain darinya. Jika hal itu memengaruhi jawabannya, witr memberi tahu, dan `sudo` (atau terminal yang dijalankan sebagai Administrator) biasanya menampilkan sisanya.

- **`sudo: witr: command not found`:** sudo tidak mencari di folder tempat witr berada. Gunakan `sudo "$(command -v witr)"` sebagai gantinya.
- **Di dalam container,** root pun mungkin tidak dapat melihat proses milik user lain. Jalankan container dengan `--cap-add SYS_PTRACE`.
- **Untuk mengetahui mengapa sesuatu tidak berjalan di Linux,** membaca jurnal sistem memerlukan `sudo`, atau keanggotaan di grup `adm` atau `systemd-journal`.

Apa yang disembunyikan setiap sistem dijelaskan di [Apa yang dapat dilihat witr](../docs/reference.md#what-witr-can-see).

---

<div align="center">

**Sekarang Anda tahu mengapa ini berjalan. Dan mengapa yang itu tidak.**

witr keliru, atau tidak bisa menjawab? [Buka issue](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Pertanyaan dan ide diterima dengan senang hati di [Discussions](https://github.com/pranshuparmar/witr/discussions), dan kode melalui [pull request](../CONTRIBUTING.md).

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Keamanan](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Playground](https://pranshuparmar.github.io/witr/?lang=id) &nbsp;·&nbsp; [Mesin Linux sungguhan](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
