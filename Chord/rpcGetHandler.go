package main

import (
	"fmt"
	"strconv"
)

func (chord *ChordNode) Ping(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Ping>:", args.Value)
	*reply = RpcArgs{"", "Ping Back", nil, nil, nil}
	return nil
}

func (chord *ChordNode) Get(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Get>")
	value := chord.Bucket[args.Key]
	fmt.Println("Lookup for Key:", args.Key)
	fmt.Println("Found value:", value)
	*reply = RpcArgs{"", value, nil, nil, nil}
	return nil
}

func (chord *ChordNode) Put(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Put>")
	chord.Bucket[args.Key] = args.Value
	fmt.Println("Stored Key & Value pair:", args.Key, args.Value)
	*reply = RpcArgs{"", "Stored", nil, nil, nil}
	return nil
}

func (chord *ChordNode) Delete(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Delete>")
	delete(chord.Bucket, args.Key)
	fmt.Println("Deleted key:", args.Key)
	*reply = RpcArgs{"", "Deleted", nil, nil, nil}
	return nil
}

func (chord *ChordNode) SendPredecessor(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Sending Predecessor>")
	*reply = RpcArgs{"", "Sent Predecessor", chord.Predecessor, nil, nil}
	return nil
}

func (chord *ChordNode) SendSuccessors(args RpcArgs, reply *[m]*Node) error {
	fmt.Println("<Sending Successors>")
	*reply = chord.Successor
	return nil
}

func (chord *ChordNode) Notified(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Notifying Node>")
	chord.notifed(args.RNode)
	*reply = RpcArgs{"", "Node Notified", nil, nil, nil}
	return nil
}

func (chord *ChordNode) FindingSuccesor(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Finding Succesor>")
	flag, node := chord.find_successor(args.Key)
	*reply = RpcArgs{"", strconv.FormatBool(flag), node, nil, nil}
	return nil
}

func (chord *ChordNode) Put_all(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Putting All>")
	received := args.Keys
	for key, value := range received {
		chord.Bucket[key] = value
	}
	*reply = RpcArgs{"", "Received Bucket", nil, nil, nil}
	return nil
}

func (chord *ChordNode) Get_all(args RpcArgs, reply *RpcArgs) error {
	fmt.Println("<Getting All>")
	newBucket := make(map[string]string)
	for key, value := range chord.Bucket {
		if between1(chord.Predecessor.Id, key, args.Key, true) {
			newBucket[key] = value
			delete(chord.Bucket, key)
		}
	}
	*reply = RpcArgs{"", "", nil, nil, newBucket}
	return nil
}
