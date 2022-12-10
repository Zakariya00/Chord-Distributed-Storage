package main

import (
	"fmt"
	"os"
)

func (chord *ChordNode) LookUp(fileName string) *Node {
	fileKey := hash(fileName).String()
	hasIt := chord.find(chord.Successor[0], fileKey)
	fmt.Printf("LookUp <%s : %s>: %+v\n", fileName, fileKey, hasIt)
	chord.call(hasIt.Address, "ChordNode.Get", RpcArgs{fileKey,
		"", nil, nil, nil})
	return hasIt
}

func (chord *ChordNode) StoreFile(filePath string) {
	fileKey := hash(filePath).String()
	sendTo := chord.LookUp(filePath)
	fmt.Printf("StoreFile <%s : %s>: %+v\n", filePath, fileKey, sendTo)
	postSender(sendTo.Address, filePath)
	chord.call(sendTo.Address, "ChordNode.Put", RpcArgs{fileKey,
		filePath, nil, nil, nil})
}

func (chord *ChordNode) DeleteFile(filePath string) {
	fileKey := hash(filePath).String()
	sendTo := chord.LookUp(filePath)
	fmt.Printf("DeleteFile <%s : %s>: %+v\n", filePath, fileKey, sendTo)
	chord.call(sendTo.Address, "ChordNode.Delete", RpcArgs{fileKey, "",
		nil, nil, nil})

}

func (chord *ChordNode) PrintState() {
	fmt.Printf("Node: %+v\n", *chord.LocalNode)
	if chord.Predecessor != nil {
		fmt.Printf("Predecessor: %+v\n", *chord.Predecessor)
	} else {
		fmt.Printf("Predecessor: {nil}\n")
	}

	for i := 0; i < m; i++ {
		fmt.Printf("Succesor[%d]: %+v\n", i, *chord.Successor[i])
	}
	/*
		for i := 0; i < 160; i++ {
			fmt.Printf("FingerTable[%sud]: %+v\n", chord.FingerTable[i].Start, *chord.FingerTable[i].Successor)
		}
	*/

	fmt.Println("Stored <key,value> pairs:")
	for key, value := range chord.Bucket {
		fmt.Printf("K: <" + key + "> -> " + "V: <" + value + ">")
	}
}

func (chord *ChordNode) Quit() {
	fmt.Println("Exit Protocol Engaged:")
	chord.put_all()
	chord.PrintState()
	os.Exit(0)

}
