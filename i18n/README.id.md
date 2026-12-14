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
*Selidiki mesin Linux simulasi lewat tutorial terpandu atau sandbox bebas bereksplorasi, tanpa perlu instalasi.*

<a href="https://pranshuparmar.github.io/witr/?lang=id"><img width="1232" alt="TUI interaktif witr, witr all --listening --summary --tree yang menjelaskan setiap proses yang listening dan apa yang membuatnya tetap berjalan, serta witr --port 5000 --short yang melacak sebuah port hingga ke node melalui PM2" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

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

Ketika sesuatu berjalan di sebuah sistem, entah itu proses, layanan, atau sesuatu yang terikat ke sebuah port, selalu ada penyebabnya. Penyebab itu sering kali tidak langsung, tidak kentara, atau tersebar di beberapa lapisan seperti supervisor, container, layanan, atau shell.

Tool yang sudah ada (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) menampilkan status dan metadata. Tool tersebut menunjukkan _apa_ yang berjalan, tetapi membiarkan pengguna menyimpulkan _mengapa_ dengan mencocokkan output dari berbagai tool secara manual.

**witr** membuat hubungan sebab-akibat itu menjadi eksplisit. Port, layanan, container, dan file semuanya dipetakan kembali ke sebuah **PID**, lalu witr menjawab:

1. Apa yang berjalan?
2. Bagaimana ia dimulai?
3. Apa yang membuatnya tetap berjalan?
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
- Mendeteksi arsitektur CPU Anda (`amd64`, `arm64`, atau `loong64` di Linux)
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


Anda dapat menginstal **witr** dari repositori resmi Debian dan Ubuntu (Ubuntu 26.04+, Debian sid dan yang lebih baru), serta dari distribusi turunannya seperti Kali Linux, Devuan, dan Raspbian:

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

