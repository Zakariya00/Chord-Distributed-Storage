package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"
)

var cNode = ChordNode{}

func main() {
	ip := os.Args[1]
	port := os.Args[2]
	address := ip + ":" + port
	id := hash(address).String()
	cNode.LocalNode = &Node{id, ip, port, address}
	fmt.Printf("LocalNode: %+v\n", *cNode.LocalNode)

	if len(os.Args) < 4 {
		cNode.create()

	} else {
		hostIP := os.Args[3]
		hostPort := os.Args[4]
		hostAddress := hostIP + ":" + hostPort
		hostID := hash(hostAddress).String()
		hostNode := Node{hostID, hostIP, hostPort, hostAddress}
		fmt.Printf("HostNode: %+v\n", hostNode)
		cNode.join(&hostNode)
	}

	err := rpc.Register(&cNode)
	if err != nil {
		log.Fatal("error registering node", err)
	}
	rpc.HandleHTTP()
	http.HandleFunc("/favicon.ico", faviconHandler)
	http.HandleFunc("/", serverHandler)

	l, e := net.Listen("tcp", ":"+cNode.LocalNode.Port)
	if e != nil {
		log.Fatal("listen error:", e)
	}
	go http.Serve(l, nil)

	for {
		cNode.handleKeyBoard()
	}
}
