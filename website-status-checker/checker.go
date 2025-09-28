package main

import (
	"fmt"
	"net"
	"time"
)

func Checker(point string, port string) string {
	address := point + ":" + port
	timer := time.Duration(5 * time.Second)
	connect, err := net.DialTimeout("tcp", address, timer)

	var stats string
	if err != nil {
		stats = fmt.Sprintf("[DOWN] %v couldn't be reached\nError: %v", point, err)
	} else {
		stats = fmt.Sprintf("[UP] %v is reachable\nFrom: %v\nTo: %v", point, connect.LocalAddr(), connect.RemoteAddr())
		connect.Close() // Close the connection to prevent resource leak
	}
	return stats
}
