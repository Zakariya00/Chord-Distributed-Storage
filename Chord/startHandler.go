package main

import (
	"fmt"
)

// Functions for Creating or Joining rings
func (chord *ChordNode) create() {
	fmt.Println("<Create Chord Ring>")
	chord.Predecessor = nil
	chord.FingerTable = new([162]*Entry)[1:161]

	for i := 0; i < 160; i++ {
		chord.FingerTable[i] = &Entry{}
		chord.FingerTable[i].Start = jump(chord.LocalNode.Address, i+1).String()
		chord.FingerTable[i].Successor = chord.LocalNode
	}

	for i := 0; i < m; i++ {
		chord.Successor[i] = chord.LocalNode
	}

	chord.Bucket = make(map[string]string)
	//chord.stabilize()
	go chord.backGroundStabilize()
}

func (chord *ChordNode) join(hostNode *Node) {
	fmt.Println("<Join Chord Ring>")
	chord.Predecessor = nil
	chord.Successor[0] = chord.find(hostNode, chord.LocalNode.Id)
	chord.Bucket = chord.get_all()
	//chord.stabilize()
	go chord.backGroundStabilize()
}

/*
func (chord *ChordNode) join(hostNode *Node) {
	fmt.Println("<Join Chord Ring>")
	chord.Successor[0] = hostNode
	chord.Predecessor = chord.getPredecessor()
	chord.Successor = chord.getSuccessors()
}
*/
