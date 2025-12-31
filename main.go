package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("Kullanım: go run main.go <targets.yaml>")
	}
	inputFileName := os.Args[1]

	startTimestamp := time.Now().Format("2006-01-02_15-04-05")
	
	logFileName := fmt.Sprintf("output_%s.log", startTimestamp)

	logFile, err := os.Create(logFileName)
	if err != nil {
		fmt.Printf("Log dosyası oluşturulamadı: %v\n", err)
		return
	}
	defer logFile.Close()

	mw := io.MultiWriter(os.Stdout, logFile)

	fmt.Fprintf(mw, "--- TOR SCRAPER BAŞLATILIYOR [%s] ---\n", startTimestamp)

	inputFile, err := os.Open(inputFileName)
	if err != nil {
		fmt.Fprintf(mw, "[FATAL] Dosya okuma hatası: %v\n", err)
		return
	}
	defer inputFile.Close()

	var targets []string
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Boş satır ve yorumları atla
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// YAML tiresini temizle
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimSpace(line)
		
		if line != "" {
			targets = append(targets, line)
		}
	}
	fmt.Fprintf(mw, "[INFO] %d adet hedef yüklendi.\n", len(targets))

	dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:9050", nil, proxy.Direct)
	if err != nil {
		fmt.Fprintf(mw, "[FATAL] Tor Proxy hatası: %v\n", err)
		return
	}
	tran := &http.Transport{Dial: dialer.Dial}
	client := &http.Client{
		Transport: tran,
		Timeout:   30 * time.Second,
	}

	ipResp, err := client.Get("https://check.torproject.org/api/ip")
	if err != nil {
		fmt.Fprintf(mw, "[WARN] IP kontrolü yapılamadı: %v\n", err)
	} else {
		ipBody, _ := io.ReadAll(ipResp.Body)
		ipResp.Body.Close()
		fmt.Fprintf(mw, "[INIT] Tor IP Kontrolü: %s\n", strings.TrimSpace(string(ipBody)))
	}

	for _, url := range targets {
		targetURL := url
		if !strings.HasPrefix(targetURL, "http") {
			targetURL = "http://" + targetURL
		}

		fmt.Fprintf(mw, "[SCAN] Taranıyor: %s ... ", targetURL)

		resp, err := client.Get(targetURL)
		if err != nil {
			fmt.Fprintf(mw, "BASARISIZ -> %v\n", err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close() // Loop içinde defer yerine hemen kapatıyoruz
		if err != nil {
			fmt.Fprintf(mw, "OKUMA HATASI -> %v\n", err)
			continue
		}

		safeName := strings.ReplaceAll(targetURL, "://", "_")
		safeName  = strings.ReplaceAll(safeName, ".", "_")
		safeName  = strings.ReplaceAll(safeName, "/", "_")
		
		fileTimestamp := time.Now().Format("2006-01-02_15-04-05")
		
		outputFileName := fmt.Sprintf("%s_%s.html", safeName, fileTimestamp)

		// Dosyayı oluştur ve yaz
		outFile, err := os.Create(outputFileName)
		if err != nil {
			fmt.Fprintf(mw, "DOSYA YAZMA HATASI -> %v\n", err)
		} else {
			_, writeErr := outFile.Write(body)
			outFile.Close() // İşimiz bitince kapat
			
			if writeErr != nil {
				fmt.Fprintf(mw, "DOSYA YAZMA HATASI -> %v\n", writeErr)
			} else {
				fmt.Fprintf(mw, "BASARILI -> %s (%d byte)\n", outputFileName, len(body))
			}
		}
	}

	fmt.Fprintf(mw, "--- TARAMA TAMAMLANDI [%s] ---\n", time.Now().Format(time.DateTime))
}
