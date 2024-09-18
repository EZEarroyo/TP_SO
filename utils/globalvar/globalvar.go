package globalvar

import "sync"

type Pcb struct {
	Pid   int
	Tid   []int
	Mutex []sync.Mutex
}
type Tcb struct {
	Tid       int
	Prioridad int
	Pcb       *Pcb
}

var ColaNew []*Pcb
var ColaReady []*Tcb
var ColaExec *Tcb
var ColaBlock []*Tcb
var ColaExit []*Tcb
var ContProcesos int = 0

var CantPrioridades int = 8
