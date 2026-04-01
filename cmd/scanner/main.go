package main

import (
	"flag"
	"fmt"
	"time"

	"port_scanner/internal/scanner"
)

func main() {
	host := flag.String("host", "127.0.0.1", "cible à scanner")
	startPort := flag.Int("start", 1, "port de début")
	endPort := flag.Int("end", 65535, "port de fin")
	timeout := flag.Duration("timeout", 500*time.Millisecond, "timeout par connexion")
	workers := flag.Int("workers", 200, "nombre de goroutines")
	flag.Parse()

	cfg := scanner.Config{
		Host:      *host,
		StartPort: *startPort,
		EndPort:   *endPort,
		Timeout:   *timeout,
		Workers:   *workers,
	}

	fmt.Printf("Scan de %s [ports %d-%d] avec %d workers\n", cfg.Host, cfg.StartPort, cfg.EndPort, cfg.Workers)
	start := time.Now()

	onFound := func(port int) {
		fmt.Printf("  [+] PORT %d/tcp OUVERT\n", port)
	}

	onProgress := func(scanned, total int) {
		pct := float64(scanned) / float64(total) * 100
		fmt.Printf("\r  Progression: %d/%d (%.0f%%)", scanned, total, pct)
	}

	openPorts := scanner.Run(cfg, onFound, onProgress)

	fmt.Printf("\n\n--- Résultats ---\n")
	for _, port := range openPorts {
		fmt.Printf("  PORT %d/tcp OUVERT\n", port)
	}
	fmt.Printf("\n%d ports ouverts sur %d scannés (en %s)\n",
		len(openPorts), cfg.EndPort-cfg.StartPort+1, time.Since(start).Round(time.Millisecond))
}
