package main

import (
	"fmt"
	"log"
	"net"
	"os"
)

func getLocalAddress() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)

	return localAddr.IP.String()
}

func fileExists(fileName string) bool {
	if _, err := os.Stat(fileName); err == nil {
		//fmt.Printf("File exists\n")
		return true
	} else {
		fmt.Printf("File does not exist\n")
		return false
	}
}
