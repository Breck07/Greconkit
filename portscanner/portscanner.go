package portscanner

/*
	Author: Breck, Version 1.21
	Creation Date: Nov 16, 2026
	GO VERSION: 1.27.4

	Open source multithreaded port scanner
	implemented with goroutines and net library.
	This library is updated often, check the repository
	for new releases.

	*WARNING* This port scanner is to be used only on networks
	with given permission and educational purposes!
*/

import (
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ScanResult struct {
	Port    int
	Open    bool
	Banner  string
	Service string
}

// Struct for the port scanner
type PortScanner struct {
	Host    string
	Timeout time.Duration
	Workers int
}

// This function creates a new port scanner with passed in parameters
func NewScanner(host string, timeout time.Duration, workers int) *PortScanner {
	return &PortScanner{
		Host:    host,
		Timeout: timeout,
		Workers: workers,
	}
}

// Scans a single port and returns boolean value
func (ps *PortScanner) ScanPort(port int) ScanResult {
	result := ScanResult{Port: port, Open: false}
	ipAddr := net.JoinHostPort(ps.Host, strconv.Itoa(port)) // Itoa to handle IPv6 & IPv4

	// Attempt to connect by dialing via TCP
	conn, err := net.DialTimeout("tcp", ipAddr, ps.Timeout)

	if err != nil {
		return result
	}
	defer conn.Close()

	result.Open = true
	conn.SetReadDeadline(time.Now().Add(ps.Timeout))

	// Read in first banner bytes to grab service
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		conn.Write([]byte("HEAD / HTTP/1.0\r\n\r\n"))
		conn.SetReadDeadline(time.Now().Add(ps.Timeout))
		n, err = conn.Read(buffer)
		if err != nil {
			result.Service = "Unknown"
			return result
		}
	}

	// Grab the banner then set the result struct banner to it, and the service
	banner := strings.TrimSpace(string(buffer[:n]))
	result.Banner = banner
	result.Service = identifyService(banner, port)

	return result
}

// Function to identify the service running on a port
func identifyService(banner string, port int) string {
	lower := strings.ToLower(banner)

	switch {
	case strings.HasPrefix(lower, "ssh-"):
		return "SSH"
	case strings.Contains(lower, "http/"):
		return "HTTP"
	case strings.HasPrefix(lower, "220") && (strings.Contains(lower, "ftp") || port == 21):
		return "FTP"
	case strings.HasPrefix(lower, "220") && (strings.Contains(lower, "smtp") || port == 25 || port == 587):
		return "SMTP"
	case strings.HasPrefix(lower, "+ok"):
		return "POP3"
	case strings.HasPrefix(lower, "* ok"):
		return "IMAP"
	case strings.Contains(lower, "mysql") || strings.Contains(lower, "mariadb"):
		return "MySQL / MariaDB"
	case strings.Contains(lower, "redis") || strings.HasPrefix(lower, "-err"):
		return "Redis"
	default:
		return "Unknown"
	}
}

// This function scans a range of ports using goroutines
func (ps *PortScanner) ScanPortRange(startPort, endPort int) <-chan ScanResult {
	ports := make(chan int, ps.Workers) // Channel size is set to the # of workers so each worker has a port
	results := make(chan ScanResult)
	var wg sync.WaitGroup // Wait group tracks active workers in sync

	// Starts the workers
	for i := 0; i < ps.Workers; i++ {
		wg.Go(func() {
			for p := range ports {
				res := ps.ScanPort(p)
				if res.Open {
					results <- res // Send the port into results if it is open
				}
			}
		})
	}

	// Loads ports into channel
	go func() {
		for p := startPort; p <= endPort; p++ {
			ports <- p
		}
		close(ports)
	}()

	// Spins up closing function to wait for wg to finish and then closes results channel
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}
