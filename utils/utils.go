package utils

import (
	"fmt"
	"strconv"
	"time"
)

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
