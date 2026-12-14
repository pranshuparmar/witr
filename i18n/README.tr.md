<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · **Türkçe** · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Bu belge, referans kabul edilen ve daha güncel olabilecek [İngilizce README](../README.md) dosyasının çevirisidir.</sub>

# witr

### Bu neden çalışıyor?
Herhangi bir süreci, portu, konteyneri veya dosyayı geriye doğru izleyip onu başlatan zinciri tam olarak bulun.<br>
Tek komut, makine tarafından okunabilir JSON ya da [etkileşimli bir TUI](#5-etkileşimli-mod-tui).

[![Son Sürüm](https://img.shields.io/github/v/release/pranshuparmar/witr?label=Latest%20Release&style=flat-square)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr) [![Platformlar](https://img.shields.io/badge/platforms-linux%20%7C%20macos%20%7C%20windows%20%7C%20freebsd-blue?style=flat-square)](#9-platform-desteği) <br> [![Paket Yöneticileri](https://img.shields.io/badge/Package%20Managers-brew%20|%20conda%20|%20aur%20|%20winget%20|%20npm%20|%20ports%20|%20...%20-blue?style=flat-square)](https://repology.org/project/witr/versions)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift'te pranshuparmar/witr" width="250" height="55" /></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift'te ayın #1 Go deposu" width="250" height="55" /></a><br>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News'te ayın #1 Show HN gönderisi, Aralık 2025" width="250" height="55" /></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Bu neden çalışıyor? Süreci, portu, konteyneri veya dosyayı izleyin. | Product Hunt" width="250" height="54" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

🖥️ [**`witr all`**](#69-tüm-süreçler-witr-all) ile tüm süreçler &nbsp;·&nbsp; 🤖 [**Yapay zeka ajanları**](#3-witrı-yapay-zeka-kodlama-ajanlarıyla-kullanma) için JSON ve beceri &nbsp;·&nbsp; ⚙️ [**GitHub Actions**](#4-witrı-github-actionsta-kullanma) için setup-witr

### 🎮 [**witr'ı tarayıcınızda deneyin →**](https://pranshuparmar.github.io/witr/?lang=tr)
*Simüle edilmiş bir Linux makinesini rehberli bir eğitimle ya da serbest modda kendi başınıza inceleyin; kurulum gerekmez.*

<a href="https://pranshuparmar.github.io/witr/?lang=tr"><img width="1232" alt="witr'ın etkileşimli TUI'si, dinleyen her süreci ve onu neyin çalışır tuttuğunu açıklayan witr all --listening --summary --tree ve bir portu PM2 üzerinden node'a kadar izleyen witr --port 5000 --short" src="https://github.com/user-attachments/assets/4cfd8662-eeff-4263-b965-61df5e9b0f36" /></a>

</div>

---

<div align="center">

[**Amaç**](#1-amaç) • [**Kurulum**](#2-kurulum) • [**Yapay Zeka Ajanları**](#3-witrı-yapay-zeka-kodlama-ajanlarıyla-kullanma) • [**GitHub Actions**](#4-witrı-github-actionsta-kullanma) • [**TUI**](#5-etkileşimli-mod-tui)
<br>
[**Örnekler**](#6-örnek-çıktılar) • [**Bayraklar**](#7-bayraklar-ve-seçenekler) • [**Çıktı Davranışı**](#8-çıktı-davranışı) • [**Platformlar**](#9-platform-desteği) • [**Sponsorlar**](#10-sponsorlar)

</div>

---

## 1. Amaç

**witr** tek bir soruyu yanıtlamak için var:

> **Bu neden çalışıyor?**

Bir sistemde bir şey çalışıyorsa, bu ister bir süreç, ister bir servis, ister bir porta bağlı herhangi bir şey olsun, bunun her zaman bir nedeni vardır. Bu neden çoğu zaman dolaylıdır, kolayca görülmez ya da denetleyiciler (supervisor), konteynerler, servisler veya kabuklar gibi birden fazla katmana dağılmıştır.

Mevcut araçlar (`ps`, `top`, `lsof`, `ss`, `systemctl`, `docker ps`) durumu ve meta verileri gösterir. _Neyin_ çalıştığını gösterirler, ama _neden_ çalıştığını kullanıcının, farklı araçların çıktılarını elle birbirine bağlayarak çıkarmasına bırakırlar.

**witr** bu nedenselliği açıkça ortaya koyar. Portların, servislerin, konteynerlerin ve dosyaların hepsi sonunda bir **PID**'ye çıkar ve witr şu soruları yanıtlar:

1. Ne çalışıyor?
2. Nasıl başladı?
3. Onu ne çalışır durumda tutuyor?
4. Hangi bağlama ait?
5. Bu sistemde başka neler çalışıyor ve neden?

Yanıt; insanların okuyabileceği tek bir rapor, betikler ve yapay zeka ajanları için JSON ya da **etkileşimli bir TUI gösterge paneli** olarak gelir.

```bash
witr node                 # bu node süreci neden çalışıyor?
witr --port 8080          # 8080 portunu ne tutuyor ve neden?
witr --pid 1234 --tree    # ataları ve alt süreçleri, ağaç olarak
witr --container redis    # bir konteyner: Docker, Podman, Kubernetes ve dahası
witr all --summary --tree # makinedeki tüm süreçler ve her birinin neden çalıştığı
witr --port 8080 --json   # aynı yanıt, betikler ve yapay zeka ajanları için
witr                      # her şeye etkileşimli TUI'de göz atın
```

> 📖 witr'ın nasıl ortaya çıktığını merak mı ediyorsunuz? [Hikâyesini okuyun](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

---

## 2. Kurulum

witr; Linux, macOS, FreeBSD ve Windows için tek bir statik ikili dosya olarak dağıtılır. 0.4.0'dan itibaren, bir sürümün `SHA256SUMS` dosyasında listelenen her dosya ayrıca bir [derleme kanıtı](https://github.com/pranshuparmar/witr/attestations) (build attestation) taşır: dosyayı witr'ın kendi sürüm iş akışının derlediğine dair imzalı bir kayıt. Nasıl kontrol edileceği [Elle Kurulum](#23-kaynak-koddan-ve-elle-kurulum) bölümünde gösterilir.

Ayrıca birçok dağıtım ve paket yöneticisi tarafından paketlenir (güncel durumu [Repology](https://repology.org/project/witr/versions) üzerinde görebilirsiniz); topluluk paketleri GitHub sürümlerinin gerisinde kalabilir.

> [!TIP]
> Bir paket yöneticisi (Homebrew, Conda, Winget vb.) kullanıyorsanız, güncellemeleri kolaylaştırmak için witr'ı onunla kurmanızı öneririz. Aksi hâlde başlamanın en hızlı yolu kurulum betiğidir.

---

### 2.1 Hızlı Kurulum

#### Unix (Linux, macOS ve FreeBSD)

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

<details>
<summary>Betik Ayrıntıları</summary>

Betik şunları yapar:
- İşletim sisteminizi algılar (`linux`, `darwin` veya `freebsd`)
- CPU mimarinizi algılar (`amd64`, `arm64` veya Linux'ta `loong64`)
- En son yayımlanan ikili dosyayı ve man sayfalarını indirir
- Bunları sürümün `SHA256SUMS` dosyasıyla doğrular, eşleşmezlerse durur
- İkili dosyayı `/usr/local/bin/witr` konumuna kurar
- Man sayfalarını (`witr.1` ve her alt komut için bir tane, örneğin `witr-all.1`) `/usr/local/share/man/man1/` dizinine kurar

FreeBSD'de betik, temel sistemde bulunmayan `bash` ve `curl` araçlarına ihtiyaç duyar: önce `pkg install bash curl` komutunu çalıştırın ya da witr'ı `pkg install witr` ile kurun (aşağıda).

Başka bir yere, örneğin `~/.local` dizinine kurmak için (sudo gerekmez) `INSTALL_PREFIX` değişkenini `bash` komutuna verin:

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | INSTALL_PREFIX="$HOME/.local" bash
```

</details>

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

<details>
<summary>Betik Ayrıntıları</summary>

Betik şunları yapar:
- CPU mimarinizi algılar (`amd64` veya `arm64`)
- En son sürümün zip dosyasını indirir
- Bunu sürümün `SHA256SUMS` dosyasıyla doğrular, eşleşmezse durur
- `witr.exe` dosyasını `%LocalAppData%\witr\bin` dizinine çıkarır
- Bu dizini kullanıcı `PATH` değişkeninize ekler

</details>

---

### 2.2 Paket Yöneticileri

<details>
<summary><strong>APT (Debian, Ubuntu ve Türevleri)</strong> <a href="https://packages.debian.org/sid/witr"><img src="https://repology.org/badge/version-for-repo/debian_unstable/witr.svg?style=flat-square" alt="Debian"></a></summary>
<br>


**witr**'ı resmî Debian ve Ubuntu depolarından (Ubuntu 26.04+, Debian sid ve sonrası) ve Kali Linux, Devuan, Raspbian gibi türev dağıtımlardan kurabilirsiniz:

```bash
sudo apt install witr
```
</details>

<details>
<summary><strong>Homebrew (macOS ve Linux)</strong> <a href="https://formulae.brew.sh/formula/witr"><img src="https://img.shields.io/homebrew/v/witr?style=flat-square" alt="Homebrew"></a></summary>
<br>


**witr**'ı macOS veya Linux'ta [Homebrew](https://brew.sh/) ile kurabilirsiniz:

```bash
brew install witr
```
</details>

<details>
<summary><strong>MacPorts (macOS)</strong> <a href="https://ports.macports.org/port/witr/"><img src="https://repology.org/badge/version-for-repo/macports/witr.svg?style=flat-square" alt="MacPorts"></a></summary>
<br>


**witr**'ı macOS'ta [MacPorts](https://www.macports.org/) ile kurabilirsiniz:

```bash
sudo port install witr
```
</details>

<details>
<summary><strong>Conda (macOS, Linux ve Windows)</strong> <a href="https://anaconda.org/conda-forge/witr"><img src="https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square" alt="Conda"></a></summary>
<br>


**witr**'ı macOS, Linux ve Windows'ta [conda](https://docs.conda.io/en/latest/), [mamba](https://mamba.readthedocs.io/en/latest/) veya [pixi](https://pixi.prefix.dev/latest/) ile kurabilirsiniz:

```bash
conda install -c conda-forge witr
# ya da mamba ile
mamba install -c conda-forge witr
# ya da pixi ile
pixi global install witr
```
</details>

<details>
<summary><strong>Arch Linux (AUR)</strong> <a href="https://aur.archlinux.org/packages/witr-bin"><img src="https://img.shields.io/aur/version/witr-bin?style=flat-square" alt="AUR"></a></summary>
<br>


Arch Linux ve türevlerinde [AUR paketinden](https://aur.archlinux.org/packages/witr-bin) kurun:

```bash
yay -S witr-bin
# ya da paru ile
paru -S witr-bin
# veya tercih ettiğiniz AUR yardımcısını kullanın
```
</details>

<details>
<summary><strong>Winget (Windows)</strong> <a href="https://winstall.app/apps/PranshuParmar.witr"><img src="https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square" alt="Winget"></a></summary>
<br>


**witr**'ı [winget](https://learn.microsoft.com/en-us/windows/package-manager/winget/) ile kurabilirsiniz:

```powershell
winget install -e --id PranshuParmar.witr
```
</details>

<details>
<summary><strong>NPM (Platformlar arası)</strong> <a href="https://www.npmjs.com/package/@pranshuparmar/witr"><img src="https://img.shields.io/npm/v/@pranshuparmar/witr?label=npm&color=blue&style=flat-square" alt="NPM"></a></summary>
<br>

**witr**'ı [npm](https://www.npmjs.com/package/@pranshuparmar/witr) ile kurabilirsiniz:

```bash
npm install -g @pranshuparmar/witr
```
</details>

<details>
<summary><strong>FreeBSD Ports</strong> <a href="https://www.freshports.org/sysutils/witr/"><img src="https://repology.org/badge/version-for-repo/freebsd/witr.svg?style=flat-square" alt="FreeBSD Port"></a></summary>
<br>


**witr**'ı FreeBSD'de [FreshPorts'taki porttan](https://www.freshports.org/sysutils/witr/) kurabilirsiniz:

```bash
pkg install witr
# veya
pkg install sysutils/witr
```

Ya da Ports'tan derleyin:

```bash
cd /usr/ports/sysutils/witr/
make install clean
```
</details>

<details>
<summary><strong>Chocolatey (Windows)</strong> <a href="https://community.chocolatey.org/packages/witr"><img src="https://img.shields.io/chocolatey/v/witr?style=flat-square" alt="Chocolatey"></a></summary>

<br>


**witr**'ı [Chocolatey](https://community.chocolatey.org) ile kurabilirsiniz:

```powershell
choco install witr
```
</details>

<details>
<summary><strong>Scoop (Windows)</strong> <a href="https://scoop.sh/#/apps?q=witr"><img src="https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square" alt="Scoop"></a></summary>
<br>


**witr**'ı [Scoop](https://scoop.sh) ile kurabilirsiniz:

```powershell
scoop install main/witr
```
</details>

<details>
<summary><strong>AOSC OS</strong> <a href="https://packages.aosc.io/packages/witr"><img src="https://repology.org/badge/version-for-repo/aosc/witr.svg?style=flat-square" alt="AOSC OS"></a></summary>
<br>


**witr**'ı [AOSC OS deposundan](https://packages.aosc.io/packages/witr) kurabilirsiniz:

```bash
oma install witr
```
</details>

<details>
<summary><strong>GNU Guix</strong> <a href="https://packages.guix.gnu.org/packages/witr/"><img src="https://repology.org/badge/version-for-repo/gnuguix/witr.svg?style=flat-square" alt="GNU Guix"></a></summary>
<br>


**witr**'ı [GNU Guix deposundan](https://packages.guix.gnu.org/packages/witr/) kurabilirsiniz:

```bash
guix install witr
```
</details>

<details>
<summary><strong>Nixpkgs (NixOS ve Nix)</strong> <a href="https://search.nixos.org/packages?channel=unstable&show=witr&query=witr"><img src="https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?style=flat-square" alt="Nixpkgs"></a></summary>
<br>

**witr**'ı [nixpkgs](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) üzerinden kurabilirsiniz:

```bash
# Geçici bir kabukta deneyin
nix-shell -p witr

# Ya da profilinize kurun
nix profile install nixpkgs#witr
```

NixOS'ta sistem yapılandırmanıza ekleyin:

```nix
environment.systemPackages = [ pkgs.witr ];
```
</details>

<details>
<summary><strong>Gentoo (gentoo-zh overlay)</strong></summary>
<br>


Gentoo'da **witr**, [gentoo-zh](https://github.com/microcai/gentoo-zh) topluluk overlay'inde ([paket](https://github.com/microcai/gentoo-zh/tree/master/sys-process/witr)) bulunur ve kaynak koddan derlenir:

```bash
eselect repository enable gentoo-zh
emaint sync -r gentoo-zh
emerge --ask sys-process/witr
```

Test (testing) olarak işaretlenmiştir; kararlı bir sistemde önce bunu kabul edin:

```bash
echo "sys-process/witr" >> /etc/portage/package.accept_keywords/witr
```
</details>

<details>
<summary><strong>Uniget (Linux)</strong> <a href="https://github.com/uniget-org/tools/tree/main/tools/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=uniget&style=flat-square&color=blue" alt="Uniget"></a></summary>
<br>

**witr**'ı [uniget](https://uniget.dev/) ile kurabilirsiniz:

```bash
uniget install witr
```
</details>

<details>
<summary><strong>Aqua (macOS, Linux ve Windows)</strong> <a href="https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr"><img src="https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Faquaproj%2Faqua-registry%2Fmain%2Fpkgs%2Fpranshuparmar%2Fwitr%2Fpkg.yaml&query=%24.packages%5B0%5D.name&label=aqua&style=flat-square&color=blue" alt="Aqua"></a></summary>
<br>

**witr**'ı [aqua](https://aquaproj.github.io/) ile kurabilirsiniz:

```bash
# Paketi ekleyin
aqua g -i pranshuparmar/witr

# aqua.yaml dosyasında listelenen paketleri kurun
aqua i
```
</details>

<details>
<summary><strong>Brioche (Linux)</strong> <a href="https://github.com/brioche-dev/brioche-packages/tree/main/packages/witr"><img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fbrioche-dev%2Fbrioche-packages%2Fmain%2Fpackages%2Fwitr%2Fproject.bri&search=version%3A%20%22(%5B%5E%22%5D%2B)%22&replace=v%241&label=brioche&color=blue&style=flat-square" alt="Brioche"></a></summary>
<br>

**witr**'ı [brioche](https://brioche.dev/) ile kurabilirsiniz:

```bash
brioche install -r witr
```
</details>

<details>
<summary><strong>Mise (macOS, Linux ve Windows)</strong> <a href="https://github.com/jdx/mise/blob/main/registry/witr.toml"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=mise&style=flat-square" alt="Mise"></a></summary>
<br>

**witr**'ı [mise](https://mise.jdx.dev/) ile kurabilirsiniz:

```bash
mise use -g witr
# 2026.7.18'den eski mise sürümlerinde
mise use -g github:pranshuparmar/witr
```
</details>

<details>
<summary><strong>pkgx (macOS ve Linux)</strong> <a href="https://github.com/pkgxdev/pantry/tree/main/projects/github.com/pranshuparmar/witr"><img src="https://img.shields.io/github/v/release/pranshuparmar/witr?label=pkgx&style=flat-square" alt="pkgx"></a></summary>
<br>

**witr**'ı [pkgx](https://pkgx.sh/) ile gelen `pkgm` aracıyla kurabilirsiniz:

```bash
pkgm install witr
```
</details>

<details>
<summary><strong>Hazır Paketler (deb, rpm, apk)</strong></summary>
<br>

**witr**, başlıca Linux dağıtımları için yerel paketler sunar: [GitHub sürümler sayfasında](https://github.com/pranshuparmar/witr/releases/latest) amd64, arm64 ve loong64 için `.deb`, `.rpm` ve `.apk` dosyaları bulunur. Dosya adları sürümü içerdiğinden bu komutlar en son paketi sürümün `SHA256SUMS` dosyasında bulur ve indirilen dosyayı onunla doğrular:

```bash
FORMAT=deb   # deb, rpm veya apk
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS
PKG=$(grep -o "witr-[^ ]*-linux-${ARCH}\.${FORMAT}\$" SHA256SUMS)
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/${PKG}" -o "${PKG}"
grep " ${PKG}\$" SHA256SUMS | sha256sum -c -
```

Ardından kurun:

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

### 2.3 Kaynak Koddan ve Elle Kurulum

<details>
<summary><strong>Go (platformlar arası)</strong></summary>
<br>

En son sürümü doğrudan kaynak koddan kurabilirsiniz:

```bash
go install github.com/pranshuparmar/witr/cmd/witr@latest
```

Go 1.26 veya üstü gerekir. Komut `witr`'ı `$(go env GOBIN)` dizinine, bu ayarlı değilse `$(go env GOPATH)/bin` dizinine koyar; bu dizin `PATH` değişkeninizde olmalıdır.
</details>

<details>
<summary><strong>Elle Kurulum</strong></summary>
<br>

Elle kurmayı tercih ediyorsanız, platformunuz için şu basit adımları izleyin:

**Unix (Linux, macOS, FreeBSD)**

```bash
# 1. İşletim sistemini ve mimariyi belirleyin
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
[ "$ARCH" = "x86_64" ] && ARCH="amd64"
[ "$ARCH" = "aarch64" ] && ARCH="arm64"
[ "$ARCH" = "loongarch64" ] && ARCH="loong64"

# 2. İkili dosyayı SHA256SUMS'taki adıyla indirin, SHA256SUMS dosyasını da indirin
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/witr-${OS}-${ARCH}" -o "witr-${OS}-${ARCH}"
curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -o SHA256SUMS

# 3. Sağlama toplamını doğrulayın (isteğe bağlı; çıktıda OK yazmıyorsa burada durun)
grep " witr-${OS}-${ARCH}\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi
# GitHub CLI ile, dosyayı witr'ın sürüm iş akışının derlediğini de doğrulayın (witr 0.4.0 ve sonrası)
gh attestation verify "witr-${OS}-${ARCH}" --repo pranshuparmar/witr

# 4. Yeniden adlandırın ve kurun
mv "witr-${OS}-${ARCH}" witr
chmod +x witr
sudo mkdir -p /usr/local/bin
sudo mv witr /usr/local/bin/witr

# 5. Man sayfalarını kurun (isteğe bağlı): witr.1 ve her alt komut için bir tane, örneğin witr-all.1
sudo mkdir -p /usr/local/share/man/man1
for name in $(awk '$2 ~ /^witr(-[a-z0-9-]+)?\.1$/ { print $2 }' SHA256SUMS); do
  curl -fsSL "https://github.com/pranshuparmar/witr/releases/latest/download/$name" -o "$name" &&
    grep " $name\$" SHA256SUMS | if command -v sha256sum >/dev/null; then sha256sum -c -; else shasum -a 256 -c -; fi &&
    sudo install -m 644 "$name" "/usr/local/share/man/man1/$name" && rm "$name"
done

# 6. Temizlik
rm SHA256SUMS
```

**Windows (PowerShell)**

```powershell
# 1. Mimariyi belirleyin
if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
    $ZipName = "witr-windows-amd64.zip"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
    $ZipName = "witr-windows-arm64.zip"
} else {
    throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
}

# 2. Zip dosyasını indirin
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/$ZipName" -OutFile "witr.zip"

# 3. Sağlama toplamını doğrulayın (isteğe bağlı; çıktıda OK yazmıyorsa burada durun)
Invoke-WebRequest -Uri "https://github.com/pranshuparmar/witr/releases/latest/download/SHA256SUMS" -OutFile "SHA256SUMS"
$hash = Get-FileHash -Algorithm SHA256 .\witr.zip
$expected = Select-String -Path .\SHA256SUMS -Pattern $ZipName -SimpleMatch
if ($expected -and $hash.Hash.ToLower() -eq $expected.Line.Split(' ')[0]) { Write-Host "Checksum OK" } else { throw "Checksum mismatch: don't install this download" }
# GitHub CLI ile, dosyayı witr'ın sürüm iş akışının derlediğini de doğrulayın (witr 0.4.0 ve sonrası)
gh attestation verify .\witr.zip --repo pranshuparmar/witr

# 4. Zip dosyasını ayrı bir klasöre çıkarın
Expand-Archive -Path "witr.zip" -DestinationPath ".\witr-zip" -Force

# 5. Yerel bin dizinine kurun
$InstallDir = "$env:LocalAppData\witr\bin"
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Move-Item .\witr-zip\witr.exe $InstallDir\witr.exe -Force

# 6. Kullanıcı Path değişkenine ekleyin (kalıcı)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    $env:Path += ";$InstallDir"
    Write-Host "Added to Path. You may need to restart PowerShell."
}

# 7. Temizlik
Remove-Item witr.zip, SHA256SUMS
Remove-Item -Recurse .\witr-zip
```
</details>

---

### 2.4 Kurulum Yapmadan Çalıştırma

<details>
<summary><strong>Nix</strong></summary>
<br>

Nix kullanıyorsanız **witr**'ı nixpkgs'teki hazır paketle kurmadan çalıştırabilirsiniz:

```bash
nix run nixpkgs#witr -- --help
```

Ya da witr'ın kendi flake'iyle kaynak koddan derleyebilirsiniz:

```bash
nix run github:pranshuparmar/witr -- --help
```

Bunun yerine flake'in derlemesini man sayfaları ve kabuk tamamlamalarıyla birlikte profilinize kurmak için:

```bash
nix profile install github:pranshuparmar/witr
```

</details>

<details>
<summary><strong>Pixi</strong></summary>
<br>

[pixi](https://pixi.prefix.dev/latest/) kullanıyorsanız witr'ı Linux, macOS veya Windows'ta kurmadan çalıştırabilirsiniz:

```bash
pixi exec witr --help
```
</details>

<details>
<summary><strong>pkgx</strong></summary>
<br>

[pkgx](https://pkgx.sh/) kullanıyorsanız witr'ı macOS veya Linux'ta kurmadan çalıştırabilirsiniz:

```bash
pkgx witr --help
```
</details>

---

### 2.5 Diğer Görevler

<details>
<summary><strong>Kurulumu Doğrulama</strong></summary>
<br>

```bash
witr --version
man witr    # Linux, macOS ve FreeBSD
```
</details>

<details>
<summary><strong>Kabuk Tamamlamaları</strong></summary>
<br>

`witr`; alt komutlarını ve bayraklarını, `--pid` ile `--parent` için çalışan PID'leri, `--port` için dinleyen portları ve `witr all --source` değerlerini tamamlar. deb, rpm ve apk paketleri, Homebrew ve Nix flake'i Bash, Zsh ve Fish için tamamlama betiklerini kurar; aksi hâlde kabuğunuza uygun satırı ekleyin:

**Bash** (`bash-completion` paketi gerekir; macOS'ta Zsh'yi ya da Homebrew'dan kurulan `bash`'i `bash-completion@2` ile kullanın)
```bash
echo 'eval "$(witr completion bash)"' >> ~/.bashrc
source ~/.bashrc
```

**Zsh**

İlk satır `compinit`'i etkinleştirir; `~/.zshrc` dosyanız bunu zaten çalıştırıyorsa bu satırı atlayın.

```zsh
echo 'autoload -Uz compinit && compinit' >> ~/.zshrc
echo 'eval "$(witr completion zsh)"' >> ~/.zshrc
source ~/.zshrc
```

**Fish**
```fish
witr completion fish | source
# Kalıcı hâle getirmek için:
witr completion fish > ~/.config/fish/completions/witr.fish
```

**PowerShell**
```powershell
witr completion powershell | Out-String | Invoke-Expression
# Kalıcı hâle getirmek için yukarıdaki satırı $PROFILE dosyanıza ekleyin
```
</details>

<details>
<summary><strong>Kaldırma</strong></summary>
<br>

Bir paket yöneticisiyle (Homebrew, Conda vb.) kurduysanız lütfen o paket yöneticisinin kaldırma komutunu kullanın (örneğin `brew uninstall witr`).

Betikle veya elle kurulmuş **witr**'ı tamamen kaldırmak için:

**Unix (Linux, macOS, FreeBSD)**

```bash
sudo rm -f /usr/local/bin/witr
sudo sh -c 'rm -f /usr/local/share/man/man1/witr.1 /usr/local/share/man/man1/witr-*.1'
```

`INSTALL_PREFIX` ile kurduysanız `/usr/local` yerine o klasörü kullanın (klasör size aitse `sudo` olmadan).

**Windows**

```powershell
Remove-Item -Recurse -Force "$env:LocalAppData\witr"

# Kurulum dizinini kullanıcı PATH değişkeninizden kaldırın
$InstallDir = "$env:LocalAppData\witr\bin"
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
[Environment]::SetEnvironmentVariable("Path", (($UserPath -split ';') | Where-Object { $_ -and $_ -ne $InstallDir }) -join ';', "User")
```
</details>

---

## 3. witr'ı Yapay Zeka Kodlama Ajanlarıyla Kullanma

Yapay zeka kodlama ajanları (Claude Code, Codex, Cursor ve diğerleri) sık sık zaten kullanımda olan portlarla, geride unutulmuş geliştirme sunucularıyla ve kafa karıştırıcı konteynerlerle karşılaşır; bunları da `lsof`, `ps`, `netstat` ve `docker ps` komutlarını art arda zincirleyerek aşmaya çalışır. witr aynı soruları tek komutla yanıtlar ve iki özelliği sayesinde bir ajan onu kolayca kullanabilir:

- **`--json`** tam raporu (süreç, ata zinciri, onu başlatan kaynak ve varsa uyarılar), başarısız bir aramayı ise `{Target, Error}` olarak yazdırır. `witr all --json` aynısını tüm süreçler için tek seferde ya da bir adla veya filtreyle eşleşen her süreç için yapar. Tüm biçimler [8.3 JSON Çıktısı](#83-json-çıktısı) bölümünde listelenir.
- **Çıkış kodları**, hiçbir metni ayrıştırmaya gerek bırakmadan ne olduğunu söyler (bkz. [8.1 Çıkış Kodları](#81-çıkış-kodları)). `1` çıkış kodu, sürecin bulunduğu ve uyarıları olduğu anlamına gelir; bir hata değildir.

Projenizin ajan talimatlarına (`AGENTS.md`, `CLAUDE.md` veya benzeri) bunun gibi kısa bir not ekleyin:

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

### Resmî ajan becerisi

Daha kapsamlı yönlendirme için resmî beceriyi (skill) kurun: bu beceri ajana duruma hangi komutun uyduğunu, JSON çıktısını ve çıkış kodlarını nasıl okuyacağını ve witr'ın bulduğu bir şeyi durdurmadan önce size sorması gerektiğini söyler. `witr` ikili dosyasının yine de kurulu olması gerekir.

- **Claude Code:** önce `/plugin marketplace add pranshuparmar/witr`, ardından `/plugin install witr@witr` komutunu çalıştırın.
- **Agent Skills'i okuyan diğer ajanlar veya elle kurulum:** [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) klasörünü ajanın skills klasörüne kopyalayın (Claude Code için `~/.claude/skills/`).

---

## 4. witr'ı GitHub Actions'ta Kullanma&nbsp;[![setup-witr action](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square)](https://github.com/marketplace/actions/setup-witr)

CI işleri çoğu zaman witr'ın tek komutla açıklayabildiği nedenlerle başarısız olur: bir servis konteynerinin ya da önceki bir adımın çalışır hâlde bıraktığı bir sunucunun zaten tuttuğu bir port, kendi barındırdığınız bir runner'da birikip duran süreçler veya beklenmedik bir şey başlatan bir derleme.

[setup-witr](https://github.com/pranshuparmar/setup-witr), witr'ı Linux, macOS ve Windows runner'larına sürümün sağlama toplamlarıyla ve 0.4.0'dan itibaren derleme kanıtlarıyla (build attestations) doğrulayarak kurar. Örneğin bir adım başarısız olduğunda meşgul bir portu açıklamak için:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true`, witr'ın kendi çıkış kodunun adımı başarısız saymasını önler (bkz. [8.1 Çıkış Kodları](#81-çıkış-kodları)).

Kendi barındırdığınız bir runner'da `witr all`, bir işin çalışır hâlde bıraktığı her şeyi ve her sürecin neden hâlâ orada olduğunu listeler. Çalıştığı her durumda 0 ile çıktığı için `|| true` gerektirmez:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: ./integration-tests.sh

  - name: List what this job left running
    if: always()
    run: witr all --user "$(id -un)" --since 30m --short
```

setup-witr'ın README dosyasında, işin sonuçlarıyla birlikte tüm süreçlerin anlık görüntüsünü saklamak gibi başka tarifler de bulunur.

---

## 5. Etkileşimli Mod (TUI)

`witr`'ı argümansız ya da `-i` ile çalıştırdığınızda süreçler, portlar, konteynerler ve dosya kilitleri için sekmeleri olan canlı bir terminal gösterge paneli açılır (Windows'ta Locks sekmesi yoktur). Paneli belirli bir hedefe odaklanmış olarak açmak için komuta o hedefi ekleyin: `witr -i -p 1234` o PID'yi seçer, `witr -i nginx` süreç listesini filtreler; `-o 5432`, `-c web` veya `-f /path` ise Ports, Containers veya Locks sekmesini o hedefe göre filtrelenmiş olarak açar.

### Temel Özellikler:
- **Processes sekmesi**: Tüm süreçlerin canlı, sıralanabilir ve filtrelenebilir listesi; vurgulanan sürecin ataları yan panelde gösterilir.
- **Ports sekmesi**: Dinleyen (ya da `a` ile tüm) portlar; sahibi olan süreçler yan panelde gösterilir. Enter, sahip süreci ya da portun yayımlandığı konteyneri açar.
- **Containers sekmesi**: witr'ın bulduğu tüm çalışma zamanlarındaki (Docker, Podman, nerdctl, Kubernetes, Incus, LXC, LXD, FreeBSD jail'leri, Apple'ın `container` aracı) çalışan konteynerler tek listede; her birinin bir ayrıntı görünümü vardır.
- **Locks sekmesi**: Sistem genelindeki dosya kilitleri; `a` tüm açık dosyaları da ekler. Bir not, taramanın neleri kapsayamadığını söyler; örneğin sudo olmadan diğer kullanıcıların kilitleri.
- **Süreç ayrıntıları**: Tam ata ağacı, alt süreçler, ortam değişkenleri, çalışma dizini, soketler, açık dosyalar ve dahası.
- **Süreç eylemleri**: Listeden veya ayrıntılardan (`a`) süreci öldürme (kill), sonlandırma (terminate), duraklatma, sürdürme ya da önceliğini değiştirme (renice); onay ekranı önce hedeflenen süreci tam olarak adlandırır. witr kendisine ya da altında çalıştığı kabuğa, `sudo`'ya, tmux'a veya terminale dokunmaz.
- **Uyarlanabilir tema**: Renkler açık veya koyu terminal arka planına uyum sağlar; `NO_COLOR` veya `--no-color` renkleri kapatır.
- **Otomatik yenileme**: Her sekme kendiliğinden, 3 saniyede bir yenilenir; sistem yük altındayken daha seyrek yenilenir.

### Tuşlar

| Nerede | Tuşlar |
|-------|------|
| Her yerde | `1`–`4` sekmeler arasında geçiş yapar (Windows'ta `1`–`3`); `/` geçerli sekmede arama yapar (Enter veya Esc arama kutusundan çıkar); `q` veya Esc programdan çıkar, Ctrl+C ise her durumda çıkar |
| Listeler | ↑/↓ hareket eder; Enter vurgulanan süreci, bir portun sahibini veya bir konteyneri açar; Tab, Shift+Tab, ←/→ veya `h`/`l` liste ile yan paneli arasında geçiş yapar (Processes ve Ports sekmeleri); `a` eylemleri açar (Processes), LISTEN/ALL arasında geçiş yapar (Ports) ya da tüm açık dosyaları gösterip gizler (Locks) |
| Sıralama (tersine çevirmek için tekrar basın) | Processes: `p` PID, `n` ad, `u` kullanıcı, `c` CPU, `m` bellek, `t` başlangıç zamanı · Ports: `p` port, `t` protokol, `n` adres, `s` durum · Containers: `i` ID, `n` ad, `r` çalışma zamanı, `g` imaj, `s` durum · Locks: `p` PID, `n` süreç, `t` tür, `m` mod, `f` yol |
| Süreç ayrıntıları | ↑/↓ kaydırır; ←/→, `h`/`l` veya Tab ayrıntılar ile ortam değişkenleri arasında geçiş yapar; `a` eylemleri açar; Esc, `q` veya Backspace geri döner |
| Eylemler (`a`'dan sonra) | `k` kill, `t` terminate, `p` pause, `r` resume, `n` renice; ardından `y` onaylar, `n` veya Esc iptal eder. Renice bunun yerine bir nice değeri ister (−20 ile 19 arası): Enter uygular, Esc iptal eder |

Fare de çalışır: seçmek için bir satıra tıklayın, açmak için çift tıklayın, sıralamak için bir sütun başlığına tıklayın ve tekerlekle kaydırın.

---

## 6. Örnek Çıktılar

> 💡 Yaparak öğrenmeyi mi tercih ediyorsunuz? Bu örnekler, [tarayıcıdaki etkileşimli eğitimde](https://pranshuparmar.github.io/witr/?lang=tr) yer alan simüle edilmiş makineden alınmıştır; orada bunları kendiniz çalıştırabilirsiniz, kurulum gerekmez.

### 6.1 Süreç Adıyla Sorgulama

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

### 6.2 Kısa Çıktı

```bash
witr --port 5000 --short
```

```
systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)
```

---

### 6.3 Ağaç Çıktısı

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

Not: _Ağaç görünümü hedefin doğrudan alt süreçlerini (en fazla 10 tane) içerir ve hedef süreci vurgular._

---

### 6.4 Birden Fazla Eşleşme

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

Adlar alt dize olarak eşleşir; bu yüzden `ssh` her `sshd`'yi de bulur. `witr ssh -x` yalnızca adın tamamıyla (veya bir argümanın tamamıyla) eşleşir, `witr all ssh` ise her eşleşmeyi açıklar (bkz. [6.9](#69-tüm-süreçler-witr-all)).

---

### 6.5 Dosyayla Sorgulama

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

`--file`, bir dosyayı açık tutan süreçleri bulur: bir kilit dosyası, bir log dosyası, adlandırılmış bir kanal (named pipe) ya da bir Unix soketinin arkasındaki sunucu (istemcileri değil; sunucu ve onun kabul ettiği bağlantılar).

---

### 6.6 Konteynerle Sorgulama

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

Bir konteyneri; adına, ID'sine, imajına, komutuna veya Compose projesine/servisine göre witr'ın bulduğu tüm çalışma zamanlarında arar. Konteyner bir sanal makinenin içinde çalışıyorsa (Docker Desktop, bir Podman makinesi, Apple'ın `container` aracı) witr bunun yerine çalışma zamanının o konteynere ilişkin görünümünü gösterir.

---

### 6.7 Birden Fazla Girdi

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

Hedef bayrakları tekrarlanabilir ve birlikte kullanılabilir; sonuçlar sizin yazdığınız sırayı izler ve her çıktı modu birden fazla hedefle çalışır. Başarısız olan bir hedef, hatasını kendi bölümünde gösterir.

---

### 6.8 Uyarılar, Ayrıntılı Çıktı ve JSON

Uyarılar standart raporun sonunda yer alır (bkz. 6.6). `--warnings` yalnızca uyarıları gösterir:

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
<summary><strong><code>--verbose</code></strong>: standart rapora CPU, bellek, I/O, açık dosyalar ve kilitler, dosya tanımlayıcıları, iş parçacıkları ve alt süreçleri ekler</summary>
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
<summary><strong><code>--json</code></strong>: betikler ve yapay zeka ajanları için aynı rapor (kısaltılmış)</summary>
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

Tüm JSON biçimleri [8.3 JSON Çıktısı](#83-json-çıktısı) bölümünde listelenir.
</details>

---

### 6.9 Tüm Süreçler (`witr all`)

`witr all`, tek bir anda çalışan tüm süreçleri, witr'ın tek bir süreç için verdiği yanıtın aynısıyla açıklar. Adlar ve filtreler bunu eşleşen süreçlerle sınırlar; tüm çıktı modları da onunla çalışır. `--summary`, süreçleri her birini neyin çalışır tuttuğuna göre gruplayarak tüm makineyi tek bakışta gösterir:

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

`--summary --tree` tüm süreçleri tek bir ağaç olarak çizer ve başlatıcının değiştiği yerlerde her süreci onu neyin başlattığıyla etiketler:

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

`--summary` olmadan, birden fazla girdide olduğu gibi her süreç bir ayırıcının altında ana komutun çıktısını alır: tam rapor ya da `--short` (her biri tek satır), `--tree`, `--warnings` (yalnızca uyarısı olan süreçler) veya `--env`. Bazı kullanım örnekleri:

```bash
witr all nginx                      # tüm nginx süreçleri (witr nginx ise birini seçmenizi isterdi)
witr all --source unknown --short   # hiçbir şeyin açıklamadığı süreçler, her biri tek satır
witr all --listening                # dinleyen her şey ve neden çalıştığı
witr all --user postgres --since 1h # bir kullanıcının son bir saatte başlamış süreçleri
witr all --parent 1234 --tree       # bir sürecin doğrudan ya da başkaları aracılığıyla başlattığı her şey
witr all --json | gzip > snapshot.json.gz   # saklayıp sonra incelemek için bir anlık görüntü
```

witr geçmiş tutmaz: anlık görüntüleri saklamak ve karşılaştırmak size kalmıştır. Filtreler için bkz. [7.1](#71-witr-all).

---

## 7. Bayraklar ve Seçenekler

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

Konumsal argümanlar süreç adlarıdır ve alt dize olarak eşleşir. Bir süreç önce kendi adıyla aranır; komut satırıyla (bir betiğin adı, bir argüman) ise yalnızca o ada sahip hiçbir süreç yoksa bulunur. `--exact` adın tamamıyla ya da bir argümanın veya yol bileşeninin tamamıyla eşleşir (`/srv/app.py` içindeki `app.py` gibi).

`--pid`, `--port` ve `--container` virgülle ayrılmış listeler de alır (`--pid 1234,5678`); `--file` ise her bayrakta tek bir yol alır, çünkü bir yol virgül içerebilir.

`--container` bir konteynerin adıyla, imajıyla, komutuyla, Compose projesi veya servisiyle ya da ID'siyle (veya en az 4 karakterlik bir önekiyle) eşleşir. Yalnızca durdurulmuş konteynerler eşleşirse witr onları adlarıyla belirtir (çıkış kodu `2`). Her çalışma zamanına yanıt vermesi için 10 saniye tanınır; biri yanıt vermezse ve başka hiçbir şey eşleşmezse witr, hiç konteyner olmadığını söylemek yerine bunu bilemediğini söyler (çıkış kodu `5`).

Hedef verilmezse witr TUI'yi açar. Terminal yoksa (bir betik, bir pipe, CI) ya da `--json` gibi bir çıktı modu verilip hedef verilmezse bunun yerine `4` ile çıkar ve bir hedef ister; bir çıktı moduyla birlikte `-i` verildiğinde de `4` ile çıkar.

Renk yalnızca çıktı bir terminale gidiyorsa kullanılır. `--no-color` ya da herhangi bir değere sahip `NO_COLOR` ortam değişkeni, TUI dahil renkleri kapatır.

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

- Konumsal argümanlar süreç adlarıdır ve ana komuttaki gibi eşleşir.
- Tekrarlanan bir filtre, değerlerinden herhangi biriyle eşleşir (`--user root --user www-data`); farklı filtrelerin ise hepsinin eşleşmesi gerekir. Boş bir değer (`PID` ayarlı değilken `--pid "$PID"`) bir hatadır (çıkış kodu `4`); asla sessizce her şeyle eşleşen bir filtre olarak işlenmez.
- Adlar, `--pid`, `--port`, `--file` ve `--container` süreçleri baştan seçer; bu yüzden `witr all nginx` aşağı yukarı `witr nginx` kadar maliyetlidir.
- `--container` konteynerdeki tüm süreçleri alır. Bunun için süreçlerin bu ana makinede çalışması gerekir (Linux, FreeBSD jail'leri); bir sanal makinedeki konteyner için (Docker Desktop, macOS, Windows) `witr --container <name>` kullanın.
- `--port`, yayımlanmış bir portun arkasındaki konteyner dahil, `witr --port`'un bulduğu her şeyi bulur.
- `--warnings`, görünüm ne olursa olsun her zaman uyarısı olan süreçlerle sınırlar; `--summary --tree` tek bir ağaç çizer.
- witr'ın kendisi ve çekirdek iş parçacıkları dışarıda bırakılır. Okunamayan süreçler sonda listelenir (`Not read`); bir `Note` da erişim eksikliği nedeniyle bir filtrenin süreçleri kaçırabileceği durumları bildirir ya da var olmayan bir `--user` değerini veya çalışmayan bir `--parent` değerini adlandırır.

---

## 8. Çıktı Davranışı

### 8.1 Çıkış Kodları

witr; betiklerde, CI hatlarında ve izlemede kullanılmak üzere anlamlı çıkış kodları döndürür:

| Kod | Anlamı |
|------|---------|
| 0 | Temiz: süreç bulundu, uyarı yok |
| 1 | Uyarılar: süreç bulundu ama bir veya daha fazla uyarısı var |
| 2 | Bulunamadı: eşleşen süreç, servis veya konteyner yok |
| 3 | İzin reddedildi: yetkiler yetersiz (sudo ile yeniden deneyin; bkz. [9.2](#92-yetkiler-hakkında-not)) |
| 4 | Geçersiz girdi: hatalı argümanlar veya belirsiz eşleşme |
| 5 | İç hata: beklenmeyen bir hata oluştu ya da bir konteyner çalışma zamanı vaktinde yanıt vermedi |
| 6 | Nedeni bilinmiyor: süreç bulundu ama onu neyin başlattığı izlenemiyor (uyarıları nedenini söyler). Bunun olağan olduğu Windows'ta kullanılmaz |

Birden fazla hedef varsa en ciddi sonuç geçerli olur. "Nedeni bilinmiyor", uyarılardan üstte ama tüm hatalardan (2 ile 5 arası) altta yer alır.

Neredeyse her makinede uyarısı olan bir süreç bulunduğundan `witr all` çalıştığı her durumda `0` ile çıkar. Adlar, `--pid`, `--port`, `--file` veya `--container` hiçbir süreçle eşleşmezse `2` (süreç sizden gizlenmiş olabilecekse `3`), hatalı girdide `4`, süreç listesini okuyamazsa `5` (veya `3`) ile çıkar. `--json` ile stdout her zaman anlık görüntü belgesidir; nedeni `Errors` alanında yer alır.

#### Kullanım Örneği:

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

### 8.2 Standart Çıktının Bölümleri

#### Hedef (Target)

Kullanıcının sorduğu şey.

#### Süreç (Process)

Çalıştırılabilir dosya, PID, kullanıcı, komut, başlangıç zamanı ve yeniden başlatma sayısı (systemd'den veya konteyner çalışma zamanından, konteynerin yeniden başlatma ilkesiyle birlikte); konteynerdeki bir süreç için ayrıca konteyneri, imajı, yayımlanan portları ve Compose projesi. Windows'ta kullanıcı bilgisi, bütünlük düzeyi olağan Medium değilse bu düzeyi de gösterir (yönetici için `(elevated)`); Linux'ta bir `Security` satırı, kısıtlanmış bir sürecin AppArmor profilini veya SELinux bağlamını gösterir.

Zamanlar yerel saat diliminde gösterilir; Windows dışında `TZ` ile başka bir saat dilimi seçilebilir (`Europe/Berlin` ya da `UTC+3` gibi bir POSIX kuralı).

#### Neden Var (Why It Exists)

Sürecin nasıl var olduğunu gösteren nedensel ata zinciri.
witr'ın asıl değeri budur.

Süreci başlatan süreç sonlanmışsa zincir, onu sahiplenen süreci başlatıcı saymak yerine kopukluğu `? (original parent exited)` ile işaretler.

#### Kaynak (Source)

Süreci başlatmaktan veya denetlemekten sorumlu birincil sistem (mümkün olduğunca).

Örnekler:

- zamanlayıcıyla tetiklenen servisler için zamanlama bilgisiyle birlikte systemd birimi (Linux)
- zamanlama/tetikleme ayrıntılarıyla birlikte launchd servisi (macOS)
- SSH oturumu (uzak IP ve terminal ile)
- docker konteyneri
- süreç yöneticisi (pm2, supervisord, runit, s6, circus, monit, god, nssm)
- cron görevi
- etkileşimli kabuk (tmux/screen oturumlarını algılar)
- Snap/Flatpak korumalı alanı (Linux)

Bir cron görevi ya da bir süreç yöneticisinin çalışır tuttuğu bir program, cron'a veya o yöneticiye atfedilir; açıklama, yöneticiyi neyin çalıştırdığını söyler (örneğin `which systemd runs as cron.service`).

Bir **Logs** satırı, kaynağın loglarının nerede okunacağını söyler: systemd için `journalctl`, bir konteyner için çalışma zamanının `logs` komutu, bir launchd işinin çıktı dosyaları veya birleşik log (unified log), Windows servisleri için Olay Görüntüleyicisi, rc.d için `/var/log/messages`, cron'un logu, `pm2 logs <app>` veya `supervisorctl tail <program>`.

Yalnızca **tek bir birincil kaynak** seçilir. Asıl üst süreç sonlanmışsa ve sürecin kendisine ait hiçbir şey (konteyneri, servis birimi, oturumu veya launchd işi) onu açıklamıyorsa, kaynak tahmin yürütülmek yerine `unknown` olur; kaynağın init olduğu durumlarda ise init'in süreci yalnızca sahiplendiği belirtilerek kaynak `init` olarak kalır.

#### Bağlam (Context, mümkün olduğunca)

- Çalışma dizini
- Git deposunun adı ve dalı
- Soketler: önce dinleyiciler (her biri kabul ettiği bağlantı sayısıyla), ardından diğer soketler; bir bağlantı `local → remote` biçiminde gösterilir
- Genel veya özel adrese bağlanma (bind)

#### Uyarılar (Warnings)

Engelleyici olmayan gözlemler:

- Süreç zombi (defunct) ya da durdurulmuş (T durumu; Windows'ta askıya alınmış)
- Süreç yüksek CPU (toplamda 2 saatten fazla CPU süresi) veya yüksek bellek (>1GB RSS) kullanıyor
- Süreç genel bir arayüzde dinliyor (0.0.0.0 veya ::)
- Süreç root olarak çalışıyor
- Root olmayan bir süreçte tehlikeli Linux yetenekleri (capabilities: CAP_SYS_ADMIN, CAP_SYS_PTRACE vb.)
- Servis veya konteyner 5 kereden fazla yeniden başlatılmış
- Bilinen bir denetleyici veya servis yöneticisi algılanmadı
- Asıl üst süreç sonlanmış, bu nedenle süreci neyin başlattığı izlenemiyor (bir üstteki uyarının yerine gösterilir)
- Süreç 90 günden uzun süredir çalışıyor
- Süreç şüpheli bir çalışma dizininden çalışıyor (`/tmp` veya `/var/tmp`; hiçbir servis yöneticisinin başlatmadığı bir süreç için `/`)
- Süreç geçici bir dizindeki (`/tmp`, `/var/tmp` veya `/dev/shm`) bir çalıştırılabilir dosyayı çalıştırıyor
- Konteynerde yapılandırılmış bir sağlık denetimi (healthcheck) yok
- Servis adı ile süreç adı eşleşmiyor (adları program adı olmayan Windows servisleri için geçerli değil)
- Süreç silinmiş bir ikili dosyadan çalışıyor
- Kütüphane enjeksiyonu belirtileri (Linux ve FreeBSD'de `LD_PRELOAD`, macOS'ta `DYLD_*`)

---

### 8.3 JSON Çıktısı

`--json` betikler ve araçlar için tasarlanmıştır ve çıktısı bir sözleşmedir:

- **Kararlı:** alan adları, anlamları ve türleri. Yeni sürümler alan ekleyebilir; tanımadığınız alanları yok sayın.
- **Sözleşmenin parçası değil:** alan sırası, boşluklar ve insanların okuması için yazılmış metinlerin ifadesi (`Error`, `Note`, `Description` ve uyarı mesajları). Cümlelere göre değil, alanlara ve çıkış kodlarına göre eşleştirme yapın.
- **Boş değerler** `null` veya boş bir liste olabilir ya da hiç yer almayabilir.
- **Uyumluluğu bozan değişiklikler** (bir alanı yeniden adlandırmak, kaldırmak veya türünü değiştirmek) yalnızca sürüm notlarında açıkça belirtildikleri bir sürümde yayımlanır. Bir test her biçimin her alanını sabitler; bu yüzden yanlışlıkla yapılan bir yeniden adlandırma derlemeyi başarısız kılar.

| Komut | Çıktı |
|---------|--------|
| `witr <target> --json` | Tam rapor: `Target`, `Process`, `Ancestry`, `Source`, `Warnings` ve diğerleri. Ortam değişkenleri dahil edilmez: bunlar için `--env --json` kullanın |
| `--short --json` | Zincirin tepesinden sürece kadar `{PID, Command}` girdilerinden oluşan bir liste; süreci başlatan süreç sonlanmışsa `PPID` ve `ParentExited` de eklenir; sürecin kendi girdisi ayrıca yanıtladığı `Target` değerini de belirtir |
| `--tree --json` | `{Target, Ancestry, Children}`; her biri aynı girdilerden oluşan bir liste |
| `--warnings --json` | `{Target, PID, Process, Command, Warnings}` |
| `--env --json` | `{Target, PID, Process, Command, Env}` |
| Süreçleri görünmeyen bir konteyner | `{Target, Runtime, ContainerID, ContainerName, Image, …, Warnings, Note}`; burada `Target` bir `{Type, Value}` değil, metin etiketidir (`container <name>` veya `port <n>`) |
| Başarısız bir arama | `{Target, Error}`; hedef belirsizse ayrıca `Matches` |
| Birden fazla hedef | Yukarıdakilerin bir listesi; verilen sırayla, hedef başına bir girdi |
| `witr all --json` | `{CapturedAt, Hostname, Version, BootedAt, Total, Filters, Processes, Errors, Notes}`. `Processes`, PID sırasıyla süreç başına bir girdi içerir ve kullanılan modun biçimindedir (`--short`, `--tree`, `--warnings` ve `--env` biçimleri `Target` olmadan; tam raporda `Target` PID'dir). `Total`, filtrelemeden önceki tüm süreçleri sayar; `Errors` okunamayan süreçleri (`{PID, Command, Error}`), hiçbir şey bulamayan hedefleri (`{Target, Error}`) veya çalıştırmanın neden başlayamadığını listeler; `Notes` erişim eksikliği nedeniyle sonuçların neleri kaçırmış olabileceğini söyler |
| `witr all --summary --json` | Aynısı, ancak `Processes` yerine `Sources` ile: kaynak başına bir `{Type, Name, Count, PIDs, WarningPIDs, Commands}` |
| `witr all --summary --tree --json` | Aynısı, ancak `Processes` yerine `Tree` ile: iç içe `{PID, Command, Source, Warnings, Children}`; üst süreç sonlanmışsa `PPID` ve `ParentExited` ile, yalnızca eşleşen süreçleri birbirine bağlamak için gösterilen atalarda ise `Context` ile |

---

## 9. Platform Desteği

- **Linux** (x86_64, arm64, loong64) - Tam özellik desteği (`/proc`).
- **macOS** (x86_64, arm64) - `ps`, `lsof`, `netstat`, `sysctl`, `launchctl` kullanır.
- **Windows** (x86_64, arm64) - Yerel Win32 API'leri (ToolHelp32, PSAPI, Service Control Manager). PowerShell veya WMI bağımlılığı yoktur.
- **FreeBSD** (x86_64, arm64) - Çekirdeğin süreç tablolarını (`kern.proc.*`, `kern.lockf`) okur; `ps`, `sockstat`, `netstat`, `jls`, `service` kullanır.

---

### 9.1 Özellik Uyumluluk Matrisi

| Özellik | Linux | macOS | Windows | FreeBSD | Notlar |
|---------|:-----:|:-----:|:-------:|:-------:|-------|
| **Süreç Seçimi** |
| Ada göre | ✅ | ✅ | ✅ | ✅ | |
| PID'ye göre | ✅ | ✅ | ✅ | ✅ | |
| Porta göre | ✅ | ✅ | ✅ | ✅ | |
| Dosyaya göre | ✅ | ✅ | ✅ | ✅ | |
| Konteynere göre | ✅ | ✅ | ✅ | ✅ | Çalışma zamanının CLI aracının PATH üzerinde olması gerekir. |
| Birden fazla/karma girdi | ✅ | ✅ | ✅ | ✅ | |
| Tam eşleşme | ✅ | ✅ | ✅ | ✅ | |
| Tam komut satırı | ✅ | ✅ | ✅ | ✅ | |
| Süreç başlangıç zamanı | ✅ | ✅ | ✅ | ✅ | |
| Çalışma dizini | ✅ | ✅ | ✅ | ✅ | |
| Ortam değişkenleri | ✅ | ⚠️ | ⚠️ | ✅ | macOS kendi programlarınınkini (`/bin/zsh`) gizli tutar; Windows korumalı süreçlerinkini yöneticilerden bile gizler. |
| **Ağ** |
| Dinleyen portlar | ✅ | ✅ | ✅ | ✅ | |
| Bağlantılar (uzak uç) | ✅ | ✅ | ✅ | ✅ | |
| Bağlanılan (bind) adresler | ✅ | ✅ | ✅ | ✅ | |
| Port → PID çözümleme | ✅ | ✅ | ✅ | ✅ | |
| Port → konteyner (yedek çözümleme) | ✅ | ✅ | ✅ | ✅ | PID 1'in (soket etkinleştirme), bir konteyner port yönlendiricisinin (`docker-proxy`, Docker Desktop, Podman, RootlessKit) tuttuğu ya da hiçbir sürecin tutmadığı bir port, arkasındaki servise veya konteynere kadar izlenir. |
| **Servis Algılama** |
| Servis yöneticisi | ✅ | ✅ | ✅ | ✅ | Linux: systemd, macOS: launchd, Windows: Hizmetler, FreeBSD: rc.d |
| Servis açıklaması | ✅ | ✅ | ✅ | ✅ | Linux: `Description`, macOS: `Comment`, Windows: `Display Name`, FreeBSD: `rc` başlığı |
| Yapılandırma kaynağı | ✅ | ✅ | ✅ | ✅ | Linux: birim dosyası, macOS: plist, Windows: Kayıt Defteri anahtarı, FreeBSD: rc betiği |
| Log konumu | ✅ | ✅ | ✅ | ✅ | Linux: journalctl, macOS: launchd çıktı dosyaları veya birleşik log, Windows: Olay Görüntüleyicisi, FreeBSD: `/var/log/messages`; konteynerler ve PM2 her yerde. |
| Denetleyici (supervisor) | ✅ | ✅ | ✅ | ✅ | |
| Konteynerler | ✅ | ✅ | ✅ | ✅ | Docker (Compose ile), Podman, nerdctl, Kubernetes (crictl), containerd; macOS ve Linux'ta Colima; Linux'ta Incus, LXC ve LXD; FreeBSD'de jail'ler; macOS'ta Apple'ın `container` aracı. |
| SSH oturumu algılama | ✅ | ✅ | ✅ | ✅ | Uzak IP'yi ve terminali algılar. |
| tmux/screen algılama | ✅ | ✅ | ❌ | ✅ | Oturum adını kaynakta gösterir. |
| Zamanlama algılama | ✅ | ✅ | ❌ | ❌ | Linux: systemd zamanlayıcıları, macOS: launchd aralıkları/takvimi. |
| Yeniden başlatma sayısı | ✅ | ⚠️ | ⚠️ | ⚠️ | Linux'ta systemd servisleri; Docker, Podman, nerdctl veya Kubernetes'in çalıştığı her yerde konteynerler. FreeBSD'de yalnızca `--container` ile aranan, root'a ait Podman konteynerleri. |
| Sonlanmış üst süreç algılama | ✅ | ✅ | ⚠️ | ✅ | Windows'ta kopukluk işaretlenir ama uyarı verilmez, çünkü oradaki başlatıcılar sıklıkla sonlanır. |
| Snap/Flatpak algılama | ✅ | ❌ | ❌ | ❌ | |
| **Sağlık ve Tanılama** |
| CPU kullanımı algılama | ✅ | ✅ | ✅ | ✅ | |
| Bellek kullanımı algılama | ✅ | ✅ | ✅ | ✅ | |
| Sağlık durumu algılama | ✅ | ✅ | ✅ | ✅ | |
| Açık dosyalar / tanıtıcılar | ✅ | ⚠️ | ⚠️ | ✅ | macOS ve Windows: yalnızca sayı. |
| Dosya kilitleri | ✅ | ✅ | ❌ | ✅ | macOS: Tam Disk Erişimi olmadan gizlilik korumalı klasörlerdeki (Masaüstü, Belgeler, İndirilenler, iCloud), diğer birimlerdeki veya ağ dosya sistemlerindeki dosyalar denetlenmez; bir not bunları sayar. FreeBSD: 13.2 ve sonrası. |
| Silinmiş ikili dosya algılama | ✅ | ✅ | ✅ | ✅ | Çalıştırılabilir dosya yoksa uyarır. |
| Yetenek (capability) uyarıları | ✅ | ❌ | ❌ | ❌ | Root olmayan süreçlerdeki tehlikeli yetenekler hakkında uyarır. |
| Güvenlik bağlamı | ✅ | ❌ | ✅ | ❌ | Linux: AppArmor profili veya SELinux bağlamı; Windows: bütünlük düzeyi (elevated, system, low). |
| **Bağlam** |
| Git deposu/dalı algılama | ✅ | ✅ | ✅ | ✅ | |
| **Etkileşimli Mod (TUI)** |
| Processes sekmesi | ✅ | ✅ | ✅ | ✅ | |
| Ports sekmesi | ✅ | ✅ | ✅ | ✅ | |
| Containers sekmesi | ✅ | ✅ | ✅ | ✅ | |
| Locks sekmesi | ✅ | ✅ | ❌ | ✅ | Geçiş tuşu (`a`) tüm açık dosyaları gösterir. |
| Süreç ayrıntıları | ✅ | ✅ | ✅ | ✅ | |
| Süreç eylemleri | ✅ | ✅ | ✅ | ✅ | Windows: Terminate, Kill ile aynıdır; Renice öncelik sınıfını ayarlar. |

**Açıklama:** ✅ Tam destek | ⚠️ Kısmi/sınırlı destek | ❌ Mevcut değil

---

### 9.2 Yetkiler Hakkında Not

#### Linux/FreeBSD

witr, yükseltilmiş yetkiler gerektirebilecek sistem dizinlerini inceler.

Beklediğiniz bilgileri göremiyorsanız witr'ı sudo ile çalıştırmayı deneyin:

```bash
sudo witr [your arguments]
```

Linux'ta root olmadan, başka bir kullanıcının sürecinin tuttuğu bir port için sürecin kendisi değil, yalnızca hangi kullanıcıya ait olduğu gösterilir; size ait olmayan bir dosyayı görebildiğiniz hiçbir süreç tutmuyorsa witr, dosyayı başka bir kullanıcının sürecinin tutuyor olabileceğini söyler (çıkış kodu `3`). FreeBSD, root olmadan da tüm kullanıcıların soketlerini gösterir; ancak `security.bsd.see_other_uids` veya `see_other_gids` 0 ise ya da bir jail çalışırken `see_jail_proc` 0 ise witr hangi soketleri göremediğini söyler ve `2` ile çıkar (sudo ile kontrol edebilirsiniz). Root olarak çalışırken, hiçbir sürecin tutmadığı bir port bulunamadı olarak bildirilir (çıkış kodu `2`): WSL'de bu genellikle başka bir dağıtımdaki bir süreçtir, çünkü tüm dağıtımlar tek bir ağı paylaşır. Rootless Podman ve nerdctl konteynerleri onları çalıştıran kullanıcıya aittir: witr, `sudo` altında root'un çalışma zamanının yanı sıra o kullanıcınınkine de sorar; `sudo` olmadan root olarak çalıştığında ise rootless konteynerleri çalışan her kullanıcının çalışma zamanına sorar. Podman'ın rootless modu olmayan FreeBSD'de witr, Podman'ı yalnızca root olarak çalıştırır.

Bir konteynerin içinde root genellikle `CAP_SYS_PTRACE` olmadan çalışır; bu yüzden Linux, diğer kullanıcıların süreçlerinin ayrıntılarını herkesten olduğu gibi ondan da gizler. witr bu durumda sudo yerine o yeteneği adlandırır (çıkış kodu `3`). witr'ın tüm süreçleri görebilmesi için konteyneri `--cap-add SYS_PTRACE` ile başlatın.

#### macOS

Bazı işlemler yükseltilmiş yetkiler gerektirebilir:

```bash
sudo witr [your arguments]
```

Not: macOS'un Sistem Bütünlüğü Koruması (SIP) nedeniyle bazı sistem süreçlerinin ayrıntılarına sudo ile bile erişilemeyebilir.

witr, root olmadan macOS'un soket tablolarını kendisi okur; bu sayede tüm kullanıcıların dinleyicilerini görür. macOS 27 bunları yalnızca ad-hoc ya da kendinden imzalı bir witr kopyasından (`go install` veya `go build` ile elde edilmiş ya da yeniden imzalanmış bir kopya), ad-hoc imzalı bir programın (örneğin Homebrew ile derlenmiş bir tmux) altında çalışan bir kopyadan ve Rosetta altında çalışan Intel derlemesinden (arm64 derlemesini kullanın) gizler; witr bu durumda diğer kullanıcıların soketlerinin gizli olduğunu söyler (çıkış kodu `3`). macOS kendi programlarının ortam değişkenlerini de (örneğin `/bin/zsh`) gizli tutar; `--env` bunu belirtir.

#### witr'ı root Olarak Çalıştırma (Linux, macOS, FreeBSD)

witr root olarak çalışırken `docker`, `crictl` veya `tmux` gibi yardımcı programları ancak yalnızca root'un değiştirebildiği klasörlerde bulunuyorlarsa root olarak çalıştırır; Homebrew'un klasöründeki veya ev dizininizdeki kopyaları atlar. Böyle bir kopya yoksa bunları `sudo`'yu çalıştıran kullanıcı olarak çalıştırır (`sudo` yoksa hiç çalıştırmaz). Mac'te bu, `sudo` altında Docker Desktop'un `docker` aracının sizin kullanıcınız olarak çalışacağı anlamına gelir; konteynerleriniz de zaten oradadır.

Root yetkisini emanet etmeyeceğiniz hiç kimsenin witr'ı parolasız `sudo` ile çalıştırmasına izin vermeyin: etkileşimli modu herhangi bir süreci durdurabilir veya duraklatabilir.

#### Windows

Diğer kullanıcıların süreçlerinin ve sistem servislerinin ayrıntılarını görmek için terminali **Yönetici** olarak çalıştırın.

```powershell
# Yönetici olarak açılmış PowerShell'de çalıştırın
.\witr.exe [your arguments]
```

Windows bir UDP soketinin bağlı olup olmadığını bildirmez; bu yüzden Windows'un istemcilere ayırdığı aralıktaki, yani 49152 ve üzerindeki bir porttaki UDP soketi dinleyen olarak sayılmaz (genel arayüz uyarısı verilmez, `witr all --listening` ile eşleşmez).

---

## 10. Sponsorlar

**witr**'ı destekleyen herkese özel teşekkürler ❤️

<p>
  <a href="https://github.com/timcolson" title="Tim Colson">
    <img src="https://images.weserv.nl/?url=github.com/timcolson.png&mask=circle&w=80&h=80" width="80">
  </a>
  <a href="https://github.com/R-Bose" title="Rijurekh Bose">
    <img src="https://images.weserv.nl/?url=github.com/R-Bose.png&mask=circle&w=80&h=80" width="80">
  </a>
</p>
