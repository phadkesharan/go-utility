package utils

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func ConnectTCP(config Config, timeout int) (net.Conn, error) {
	if config.TLSConfiguration.IsEnabled {
		var caCertPool *x509.CertPool

		// Load CA cert if provided
		if config.TLSConfiguration.CAFile != "" {
			caCert, err := os.ReadFile(config.TLSConfiguration.CAFile)
			if err != nil {
				return nil, fmt.Errorf("failed to read CA file: %w", err)
			}
			caCertPool = x509.NewCertPool()
			if !caCertPool.AppendCertsFromPEM(caCert) {
				return nil, fmt.Errorf("failed to append CA cert")
			}
		}

		tlsCfg := &tls.Config{
			RootCAs:            caCertPool,
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: caCertPool == nil, // fallback for self-signed/no CA
		}

		dialer := &net.Dialer{Timeout: time.Duration(timeout) * time.Second}
		return tls.DialWithDialer(dialer, "tcp", config.ServerAddr, tlsCfg)
	}

	return net.DialTimeout("tcp", config.ServerAddr, time.Duration(timeout)*time.Second)
}

// randomMAC generates a random MAC address string
func RandomMAC() string {
	b := make([]byte, 4)
	// Set the first byte to a locally administered address (LAA)
	b[0] = 0x02
	for i := 1; i < 4; i++ {
		b[i] = byte(time.Now().UnixNano() >> (8 * i) % 0xFF)
	}
	return fmt.Sprintf("99:99:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3])
}

func GetSequentialMAC(n int) string {
	return fmt.Sprintf("99:99:99:99:99:%02x", n)
}

func GetSequentialMACforNVR(baseMACaddress string, index int) string {
	// Remove colons from the MAC address
	cleanMAC := ""
	for _, c := range baseMACaddress {
		if c != ':' {
			cleanMAC += string(c)
		}
	}
	i, _ := strconv.Atoi(cleanMAC)
	return strconv.Itoa(i + index)
}
