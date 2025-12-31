package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"golang.org/x/net/proxy"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Targets []Target `yaml:"targets"`
}
type Target struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}
type TorIPResponse struct {
	IsTor bool   `json:"IsTor"`
	IP    string `json:"IP"`
}

var (
	activePort      string
	activeProxyAddr string
	outputBaseDir   = "Outputs"
	logsDir         = "logs"
	logFileName     = "scan_report.log"
	reportLogger    *log.Logger
	logMutex        sync.Mutex
	maxConcurrency  = 5
	userAgents = []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
)

func main() {
	rand.Seed(time.Now().UnixNano())
	setupDirectories()
	setupLogger()
	setupSignalHandler()

	defer func() {
		if r := recover(); r != nil {
			logSystem("CRASH", fmt.Sprintf("KRİTİK HATA: %v", r))
			fmt.Println(colorRed("\n[!] Program çöktü."))
		}
	}()

	fmt.Println(colorCyan("=== Dark_Scraper v1.0 ==="))
	logSystem("INIT", fmt.Sprintf("Sistem başlatılıyor. OS: %s | Max Threads: %d", runtime.GOOS, maxConcurrency))

	for {
		runMainProcess()

		if !askToRestart() {
			logSystem("EXIT", "Kullanıcı çıkış yaptı.")
			fmt.Println(colorCyan("Güle güle!"))
			break
		}
		logSystem("RESTART", "Yeniden başlatılıyor...")
		fmt.Println("\n--------------------------------------------------")
	}
}

func runMainProcess() {
	setupTorService()
	
	if !verifyTorIP() {
		logSystem("FATAL", "Tor bağlantısı başarısız. IP gizlenemedi.")
		return
	}

	allTargets, err := loadTargets("targets.yaml")
	if err != nil {
		logSystem("ERROR", fmt.Sprintf("Dosya hatası: %v", err))
		return
	}

	selectedTargets := showSelectionMenu(allTargets)
	if len(selectedTargets) == 0 {
		return
	}

	logSystem("USER", fmt.Sprintf("Tarama başlatıldı. Hedef sayısı: %d", len(selectedTargets)))
	fmt.Printf("\n[INFO] %d adet hedef taranacak. (Eş Zamanlı Mod)\n", len(selectedTargets))

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrency)
	startTime := time.Now()

	for i, t := range selectedTargets {
		wg.Add(1)

		go func(idx int, target Target) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			target.URL = strings.TrimSpace(target.URL)
			processTarget(target, idx+1, len(selectedTargets))

		}(i, t)
	}

	fmt.Println(colorCyan("\n>>> Tüm görevler dağıtıldı, tamamlanmaları bekleniyor..."))
	wg.Wait()

	totalDuration := time.Since(startTime)
	logSystem("FINISH", fmt.Sprintf("Tüm görevler tamamlandı. Toplam Süre: %s", totalDuration))
	fmt.Printf(colorGreen("\n=== TÜM TARAMALAR BİTTİ (Süre: %s) ===\n"), totalDuration)
}

