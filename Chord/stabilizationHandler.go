package main

import (
	"fmt"
)

func (chord *ChordNode) notifed(newPredecessor *Node) {
	fmt.Println("predecessor:", newPredecessor)
	if chord.Predecessor == nil ||
		between1(chord.Predecessor.Id, newPredecessor.Id,
			chord.LocalNode.Id, false) {
		chord.Predecessor = newPredecessor
		return
	}
	fmt.Println("Fuck Off <Don't need a new predecessor>")
}

func (chord *ChordNode) stabilize() {
	//if chord.Successor[0] == chord.LocalNode {return}
	fmt.Println("<Stabilizing>")
	var list [m]*Node
	var successors [m]*Node
	var predecessor *Node

	for {
		var err error
		var err1 error
		predecessor, err = chord.getPredecessor()
		successors, err1 = chord.getSuccessors()
		if err != nil || err1 != nil {
			fmt.Println("Failed to contact Successor:", err)
			fmt.Println(err1)
			for i := 0; i < m-1; i++ {
				chord.Successor[i] = chord.Successor[i+1]
			}
			chord.Successor[m-1] = chord.LocalNode
			return
		}
		break
	}

	if predecessor != nil {
		if between1(chord.LocalNode.Id, predecessor.Id, chord.Successor[0].Id, false) {
			chord.Successor[0] = predecessor
		}
		list[0] = chord.Successor[0]
		for i := 1; i < m; i++ {
			list[i] = successors[i-1]
		}
		chord.Successor = list
	}

	//chord.Predecessor = predecessor
	chord.notify()
	fmt.Println(predecessor)
}

//func (chord *ChordNode) check_predecessor() {}

//func (chord *ChordNode) fix_fingers() {}
