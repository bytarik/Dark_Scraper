# ⚡ Dark_Scraper - Advanced Dark Web CTI Tool

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![Tor Network](https://img.shields.io/badge/Network-Tor%20Onion-7D4698?style=flat&logo=tor-browser)

**Dark_Scraper**, Siber Tehdit İstihbaratı (CTI) uzmanları ve güvenlik araştırmacıları için geliştirilmiş, **Go (Golang)** tabanlı gelişmiş bir Dark Web otomasyon ve veri toplama aracıdır.

Bu araç, `.onion` uzantılı siteleri (Forumlar, Marketler, Ransomware blogları) otomatik olarak tarar, anti-bot korumalarını (Dread) aşar ve delil niteliğinde tam sayfa ekran görüntüleri ile HTML dökümlerini kaydeder.

---

## 🚀 Özellikler

### 🛡️ İleri Seviye OpSec ve Bağlantı
* **Akıllı Tor Yönetimi:** Sistemde Tor servisini (Port 9050) veya Tor Browser'ı (Port 9150) otomatik algılar. Kapalıysa otomatik başlatır ve bağlantı kurulana kadar bekler.
* **IP Sızıntı Koruması:** WebRTC devre dışı bırakılmış özel `Chromedp` yapılandırması ve `golang.org/x/net/proxy` ile tam SOCKS5 tünelleme.
* **Protokol Uyumluluğu:** `net/http` ve `http.Transport` kullanılarak oluşturulmuş özel HTTP istemci mimarisi ile ön bağlantı kontrolü.

### 🧠 Akıllı Tarama ve Anti-Bot Bypass
* **Otomatik Koruma Aşma:**
    * **Dread:** DDoS bekleme ekranlarını algılar ve gereken süre kadar (35sn) bekler.
* **Masaüstü Emülasyonu:** Windows 10 / Chrome user-agent ve 1920x1080 çözünürlük ile gerçek kullanıcı taklidi yapar.

### 📂 Adli Bilişim (Forensics) Odaklı Kayıt
* **Tam Sayfa Ekran Görüntüsü:** Sayfa ne kadar uzun olursa olsun aşağı kadar kaydırır ve tek parça `.png` olarak kaydeder.
* **HTML Dökümü:** Sayfanın render edilmiş son halini `.html` olarak saklar.
* **Detaylı Loglama:** `scan_report.log` dosyasında her adımı (INIT, HTTP, BYPASS, SAVE, ERROR) saniyesi saniyesine ve işlem türüne göre kayıt altına alır.

### ⚙️ Sistem Kararlılığı ve UX
* **Etkileşimli Menü:** Otomatik (Tüm Liste) veya Manuel (Seçmeli, örn: "1,3,5") tarama modu.
* **Crash Recovery:** Beklenmedik hatalarda programın çökmesini engelleyen ve hatayı raporlayan "Panic Recovery" sistemi.
* **Graceful Shutdown:** `Ctrl+C` ile çıkış yapıldığında verileri kaybetmeden güvenli kapanış ve loglama.
* **Restart Döngüsü:** Görev bittiğinde çıkış yapma veya programı yeniden başlatma seçeneği.

---

## 🛠️ Kurulum

Projenin çalışması için bilgisayarınızda **Go** ve **Tor** kurulu olmalıdır.

```bash
git clone [https://github.com/bytarik/Dark-Scraper.git](https://github.com/bytarik/Dark_Scraper.git)
cd Dark_Scraper
go mod init Dark_Scraper
go mod tidy

```
# Tor kurulumu

MacOS: ```brew install tor && brew services start tor```

Windows: Tor Browser indirin ve açın ("Connect" butonuna basın).

Linux: ```sudo apt install tor && sudo service tor start```

---

# 📖 Kullanım

Proje ana dizinindeki ```targets.yaml``` dosyasına taramak istediğiniz ```.onion``` adreslerini ekleyin.

YAML

```bash
targets:
  - name: "Darkzone"
    url: "[http://darkobds5j7xpsncsexzwhzaotyc4sshuiby3wtxslq5jy2mhrulnzad.onion/](http://darkobds5j7xpsncsexzwhzaotyc4sshuiby3wtxslq5jy2mhrulnzad.onion/)"
  - name: "Dread"
    url: "[http://dreadytofatroptsdj6io7l3xptbet6onoyno2yv7jicoxknyazubrad.onion/](http://dreadytofatroptsdj6io7l3xptbet6onoyno2yv7jicoxknyazubrad.onion/)"
```

Aracı Çalıştırın:
```bash
go run main.go
```

Mod Seçimi: Program açıldığında Tor bağlantısını kontrol edecek ve size soracaktır:

1) Otomatik Mod: Listedeki her şeyi sırayla tarar.
2) Manuel Mod: Sadece istediğiniz siteleri (Örn: 1,3) tarar.

# 📂 Çıktı Yapısı
Tarama tamamlandığında Outputs klasörü altında her site için hiyerarşik bir yapı oluşturulur:
```
Dark_Scraper/
├── targets.yaml
├── logs/
│   └── scan_report.log  <-- (Detaylı Operasyon ve Hata Logları)
└── Outputs/
    ├── Darkzone/
    │   ├── HTML/
    │   │   └── 2025-12-31_14-00-01_full.html
    │   └── Screenshots/
    │       └── 2025-12-31_14-00-01_fullpage.png
    └── Dread/
        ├── HTML/
        └── Screenshots/
```