func processTarget(t Target, currentIdx, totalCount int) {
	startTime := time.Now()
	var logBuffer bytes.Buffer

	currentUA := getRandomUserAgent()

	addLog := func(level, msg string) {
		timestamp := time.Now().Format("15:04:05")
		line := fmt.Sprintf("[%s] [%s] %s", timestamp, level, msg)
		logBuffer.WriteString(line + "\n")
	}

	fmt.Printf(colorCyan("\n %s başlatıldı... \n"), t.Name)
	addLog("START", fmt.Sprintf(">>> HEDEF: %s", t.Name))

	baseDir := filepath.Join(outputBaseDir, sanitizeName(t.Name))
	htmlDir := filepath.Join(baseDir, "HTML")
	imgDir := filepath.Join(baseDir, "Screenshots")
	os.MkdirAll(htmlDir, 0755)
	os.MkdirAll(imgDir, 0755)

	httpStatus, httpErr := dummyHTTPCheck(t, currentUA)
	if httpErr != nil {
		addLog("WARN", fmt.Sprintf("HTTP Ön Kontrol: %v", httpErr))
	} else {
		addLog("HTTP", fmt.Sprintf("HTTP OK (Code: %d)", httpStatus))
	}

	ctx, cancel := getChromeContext(currentUA)
	defer cancel()

	var htmlContent string
	var buf []byte
	timestamp := time.Now().Format("2006-01-02_15-04-05")

	tasks := []chromedp.Action{
		chromedp.ActionFunc(func(ctx context.Context) error {
			page.SetLifecycleEventsEnabled(true).Do(ctx)
			page.HandleJavaScriptDialog(true).Do(ctx)
			return nil
		}),
		emulation.SetDeviceMetricsOverride(1920, 1080, 1.0, false),
	}
	tasks = append(tasks, chromedp.Navigate(t.URL))
	bypassName := "Standart"
	var sleepTime time.Duration = 10 * time.Second

	if strings.Contains(strings.ToLower(t.Name), "dread") {
		bypassName = "Dread DDoS"
		sleepTime = 35 * time.Second
	}
	if sleepTime > 0 {
		tasks = append(tasks, chromedp.Sleep(sleepTime))
	}
	addLog("BYPASS", fmt.Sprintf("Koruma Modu: %s", bypassName))

	tasks = append(tasks,
		chromedp.Evaluate(`window.scrollTo(0, document.body.scrollHeight);`, nil),
		chromedp.Sleep(2*time.Second),
		chromedp.OuterHTML("html", &htmlContent),
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, _, contentSize, _, _, _, err := page.GetLayoutMetrics().Do(ctx)
			if err != nil {
				return err
			}
			width, height := int64(math.Ceil(contentSize.Width)), int64(math.Ceil(contentSize.Height))
			if height > 20000 {
				height = 20000
			}

			addLog("CHROME", fmt.Sprintf("Screenshot: %dx%d", width, height))

			err = emulation.SetDeviceMetricsOverride(width, height, 1, false).
				WithScreenOrientation(&emulation.ScreenOrientation{Type: emulation.OrientationTypePortraitPrimary}).Do(ctx)
			if err != nil {
				return err
			}

			buf, err = page.CaptureScreenshot().WithQuality(90).
				WithClip(&page.Viewport{X: 0, Y: 0, Width: float64(width), Height: float64(height), Scale: 1}).Do(ctx)
			return err
		}),
	)

	err := chromedp.Run(ctx, tasks...)

	statusColor := colorGreen
	statusText := "BAŞARILI"

	if err != nil {
		addLog("ERROR", fmt.Sprintf("İşlem Hatası: %v", err))
		statusColor = colorRed
		statusText = "HATA"
		if htmlContent != "" {
			addLog("INFO", "Kısmi HTML kurtarıldı.")
		}
	} else {
		addLog("SUCCESS", "Veri çekildi.")
	}
	if htmlContent != "" {
		fPath := filepath.Join(htmlDir, fmt.Sprintf("%s_full.html", timestamp))
		ioutil.WriteFile(fPath, []byte(htmlContent), 0644)
	}
	if len(buf) > 0 {
		fPath := filepath.Join(imgDir, fmt.Sprintf("%s_fullpage.png", timestamp))
		ioutil.WriteFile(fPath, buf, 0644)
	}

	duration := time.Since(startTime)
	addLog("END", fmt.Sprintf("<<< İŞLEM TAMAMLANDI (%s)", duration))

	logMutex.Lock()
	defer logMutex.Unlock()

	if reportLogger != nil {
		reportLogger.Println("\n" + strings.Repeat("-", 50))
		reportLogger.Println(fmt.Sprintf("RAPOR: %s", t.Name))
		reportLogger.Println(strings.Repeat("-", 50))
		reportLogger.Print(logBuffer.String())
	}

	fmt.Printf(statusColor("[%s] %s (Süre: %s)\n"), statusText, t.Name, duration)
}

func logSystem(level, msg string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	formattedMsg := fmt.Sprintf("%s [%s] %s", timestamp, level, msg)

	if reportLogger != nil {
		reportLogger.Println(formattedMsg)
	}
}

func showSelectionMenu(targets []Target) []Target {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n--- TARAMA MODU SEÇİN ---")
		fmt.Println("1) Otomatik Mod (Tüm Liste)")
		fmt.Println("2) Manuel Mod (Seçmeli)")
		fmt.Print("Seçiminiz (1/2): ")
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())
		if choice == "1" {
			return targets
		}
		if choice == "2" {
			return manualSelection(targets)
		}
		fmt.Println(colorRed("Geçersiz giriş."))
	}
}

func manualSelection(targets []Target) []Target {
	fmt.Println("\n--- HEDEF LİSTESİ ---")
	for i, t := range targets {
		fmt.Printf("%d) %s (%s)\n", i+1, t.Name, t.URL)
	}
	fmt.Println("\nSeçimlerinizi virgülle ayırın (Örn: 1,3) veya 'hepsi':")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input := strings.TrimSpace(scanner.Text())
	if strings.ToLower(input) == "hepsi" {
		return targets
	}
	var selected []Target
	parts := strings.Split(input, ",")
	for _, p := range parts {
		idx, err := strconv.Atoi(strings.TrimSpace(p))
		if err == nil && idx > 0 && idx <= len(targets) {
			selected = append(selected, targets[idx-1])
		}
	}
	return selected
}

