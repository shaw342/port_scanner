package scanner

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	Host      string
	StartPort int
	EndPort   int
	Timeout   time.Duration
	Workers   int
}

// Result représente un port ouvert détecté.
type Result struct {
	Port int
}

// ScanPort teste si un port TCP est ouvert sur l'hôte donné.
func ScanPort(host string, port int, timeout time.Duration) bool {
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Run lance le scan avec un pool de workers.
// Il appelle onFound à chaque port ouvert détecté et onProgress pour la progression.
func Run(cfg Config, onFound func(port int), onProgress func(scanned, total int)) []int {
	total := cfg.EndPort - cfg.StartPort + 1
	ports := make(chan int, cfg.Workers)
	var mu sync.Mutex
	var openPorts []int
	var wg sync.WaitGroup
	var scanned atomic.Int64

	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range ports {
				if ScanPort(cfg.Host, port, cfg.Timeout) {
					mu.Lock()
					openPorts = append(openPorts, port)
					mu.Unlock()
					if onFound != nil {
						onFound(port)
					}
				}
				count := int(scanned.Add(1))
				if onProgress != nil && count%500 == 0 {
					onProgress(count, total)
				}
			}
		}()
	}

	for port := cfg.StartPort; port <= cfg.EndPort; port++ {
		ports <- port
	}
	close(ports)

	wg.Wait()

	if onProgress != nil {
		onProgress(total, total)
	}

	sort.Ints(openPorts)
	return openPorts
}

func (r Result) String() string {
	return fmt.Sprintf("Port %d is open", r.Port)
}
