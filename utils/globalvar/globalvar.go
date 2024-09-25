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

type NewProc struct {
	Pcb       *Pcb
	Prioridad int
}

var ColaNew []NewProc = []NewProc{}
var ColaReady []*Tcb = []*Tcb{}
var ColaMultiPrio [][]*Tcb = [][]*Tcb{} // ColaMultiPrio [Prioridad][Hilos]
var ColaExec *Tcb
var ColaBlock []*Tcb = []*Tcb{}
var ColaExit []*Tcb = []*Tcb{}
var ContProcesos int = 0

var PrioridadMinima int = 8

type PaqueteTcb struct {
	Tcb *Tcb `json:"tcb"`
}

type PaqueteSyscall struct {
	Motivo string `json:"motivo"`
	Tcb *Tcb `json:tcb`
	params []string `json:"params"`
}