**witr** menyediakan paket native untuk distribusi Linux utama: file `.deb`, `.rpm`, dan `.apk` untuk amd64, arm64, dan loong64 di [halaman rilis GitHub](https://github.com/pranshuparmar/witr/releases/latest). Nama file-nya memuat versi, jadi perintah berikut mencari yang terbaru di `SHA256SUMS` rilis tersebut dan memeriksa hasil unduhan dengannya:

```bash
FORMAT=deb   # deb, rpm, atau apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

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
# Agar permanen, tambahkan baris di atas ke $PROFILE Anda
```
</details>

<details>
<summary><strong>Menghapus Instalasi</strong></summary>
<br>

Jika Anda menginstal melalui manajer paket (Homebrew, Conda, dll.), gunakan perintah uninstal dari manajer paket tersebut (mis. `brew uninstall witr`).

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

Agen coding AI (Claude Code, Codex, Cursor, dan lainnya) sering berhadapan dengan port yang sudah dipakai, dev server yang tertinggal, dan container yang membingungkan, lalu menyiasatinya dengan merangkai `lsof`, `ps`, `netstat`, dan `docker ps`. witr menjawab pertanyaan yang sama dalam satu perintah, dan ada dua hal yang membuatnya mudah dipakai oleh agen:

- **`--json`** mencetak laporan lengkap (proses, rantai silsilahnya, sumber yang memulainya, dan peringatan jika ada), serta pencarian yang gagal sebagai `{Target, Error}`. `witr all --json` melakukan hal yang sama untuk semua proses sekaligus, atau untuk setiap proses yang cocok dengan sebuah nama atau filter. Semua bentuk output tercantum di [8.3 Output JSON](#83-output-json).
- **Exit code** memberi tahu apa yang terjadi tanpa perlu mem-parsing teks apa pun (lihat [8.1 Exit Code](#81-exit-code)). Exit code `1` berarti proses ditemukan dan memiliki peringatan; ini bukan kegagalan.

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

Job CI sering gagal karena hal-hal yang dapat dijelaskan witr dalam satu perintah: port yang sudah dipakai oleh service container atau oleh server yang dibiarkan berjalan oleh step sebelumnya, proses yang menumpuk di self-hosted runner, atau build yang menjalankan sesuatu yang tidak terduga.

[setup-witr](https://github.com/pranshuparmar/setup-witr) menginstal witr di runner Linux, macOS, dan Windows, lalu memeriksanya dengan checksum rilis dan, mulai 0.4.0, dengan atestasi build-nya. Misalnya, untuk menjelaskan port yang sedang dipakai ketika sebuah step gagal:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true` mencegah exit code witr sendiri menggagalkan step tersebut (lihat [8.1 Exit Code](#81-exit-code)).

Di self-hosted runner, `witr all` menampilkan apa saja yang dibiarkan berjalan oleh sebuah job, dan mengapa setiap proses masih ada. Perintah ini selalu keluar dengan 0 selama berhasil berjalan, jadi tidak perlu `|| true`:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

README setup-witr berisi lebih banyak resep, misalnya menyimpan snapshot semua proses bersama hasil job.

---

## 5. Mode Interaktif (TUI)

Menjalankan `witr` tanpa argumen, atau dengan `-i`, akan membuka dasbor terminal live dengan tab untuk proses, port, container, dan kunci file (tidak ada tab Locks di Windows). Tambahkan target untuk langsung membukanya dalam keadaan terfokus: `witr -i -p 1234` memilih PID tersebut, `witr -i nginx` memfilter daftar proses, dan `-o 5432`, `-c web`, atau `-f /path` membuka tab Ports, Containers, atau Locks yang sudah difilter ke target itu.

### Fitur Utama:
- **Tab Processes**: Daftar live semua proses yang dapat diurutkan dan difilter, dengan silsilah proses yang sedang disorot di panel samping.
- **Tab Ports**: Port yang listening (atau, dengan `a`, semua port), dengan proses pemiliknya di panel samping. Enter membuka proses pemilik, atau container yang mem-publish port tersebut.
- **Tab Containers**: Container yang sedang berjalan dari setiap runtime yang ditemukan witr (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, jail FreeBSD, `container` milik Apple) dalam satu daftar, masing-masing dengan tampilan detail.
- **Tab Locks**: Kunci file di seluruh sistem; `a` menambahkan semua file yang terbuka. Sebuah catatan menyebutkan apa yang tidak dapat dicakup oleh pemindaian, seperti kunci milik user lain jika tanpa sudo.
- **Detail Proses**: Pohon silsilah lengkap, proses anak, variabel lingkungan, direktori kerja, socket, file yang terbuka, dan lainnya.
- **Aksi Proses**: Kill, terminate, pause, resume, atau renice dari daftar maupun dari detail (`a`); konfirmasinya menyebutkan proses yang dituju secara persis terlebih dahulu. witr tidak akan bertindak terhadap dirinya sendiri, atau terhadap shell, `sudo`, tmux, atau terminal tempat ia berjalan.
- **Tema Adaptif**: Warna menyesuaikan latar belakang terminal yang terang atau gelap; `NO_COLOR` atau `--no-color` mematikannya.
- **Refresh Otomatis**: Setiap tab diperbarui sendiri setiap 3 detik, dan melambat saat beban sistem tinggi.

### Tombol

| Lokasi | Tombol |
|-------|------|
| Di mana saja | `1`–`4` berpindah tab (`1`–`3` di Windows); `/` mencari di tab saat ini (Enter atau Esc keluar dari kotak pencarian); `q` atau Esc keluar dari aplikasi, dan Ctrl+C selalu bisa dipakai untuk keluar |
| Daftar | ↑/↓ berpindah baris; Enter membuka proses yang disorot, pemilik port, atau container; Tab, Shift+Tab, ←/→, atau `h`/`l` berpindah antara daftar dan panel sampingnya (tab Processes dan Ports); `a` membuka aksi (Processes), beralih antara LISTEN/ALL (Ports), atau menampilkan semua file yang terbuka (Locks) |
| Pengurutan (tekan lagi untuk membalik urutan) | Processes: `p` PID, `n` nama, `u` user, `c` CPU, `m` memori, `t` waktu mulai · Ports: `p` port, `t` protokol, `n` alamat, `s` status · Containers: `i` ID, `n` nama, `r` runtime, `g` image, `s` status · Locks: `p` PID, `n` proses, `t` tipe, `m` mode, `f` path |
| Detail proses | ↑/↓ menggulir; ←/→, `h`/`l`, atau Tab berpindah antara detail dan variabel lingkungan; `a` membuka aksi; Esc, `q`, atau Backspace kembali |
| Aksi (setelah `a`) | `k` kill, `t` terminate, `p` pause, `r` resume, `n` renice; lalu `y` mengonfirmasi, dan `n` atau Esc membatalkan. Renice akan meminta nilai nice (−20 hingga 19): Enter menerapkannya, Esc membatalkan |

Mouse juga dapat digunakan: klik sebuah baris untuk memilihnya, klik dua kali untuk membukanya, klik header kolom untuk mengurutkan, dan gulir dengan roda mouse.

---

## 6. Contoh Output

> 💡 Lebih suka belajar sambil praktik? Contoh-contoh ini berasal dari mesin simulasi di [tutorial interaktif di browser](https://pranshuparmar.github.io/witr/?lang=id), tempat Anda dapat menjalankannya sendiri, tanpa perlu instalasi.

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
Description : Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service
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

Catatan: _Tampilan pohon mencakup proses anak langsung dari target (hingga 10) dan menyorot proses target._

---

### 6.4 Beberapa Kecocokan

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

Nama dicocokkan sebagai substring, jadi `ssh` juga menemukan setiap `sshd`. `witr ssh -x` hanya mencocokkan nama utuh (atau argumen utuh), dan `witr all ssh` menjelaskan setiap kecocokan (lihat [6.9](#69-semua-proses-witr-all)).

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
```

`--file` menemukan proses yang sedang membuka sebuah file: lock file, log, named pipe, atau server di balik Unix socket (server beserta koneksi yang diterimanya, bukan kliennya).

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

Warnings    :
  • Process is running as root
  • Container has no healthcheck configured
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

Flag target dapat diulang dan dicampur, hasilnya mengikuti urutan Anda mengetikkannya, dan setiap mode output dapat digunakan dengan beberapa target. Target yang gagal menampilkan error-nya di bagiannya sendiri.

---

### 6.8 Peringatan, Verbose, dan JSON

Peringatan menjadi penutup laporan standar (lihat 6.6). `--warnings` hanya menampilkan peringatan:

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
    "Description": "Kept running by pm2 (pid 5034), which systemd runs as pm2-deploy.service",
    "UnitFile": "",
    "Logs": "pm2 logs",
    "Details": { "pid": "5034", "service": "pm2-deploy.service" }
  },
  "Warnings": null,
  ...
}
```

Semua bentuk JSON tercantum di [8.3 Output JSON](#83-output-json).
</details>

---

### 6.9 Semua Proses (`witr all`)

`witr all` menjelaskan setiap proses yang berjalan pada satu titik waktu, dengan jawaban yang sama seperti yang diberikan witr untuk satu proses. Nama dan filter mempersempitnya ke proses yang cocok, dan setiap mode output dapat digunakan bersamanya. `--summary` menampilkan gambaran seluruh mesin secara sekilas, dikelompokkan berdasarkan apa yang membuat setiap proses tetap berjalan:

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

`--summary --tree` menggambar semua proses sebagai satu pohon, dengan label yang menunjukkan apa yang memulai sebuah proses di setiap titik tempat hal itu berubah:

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

Tanpa `--summary`, setiap proses mendapat output perintah utama di bawah sebuah garis pemisah, seperti pada beberapa input: laporan lengkap, atau `--short` (satu baris per proses), `--tree`, `--warnings` (hanya proses dengan peringatan), atau `--env`. Beberapa contoh penggunaan:

```bash
witr all nginx                      # semua proses nginx, sedangkan witr nginx akan meminta Anda memilih salah satu
witr all --source unknown --short   # yang tidak dijelaskan oleh apa pun, satu baris per proses
witr all --listening                # semua yang listening, dan mengapa ia berjalan
witr all --user postgres --since 1h # proses milik seorang user yang dimulai dalam satu jam terakhir
witr all --parent 1234 --tree       # semua yang dimulai oleh sebuah proses, secara langsung atau melalui proses lain
witr all --json | gzip > snapshot.json.gz   # snapshot untuk disimpan dan ditinjau nanti
```

witr tidak menyimpan riwayat: menyimpan dan membandingkan snapshot sepenuhnya terserah Anda. Lihat [7.1](#71-witr-all) untuk daftar filternya.

---

## 7. Flag & Opsi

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

Argumen posisional adalah nama proses, yang dicocokkan sebagai substring. Proses dicari berdasarkan namanya sendiri terlebih dahulu, dan berdasarkan baris perintahnya (nama skrip, sebuah argumen) hanya jika tidak ada proses dengan nama tersebut. `--exact` mencocokkan nama utuh, atau argumen maupun segmen path yang utuh (`app.py` di `/srv/app.py`).

`--pid`, `--port`, dan `--container` juga menerima daftar yang dipisahkan koma (`--pid 1234,5678`); `--file` menerima satu path per flag, karena path bisa mengandung koma.

`--container` mencocokkan nama, image, perintah, project atau service Compose, atau ID container (atau prefiks ID minimal 4 karakter). Jika yang cocok hanya container yang sudah berhenti, witr menyebutkan container tersebut (exit `2`). Setiap runtime diberi waktu 10 detik untuk menjawab; jika ada runtime yang tidak menjawab dan tidak ada yang cocok, witr menyatakan bahwa ia tidak dapat memastikan (exit `5`), alih-alih menyatakan bahwa container tersebut tidak ada.

Tanpa target, witr membuka TUI. Tanpa terminal (skrip, pipe, CI), atau dengan mode output seperti `--json` tetapi tanpa target, witr keluar dengan `4` dan meminta target; `-i` yang dipakai bersama mode output juga keluar dengan `4`.

Warna hanya digunakan jika output ditampilkan di terminal. `--no-color`, atau environment variable `NO_COLOR` dengan nilai apa pun, mematikannya, termasuk di TUI.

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

- Argumen posisional adalah nama proses, yang dicocokkan seperti pada perintah utama.
- Mengulang sebuah filter berarti mencocokkan salah satu nilainya (`--user root --user www-data`); filter yang berbeda harus cocok semuanya. Nilai kosong (`--pid "$PID"` dengan `PID` tidak diatur) dianggap error (exit `4`), bukan filter yang diam-diam mencocokkan semuanya.
- Nama, `--pid`, `--port`, `--file`, dan `--container` memilih proses sejak awal, sehingga biaya `witr all nginx` kurang lebih sama dengan `witr nginx`.
- `--container` mengambil semua proses di dalam container. Proses-proses itu harus berjalan di host ini (Linux, jail FreeBSD); untuk container di dalam VM (Docker Desktop, macOS, Windows), gunakan `witr --container <name>`.
- `--port` menemukan apa yang ditemukan oleh `witr --port`, termasuk container di balik port yang di-publish.
- `--warnings` selalu mempersempit hasil ke proses dengan peringatan, apa pun tampilannya; `--summary --tree` menggambar satu pohon.
- witr sendiri dan kernel thread tidak disertakan. Proses yang tidak dapat dibaca dicantumkan di bagian akhir (`Not read`), dan sebuah `Note` memberi tahu jika sebuah filter mungkin melewatkan proses karena kurangnya akses, atau menyebutkan `--user` yang tidak ada atau `--parent` yang tidak sedang berjalan.

---

## 8. Perilaku Output

### 8.1 Exit Code

witr mengembalikan exit code yang bermakna untuk digunakan dalam skrip, pipeline CI, dan pemantauan:

| Kode | Arti |
|------|---------|
| 0 | Bersih: proses ditemukan, tanpa peringatan |
| 1 | Peringatan: proses ditemukan tetapi memiliki satu atau lebih peringatan |
| 2 | Tidak ditemukan: tidak ada proses, layanan, atau container yang cocok |
| 3 | Izin ditolak: hak akses tidak mencukupi (coba lagi dengan sudo; lihat [9.2](#92-catatan-izin-akses)) |
| 4 | Input tidak valid: argumen salah atau kecocokan ambigu |
| 5 | Error internal: terjadi kegagalan yang tidak terduga, atau runtime container tidak menjawab tepat waktu |
| 6 | Penyebab tidak diketahui: proses ditemukan, tetapi apa yang memulainya tidak dapat dilacak (peringatannya menjelaskan alasannya). Tidak digunakan di Windows, karena di sana hal ini lumrah terjadi |

Dengan beberapa target, hasil yang paling parah yang menentukan. Penyebab tidak diketahui berada di atas peringatan tetapi di bawah semua kegagalan (2 hingga 5).

`witr all` keluar dengan `0` selama ia berhasil berjalan, karena hampir setiap mesin memiliki proses dengan peringatan. Ia keluar dengan `2` jika nama, `--pid`, `--port`, `--file`, atau `--container` yang diberikan tidak cocok dengan proses apa pun (`3` jika proses itu mungkin tersembunyi dari Anda), `4` untuk input yang salah, dan `5` (atau `3`) jika tidak dapat membaca daftar proses. Dengan `--json`, stdout selalu berisi dokumen snapshot, dengan alasannya di `Errors`.

#### Contoh Penggunaan:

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

### 8.2 Bagian Output Standar

#### Target

Apa yang ditanyakan oleh pengguna.

#### Proses

Executable, PID, user, perintah, waktu mulai, dan jumlah restart (dari systemd atau runtime container, beserta restart policy container), serta untuk proses di dalam container: container-nya, image, port yang di-publish, dan project Compose. Di Windows, user ditampilkan dengan integrity level-nya jika bukan Medium yang normal (`(elevated)` untuk administrator); di Linux, baris `Security` menampilkan profil AppArmor atau konteks SELinux dari proses yang dibatasi (confined).

Waktu ditampilkan dalam zona waktu lokal; `TZ` memilih zona waktu lain (`Europe/Berlin`, atau aturan POSIX seperti `UTC+3`), kecuali di Windows.

#### Mengapa Proses Ini Ada

Rantai silsilah kausal yang menunjukkan bagaimana proses tersebut bisa ada.
Inilah nilai inti dari witr.

Jika proses yang memulainya sudah keluar, rantai menandai putusnya dengan `? (original parent exited)`, alih-alih menganggap proses apa pun yang mengadopsinya sebagai penyebab.

#### Sumber

Sistem utama yang bertanggung jawab memulai atau mengawasi proses tersebut (sebisa mungkin).

Contoh:

- unit systemd dengan info jadwal untuk layanan yang dipicu timer (Linux)
- layanan launchd dengan detail jadwal/pemicu (macOS)
- sesi SSH (dengan IP remote dan terminal)
- container docker
- manajer proses (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron job
- shell interaktif (mendeteksi sesi tmux/screen)
- sandbox Snap/Flatpak (Linux)

Cron job, atau program yang dijaga tetap berjalan oleh sebuah manajer proses, dianggap bersumber dari cron atau manajer tersebut; deskripsinya menyebutkan apa yang menjalankan manajer itu (misalnya `which systemd runs as cron.service`).

Baris **Logs** menunjukkan tempat membaca log dari sumber tersebut: `journalctl` untuk systemd, perintah `logs` milik runtime untuk container, file output job launchd atau unified log, Event Viewer untuk layanan Windows, `/var/log/messages` untuk rc.d, log cron, `pm2 logs <app>`, atau `supervisorctl tail <program>`.

Hanya **satu sumber utama** yang dipilih. Jika induk aslinya sudah keluar dan tidak ada hal pada proses itu sendiri (container, unit layanan, sesi, atau job launchd-nya) yang menjelaskannya, sumbernya adalah `unknown`, bukan tebakan; jika init adalah sumbernya, sumber tetap `init`, dengan catatan bahwa init hanya mengadopsinya.

#### Konteks (sebisa mungkin)

- Direktori kerja
- Nama repositori Git dan branch
- Socket: listener lebih dulu, masing-masing dengan jumlah koneksi yang diterimanya, lalu socket lainnya; sebuah koneksi ditampilkan sebagai `local → remote`
- Bind publik vs privat

#### Peringatan

Pengamatan yang tidak memblokir:

- Proses berstatus zombie (defunct) atau stopped (status T; suspended di Windows)
- Proses menggunakan CPU tinggi (total waktu CPU lebih dari 2 jam) atau memori tinggi (>1GB RSS)
- Proses listening di interface publik (0.0.0.0 atau ::)
- Proses berjalan sebagai root
- Capability Linux yang berbahaya pada proses non-root (CAP_SYS_ADMIN, CAP_SYS_PTRACE, dll.)
- Layanan atau container sudah restart lebih dari 5 kali
- Tidak terdeteksi supervisor atau manajer layanan yang dikenal
- Induk asli proses sudah keluar, sehingga apa yang memulai proses tidak dapat dilacak (ditampilkan sebagai pengganti peringatan di atas)
- Proses sudah berjalan lebih dari 90 hari
- Proses berjalan dari direktori kerja yang mencurigakan (`/tmp` atau `/var/tmp`, atau `/` untuk proses yang tidak dimulai oleh manajer layanan)
- Proses menjalankan executable dari direktori sementara (`/tmp`, `/var/tmp`, atau `/dev/shm`)
- Container tidak memiliki healthcheck yang dikonfigurasi
- Nama layanan dan nama proses tidak cocok (tidak berlaku untuk layanan Windows, yang namanya bukan nama program)
- Proses berjalan dari biner yang sudah dihapus
- Indikator library injection (`LD_PRELOAD` di Linux dan FreeBSD, `DYLD_*` di macOS)

---

### 8.3 Output JSON

`--json` ditujukan untuk skrip dan tool, dan output-nya adalah sebuah kontrak:

- **Stabil:** nama field, artinya, dan tipenya. Rilis baru dapat menambahkan field, jadi abaikan field yang tidak Anda kenali.
- **Bukan bagian dari kontrak:** urutan field, whitespace, dan susunan kata pada teks untuk manusia (`Error`, `Note`, `Description`, dan pesan peringatan). Cocokkan berdasarkan field dan exit code, bukan berdasarkan kalimat.
- **Nilai kosong** dapat berupa `null`, list kosong, atau tidak disertakan sama sekali.
- **Breaking change** (mengganti nama, menghapus, atau mengubah tipe sebuah field) hanya dirilis dalam versi yang catatan rilisnya menyebutkannya secara eksplisit. Sebuah test mengunci setiap field dari setiap bentuk, sehingga penggantian nama yang tidak disengaja akan menggagalkan build.

| Perintah | Output |
|---------|--------|
| `witr <target> --json` | Laporan lengkap: `Target`, `Process`, `Ancestry`, `Source`, `Warnings`, dan lainnya. Variabel lingkungan tidak disertakan: gunakan `--env --json` |
| `--short --json` | Daftar `{PID, Command}` dari puncak rantai hingga proses tersebut, dengan `PPID` dan `ParentExited` jika proses yang memulainya sudah keluar; entri milik proses itu sendiri juga menyebutkan `Target` yang dijawabnya |
| `--tree --json` | `{Target, Ancestry, Children}`, masing-masing berupa daftar entri yang sama |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Container yang prosesnya tidak terlihat | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; di sini `Target` adalah label teks (`container <name>` atau `port <n>`), bukan `{Type, Value}` |
| Pencarian yang gagal | `{Target, Error}`, ditambah `Matches` jika targetnya ambigu |
| Beberapa target | Daftar dari bentuk-bentuk di atas, satu entri per target, sesuai urutan yang diberikan |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes` berisi satu entri per proses, urut berdasarkan PID, dalam bentuk sesuai mode yang digunakan (bentuk `--short`, `--tree`, `--warnings`, dan `--env` tanpa `Target`; `Target` pada laporan lengkap berisi PID). `Total` menghitung semua proses sebelum difilter; `Errors` mencantumkan proses yang tidak dapat dibaca (`{PID, Command, Error}`), target yang tidak menemukan apa pun (`{Target, Error}`), atau alasan eksekusinya gagal dimulai; `Notes` menyebutkan apa yang mungkin terlewat dari hasil karena kurangnya akses |
| `witr all --summary --json` | Sama, dengan `Sources` sebagai pengganti `Processes`: satu `{Type, Name, Count, PIDs, WarningPIDs, Commands}` per sumber |
| `witr all --summary --tree --json` | Sama, dengan `Tree` sebagai pengganti `Processes`: `{PID, Command, Source, Warnings, Children}` bersarang, dengan `PPID` dan `ParentExited` jika induknya sudah keluar, serta `Context` pada leluhur yang ditampilkan hanya untuk menghubungkan proses-proses yang cocok |

---

## 9. Dukungan Platform

- **Linux** (x86_64, arm64, loong64) - Dukungan fitur penuh (`/proc`).
- **macOS** (x86_64, arm64) - Menggunakan `ps`, `lsof`, `netstat`, `sysctl`, `launchctl`.
- **Windows** (x86_64, arm64) - API Win32 native (ToolHelp32, PSAPI, Service Control Manager). Tidak bergantung pada PowerShell atau WMI.
- **FreeBSD** (x86_64, arm64) - Membaca tabel proses milik kernel (`kern.proc.*`, `kern.lockf`) dan menggunakan `ps`, `sockstat`, `netstat`, `jls`, `service`.

---

### 9.1 Matriks Kompatibilitas Fitur

| Fitur | Linux | macOS | Windows | FreeBSD | Catatan |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Pemilihan Proses** |
| Berdasarkan Nama | ✅ | ✅ | ✅ | ✅ | |
| Berdasarkan PID | ✅ | ✅ | ✅ | ✅ | |
| Berdasarkan Port | ✅ | ✅ | ✅ | ✅ | |
| Berdasarkan File | ✅ | ✅ | ✅ | ✅ | |
| Berdasarkan Container | ✅ | ✅ | ✅ | ✅ | Memerlukan CLI runtime di PATH. |
| Input ganda/campuran | ✅ | ✅ | ✅ | ✅ | |
| Pencocokan Persis | ✅ | ✅ | ✅ | ✅ | |
| Baris perintah lengkap | ✅ | ✅ | ✅ | ✅ | |
| Waktu mulai proses | ✅ | ✅ | ✅ | ✅ | |
| Direktori kerja | ✅ | ✅ | ✅ | ✅ | |
| Variabel lingkungan | ✅ | ⚠️ | ⚠️ | ✅ | macOS merahasiakan variabel milik programnya sendiri (`/bin/zsh`); Windows merahasiakan variabel milik proses yang dilindungi, bahkan dari administrator. |
| **Jaringan** |
| Port listening | ✅ | ✅ | ✅ | ✅ | |
| Koneksi (ujung remote) | ✅ | ✅ | ✅ | ✅ | |
| Alamat bind | ✅ | ✅ | ✅ | ✅ | |
| Resolusi Port → PID | ✅ | ✅ | ✅ | ✅ | |
| Fallback Port → Container | ✅ | ✅ | ✅ | ✅ | Port yang dipegang oleh PID 1 (socket activation), oleh forwarder port container (`docker-proxy`, Docker Desktop, Podman, RootlessKit), atau tidak dipegang proses apa pun, dilacak ke layanan atau container di baliknya. |
| **Deteksi Layanan** |
| Manajer Layanan | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Services, FreeBSD: rc.d |
| Deskripsi Layanan | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: header `rc` |
| Sumber Konfigurasi | ✅ | ✅ | ✅ | ✅ | Linux: file unit, macOS: plist, Windows: kunci Registry, FreeBSD: skrip rc |
| Lokasi log | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: file output launchd atau unified log, Windows: Event Viewer, FreeBSD: `/var/log/messages`; container dan PM2 di semua platform. |
| Supervisor | ✅ | ✅ | ✅ | ✅ | |
| Container | ✅ | ✅ | ✅ | ✅ | Docker (dengan Compose), Podman, nerdctl, Kubernetes (crictl), containerd; Colima di macOS dan Linux; Incus, LXC, dan LXD di Linux; jail di FreeBSD; `container` milik Apple di macOS. |
| Deteksi sesi SSH | ✅ | ✅ | ✅ | ✅ | Mendeteksi IP remote dan terminal. |
| Deteksi tmux/screen | ✅ | ✅ | ❌ | ✅ | Menampilkan nama sesi di sumber. |
| Deteksi jadwal | ✅ | ✅ | ❌ | ❌ | Linux: timer systemd, macOS: interval/kalender launchd. |
| Jumlah restart | ✅ | ⚠️ | ⚠️ | ⚠️ | Layanan systemd di Linux; container di mana pun Docker, Podman, nerdctl, atau Kubernetes berjalan. Di FreeBSD, hanya container Podman milik root yang dicari dengan `--container`. |
| Deteksi induk yang sudah keluar | ✅ | ✅ | ⚠️ | ✅ | Windows menandai putusnya rantai tetapi tidak memberi peringatan, karena launcher-nya memang rutin keluar. |
| Deteksi Snap/Flatpak | ✅ | ❌ | ❌ | ❌ | |
| **Kesehatan & Diagnostik** |
| Deteksi penggunaan CPU | ✅ | ✅ | ✅ | ✅ | |
| Deteksi penggunaan memori | ✅ | ✅ | ✅ | ✅ | |
| Deteksi status kesehatan | ✅ | ✅ | ✅ | ✅ | |
| File / Handle Terbuka | ✅ | ⚠️ | ⚠️ | ✅ | macOS dan Windows: hanya jumlahnya. |
| Kunci File | ✅ | ✅ | ❌ | ✅ | macOS: tanpa Full Disk Access, file di folder yang dilindungi privasi (Desktop, Documents, Downloads, iCloud), di volume lain, atau di sistem file jaringan tidak diperiksa; sebuah catatan menyebutkan jumlahnya. FreeBSD: 13.2 dan yang lebih baru. |
| Deteksi biner yang dihapus | ✅ | ✅ | ✅ | ✅ | Memberi peringatan jika executable tidak ada. |
| Peringatan capability | ✅ | ❌ | ❌ | ❌ | Memberi peringatan tentang capability berbahaya pada proses non-root. |
| Konteks keamanan | ✅ | ❌ | ✅ | ❌ | Linux: profil AppArmor atau konteks SELinux; Windows: integrity level (elevated, system, low). |
| **Konteks** |
| Deteksi repo/branch Git | ✅ | ✅ | ✅ | ✅ | |
| **Mode Interaktif (TUI)** |
| Tab Processes | ✅ | ✅ | ✅ | ✅ | |
| Tab Ports | ✅ | ✅ | ✅ | ✅ | |
| Tab Containers | ✅ | ✅ | ✅ | ✅ | |
| Tab Locks | ✅ | ✅ | ❌ | ✅ | Toggle (`a`) menampilkan semua file yang terbuka. |
| Detail Proses | ✅ | ✅ | ✅ | ✅ | |
| Aksi Proses | ✅ | ✅ | ✅ | ✅ | Windows: Terminate sama dengan Kill; Renice mengatur priority class. |

**Legenda:** ✅ Dukungan penuh | ⚠️ Dukungan sebagian/terbatas | ❌ Tidak tersedia

---

### 9.2 Catatan Izin Akses

#### Linux/FreeBSD

witr memeriksa direktori sistem yang mungkin memerlukan izin yang lebih tinggi.

Jika Anda tidak melihat informasi yang diharapkan, coba jalankan witr dengan sudo:

```bash
sudo witr [your arguments]
```

Di Linux tanpa root, untuk port yang dipegang oleh proses milik user lain, witr menunjukkan user pemiliknya tetapi tidak prosesnya, dan jika tidak ada proses yang dapat Anda lihat yang membuka sebuah file yang bukan milik Anda, witr menyatakan bahwa proses milik user lain mungkin sedang membukanya (exit `3`). FreeBSD menampilkan socket semua user tanpa root, kecuali jika `security.bsd.see_other_uids` atau `see_other_gids` bernilai 0, atau `see_jail_proc` bernilai 0 selagi ada jail yang berjalan: dalam hal itu witr menyatakan socket mana yang tidak dapat dilihatnya dan keluar dengan `2` (sudo dapat memeriksanya). Dengan root, port yang tidak dipegang proses apa pun dilaporkan sebagai tidak ditemukan (exit `2`): di WSL, biasanya itu adalah proses di distro lain, karena semua distro berbagi satu jaringan. Container Podman dan nerdctl rootless adalah milik user yang menjalankannya: di bawah `sudo`, witr menanyakan runtime milik user tersebut selain milik root, dan sebagai root tanpa `sudo`, witr menanyakan runtime milik setiap user yang sedang menjalankan container rootless. Di FreeBSD, tempat Podman tidak memiliki mode rootless, witr menjalankan Podman hanya sebagai root.

Di dalam container, root biasanya berjalan tanpa `CAP_SYS_PTRACE`, sehingga Linux menyembunyikan detail proses milik user lain darinya, sama seperti dari siapa pun; witr lalu menyebutkan capability tersebut alih-alih sudo (exit `3`). Jalankan container dengan `--cap-add SYS_PTRACE` agar witr dapat melihat setiap proses.

#### macOS

Beberapa operasi mungkin memerlukan izin yang lebih tinggi:

```bash
sudo witr [your arguments]
```

Catatan: Karena System Integrity Protection (SIP) di macOS, beberapa detail proses sistem mungkin tidak dapat diakses bahkan dengan sudo.

Tanpa root, witr membaca sendiri tabel socket macOS, sehingga ia dapat melihat listener milik semua user. macOS 27 menyembunyikannya dari salinan witr yang hanya ditandatangani secara ad-hoc atau self-signed (salinan hasil `go install` atau `go build`, atau yang ditandatangani ulang), dari salinan yang dijalankan di bawah program yang ditandatangani secara ad-hoc (seperti tmux hasil build Homebrew), dan dari build Intel yang berjalan di bawah Rosetta (gunakan build arm64); witr lalu menyatakan bahwa socket milik user lain disembunyikan (exit `3`). macOS juga merahasiakan environment milik programnya sendiri (seperti `/bin/zsh`), dan `--env` akan memberi tahu hal itu.

#### Menjalankan witr sebagai root (Linux, macOS, FreeBSD)

Sebagai root, witr menjalankan program pembantu seperti `docker`, `crictl`, atau `tmux` sebagai root hanya dari folder yang hanya dapat diubah oleh root, dan melewati salinan yang ada di folder Homebrew atau di folder home Anda. Jika tidak ada salinan seperti itu, witr menjalankannya sebagai user yang menjalankan `sudo` (dan tanpa `sudo`, tidak menjalankannya sama sekali). Di Mac, artinya `docker` milik Docker Desktop berjalan sebagai Anda di bawah `sudo`, dan di situlah container Anda berada.

Jangan izinkan siapa pun menjalankan witr dengan `sudo` tanpa kata sandi kecuali Anda memercayai mereka dengan akses root: mode interaktifnya dapat menghentikan atau menjeda proses apa pun.

#### Windows

Untuk melihat detail proses milik user lain dan layanan sistem, jalankan terminal sebagai **Administrator**.

```powershell
# Jalankan di PowerShell sebagai Administrator
.\witr.exe [your arguments]
```

Windows tidak memberi tahu apakah sebuah socket UDP terhubung, sehingga socket UDP pada port 49152 ke atas, yaitu rentang yang diberikan Windows kepada klien, tidak dihitung sebagai listening (tidak ada peringatan interface publik, dan tidak cocok dengan `witr all --listening`).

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
