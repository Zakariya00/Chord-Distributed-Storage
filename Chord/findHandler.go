package main

func (chord *ChordNode) find_successor(id string) (bool, *Node) {
	for {
		if between1(chord.LocalNode.Id, id, chord.Successor[0].Id, true) {
			return true, chord.Successor[0]
		} else {
			return false, chord.Successor[0]
		}
	}
}

func (chord *ChordNode) find(startNode *Node, id string) *Node {
	var n = startNode
	var n_ *Node
	var flag bool

	for {
		flag, n_ = chord.find_succesor(n, id)
		if flag == true {
			break
		}
		n = n_
	}
	return n_
}