func askToRestart() bool {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\n==========================================")
	fmt.Println("1) ÇIKIŞ (Exit)")
	fmt.Println("2) YENİDEN BAŞLAT (New Scan)")
	fmt.Print("Seçiminiz: ")
	scanner.Scan()
	return strings.TrimSpace(scanner.Text()) == "2"
}

func setupSignalHandler() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("\n" + colorRed("!!! KESME SİNYALİ (Ctrl+C) !!!"))
		logSystem("ABORT", "Kullanıcı durdurdu.")
		os.Exit(1)
	}()
}

func setupDirectories() {
	os.MkdirAll(outputBaseDir, 0755)
	os.MkdirAll(logsDir, 0755)
}

func setupLogger() {
	f, _ := os.OpenFile(filepath.Join(logsDir, logFileName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	reportLogger = log.New(f, "", 0)
}

func setupTorService() {
	for i := 0; i < 2; i++ {
		if checkPort("9050") {
			activePort = "9050"
			break
		}
		if checkPort("9150") {
			activePort = "9150"
			break
		}
		if i == 0 {
			logSystem("SYS", "Tor başlatılıyor...")
			startTorProcess()
			time.Sleep(10 * time.Second)
		}
	}
	if activePort == "" {
		logSystem("FATAL", "Tor başlatılamadı.")
		return
	}
	activeProxyAddr = "127.0.0.1:" + activePort
	logSystem("SYS", fmt.Sprintf("Tor aktif: %s", activePort))
}

func verifyTorIP() bool {
	client, _ := getTorHttpClient()
	
	resp, err := client.Get("https://check.torproject.org/api/ip")
	if err != nil {
		logSystem("ERROR", fmt.Sprintf("IP Kontrol Hatası: %v", err))
		return false
	}
	defer resp.Body.Close()

	var result TorIPResponse
	body, _ := ioutil.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &result); err != nil {
		logSystem("ERROR", "JSON Parse hatası")
		return false
	}

	if result.IsTor {
		msg := fmt.Sprintf("Tor Bağlantısı Doğrulandı! IP: %s", result.IP)
		logSystem("NET", msg)
		fmt.Println(colorGreen(">>> " + msg))
		return true
	} else {
		logSystem("WARN", "Tor ağına bağlı değilsiniz!")
		return false
	}
}

func dummyHTTPCheck(t Target, ua string) (int, error) {
	client, err := getTorHttpClient()
	if err != nil {
		return 0, err
	}
	req, _ := http.NewRequest("GET", t.URL, nil)
	req.Header.Set("User-Agent", ua)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func getChromeContext(ua string) (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer("socks5://"+activeProxyAddr),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("ignore-certificate-errors", true),
		chromedp.UserAgent(ua),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, _ := chromedp.NewContext(allocCtx)
	ctx, _ = context.WithTimeout(ctx, 400*time.Second)
	return ctx, cancel
}

func getTorHttpClient() (*http.Client, error) {
	dialer, err := proxy.SOCKS5("tcp", activeProxyAddr, nil, proxy.Direct)
	if err != nil {
		return nil, err
	}
	return &http.Client{
		Transport: &http.Transport{Dial: dialer.Dial},
		Timeout:   15 * time.Second,
	}, nil
}

func checkPort(port string) bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func startTorProcess() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		if _, err := os.Stat("/opt/homebrew/bin/tor"); err == nil {
			cmd = exec.Command("/opt/homebrew/bin/tor")
		} else {
			cmd = exec.Command("open", "-a", "Tor Browser")
		}
	case "windows":
		cmd = exec.Command("tor")
	case "linux":
		cmd = exec.Command("tor")
	}
	if cmd != nil {
		cmd.Start()
	}
}

func getRandomUserAgent() string {
	return userAgents[rand.Intn(len(userAgents))]
}

func loadTargets(f string) ([]Target, error) {
	d, err := ioutil.ReadFile(f)
	if err != nil {
		return nil, err
	}
	var c Config
	yaml.Unmarshal(d, &c)
	return c.Targets, nil
}

func sanitizeName(name string) string { return strings.ReplaceAll(strings.TrimSpace(name), " ", "_") }
func colorGreen(s string) string      { return "\033[32m" + s + "\033[0m" }
func colorRed(s string) string        { return "\033[31m" + s + "\033[0m" }
func colorCyan(s string) string       { return "\033[36m" + s + "\033[0m" }