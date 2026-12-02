# Greconkit

A modular Go reconnaissance library providing prebuilt, importable recon tools for security engineers and developers.

> **Disclaimer:** Greconkit is intended strictly for educational purposes and authorized security assessments. Only run these tools against networks, domains, and systems you own or have explicit permission to test.

## Packages & Roadmap

| Package | Description | Status |
| :--- | :--- | :--- |
| **`portscanner`** | Concurrent TCP port scanner using goroutines and the standard `net` library | Available (`v1.21`) |
| **`subdomain`** | Subdomain enumeration and discovery | Planned |
| **`subdir`** | Web directory and path brute-forcing/discovery | Planned |
| **`whoisllm`** | LLM-powered WHOIS lookup parsing and threat/ownership analysis | Planned |

## Requirements

- **Go:** 1.25 or higher *(Developed with Go 1.27.4)*

## Installation

```bash
go get ://github.com<your-username>/greconkit
```

---

## Package: `portscanner`

### Features

- **Concurrent Scanning:** Configurable worker pool powered by Go goroutines.
- **IPv4 & IPv6 Support:** Safely formats host and port pairs via `net.JoinHostPort`.
- **Streamed Results:** Emits open ports asynchronously over a receive-only channel as they are discovered.
- **Zero External Dependencies:** Built exclusively with the Go standard library.

### Usage

#### Scanning a Port Range

```go
package main

import (
	"fmt"
	"time"

	"://github.com<your-username>/greconkit/portscanner"
)

func main() {
	// Target localhost with a 500ms timeout and 100 concurrent workers
	scanner := portscanner.NewScanner("127.0.0.1", 500*time.Millisecond, 100)

	// Scan ports 1 through 1024
	openPorts := scanner.ScanPortRange(1, 1024)

	fmt.Println("Scanning ports...")
	for port := range openPorts {
		fmt.Printf("Port %d is open\n", port)
	}
	fmt.Println("Scan complete.")
}
```

#### Scanning a Single Port

```go
scanner := portscanner.NewScanner("127.0.0.1", 500*time.Millisecond, 1)

if scanner.ScanPort(80) {
	fmt.Println("Port 80 is open")
} else {
	fmt.Println("Port 80 is closed or filtered")
}
```

### API Reference

#### `type PortScanner`

```go
type PortScanner struct {
	Host    string
	Timeout time.Duration
	Workers int
}
```

#### `NewScanner`

```go
func NewScanner(host string, timeout time.Duration, workers int) *PortScanner
```

Creates a new `PortScanner` configured with a target `host`, dial `timeout`, and `workers` pool size.

#### `(*PortScanner) ScanPort`

```go
func (ps *PortScanner) ScanPort(port int) bool
```

Attempts a TCP connection to `port` on `ps.Host`. Returns `true` if the port accepts a connection before `ps.Timeout` expires.

#### `(*PortScanner) ScanPortRange`

```go
func (ps *PortScanner) ScanPortRange(startPort, endPort int) <-chan int
```

Launches `ps.Workers` goroutines to scan ports `startPort` through `endPort` (inclusive) and streams open port numbers to the returned channel until all workers finish.

---

## Author

- **Breck** — `portscanner` v1.21 *(Nov 16, 2026)*
