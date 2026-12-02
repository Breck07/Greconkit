# portscanner

A lightweight, concurrent TCP port scanner written in Go using goroutines and the standard `net` library.

> **Disclaimer:** This tool is intended strictly for educational purposes and authorized network testing. Only scan networks and hosts you own or have explicit permission to test.

## Features

- **Concurrent Scanning:** Uses a configurable worker pool powered by Go goroutines.
- **IPv4 & IPv6 Support:** Safely formats host and port pairs using `net.JoinHostPort`.
- **Streamed Results:** Returns open ports asynchronously over a receive-only channel as they are discovered.
- **Zero External Dependencies:** Built exclusively with the Go standard library.

## Requirements

- **Go:** 1.25 or higher *(Developed with Go 1.27.4)*

## Installation

Add the package to your Go module:

```bash
go get <your-module-path>/portscanner
```

## Usage

### Scanning a Range of Ports

```go
package main

import (
	"fmt"
	"time"

	"<your-module-path>/portscanner"
)

func main() {
	// Initialize a scanner targeting localhost with a 500ms timeout and 100 workers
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

### Scanning a Single Port

```go
scanner := portscanner.NewScanner("127.0.0.1", 500*time.Millisecond, 1)

if scanner.ScanPort(80) {
	fmt.Println("Port 80 is open")
} else {
	fmt.Println("Port 80 is closed or filtered")
}
```

## API Reference

### `type PortScanner`

```go
type PortScanner struct {
	Host    string
	Timeout time.Duration
	Workers int
}
```

Represents a configurable TCP port scanner instance.

### `NewScanner`

```go
func NewScanner(host string, timeout time.Duration, workers int) *PortScanner
```

Creates and returns a pointer to a new `PortScanner` configured with the target `host`, connection `timeout`, and number of concurrent `workers`.

### `(*PortScanner) ScanPort`

```go
func (ps *PortScanner) ScanPort(port int) bool
```

Attempts a TCP connection to the specified `port` on `ps.Host`. Returns `true` if the connection succeeds within `ps.Timeout`, or `false` otherwise.

### `(*PortScanner) ScanPortRange`

```go
func (ps *PortScanner) ScanPortRange(startPort, endPort int) <-chan int
```

Spawns `ps.Workers` goroutines to scan all ports from `startPort` to `endPort` (inclusive). Open ports are sent to the returned receive-only channel, which closes automatically once all workers complete.

## Author

- **Breck** — Version 1.21 *(Created Nov 16, 2026)*
