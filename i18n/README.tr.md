<div align="center">

<!-- i18n-languages:start -->
[English](../README.md) · [简体中文](README.zh-CN.md) · [Русский](README.ru.md) · [Français](README.fr.md) · [繁體中文](README.zh-TW.md) · [Español](README.es.md) · [日本語](README.ja.md) · [Português (Brasil)](README.pt-BR.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Українська](README.uk.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [עברית](README.he.md) · **Türkçe** · [Italiano](README.it.md) · [العربية](README.ar.md)
<!-- i18n-languages:end -->

<sub>Bu belge, referans kabul edilen ve daha güncel olabilecek [İngilizce README](../README.md) dosyasının çevirisidir.</sub>

<h1><img src="../docs/images/witr.svg" alt="witr" height="76"></h1>

### Bu neden çalışıyor? Peki şu neden çalışmıyor?

Bir portu, süreci, konteyneri veya dosyayı sorun.<br>
witr onu neyin başlattığını, neyin yönettiğini ve loglarının nerede olduğunu söyler.<br>
[`witr all`](#tüm-makine-tek-seferde) aynısını çalışan her şey için tek seferde yapar.<br>
Bir şey *çalışmıyorsa* da [`witr down`](#bir-şey-çalışmadığında) nasıl sonlandığını ve önünde neyin durduğunu söyler.

[![Son sürüm](https://img.shields.io/github/v/release/pranshuparmar/witr?label=release&style=flat-square&color=2da44e)](https://github.com/pranshuparmar/witr/releases/latest) [![setup-witr action'ı](https://img.shields.io/github/v/release/pranshuparmar/setup-witr?label=setup-witr%20action&style=flat-square&color=2da44e)](https://github.com/marketplace/actions/setup-witr) [![Platformlar](https://img.shields.io/badge/linux%20·%20macos%20·%20windows%20·%20freebsd-1b8fa6?style=flat-square)](#platformlar)

<a href="https://trendshift.io/repositories/18714" target="_blank"><img src="https://trendshift.io/api/badge/repositories/18714" alt="Trendshift'te pranshuparmar/witr" width="205" height="45"></a>
<a href="https://trendshift.io/repositories/18714?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-18714" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/18714/monthly?language=Go" alt="Trendshift'te ayın #1 Go deposu" width="205" height="45"></a>
<a href="https://news.ycombinator.com/item?id=46392910" target="_blank"><img src="https://github.com/user-attachments/assets/fa3e30bb-2602-4076-9fbc-002b6c349f04" alt="Hacker News'te ayın #1 Show HN gönderisi, Aralık 2025" width="205" height="45"></a>
<a href="https://www.producthunt.com/products/witr?embed=true&amp;utm_source=badge-featured&amp;utm_medium=badge&amp;utm_campaign=badge-witr" target="_blank" rel="noopener noreferrer"><img alt="witr - Bu neden çalışıyor? Süreci, portu, konteyneri veya dosyayı izleyin. | Product Hunt" width="205" height="45" src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1211309&amp;theme=light&amp;t=1785480480150"></a>

[Kurulum](#kurulum) &nbsp;·&nbsp; [Yanıtladığı sorular](#witra-sorun) &nbsp;·&nbsp; [Gösterge paneli](#gösterge-paneli) &nbsp;·&nbsp; [Yapay zekâ ajanları](#yapay-zekâ-ajanları-için) &nbsp;·&nbsp; [GitHub Actions](#github-actionsta) &nbsp;·&nbsp; [Başvuru bilgileri](#başvuru-bilgileri)

<a href="https://pranshuparmar.github.io/witr/?lang=tr"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/report-dark.svg">
  <img width="1000" src="../docs/images/report-light.svg" alt="witr --port 5000, 2 gün önce systemd, PM2, node zinciriyle başlatılan node sürecini (pid 14233) bildiriyor. Kaynağı pm2; onu da systemd, pm2-pranshu.service olarak çalıştırıyor. Rapor ayrıca sürecin loglarını, çalışma klasörünü, Git deposunu ve bağlantılarını gösteriyor.">
</picture></a>

**Tarayıcınızda deneyin:** [rehberli bir tur](https://pranshuparmar.github.io/witr/?lang=tr) ya da [gerçek bir Linux makinesi](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>

<a id="1-purpose"></a>

## Beş soru yerine tek soru

5000 portu dolu ve onu neyin kullandığını öğrenmek istiyorsunuz. İş genellikle şöyle ilerler:

```bash
sudo lsof -i :5000         # node, PID 14233. Hangi node?
ps aux | grep 14233        # node /srv/expense-manager/index.js. Onu kim başlattı?
docker ps                  # konteyner değil
systemctl status node      # bu adda bir servis de yok
sudo kill 14233            # ve az sonra yeni bir PID ile geri gelir
```

`witr --port 5000`, yukarıdaki görselde olduğu gibi bunu tek seferde yanıtlar: süreci PM2 başlatmış, PM2'yi de systemd `pm2-pranshu.service` olarak çalıştırıyor. Yani onu sonlandıran `pm2 stop` komutudur, `kill` değil. Komut Linux, macOS, Windows ve FreeBSD'de aynıdır.

<details>
<summary>Görseldeki rapor, metin olarak</summary>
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

witr şunları tanır: systemd, launchd, Windows servisleri ve rc.d; Docker, Podman, Kubernetes ve diğer konteynerler; cron; PM2 ve supervisord gibi süreç yöneticileri; SSH oturumları, tmux ve sıradan kabuklar.

- **Yalnızca okur.** Siz [gösterge panelinde](#gösterge-paneli) istemedikçe hiçbir şey durdurulmaz veya değiştirilmez.
- **Hiçbir yere bir şey göndermez.** Telemetri yoktur, kendisi de kayıt tutmaz: her yanıt sistemin zaten bildiklerinden gelir.
- **Tek bir dosyadır.** Hiçbir bağımlılığı olmayan ve root olmadan çalışan statik bir ikili dosya.
- **Uydurmaz.** Zincirin bir halkası eksikse bunu söyler.

Nasıl ortaya çıktığını merak mı ediyorsunuz? [Hikâyesini okuyun](https://medium.com/@pranshu.parmar/witr-why-is-this-running-a9a97cbedd18).

<a id="2-installation"></a><a id="21-quick-install"></a>

## Kurulum

**Linux, macOS ve FreeBSD**

```bash
curl -fsSL https://raw.githubusercontent.com/pranshuparmar/witr/main/install.sh | bash
```

FreeBSD'de önce `pkg install bash curl` gerekir. Ya da witr'ı doğrudan `pkg install witr` ile kurun.

**Windows**, PowerShell'de

```powershell
irm https://raw.githubusercontent.com/pranshuparmar/witr/main/install.ps1 | iex
```

**Homebrew**, macOS ve Linux'ta

```bash
brew install witr
```

<a id="22-package-managers"></a>

**Debian ve Ubuntu**, witr'ın kendi apt deposundan

```bash
sudo mkdir -p /etc/apt/keyrings
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.asc -o /etc/apt/keyrings/witr.asc
sudo curl -fsSL https://github.com/pranshuparmar/witr/releases/latest/download/witr.sources -o /etc/apt/sources.list.d/witr.sources
sudo apt update
sudo apt install witr
```

<details>
<summary><b>apt deposu hakkında daha fazlası</b>: Dockerfile içinde, desteklenen sürümler, güncellemeler</summary>
<br>

Bir Dockerfile'da yukarıdaki komutları `apt-get install -y curl ca-certificates` komutundan sonra `sudo` olmadan çalıştırın ve `apt-get install -y witr` ile bitirin.

Bu depo, witr'ın derlendiği her işlemcide Debian 11, Ubuntu 20.04 ve sonrası ile bunların türevleri içindir. `sudo apt upgrade` witr'ı güncel tutar.

Debian testing ve Ubuntu 26.04 witr'ı kendi depolarında da sunar (`sudo apt install witr`); oradaki genellikle daha eski bir sürümdür.
</details>

<details>
<summary><b>Tüm paket yöneticileri</b>: Homebrew, AUR, Nix, Winget, Scoop, Chocolatey, Conda, npm, mise ve diğerleri</summary>
<br>

| | Komut | Sürüm |
|---|---------|---------|
| **Homebrew** · macOS, Linux | `brew install witr` | [![Homebrew](https://img.shields.io/homebrew/v/witr?style=flat-square&label=&color=0969da)](https://formulae.brew.sh/formula/witr) |
| **deb, rpm, apk** · tüm Linux dağıtımları | [dosyayı indirin](../docs/install.md#deb-rpm-and-apk-files) | [![GitHub release](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/pranshuparmar/witr/releases/latest) |
| **AUR** · Arch Linux | `yay -S witr-bin` | [![AUR](https://img.shields.io/aur/version/witr-bin?style=flat-square&label=&color=0969da)](https://aur.archlinux.org/packages/witr-bin) |
| **Nixpkgs** · NixOS, Nix | `nix profile install nixpkgs#witr` | [![Nixpkgs](https://repology.org/badge/version-for-repo/nix_unstable/witr.svg?header=)](https://search.nixos.org/packages?channel=unstable&show=witr&query=witr) |
| **FreeBSD** | `pkg install witr` | [![FreeBSD port](https://repology.org/badge/version-for-repo/freebsd/witr.svg?header=)](https://www.freshports.org/sysutils/witr/) |
| **Winget** · Windows | `winget install -e --id PranshuParmar.witr` | [![Winget](https://img.shields.io/winget/v/PranshuParmar.witr?style=flat-square&label=&color=0969da)](https://winstall.app/apps/PranshuParmar.witr) |
| **Scoop** · Windows | `scoop install main/witr` | [![Scoop](https://img.shields.io/scoop/v/witr?bucket=main&style=flat-square&label=&color=0969da)](https://scoop.sh/#/apps?q=witr) |
| **Chocolatey** · Windows | `choco install witr` | [![Chocolatey](https://img.shields.io/chocolatey/v/witr?style=flat-square&label=&color=0969da)](https://community.chocolatey.org/packages/witr) |
| **Conda** · macOS, Linux, Windows | `conda install -c conda-forge witr` | [![Conda](https://img.shields.io/conda/vn/conda-forge/witr?style=flat-square&label=&color=0969da)](https://anaconda.org/conda-forge/witr) |
| **npm** · macOS, Linux, Windows | `npm install -g @pranshuparmar/witr` | [![npm](https://img.shields.io/npm/v/@pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://www.npmjs.com/package/@pranshuparmar/witr) |
| **mise** · macOS, Linux, Windows | `mise use -g witr` | [![mise](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/jdx/mise/blob/main/registry/witr.toml) |
| **Go** 1.26+ · tüm sistemler | `go install github.com/pranshuparmar/witr/cmd/witr@latest` | [![Go](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://pkg.go.dev/github.com/pranshuparmar/witr) |
| **MacPorts** · macOS | `sudo port install witr` | [![MacPorts](https://repology.org/badge/version-for-repo/macports/witr.svg?header=)](https://ports.macports.org/port/witr/) |
| **GNU Guix** | `guix install witr` | [![GNU Guix](https://repology.org/badge/version-for-repo/gnuguix/witr.svg?header=)](https://hpc.guix.info/package/witr) |
| **Gentoo** · [gentoo-zh overlay'i](https://github.com/gentoo-zh/overlay) | [üç komut](../docs/install.md#package-managers) | [![Gentoo](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgentoo-zh%2Foverlay%2Fmaster%2Fsys-process%2Fwitr%2FManifest&search=%5B%5Cs%5CS%5D%2ADIST%20witr-%28%5B0-9.%5D%2B%29%5C.tar%5B%5Cs%5CS%5D%2A&replace=v%241&label=&style=flat-square&color=0969da)](https://github.com/gentoo-zh/overlay/tree/master/sys-process/witr) |
| **pkgx** · macOS, Linux | `pkgm install witr` | [![pkgx](https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fdist.pkgx.dev%2Fgithub.com%2Fpranshuparmar%2Fwitr%2Flinux%2Fx86-64%2Fversions.txt&search=%28%5B0-9.%5D%2B%29%5Cs*%24&replace=v%241&label=&style=flat-square&color=0969da)](https://pkgx.dev/pkgs/github.com/pranshuparmar/witr/) |
| **aqua** · macOS, Linux, Windows | `aqua g -i pranshuparmar/witr`, ardından `aqua i` | [![aqua](https://img.shields.io/github/v/release/pranshuparmar/witr?style=flat-square&label=&color=0969da)](https://github.com/aquaproj/aqua-registry/blob/main/pkgs/pranshuparmar/witr) |
| **AOSC OS** | `oma install witr` | [![AOSC OS](https://repology.org/badge/version-for-repo/aosc/witr.svg?header=)](https://packages.aosc.io/packages/witr) |
| **uniget** · Linux | `uniget install witr` | [![uniget](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Funiget-org%2Ftools%2Fmain%2Ftools%2Fwitr%2Fmanifest.yaml&query=%24.version&label=&prefix=v&style=flat-square&color=0969da)](https://github.com/uniget-org/tools/tree/main/tools/witr) |

Bunların çoğuyla gönüllüler ilgilenir; bu yüzden bazıları bir iki sürüm geriden gelir. Hangi dağıtımda hangi witr sürümünün olduğunu [Repology](https://repology.org/project/witr/versions) gösterir.
</details>

<a id="24-run-without-installation"></a>

<details>
<summary><b>Kurmadan çalıştırma</b>: Nix, Pixi veya pkgx ile ya da indirilen tek bir dosya olarak</summary>
<br>

```bash
nix run nixpkgs#witr -- --port 8080
pixi exec witr --port 8080
pkgx witr --port 8080
```

Bunların hiçbiri yoksa [programın kendisini indirin](../docs/install.md#without-installing): tek bir dosyadır, bulunduğu yerden çalıştırın. İşiniz bitince dosyayı silin; witr geride başka hiçbir şey bırakmaz.
</details>

<a id="with-an-ai-coding-agent"></a>

**Bir yapay zekâ kodlama ajanıyla** (Claude Code, Codex, Cursor ve diğerleri): ajana şunu yapıştırın; witr'ı kurar ve kullanmayı öğrenir.

```text
Set up witr from https://github.com/pranshuparmar/witr and read its skill.
```

<a id="23-source--manual-installation"></a><a id="25-other-operations"></a>

Elle kurulum adımları, indirilen dosyanın imzasını kontrol etme, kabuk tamamlama ve witr'ı kaldırma [witr kurulumu](../docs/install.md) sayfasında anlatılır.

<a id="6-example-outputs"></a>

## witr'a sorun

| Merak ettiğiniz | Yazacağınız komut |
|------------|----------|
| 8080 portunu ne kullanıyor? | `witr --port 8080` |
| nginx neden çalışıyor? | `witr nginx` |
| 14233 numaralı süreç nedir? | `witr --pid 14233` |
| Bu dosyayı, logu veya kilidi hangi süreç tutuyor? | `witr --file /var/lib/dpkg/lock` |
| Bu konteyner nedir ve Compose dosyası nerede? | `witr --container api` |
| Servisim neden durdu? | `witr certbot` |
| Bir `certbot` çalışıyor, peki ya başarısız olan? | `witr down certbot` |
| Ben yokken neler başarısız oldu? | `witr down` |
| Bu makinede neler dinliyor? | `witr all --listening --summary --tree` |
| SSH üzerinden neler başlatıldı? | `witr all --source ssh` |
| `deploy` son bir saatte neler başlattı? | `witr all --since 1h --user deploy` |
| Hangi süreçlerin kaynağı izlenemiyor? | `witr all --source unknown` |
| Sadece göz atabilir miyim? | `witr` |

Hedefleri karıştırarak birkaçını birden sorabilirsiniz: `witr nginx --port 5432 --pid 8123`. Ardından ne kadarını okumak istediğinizi seçin:

| Ekleyeceğiniz | Alacağınız yanıt |
|-----|---------|
| `--short` | Yalnızca zincir, tek satırda: `systemd (pid 1) → PM2 v5.3.1: God (pid 5034) → node (pid 14233)` |
| `--tree` | Ağaç olarak zincir, sürecin başlattığı süreçlerle birlikte |
| `--verbose` | Rapor; ek olarak CPU, bellek, I/O, iş parçacıkları, açık dosyalar, kilitler ve alt süreçler |
| `--warnings` | Yalnızca uyarıları ve notları |
| `--env` | Sürecin ortam değişkenleri; bunlar parola veya token içerebilir |
| `--json` | JSON olarak rapor, [betikler](#json) ve yapay zekâ ajanları için. Bellek ve G/Ç `--verbose` ile eklenir |

<a id="610-what-isnt-running-witr-down"></a>

### Bir şey çalışmadığında

“Bu neden çalışıyor?” sorusunun yanıtı bazen aslında çalışmadığıdır. O zaman witr nasıl sonlandığını araştırır:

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

Bunun altında programın kendi son çıktısı yer alır. Çalışmayan her şeyde olduğu gibi [çıkış kodu](#çıkış-kodları) 2'dir.

O adda başka bir şey çalışıyorsa onun raporunu, başarısız olanla ilgili bir satırla birlikte alırsınız. `witr down certbot` ise yalnızca çalışmayanlara bakar ve en fazla on eşleşmeyi, `--verbose` ile hepsini eksiksiz açıklar.

Ad verilmeden çalıştırılan `witr down`, sistem açıldığından beri başarısız olan, çöken veya öldürülen ve geri gelmeyen her şeyi listeler:

```console
$ witr down --short
expense-manager-worker-1 [killed] it went over its memory limit of 256 MB → the kernel killed celery
certbot.service [failed] nginx (pid 1201) holds port 80 → certbot (pid 21877) exited with code 1
convert-im6.q16 [crashed] convert-im6.q16 (pid 19344) crashed with SIGSEGV
```

witr bunun için kayıt tutmaz. Sistemde zaten var olanı okur: servis yöneticisini, onun loglarını, çekirdeğin mesajlarını, çökme raporlarını ve konteyner çalışma zamanlarını. Hiçbiri bilmiyorsa [witr da bilmez](../docs/reference.md#when-it-isnt-running).

<a id="69-every-process-witr-all"></a>

### Tüm makine tek seferde

`witr all` tüm süreçleri ya da bir adla veya filtreyle eşleşenleri açıklar. Küçük bir web sunucusunda dinleyen her şey ve onları neyin başlattığı şöyle görünür:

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

Burada iki şey dikkat çekiyor: Docker'ın API'si tüm ağ arayüzlerinde dinliyor (`:2375`) ve birinin SSH oturumu hâlâ 8000 portunda bir klasör sunuyor. Bu görünüm tam da bunun içindir. `witr all --listening --summary --json` aynısını JSON olarak, her kaynağın `Ports` alanıyla birlikte verir. Bir anlık görüntüyü saklayıp sonra karşılaştırmak için `witr all --json` çıktısını kaydedin.

### witr emin olmadığında

**Bu ada sahip birden fazla program var.** witr her birini neyin başlattığını gösterir ve seçimi size bırakır:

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

Bir sunucu ve başlattığı worker'lar tek sayılır: sunucuyu ve worker'ların PID'lerini alırsınız.

**Bu ada sahip hiçbir şey yok.** Kastetmiş olabileceğiniz komutu alırsınız:

```console
$ witr ngnix
no running process or service named "ngnix"

Did you mean:
  witr nginx    3 processes have that name
```

**Süreci başlatan artık çalışmıyor.** Zincirde `? (original parent exited)` yazar ve witr geriye kalanlara bakar: oturuma, servise ve sürecin kendi ortamının, sürecin nerede başlatıldığı hakkında söylediklerine (örneğin bir npm betiği, bir yapay zekâ ajanı veya bir CI işi).

Adların nasıl eşleştirildiği ve diğer tüm kurallar [Ayrıntılarıyla witr](../docs/reference.md) sayfasındadır.

<a id="5-interactive-mode-tui"></a>

## Gösterge paneli

Tek başına `witr` paneli açar. Doğrudan bir hedefte açmak için `-i` ekleyin: `witr -i nginx` veya `witr -i --port 5432`.

<p><picture>
  <source media="(prefers-color-scheme: dark)" srcset="../docs/images/dashboard-dark.svg">
  <img width="1000" src="../docs/images/dashboard-light.svg" alt="Gösterge paneli: süreçler, portlar, konteynerler, kilitler ve ayakta olmayanlar için sekmeler, CPU ve bellek kullanımlarıyla birlikte süreçlerin listesi, yanında da seçili sürecin kaynağı, ataları ve komutu.">
</picture></p>

- **Beş sekme:** süreçler, portlar, konteynerler, dosya kilitleri (Windows'ta yok) ve ayakta olmayanlar. Kendiliğinden yenilenirler.
- **Enter** tam raporu açar. **/** arama yapar, **Tab** bölmeler arasında geçiş yapar, **?** ise bulunduğunuz ekranın tüm tuşlarını gösterir. Fare de çalışır.
- **a**, süreci adıyla belirten bir onaydan sonra onu durdurur, duraklatır, sürdürür veya önceliğini değiştirir (renice). witr kendisine ya da içinde çalıştığı kabuğa dokunmaz.

Tuşlar ve her sekmenin nasıl davrandığı [Etkileşimli mod](../docs/reference.md#interactive-mode) başlığında anlatılır.

<a id="3-using-witr-with-ai-coding-agents"></a>

## Yapay zekâ ajanları için

Kodlama ajanları gün boyu meşgul portlarla ve geride kalmış geliştirme sunucularıyla karşılaşır ve yanıtı `lsof`, `ps` ve `docker ps` çıktılarından parça parça birleştirir. witr tek çağrıda, [alan alan açıklanmış](#json) JSON olarak ve ne olduğunu söyleyen bir çıkış koduyla yanıt verir.

witr henüz kurulu değilse [tek bir cümle](#with-an-ai-coding-agent) ajanın onu kurup kılavuzunu okumasına yeter. Kuruluysa size uyanı seçin.

<a id="official-agent-skill"></a>

### Beceri (skill)

Bir ajana hangi komutun uygun olduğunu, yanıtın nasıl okunacağını ve bir şeyi durdurmadan önce sorması gerektiğini öğretir:

- Claude Code: `/plugin marketplace add pranshuparmar/witr`, ardından `/plugin install witr@witr`
- Diğer ajanlar: [`plugins/witr/skills/witr`](../plugins/witr/skills/witr) klasörünü ajanın skills klasörüne kopyalayın
- Her yerde: `witr skill`, sizdeki witr sürümünün kılavuzunu ağ bağlantısı gerekmeden yazdırır. Saklamak için: `witr skill > SKILL.md` ya da Windows PowerShell 5.1'de `cmd /c "witr skill > SKILL.md"`

### MCP sunucusu

[Model Context Protocol](https://modelcontextprotocol.io) destekleyen uygulamalar için. Günlük dille sorarsınız: “3000 portunda ne var?”, “web1'de nginx neden durdu?” Claude Code'da:

```bash
claude mcp add witr -- witr mcp
```

Diğer uygulamaların çoğunda sunucu ayarlara eklenir. İkinci girdi, zaten kullandığınız SSH erişimi üzerinden başka bir makineye sorar (uygulama parola yazamadığı için bir anahtarla):

```json
{
  "mcpServers": {
    "witr": { "command": "witr", "args": ["mcp"] },
    "web1": { "command": "ssh", "args": ["web1", "witr", "mcp"] }
  }
}
```

Sunucu üç araç sunar: `explain`, `list` ve `down`; bunlar yalnızca okur. Port açmaz, ortam değişkenlerini asla göstermez ve uygulamayı çalıştıran kullanıcının yetkilerine sahiptir. Uygulama komut satırlarını ise görür ve bunlar bazen parola veya token içerir. [Daha fazla bilgi](../docs/reference.md#mcp-server).

### Projeniz için bir not

<details>
<summary>Ajanların aklına witr gelsin diye <code>AGENTS.md</code> veya <code>CLAUDE.md</code> dosyasına ne yazmalısınız</summary>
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

[llms.txt](../llms.txt), witr'ın belgelerini düz Markdown olarak listeler.

<a id="4-using-witr-in-github-actions"></a>

## GitHub Actions'ta

[setup-witr](https://github.com/marketplace/actions/setup-witr), witr'ı Linux, macOS ve Windows runner'larına kurar. Bir test, portunu zaten başka bir şey tuttuğu için başarısız olursa log bunun ne olduğunu da söyler:

```yaml
steps:
  - uses: pranshuparmar/setup-witr@v1

  - run: npm test

  - name: Explain the database port
    if: failure()
    run: witr --port 5432 || true
```

`|| true`, witr'ın kendi [çıkış kodunun](#çıkış-kodları) adımı başarısız kılmasını önler. setup-witr'da [başka tarifler](https://github.com/pranshuparmar/setup-witr#recipes) de vardır; örneğin bir işin, kendi barındırdığınız bir runner'da çalışır hâlde bıraktıklarını listelemek.

<a id="7-flags--options"></a><a id="8-output-behavior"></a>

## Başvuru bilgileri

### Seçenekler

```text
witr <name>                  en yakın eşleşme; -x, --exact ile yalnızca tam ad
  -o, --port <number>        bu portu kullanan
  -p, --pid <number>         bu süreç
  -f, --file <path>          bu dosyayı tutan
  -c, --container <name>     bu konteyner
      --short, --tree, --verbose, --warnings, --env, --json     ne kadarını göreceğiniz
  -i, --interactive          gösterge panelini açar

witr all                     tüm süreçler ya da verdiğiniz her filtreye uyanlar:
                             bir ad, --port, --pid, --file, --container, --user, --source,
                             --since 30m (2h, 1d), --listening, --parent <pid>, --warnings
      --summary              onları neyin başlattığına göre gruplar; --tree ile tek ağaç
      --short, --tree, --verbose, --env, --json     ne kadarını göreceğiniz

witr down                    sorunlu biçimde sonlanan ve hâlâ ayakta olmayanlar
witr down <name>             bu adda olup çalışmayan her şey
      --since 1d             yalnızca bu süre içinde sonlananlar
      --short, --verbose, --json     ne kadarını göreceğiniz

witr skill, witr mcp         yapay zekâ ajanları için
witr completion <shell>      bash, zsh, fish ve powershell için
```

<a id="71-witr-all"></a><a id="72-witr-down"></a><a id="73-other-commands"></a>

- Hedefler tekrarlanabilir ve karıştırılabilir. `--file` dışındakiler liste de alır: `--port 80,443`.
- Renk yalnızca terminalde kullanılır. `--no-color` veya `NO_COLOR` rengi kapatır; `--force-color` ise `less -R` veya [fzf](../docs/reference.md#fzf-and-skim) için pipe'ta da korur.
- Adı witr'ın komutlarından biriyle (`all`, `down`, `skill`, `mcp`, `completion`, `help`) aynı olan bir sürecin önüne `--` yazılmalıdır: `witr -- down`.

Tüm seçenekler [CLI başvurusunda](../docs/cli/witr.md) ve `man witr` sayfasındadır.

<a id="81-exit-codes"></a>

### Çıkış kodları

| Kod | Anlamı |
|:----:|---------|
| 0 | Bulundu ve sorunlu görünen bir şey yok |
| 1 | Bulundu, uyarılar var |
| 2 | Bulunamadı ya da çalışmıyor; witr nasıl sona erdiğini söyleyebilse bile. Yalnızca sizden gizleniyor olabilirse mesaj bunu söyler |
| 3 | Var ya da olabilir, ama sistem veya bir konteyner çalışma zamanı onu görmenize izin vermiyor; örneğin başka bir kullanıcının sürecinin tuttuğu bir port: `sudo` ile yeniden deneyin |
| 4 | Geçersiz girdi ya da birden fazla program eşit derecede eşleşiyor |
| 5 | Bir şey başarısız oldu ya da bir konteyner çalışma zamanı, bir ağ diski veya macOS'un `lsof` aracı zamanında yanıt vermedi |
| 6 | Bulundu, ama onu neyin başlattığı izlenemiyor |

Birden fazla hedef varsa en ciddi sonuç geçerli olur; 6, 1'in üstünde, 2 ile 5 arasındakilerin altında yer alır. `witr all` çalıştığı her durumda 0 ile çıkar; ancak verilen hedefler hiçbir şeyle eşleşmezse 2, gizlenmiş olabileceklerse 3 ile çıkar. `witr down`, sorunlu biçimde sonlanan ve hâlâ ayakta olmayan bir şey varsa 1, yoksa 0, hiçbir şeyin taşımadığı bir ad verildiyse 2 ile çıkar.

<a id="82-standard-output-sections"></a>

### Uyarılar ve notlar

**Uyarılar** bir sorun olduğunun belirtileridir. Çıkış kodunu 1, süreci neyin başlattığı izlenemiyorsa 6 yapar:

- zombi ya da durdurulmuş bir süreç
- 5'ten fazla otomatik yeniden başlatma
- arkasında bir servis yöneticisi veya denetleyici (supervisor) olmaması
- onu başlatan sürecin sonlanmış olması
- başladıktan sonra silinmiş ya da geçici bir klasörden çalışan bir program
- `LD_PRELOAD` veya `DYLD_*` değişkeninin ayarlanmış olması; bunlar bir kütüphane enjekte edebilir

**Notlar** bilmeye değer ama olağan şeylerdir: root olarak çalışma, tüm arayüzlerde dinleme, sağlık denetimi (healthcheck) olmayan bir konteyner, 90 günden uzun çalışma süresi ve [birkaç şey daha](../docs/reference.md#warnings-and-notes).

[Raporu okuma](../docs/reference.md#reading-the-report) başlığı her satırı tek tek açıklar.

<a id="83-json-output"></a>

### JSON

`--json` her görünümle çalışır. Bu, `witr --port 5000 --json` çıktısıdır; yalnızca soruların çoğunu yanıtlayan alanlar bırakılmıştır:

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

`Source` süreci yönetendir; `Ancestry` ise onu başlatan zincirdir, ilk süreçten bu sürece kadar.

Tek ve net bir yanıtı olmayan bir arama da JSON döndürür: `{Target, Error}`; seçilecek birden fazla eşleşme varsa `Matches`, kastetmiş olabilecekleriniz için `Suggestions`, nasıl sonlandığı için de `NotRunning` ile birlikte. Oradaki her girdide bir `State` (`failed`, `crashed`, `killed`, `stopped`, `exited`, `not started`, `disabled`, `restarting` veya `ended`), buna neyin yol açtığını gösteren bir `Chain` ve son çıktıyı içeren `LastOutput` bulunur. [Tüm biçimler](../docs/reference.md#json-shapes) alanlarıyla birlikte listelenmiştir.

Çıktı bir sözleşmedir:

- **Alanların adları, türleri ve anlamları değişmez.** Yeni sürümler yalnızca alan ekler; bu yüzden tanımadığınız alanları yok sayın. Bunun dışında bir değişiklik olursa sürüm notlarında açıkça belirtilir.
- **Metinlerin ifadesi değişebilir.** Hata, not, uyarı veya açıklama metinlerine göre değil, alanlara ve çıkış kodlarına göre eşleştirme yapın.
- **Her belge kendi şemasını belirtir.** İlk alan olan `$schema`, her alanın ne anlama geldiğini söyleyen [JSON Schema](https://json-schema.org) belgesinin adresidir.
- **Eksik, sıfır demek değildir.** witr'ın okuyamadığı bir sayı yazılmaz; 0 ise gerçek bir 0'dır, tek bir [istisna](../docs/reference.md#json-shapes) dışında. İçinde hiçbir şey olmayan bir liste `[]` olur ya da yazılmaz, asla `null` olmaz.

<a id="9-platform-support"></a><a id="91-feature-compatibility-matrix"></a>

## Platformlar

**Linux:** x86_64, arm64, loong64, 32 bit x86 ve 32 bit ARM (ARMv6 ve sonrası). **macOS, Windows ve FreeBSD:** x86_64 ve arm64.

Her tür arama dördünde de çalışır; zincir, servis ve süreç yöneticileri, konteynerler, SSH oturumları, soketler, Git, uyarılar, JSON ve gösterge paneli de öyle. Gerisi sistemin sunduklarına bağlıdır:

| | Linux | macOS | Windows | FreeBSD | |
|---|:---:|:---:|:---:|:---:|---|
| Bir şeyin neden çalışmadığı, `witr down` | ✅ | ✅ | ◐ | ◐ | Windows: son çıktı yok. FreeBSD: kendiliğinden sonlanan ya da root'un `sudo` olmadan durdurduğu bir servis kayıt bırakmaz |
| Önceki çalışmanın nasıl sonlandığı | ✅ | ✅ | ✅ | ◐ | FreeBSD: yalnızca konteynerler |
| Cron görevleri | ✅ | ✅ | – | ✅ | Windows: Görev Zamanlayıcı'nın işleri zamanlanmış görev olarak tanınmaz |
| Zamanlamalar | ✅ | ✅ | – | – | systemd zamanlayıcıları, launchd aralıkları ve takvimleri |
| Yeniden başlatma ayarı | ✅ | ✅ | ✅ | – | `Restart=`, KeepAlive, kurtarma eylemleri. Konteynerlerinki her yerde |
| Yeniden başlatma sayısı | ✅ | ◐ | ◐ | ◐ | Linux: servisler ve konteynerler. Diğerleri: konteynerler |
| Log konumu | ✅ | ✅ | ◐ | ✅ | Windows: Olay Görüntüleyicisi; bir sürecin yazdığı dosyalar değil |
| Ortam değişkenleri | ✅ | ◐ | ◐ | ✅ | macOS ve Windows, korumalı programlarınkini gizli tutar |
| Dosya kilitleri | ✅ | ✅ | – | ✅ | FreeBSD: 13.2 ve sonrası |
| Açık dosyalar (`--verbose`) | ✅ | ◐ | ◐ | ◐ | macOS: dosya sayısı ve ilk on dosya. Diğerleri: dosya sayısı |
| Kimin oturumundan başlatıldığı, örneğin `sudo` ile | ✅ | – | – | ✅ | |
| Bir SSH oturumunun hangi anahtarla açıldığı | ✅ | ◐ | – | ✅ | `sudo` ile; macOS'ta ayrıca `--verbose` ile |
| tmux veya screen oturumu | ✅ | ✅ | – | ✅ | |
| Snap, Flatpak, yükseltilmiş yetenekler (capabilities) | ✅ | – | – | – | |
| Duraklatma, öncelik değiştirme (renice) ve sinyaller | ✅ | ✅ | ◐ | ✅ | Windows: hangup ve interrupt yoktur; Terminate, Kill ile aynıdır |

✅ var &nbsp; ◐ kısmen &nbsp; – yok

Konteynerler: her yerde Docker, Podman, nerdctl ve Kubernetes; Linux ve macOS'ta Colima; Linux'ta Incus, LXC ve LXD; FreeBSD'de jail'ler; macOS'ta Apple'ın `container` aracı.

<a id="92-permissions-note"></a>

### Yetkiler

witr root olmadan çalışır, ancak sistem diğer kullanıcıların süreçlerini ondan gizleyebilir. Bu, yanıt için önemliyse witr bunu söyler; `sudo` (ya da Yönetici olarak çalıştırılan bir terminal) genellikle gerisini de gösterir.

- **`sudo: witr: command not found`:** sudo, witr'ın bulunduğu klasöre bakmaz. Bunun yerine `sudo "$(command -v witr)"` kullanın.
- **Bir konteynerin içinde** root bile diğer kullanıcıların süreçlerini göremeyebilir. Konteyneri `--cap-add SYS_PTRACE` ile başlatın.
- **Linux'ta bir şeyin neden çalışmadığını öğrenmek için** sistem günlüğünün (journal) okunması gerekir; bu da `sudo` ya da `adm` veya `systemd-journal` grubuna üyelik ister.

Her sistemin neleri gizlediği [witr neleri görebilir](../docs/reference.md#what-witr-can-see) başlığında anlatılır.

---

<div align="center">

**Artık bunun neden çalıştığını biliyorsunuz. Şunun neden çalışmadığını da.**

witr yanıldı mı, yoksa yanıt veremedi mi? [Bir issue açın](https://github.com/pranshuparmar/witr/issues/new/choose).<br>
Sorularınızı ve fikirlerinizi [Discussions](https://github.com/pranshuparmar/witr/discussions) bölümünde, kodunuzu ise [pull request](../CONTRIBUTING.md) olarak bekliyoruz.

[Apache 2.0](../LICENSE) &nbsp;·&nbsp; [Güvenlik](../SECURITY.md) &nbsp;·&nbsp; [GitHub Action](https://github.com/marketplace/actions/setup-witr) &nbsp;·&nbsp; [Deneme alanı](https://pranshuparmar.github.io/witr/?lang=tr) &nbsp;·&nbsp; [Gerçek Linux makinesi](https://pranshuparmar.github.io/tabserver/?machine=witr)

</div>
