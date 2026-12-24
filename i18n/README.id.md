<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · **Bahasa Indonesia** · [ไทย](README.th.md) · [עברית](README.he.md) · [Türkçe](README.tr.md) · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Ini adalah terjemahan dari [README bahasa Inggris](../README.md), yang menjadi acuan dan mungkin lebih baru.</sub>

# witr

### Mengapa ini berjalan?
Lacak proses, port, container, atau file apa pun hingga ke rantai yang sebenarnya memulainya.<br>
Satu perintah, JSON yang dapat dibaca mesin, atau [TUI interaktif](#5-mode-interaktif-tui).

[![Rilis Terbaru](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Platform](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-dukungan-platform) <br> [![Manajer Paket](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="pranshuparmar/witr di Trendshift" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="#1 Repositori Go Bulanan di Trendshift" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="#1 Show HN Bulanan di Hacker News, Desember 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Mengapa ini berjalan? Lacak proses, port, container, atau file. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-semua-proses-witr-all) untuk semua proses &nbsp;·&nbsp; 🤖 [**Agen AI**](#3-menggunakan-witr-dengan-agen-coding-ai) dengan JSON dan skill &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-menggunakan-witr-di-github-actions) dengan setup-witr

### 🎮 [**Coba witr di browser Anda →**](https://pranshuparmar.github.io/witr/?lang=id)
*Selidiki mesin Linux simulasi lewat tutorial terpandu atau sandbox bebas bereksplorasi, tanpa perlu instalasi.*<br>
*Atau jalankan witr yang asli di [**mesin Linux sungguhan di dalam tab browser Anda**](https://pranshuparmar.github.io/tabserver/?machine=witr).*

<a href="https://pranshuparmar.github.io/witr/?lang=id"><img width="1232" alt="TUI interaktif witr, witr all --listening --summary --tree yang menampilkan apa yang memulai setiap proses yang listening, witr --port 5000 --short yang melacak sebuah port hingga ke node melalui PM2, dan workflow GitHub Actions yang menggunakan setup-witr" src="https://github.com/user-attachments/assets/cd3beeca-6a89-4477-a6b7-9522b3160a25" /></a>

</div>

---

<div align="center">

[**Tujuan**](#1-tujuan) • [**Instalasi**](#2-instalasi) • [**Agen AI**](#3-menggunakan-witr-dengan-agen-coding-ai) • [**GitHub Actions**](#4-menggunakan-witr-di-github-actions) • [**TUI**](#5-mode-interaktif-tui)
<br>
[**Contoh**](#6-contoh-output) • [**Flag**](#7-flag--opsi) • [**Perilaku Output**](#8-perilaku-output) • [**Platform**](#9-dukungan-platform) • [**Sponsor**](#10-sponsor)

</div>

---

## 1. Tujuan

**witr** hadir untuk menjawab satu pertanyaan:

> **Mengapa ini berjalan?**

Ketika sesuatu berjalan di sebuah sistem, selalu ada penyebabnya. Penyebab itu sering kali tidak langsung, atau tersebar di supervisor, container, layanan, dan shell.

Tool yang sudah ada (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) menunjukkan _apa_ yang berjalan, dan membiarkan Anda mencari tahu sendiri _mengapa_ dengan menggabungkan output-nya.

**witr** membuat penyebab itu menjadi eksplisit. Port, layanan, container, dan file semuanya dipetakan kembali ke sebuah **PID**, lalu witr menjawab:

1. Apa yang berjalan?
2. Apa yang memulainya?
3. Apa yang mengelolanya?
4. Ia termasuk dalam konteks apa?
5. Apa lagi yang berjalan di sistem ini, dan mengapa?

Jawabannya tersedia sebagai satu laporan yang mudah dibaca manusia, sebagai JSON untuk skrip dan agen AI, atau dalam **dasbor TUI interaktif**.

```bash
witr node                 # mengapa proses node ini berjalan?
witr --port 8080          # apa yang memakai port 8080, dan mengapa?
witr --pid 1234 --tree    # silsilah dan proses anaknya dalam bentuk pohon
witr --container redis    # sebuah container, di Docker, Podman, Kubernetes, dan lainnya
witr all --summary --tree # semua proses di mesin ini, dan mengapa masing-masing berjalan
witr --port 8080 --json   # jawaban yang sama untuk skrip dan agen AI
witr                      # jelajahi semuanya di TUI interaktif
```

witr hanya membaca, dan tidak memiliki telemetri. witr menghentikan atau mengubah sebuah proses hanya jika Anda memerintahkannya di tampilan interaktif.

> 📖 Penasaran bagaimana witr tercipta? [Baca kisahnya](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Instalasi

witr didistribusikan sebagai satu biner statis untuk Linux, macOS, FreeBSD, dan Windows. Mulai 0.4.0, setiap file yang tercantum dalam `SHA256SUMS` sebuah rilis juga disertai [atestasi build](https://github.com/pranshuparmar/witr/attestations): catatan bertanda tangan bahwa workflow rilis witr sendiri yang membangunnya. [Instalasi Manual](#23-instalasi-dari-kode-sumber--manual) menunjukkan cara memeriksanya.

witr juga dikemas oleh banyak distribusi dan manajer paket (lihat statusnya di [Repology](https://repology.org/project/witr/versions)); paket komunitas mungkin tertinggal dari rilis GitHub.

> [!TIP]
> Jika Anda menggunakan manajer paket (Homebrew, Conda, Winget, dll.), sebaiknya instal melalui manajer paket tersebut agar pembaruan lebih mudah. Jika tidak, skrip instalasi adalah cara tercepat untuk memulai.

---

### 2.1 Instalasi Cepat

#### Unix (Linux, macOS & FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Detail Skrip</summary>

Skrip ini akan:
- Mendeteksi sistem operasi Anda (`linux`, `darwin`, atau `freebsd`)
- Mendeteksi arsitektur CPU Anda (`amd64` atau `arm64`; di Linux juga `loong64`, `386` untuk x86 32-bit, dan `armv6` untuk ARM 32-bit, termasuk ARMv7)
- Mengunduh biner dan man page dari rilis terbaru
- Memverifikasinya dengan `SHA256SUMS` milik rilis tersebut, dan berhenti jika tidak cocok
- Menginstalnya ke `/usr/local/bin/witr`
- Menginstal man page (`witr.1` dan satu per subcommand, misalnya `witr-all.1`) ke `/usr/local/share/man/man1/`

Di FreeBSD, skrip ini membutuhkan `bash` dan `curl`, yang tidak tersedia di sistem dasar: jalankan `pkg install bash curl` terlebih dahulu, atau instal witr dengan `pkg install witr` (lihat di bawah).

Untuk menginstal di lokasi lain, misalnya `~/.local` (tanpa perlu sudo), atur `INSTALL_PREFIX` pada `bash`:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Detail Skrip</summary>

Skrip ini akan:
- Mendeteksi arsitektur CPU Anda (`amd64` atau `arm64`)
- Mengunduh file zip rilis terbaru
- Memverifikasinya dengan `SHA256SUMS` milik rilis tersebut, dan berhenti jika tidak cocok
- Mengekstrak `witr.exe` ke `%LocalAppData%\witr\bin`
- Menambahkan folder tersebut ke `PATH` pengguna Anda

</details>

---

### 2.2 Manajer Paket

<details>
<summary><strong>APT (Debian, Ubuntu & Turunannya)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


Instal **witr** dari repositori apt miliknya sendiri, yang langsung memuat setiap rilis baru (Debian 11 dan Ubuntu 20.04 atau yang lebih baru, serta turunannya; amd64, arm64, loong64, i386, dan armhf):

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

Setelah itu, `sudo apt upgrade` akan menjaganya tetap terbaru. Repositori ini adalah bagian dari rilis GitHub witr dan hanya memuat versi terbaru. apt memeriksa setiap unduhan dengan daftar paket bertanda tangan milik rilis tersebut.

Debian dan Ubuntu juga mengemas **witr** sendiri (Ubuntu 26.04+, Debian testing dan sid), begitu pula turunannya seperti Kali Linux, Devuan, dan Raspbian. Sebuah rilis distribusi tetap memakai versi yang ada saat rilis itu keluar, jadi paket ini bisa tertinggal beberapa versi:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS & Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


Anda dapat menginstal **witr** menggunakan [Homebrew](https://brew.sh/) di macOS atau Linux:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


Anda dapat menginstal **witr** menggunakan [MacPorts](https://www.macports.org/) di macOS:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux & Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


Anda dapat menginstal **witr** menggunakan [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/), atau [pixi](https://pixi.prefix.dev/latest/) di macOS, Linux, dan Windows:

```bash
conda install -c conda-forge witr
# alternatif menggunakan mamba
mamba install -c conda-forge witr
# alternatif menggunakan pixi
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Di Arch Linux dan turunannya, instal dari [paket AUR](https://aur.archlinux.org/packages/witr-bin):

```bash
yay -S witr-bin
# alternatif menggunakan paru
paru -S witr-bin
# atau gunakan AUR helper pilihan Anda
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


Anda dapat menginstal **witr** melalui [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/):

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (Lintas Platform)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan [npm](https://www.npmjs.com/package/@pranshuparmar/witr):

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


Anda dapat menginstal **witr** di FreeBSD dari [port FreshPorts](https://www.freshports.org/sysutils/witr/):

```bash
pkg install witr
# atau
pkg install sysutils/witr
```

Atau build dari Ports:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


Anda dapat menginstal **witr** menggunakan [Chocolatey](https://community.chocolatey.org):

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


Anda dapat menginstal **witr** menggunakan [Scoop](https://scoop.sh):

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


Anda dapat menginstal **witr** dari [repositori AOSC OS](https://packages.aosc.io/packages/witr):

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


Anda dapat menginstal **witr** dari [repositori GNU Guix](https://packages.guix.gnu.org/packages/witr/):

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS & Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

Anda dapat menginstal **witr** dari [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr):

```bash
# Coba di shell sementara
nix-shell -p witr

# Atau instal ke profil Anda
nix profile install nixpkgs#witr
```

Di NixOS, tambahkan ke konfigurasi sistem Anda:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (overlay gentoo-zh)</strong></summary>
<br>


Di Gentoo, **witr** tersedia di overlay komunitas [gentoo-zh](https://github.com/microcai/gentoo-zh) ([paket](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)), di-build dari kode sumber:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Paket ini masih diberi keyword pengujian (testing); pada sistem stabil, terima terlebih dahulu:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan [uniget](https://uniget.dev/):

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux & Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan [aqua](https://aquaproj.github.io/):

```bash
# Tambahkan paket
aqua g -i pranshuparmar/witr

# Instal paket-paket yang tercantum di aqua.yaml
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan [brioche](https://brioche.dev/):

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux & Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan [mise](https://mise.jdx.dev/):

```bash
mise use -g witr
# pada mise yang lebih lama dari 2026.7.18
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS & Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

Anda dapat menginstal **witr** menggunakan `pkgm` dari [pkgx](https://pkgx.sh/):

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Paket Siap Pakai (deb, rpm, apk)</strong></summary>
<br>

**witr** menyediakan paket native untuk distribusi Linux utama: file `.deb`, `.rpm`, dan `.apk` untuk amd64, arm64, loong64, x86 32-bit (`386`), dan ARM 32-bit (`armv6`, yang juga berjalan di ARMv7) di [halaman rilis GitHub](https://github.com/pranshuparmar/witr/releases/latest). Nama file-nya memuat versi, jadi perintah berikut mencari yang terbaru di `SHA256SUMS` rilis tersebut dan memeriksa hasil unduhan dengannya:

```bash
FORMAT=deb   # deb, rpm, atau apk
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

Lalu instal paketnya:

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

Di ARM dan x86 32-bit:

- Sistem 32-bit dapat berjalan di atas kernel 64-bit, seperti Raspberry Pi OS 32-bit di model-model yang lebih baru. Dalam hal itu, `uname -m` menyebutkan arsitektur kernel-nya, jadi atur sendiri `ARCH="armv6"` atau `ARCH="386"`.
- Alpine hanya menerima paket yang dibuat untuk arsitektur yang persis sama, jadi edisi ARMv7-nya menolak paket `armv6`. Gunakan skrip instalasi di sana.
</details>

---

### 2.3 Instalasi dari Kode Sumber & Manual

<details>
<summary><strong>Go (lintas platform)</strong></summary>
<br>

Anda dapat menginstal versi terbaru langsung dari kode sumber:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Perintah ini memerlukan Go 1.26 atau yang lebih baru, dan menaruh `witr` di `$(go env GOBIN)`, atau di `$(go env GOPATH)/bin` jika GOBIN tidak diatur; direktori tersebut harus ada di `PATH` Anda.
</details>

<details>
<summary><strong>Instalasi Manual</strong></summary>
<br>

Jika Anda lebih suka instalasi manual, ikuti langkah-langkah sederhana berikut untuk platform Anda:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. Tentukan OS dan arsitektur
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"
case "$ARCH" in i[3-6]86) ARCH="386" ;; armv[6-8]l) ARCH="armv6" ;; esac

# 2. Unduh biner (dengan nama yang tercantum di SHA256SUMS) beserta SHA256SUMS
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Verifikasi checksum (opsional; berhenti di sini jika hasilnya bukan OK)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# Dengan GitHub CLI, periksa juga bahwa workflow rilis witr yang membangunnya (witr 0.4.0 ke atas)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Ganti nama dan instal
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Instal man page (opsional): witr.1 dan satu per subcommand, misalnya witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Bersihkan
rm SHA256SUMS
```

Jika Anda menyertakan witr di dalam produk Anda sendiri, sertakan juga `witr-licenses.txt` dari rilis yang sama: file itu memuat teks lisensi witr dan semua komponen yang ada di dalamnya. Paket-paket dan file zip untuk Windows sudah menyertakannya.

**Windows (PowerShell)**

```powershell
# 1. Tentukan arsitektur
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Unduh zip
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Verifikasi checksum (opsional; berhenti di sini jika hasilnya bukan OK)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# Dengan GitHub CLI, periksa juga bahwa workflow rilis witr yang membangunnya (witr 0.4.0 ke atas)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Ekstrak zip ke folder tersendiri
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Instal ke direktori bin lokal
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Tambahkan ke Path pengguna (permanen)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Bersihkan
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Menjalankan Tanpa Instalasi

<details>
<summary><strong>Nix</strong></summary>
<br>

Jika Anda menggunakan Nix, Anda dapat menjalankan **witr** tanpa instalasi dari paket siap pakai nixpkgs:

```bash
nix run nixpkgs#witr -- --help
```

Atau mem-build-nya dari kode sumber dengan flake milik witr sendiri:

```bash
nix run github:pranshuparmar/witr -- --help
```

Untuk menginstal hasil build flake tersebut ke profil Anda sebagai gantinya, lengkap dengan man page dan pelengkapan otomatis shell:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

Jika Anda menggunakan [pixi](https://pixi.prefix.dev/latest/), Anda dapat menjalankannya tanpa instalasi di Linux, macOS, atau Windows:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

Jika Anda menggunakan [pkgx](https://pkgx.sh/), Anda dapat menjalankannya tanpa instalasi di macOS atau Linux:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Operasi Lainnya

<details>
<summary><strong>Verifikasi Instalasi</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS, dan FreeBSD
```
</details>

<details>
<summary><strong>Pelengkapan Otomatis Shell</strong></summary>
<br>

`witr` melengkapi subcommand dan flag-nya, PID yang sedang berjalan untuk `--pid` dan `--parent`, port yang sedang listening untuk `--port`, serta nilai `witr all --source`. Paket deb, rpm, dan apk, Homebrew, serta Nix flake sudah menginstal skripnya untuk Bash, Zsh, dan Fish; jika tidak, tambahkan baris untuk shell Anda:

**Bash** (memerlukan paket `bash-completion`; di macOS, gunakan Zsh atau `bash` dari Homebrew dengan `bash-completion@2`)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

Baris pertama mengaktifkan `compinit`; hapus baris itu jika `~/.zshrc` Anda sudah menjalankannya.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Agar permanen:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Agar permanen:
if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Path $PROFILE -Force }
Add-Content $PROFILE 'witr completion powershell | Out-String | Invoke-Expression'
```

Jika setelah itu jendela baru menampilkan pesan bahwa menjalankan skrip dinonaktifkan, izinkan profil Anda sendiri dengan `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser`.
</details>

<details>
<summary><strong>Menghapus Instalasi</strong></summary>
<br>

Jika Anda menginstal melalui manajer paket (Homebrew, Conda, dll.), gunakan perintah uninstal dari manajer paket tersebut (mis. `brew uninstall witr`). Jika Anda memakai repositori apt milik witr, hapus juga kedua file-nya:

```bash
sudo apt remove witr
sudo rm -f /etc/apt/sources.list.d/witr.sources /etc/apt/keyrings/witr.asc
```

Untuk menghapus sepenuhnya **witr** yang diinstal lewat skrip atau secara manual:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

Jika Anda menginstal dengan `INSTALL_PREFIX`, gunakan folder tersebut sebagai pengganti `/usr/local` (tanpa `sudo` jika folder itu milik Anda).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Hapus direktori instalasi dari PATH pengguna Anda
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. Menggunakan witr dengan Agen Coding AI

Agen coding AI (Claude Code, Codex, Cursor, dan lainnya) sering berhadapan dengan port yang sedang dipakai, dev server yang tertinggal, dan container yang membingungkan, lalu merangkai `lsof`, `ps`, `netstat`, dan `docker ps` untuk menelusurinya. witr menjawabnya dalam satu perintah:

- **`--json`** mencetak laporan lengkap, serta pencarian yang gagal sebagai `{Target, Error}`. `witr all --json` melakukan hal yang sama untuk semua proses, atau untuk setiap proses yang cocok dengan sebuah nama atau filter. Lihat [8.3 Output JSON](#83-output-json).
- **Exit code** memberi tahu apa yang terjadi tanpa perlu mem-parsing teks apa pun. Exit code `1` berarti proses ditemukan dan memiliki peringatan; ini bukan kegagalan witr. Lihat [8.1 Exit Code](#81-exit-code).
- **Dokumentasi untuk agen:** [llms.txt](../llms.txt) mencantumkan setiap halaman sebagai Markdown biasa, dan [witr secara rinci](../docs/reference.md) memuat aturan persisnya, setiap bentuk JSON, dan apa yang disembunyikan oleh setiap sistem.

Tambahkan catatan singkat seperti ini ke instruksi agen di proyek Anda (`AGENTS.md`, `CLAUDE.md`, atau yang serupa):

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

### Skill Agen Resmi

Untuk panduan yang lebih lengkap, instal skill resminya: skill ini memberi tahu agen perintah mana yang sesuai dengan situasi, cara membaca JSON dan exit code, serta agar bertanya terlebih dahulu sebelum menghentikan apa pun yang ditemukan witr. Biner `witr` tetap perlu diinstal.

- **Claude Code:** jalankan `/plugin marketplace add pranshuparmar/witr`, lalu `/plugin install witr@witr`.
- **Agen lain yang membaca Agent Skills, atau instalasi manual:** salin [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) ke folder skill milik agen (untuk Claude Code, `~/.claude/skills/`).

---

## 4. Menggunakan witr di GitHub Actions&nbsp;[![Action setup-witr](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

Job CI sering gagal karena hal-hal yang dapat dijelaskan witr dalam satu perintah, misalnya port yang masih dipegang oleh server dari step sebelumnya, atau proses yang menumpuk di self-hosted runner.

[setup-witr](https://github.com/pranshuparmar/setup-witr) menginstal dan memverifikasi witr di runner Linux, macOS, dan Windows. Misalnya, untuk menjelaskan port yang sedang dipakai ketika sebuah step gagal:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` mencegah exit code witr sendiri menggagalkan step tersebut (lihat [8.1 Exit Code](#81-exit-code)).

Di self-hosted runner, `witr all` menampilkan apa saja yang dibiarkan berjalan oleh sebuah job, dan apa yang memulai setiap proses. Perintah ini selalu keluar dengan 0 selama berhasil berjalan, jadi tidak perlu `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

[README setup-witr](https://github.com/pranshuparmar/setup-witr#recipes) berisi lebih banyak resep, misalnya menyimpan snapshot semua proses bersama hasil job.

---

## 5. Mode Interaktif (TUI)

Menjalankan `witr` tanpa argumen, atau dengan `-i`, akan membuka dasbor terminal live. Tambahkan target untuk membukanya di dasbor itu: `witr -i nginx`, `witr -i --port 5432`, `witr -i --container web`, atau `witr -i --file <path>`.

- **Processes:** semua proses, dapat diurutkan dan dicari, dengan sumber dan silsilah proses yang sedang disorot di sampingnya.
- **Ports:** port yang sedang listening dan proses yang memilikinya; `a` menampilkan semua socket.
- **Containers:** container yang sedang berjalan dari setiap runtime yang ditemukan witr, dalam satu daftar.
- **Locks:** kunci file di seluruh sistem; `a` menambahkan semua file yang terbuka. Tidak tersedia di Windows.
- **Detail:** Enter membuka laporan lengkap, dengan proses anak, file yang terbuka, dan variabel lingkungan.
- **Aksi:** kill, terminate, hang up, interrupt, pause, resume, atau renice sebuah proses, setelah konfirmasi yang menyebutkan proses tersebut. witr tidak akan bertindak terhadap dirinya sendiri, atau terhadap shell dan terminal tempat ia berjalan. Di Windows tidak ada hang up atau interrupt.

Setiap tab diperbarui sendiri setiap 3 detik, dan lebih jarang jika mesin terlalu sibuk untuk mengimbanginya. Warnanya menyesuaikan terminal yang terang atau gelap.

### Tombol

| Lokasi | Tombol |
|-------|------|
| Di mana saja | `1`–`4` berpindah tab (`1`–`3` di Windows); `/` mencari baris di tab saat ini yang memuat semua kata yang diketik, dalam urutan apa pun (`python 8000`); `q` atau Esc kembali atau keluar dari aplikasi; Ctrl+C selalu keluar dari aplikasi |
| Daftar | ↑/↓ atau `j`/`k` berpindah baris; Enter membuka baris tersebut; Tab, ←/→, atau `h`/`l` berpindah antara daftar dan panel sampingnya; `a` membuka aksi (Processes), atau menampilkan semua socket (Ports) atau semua file yang terbuka (Locks) |
| Pengurutan (tekan lagi untuk membalik urutan) | Processes: `p` PID, `n` nama, `u` user, `c` CPU, `m` memori, `t` waktu mulai · Ports: `p` port, `t` protokol, `n` alamat, `s` status · Containers: `i` ID, `n` nama, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` proses, `t` tipe, `m` mode, `f` path |
| Detail proses | ↑/↓ menggulir; Tab, ←/→, atau `h`/`l` berpindah antara laporan dan variabel lingkungan; `a` membuka aksi |
| Aksi (setelah `a`) | `k` kill, `t` terminate, `h` hang up (SIGHUP), `i` interrupt (SIGINT, seperti Ctrl+C), `p` pause, `r` resume, `n` renice; lalu `y` mengonfirmasi, dan `n` atau Esc membatalkan. Renice akan meminta nilai nice (−20 hingga 19) sebagai gantinya |

Mouse juga dapat digunakan: klik untuk memilih, klik dua kali untuk membuka, klik header kolom untuk mengurutkan.

---

## 6. Contoh Output

> 💡 Lebih suka belajar sambil praktik? Contoh-contoh ini berasal dari mesin simulasi di [tutorial interaktif di browser](https://pranshuparmar.github.io/witr/?lang=id), tempat Anda dapat menjalankannya sendiri. Untuk witr yang asli, tersedia [mesin Linux sungguhan di tab browser Anda](https://pranshuparmar.github.io/tabserver/?machine=witr).

### 6.1 Kueri Berdasarkan Nama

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

### 6.2 Output Singkat

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Output Pohon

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

Pohon ini mencakup proses anak langsung dari target (hingga 10).

---

### 6.4 Beberapa Kecocokan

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

witr meminta Anda memilih hanya jika yang cocok adalah program-program yang terpisah. Jika salah satunya memulai yang lain, seperti server yang memulai worker-nya, witr menjelaskan proses itu dan menyebutkan sisanya:

```
Process     : nginx (pid 1201)
Also matched: 2 nginx processes under it (pid 1202, 1203)
```

`--port` dan `--file` melakukan hal yang sama. `witr all nginx` menjelaskan semuanya satu per satu.

Nama dicocokkan sebagai substring, jadi `ssh` juga menemukan setiap `sshd`; `witr ssh -x` hanya mencocokkan nama utuh. Aturan persisnya ada di [Menemukan proses](../docs/reference.md#finding-a-process).

---

### 6.5 Kueri Berdasarkan File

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

`--file` menemukan proses yang sedang membuka sebuah file: lock file, log, program yang sedang berjalan (inilah maksud pesan "Text file busy"), atau server di balik Unix socket.

---

### 6.6 Kueri Berdasarkan Container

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

Mencari container berdasarkan nama, ID, image, perintah, atau project/service Compose di setiap runtime yang ditemukan witr. Jika container berjalan di dalam VM (Docker Desktop, Podman machine, `container` milik Apple), witr menampilkan container tersebut sebagaimana dilihat oleh runtime-nya.

---

### 6.7 Beberapa Input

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

Flag target dapat diulang dan dicampur, dan setiap mode output dapat digunakan dengan beberapa target. Target yang gagal menampilkan error-nya di bagiannya sendiri.

---

### 6.8 Peringatan, Verbose, dan JSON

Laporan standar diakhiri dengan catatan dan peringatan, jika ada. Catatan adalah fakta yang perlu diketahui tetapi normal bagi banyak proses, misalnya berjalan sebagai root (lihat 6.6). Peringatan adalah tanda bahwa ada yang tidak beres, dan membuat witr keluar dengan `1`. `--warnings` hanya menampilkan keduanya:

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

Di sini Node.js diperbarui selagi PM2 tetap berjalan, sehingga PM2 masih menjalankan salinan yang lama.

<details>
<summary><strong><code>--verbose</code></strong>: menambahkan CPU, memori, I/O, file dan kunci yang terbuka, file descriptor, thread, dan proses anak ke laporan standar</summary>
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
<summary><strong><code>--json</code></strong>: laporan yang sama untuk skrip dan agen AI (dipangkas)</summary>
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

[8.3 Output JSON](#83-output-json) menjelaskan apa yang dapat diandalkan oleh skrip.
</details>

---

### 6.9 Semua Proses (`witr all`)

`witr all` menjelaskan setiap proses yang berjalan pada satu titik waktu, atau setiap proses yang cocok dengan sebuah nama atau filter. `--summary` menampilkan gambaran seluruh mesin secara sekilas, dikelompokkan berdasarkan apa yang memulai setiap proses:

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
<summary><strong><code>--summary --tree</code></strong>: semua proses sebagai satu pohon, dengan label tentang apa yang memulainya</summary>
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

Tanpa `--summary`, setiap proses mendapat laporannya sendiri, atau `--short`, `--tree`, `--warnings` (hanya proses dengan peringatan), atau `--env`. Beberapa contoh penggunaan:

```bash
witr all nginx                      # semua proses nginx, bukan hanya yang memulai sisanya
witr all --source unknown --short   # yang tidak dijelaskan oleh apa pun, satu baris per proses
witr all --listening                # semua yang listening, dan mengapa ia berjalan
witr all --user postgres --since 1h # proses milik seorang user yang dimulai dalam satu jam terakhir
witr all --parent 1234 --tree       # semua yang dimulai oleh sebuah proses, secara langsung atau melalui proses lain
witr all --json | gzip > snapshot.json.gz   # snapshot untuk disimpan dan ditinjau nanti
```

witr tidak menyimpan riwayat: menyimpan dan membandingkan snapshot sepenuhnya terserah Anda. Daftar filternya ada di [7.1](#71-witr-all).

---

## 7. Flag & Opsi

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

- **Nama** dicocokkan sebagai substring, pertama-tama pada nama proses, dan pada baris perintah hanya jika tidak ada proses dengan nama tersebut.
- **Daftar:** `--pid`, `--port`, dan `--container` juga menerima nilai yang dipisahkan koma (`--pid 1234,5678`). `--file` menerima satu path per flag, karena path bisa mengandung koma.
- **Tanpa target**, witr membuka TUI. Di dalam skrip, pipe, atau CI, atau dengan mode output seperti `--json`, hal ini justru menjadi error (exit `4`).
- **Warna** hanya digunakan di terminal. `--no-color` atau environment variable `NO_COLOR` mematikannya. `--force-color` mempertahankannya di dalam pipe, untuk pager (`witr nginx --force-color | less -R`) atau pratinjau [fzf atau skim](../docs/reference.md#fzf-and-skim).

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

- Mengulang sebuah filter berarti mencocokkan salah satu nilainya (`--user root --user www-data`); filter yang berbeda harus cocok semuanya.
- Nilai kosong (`--pid "$PID"` dengan `PID` tidak diatur) dianggap error, bukan filter yang diam-diam mencocokkan semuanya.
- `--container` mengharuskan proses-proses container berjalan di host ini (Linux, FreeBSD). Untuk container di dalam VM (Docker Desktop, macOS, Windows), gunakan `witr --container <name>`.
- witr sendiri dan kernel thread tidak disertakan. Proses yang tidak dapat dibaca dicantumkan di bagian akhir.

---

## 8. Perilaku Output

### 8.1 Exit Code

| Kode | Arti |
|------|---------|
| 0 | Bersih: proses ditemukan, tanpa peringatan (mungkin ada catatan) |
| 1 | Peringatan: proses ditemukan tetapi memiliki satu atau lebih peringatan |
| 2 | Tidak ditemukan: tidak ada proses, layanan, atau container yang cocok, atau tidak ada yang boleh Anda lihat (pesannya akan menyebutkan hal itu) |
| 3 | Izin ditolak: hak akses tidak mencukupi, atau runtime container menolak Anda (coba lagi dengan sudo; lihat [9.2](#92-catatan-izin-akses)) |
| 4 | Input tidak valid: argumen salah, atau ada beberapa program terpisah yang cocok |
| 5 | Error internal: terjadi kegagalan yang tidak terduga, atau runtime container tidak menjawab tepat waktu |
| 6 | Penyebab tidak diketahui: proses ditemukan, tetapi apa yang memulainya tidak dapat dilacak (peringatannya menjelaskan alasannya) |

Dengan beberapa target, hasil yang paling parah yang menentukan. Penyebab tidak diketahui berada di atas peringatan tetapi di bawah semua kegagalan (2 hingga 5).

`witr all` keluar dengan `0` selama ia berhasil berjalan, dengan atau tanpa peringatan. Ia keluar dengan `2` jika nama, `--pid`, `--port`, `--file`, atau `--container` yang diberikan tidak cocok dengan apa pun (`3` jika yang Anda minta mungkin tersembunyi dari Anda), `4` untuk input yang salah, dan `5` atau `3` jika tidak dapat membaca daftar proses.

---

### 8.2 Bagian Output Standar

| Bagian | Apa yang ditampilkan |
|---------|---------------|
| **Process** | Nama, PID, user, perintah, waktu mulai, dan kesehatan (`zombie`, `stopped`, `high-cpu`, `high-mem`). Jika berlaku: jumlah restart beserta restart policy-nya, container beserta image, port, dan project Compose-nya, serta bagaimana proses tersebut dibatasi (AppArmor, SELinux, App Sandbox, elevated, …) |
| **Why It Exists** | Rantai proses yang berujung pada proses ini. `? (original parent exited)` menandai tempat mata rantai yang hilang, alih-alih menganggap proses apa pun yang mengadopsinya sebagai penyebab |
| **Source** | Apa yang memulai atau mengelola proses, beserta file unit, jadwal, dan pengaturan restart-nya jika ada |
| **Logs** | Tempat membaca log-nya: file tujuan output-nya, atau perintah yang menampilkannya, seperti `journalctl -u nginx.service` |
| **Konteks** | Direktori kerja, repositori Git dan branch, serta socket: listener lebih dulu, lalu koneksi sebagai `local → remote` |
| **Notes** | Fakta yang normal bagi banyak proses |
| **Warnings** | Tanda bahwa ada yang tidak beres |

#### Sumber

witr menyebutkan satu sumber utama:

- unit systemd, job launchd, layanan Windows, atau layanan rc.d FreeBSD
- container (Docker, Podman, Kubernetes, dan lainnya), atau sandbox Snap/Flatpak (Linux)
- manajer proses (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- sesi SSH, dengan IP remote dan terminal
- shell interaktif, dengan sesi tmux atau screen-nya
- `unknown`, jika proses yang memulainya sudah keluar dan tidak ada hal lain yang menjelaskannya

Pengaturan restart (`Restart=` milik systemd, KeepAlive milik launchd, recovery action layanan Windows, policy container) ditampilkan sebagaimana tersimpan. Pengaturan ini tidak menjanjikan bahwa proses yang dimatikan akan berjalan kembali.

#### Peringatan

Salah satu saja dari peringatan ini membuat witr keluar dengan `1` (atau `6` jika apa yang memulai proses tidak dapat dilacak):

- Proses berstatus zombie (defunct) atau stopped
- Layanan atau container sudah restart lebih dari 5 kali
- Tidak ada supervisor atau manajer layanan yang dikenal
- Induk asli proses sudah keluar
- Executable berada di direktori sementara, atau sudah dihapus sejak proses dimulai
- `LD_PRELOAD` (Linux, FreeBSD) atau `DYLD_*` (macOS) diatur; variabel ini dapat menyuntikkan library

#### Catatan

Catatan tidak mengubah exit code:

- Berjalan sebagai root, atau dengan capability istimewa (Linux)
- Listening di semua interface
- Direktori kerja yang tidak biasa (`/tmp`, `/var/tmp`, atau `/` tanpa manajer layanan)
- Waktu CPU yang terpakai lebih dari 2 jam, memori yang digunakan lebih dari 1 GB, atau sudah berjalan lebih dari 90 hari
- Tidak ada healthcheck yang dikonfigurasi untuk container-nya
- Proses ditangguhkan (Windows)

[Membaca laporan](../docs/reference.md#reading-the-report) menjelaskan setiap bagian secara rinci.

---

### 8.3 Output JSON

`--json` ditujukan untuk skrip dan tool, dan output-nya adalah sebuah kontrak:

- **Stabil:** nama field, artinya, dan tipenya. Rilis baru dapat menambahkan field, jadi abaikan field yang tidak Anda kenali.
- **Bukan bagian dari kontrak:** urutan field, whitespace, dan susunan kata pada pesan (`Error`, `Note`, `Notes`, `Description`, peringatan). Cocokkan berdasarkan field dan exit code, bukan berdasarkan kalimat.
- **Nilai kosong** dapat berupa `null`, list kosong, atau tidak disertakan sama sekali. Angka yang tidak disertakan berarti witr tidak dapat membacanya atau sistem tidak memberikannya; 0 benar-benar berarti 0.
- **Breaking change** hanya dirilis dalam versi yang catatan rilisnya menyebutkannya secara eksplisit.

| Perintah | Output |
|---------|--------|
| `witr <target> --json` | Laporan lengkap: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, `Notes`, dan lainnya. Variabel lingkungan tidak disertakan: gunakan `--env --json` |
| `--short`, `--tree`, `--warnings`, atau `--env` dengan `--json` | Hanya bagian laporan tersebut |
| Pencarian yang gagal | `{Target, Error}`, ditambah `Matches` jika ada beberapa program yang cocok |
| Beberapa target | Sebuah daftar, satu entri per target, sesuai urutan yang diberikan |
| `witr all --json` | `{CapturedAt, Hostname, …, Processes, Errors, Notes}`; dengan `--summary`, `Sources` sebagai pengganti `Processes`, dan dengan `--summary --tree`, `Tree` |

[Bentuk JSON](../docs/reference.md#json-shapes) mencantumkan semuanya secara lengkap.

---

## 9. Dukungan Platform

- **Linux:** x86_64, arm64, loong64, x86 32-bit, ARM 32-bit (ARMv6 dan yang lebih baru)
- **macOS, Windows, FreeBSD:** x86_64, arm64

### 9.1 Matriks Kompatibilitas Fitur

#### Di Semua Sistem

| Fitur | Linux | macOS | Windows | FreeBSD | Catatan |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Pencarian berdasarkan nama, PID, port, file, atau container | ✅ | ✅ | ✅ | ✅ | Beberapa sekaligus, dalam campuran apa pun |
| Semua proses sekaligus (`witr all`) | ✅ | ✅ | ✅ | ✅ | |
| Silsilah, induk yang sudah keluar | ✅ | ✅ | ✅ | ✅ | |
| Baris perintah, waktu mulai, direktori kerja | ✅ | ✅ | ✅ | ✅ | |
| Repositori Git dan branch | ✅ | ✅ | ✅ | ✅ | |
| Port listening, koneksi | ✅ | ✅ | ✅ | ✅ | |
| Port container yang di-publish | ✅ | ✅ | ✅ | ✅ | Dilacak hingga ke container di baliknya |
| Manajer layanan | ✅ | ✅ | ✅ | ✅ | systemd, launchd, Windows Services, rc.d; dengan file unit, plist, kunci Registry, atau skrip rc |
| Manajer proses | ✅ | ✅ | ✅ | ✅ | PM2, supervisord, runit, s6, NSSM, dan lainnya |
| Container | ✅ | ✅ | ✅ | ✅ | Docker, Podman, nerdctl, dan Kubernetes (crictl) melalui perintahnya masing-masing; Colima di Linux dan macOS; Incus, LXC, dan LXD di Linux; jail di FreeBSD; `container` milik Apple di macOS |
| Sesi SSH | ✅ | ✅ | ✅ | ✅ | |
| CPU, memori, kesehatan | ✅ | ✅ | ✅ | ✅ | |
| Bagaimana sebuah proses dibatasi | ✅ | ✅ | ✅ | ✅ | AppArmor atau SELinux; App Sandbox, hardened runtime; integrity level; Capsicum, label MAC |
| Peringatan dan catatan, output JSON | ✅ | ✅ | ✅ | ✅ | |
| Tab Processes, Ports, dan Containers (TUI) | ✅ | ✅ | ✅ | ✅ | |

#### Bergantung pada Sistem

| Fitur | Linux | macOS | Windows | FreeBSD | Catatan |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| Cron job | ✅ | ✅ | ❌ | ✅ | |
| Jadwal | ✅ | ✅ | ❌ | ❌ | timer systemd, interval dan kalender launchd |
| Pengaturan restart | ✅ | ✅ | ✅ | ❌ | `Restart=` milik systemd, KeepAlive milik launchd, recovery action milik Windows. Restart policy container di semua sistem |
| Jumlah restart | ✅ | ⚠️ | ⚠️ | ⚠️ | Layanan systemd di Linux, container di semua sistem. Di FreeBSD, hanya container Podman milik root yang dicari dengan `--container` |
| Lokasi log | ✅ | ✅ | ⚠️ | ✅ | Windows: Event Viewer untuk layanan, tetapi tidak termasuk file yang ditulis oleh sebuah proses |
| Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| Nama sesi tmux/screen | ✅ | ✅ | ❌ | ✅ | |
| Variabel lingkungan | ✅ | ⚠️ | ⚠️ | ✅ | macOS merahasiakan variabel milik programnya sendiri, Windows merahasiakan variabel milik proses yang dilindungi |
| Capability istimewa | ✅ | ❌ | ❌ | ❌ | |
| File yang terbuka (`--verbose`) | ✅ | ⚠️ | ⚠️ | ⚠️ | macOS: jumlahnya dan sepuluh yang pertama. Windows dan FreeBSD: hanya jumlahnya |
| Kunci file, tab Locks | ✅ | ✅ | ❌ | ✅ | macOS: beberapa folder memerlukan Full Disk Access. FreeBSD: 13.2 dan yang lebih baru |
| Aksi proses (TUI) | ✅ | ✅ | ⚠️ | ✅ | Windows: Terminate sama dengan Kill, dan tidak ada hang up atau interrupt |

✅ Dukungan penuh | ⚠️ Dukungan sebagian | ❌ Tidak tersedia

### 9.2 Catatan Izin Akses

witr dapat digunakan tanpa root, tetapi sistem mungkin menyembunyikan proses milik user lain darinya. Jika hal itu memengaruhi jawabannya, witr akan memberi tahu (sering kali dengan exit `3`), dan menjalankannya dengan `sudo`, atau dari terminal **Administrator** di Windows, akan menampilkan sisanya:

```bash
sudo witr [your arguments]
```

- **`witr: command not found` dengan sudo:** sudo tidak mencari di folder tempat witr berada (sering kali `~/go/bin`). Berikan path lengkapnya: `sudo "$(command -v witr)" [your arguments]`.
- **Di dalam container,** root biasanya juga tidak dapat melihat proses milik user lain. Jalankan container dengan `--cap-add SYS_PTRACE`.
- **Di macOS,** beberapa proses sistem tetap tidak dapat diakses bahkan dengan sudo. macOS 27 juga menyembunyikan socket milik user lain dari salinan witr yang ditandatangani ulang, atau yang dijalankan di dalam tmux hasil build Homebrew. witr akan memberi tahu hal itu, dan dengan sudo socket tersebut terlihat.
- **Container dengan sudo:** witr menanyakan Podman atau nerdctl rootless milik Anda sendiri selain milik root.

> [!WARNING]
> Jangan izinkan siapa pun menjalankan witr dengan `sudo` tanpa kata sandi kecuali Anda memercayai mereka dengan akses root: mode interaktifnya dapat menghentikan atau menjeda proses apa pun.

Apa yang disembunyikan oleh setiap sistem, dan bagaimana witr menjalankan program pembantu sebagai root, dijelaskan di [Apa yang dapat dilihat witr](../docs/reference.md#what-witr-can-see).

---

## 10. Sponsor

Terima kasih khusus kepada orang-orang yang telah mendukung **witr** ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
