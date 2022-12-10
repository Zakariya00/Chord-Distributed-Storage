package main

import (
	"fmt"
	"net/rpc"
	"strconv"
)

func (chord *ChordNode) call(address string, method string, request RpcArgs) (RpcArgs, error) {
	var reply RpcArgs
	client, err := rpc.DialHTTP("tcp", address)
	if err != nil {
		fmt.Println("RPC dial error:", err)
		return reply, err
	}
	defer client.Close()
	if err := client.Call(method, request, &reply); err != nil {
		fmt.Println("Client call error:", err)
		return reply, err
	}
	fmt.Println(reply.Value)
	return reply, nil
}

func (chord *ChordNode) getPredecessor() (*Node, error) {
	address := chord.Successor[0].Address
	response, err := chord.call(address, "ChordNode.SendPredecessor", RpcArgs{"0", "", nil, nil, nil})
	if err != nil {
		fmt.Println("Failure to get predecessor!!!!!! <", err)
		return nil, err
	}
	return response.RNode, nil
}

func (chord *ChordNode) getSuccessors() ([m]*Node, error) {
	var reply [m]*Node
	address := chord.Successor[0].Address
	client, err := rpc.DialHTTP("tcp", address)
	if err != nil {
		fmt.Println("RPC dial error:", err)
		return reply, nil
	}
	defer client.Close()

	if err := client.Call("ChordNode.SendSuccessors", RpcArgs{}, &reply); err != nil {
		fmt.Println("Client call error:", err)
		return reply, nil
	}
	fmt.Println("Sent Successors")
	return reply, nil
}

func (chord *ChordNode) notify() {
	address := chord.Successor[0].Address
	_, err := chord.call(address, "ChordNode.Notified", RpcArgs{"", "Notifying", chord.LocalNode, nil, nil})
	if err != nil {
		fmt.Println("Failure to send Notification! <", err)
	}
}

func (chord *ChordNode) find_succesor(sendTo *Node, id string) (bool, *Node) {
	address := sendTo.Address
	reply, err := chord.call(address, "ChordNode.FindingSuccesor", RpcArgs{id, "Find The Successor", nil, nil, nil})
	if err != nil {
		fmt.Println("Failure to find_succesor request! <", err)
	}

	flag, _ := strconv.ParseBool(reply.Value)
	node := reply.RNode

	return flag, node
}

func (chord *ChordNode) put_all() {
	address := chord.Successor[0].Address
	_, err := chord.call(address, "ChordNode.Put_all", RpcArgs{"", "", nil, nil, chord.Bucket})
	if err != nil {
		fmt.Println("Failure to hand over keys! <", err)
	}
}

func (chord *ChordNode) get_all() map[string]string {
	address := chord.Successor[0].Address
	reply, err := chord.call(address, "ChordNode.Get_all", RpcArgs{"", "GET", chord.LocalNode, nil, nil})
	if err != nil {
		fmt.Println("Failure to send Notification! <", err)
	}
	return reply.Keys
}
