package scanner

import (
	"net"
	"testing"
	"time"
)

func startTestServer(t *testing.T) (int, func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("impossible de démarrer le listener: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	return port, func() { listener.Close() }
}

func TestScanPort_Open(t *testing.T) {
	port, cleanup := startTestServer(t)
	defer cleanup()

	if !ScanPort("127.0.0.1", port, 1*time.Second) {
		t.Errorf("le port %d devrait être ouvert", port)
	}
}

func TestScanPort_Closed(t *testing.T) {
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	if ScanPort("127.0.0.1", port, 500*time.Millisecond) {
		t.Errorf("le port %d devrait être fermé", port)
	}
}

func TestRun(t *testing.T) {
	port, cleanup := startTestServer(t)
	defer cleanup()

	cfg := Config{
		Host:      "127.0.0.1",
		StartPort: port,
		EndPort:   port,
		Timeout:   1 * time.Second,
		Workers:   1,
	}

	var found []int
	results := Run(cfg, func(p int) {
		found = append(found, p)
	}, nil)

	if len(results) != 1 || results[0] != port {
		t.Errorf("attendu [%d], obtenu %v", port, results)
	}
	if len(found) != 1 || found[0] != port {
		t.Errorf("callback onFound: attendu [%d], obtenu %v", port, found)
	}
}
