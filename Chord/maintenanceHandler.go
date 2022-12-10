package main

import "time"

var sdelay time.Duration

//var fDelay time.Duration;
//var cDelay time.Duration;

/*
func (chord *ChordNode) backGroundProcess() {
	go chord.backGroundStabilize()
	go chord.backGroundFix()
	go chord.backGroundCheck()
}

*/

func (chord *ChordNode) backGroundStabilize() {
	sdelay = 15
	for {
		chord.stabilize()
		time.Sleep(sdelay * time.Second)
	}
}

/*
func (chord *ChordNode) backGroundFix() {
	for {
		chord.FixFingers()
		time.Sleep(fDelay*time.Millisecond)

	}
}
func (chord *ChordNode) backGroundCheck() {
	for {
		chord.CheckPredecessor()
		time.Sleep(cDelay*time.Millisecond)
	}
}

*/
