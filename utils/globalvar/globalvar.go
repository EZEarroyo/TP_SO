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
	//instrucciones en caso de dejarlas en el tcb y NO en archivo
	Instrucciones []string
}

type NewProc struct {
	Pcb       *Pcb
	Prioridad int
	Espacio   int
}

type Registros struct {
	PC     uint32 `json:"pc"`
	AX     uint32 `json:"ax"`
	BX     uint32 `json:"bx"`
	CX     uint32 `json:"cx"`
	DX     uint32 `json:"dx"`
	EX     uint32 `json:"ex"`
	FX     uint32 `json:"fx"`
	GX     uint32 `json:"gx"`
	HX     uint32 `json:"hx"`
	Base   uint32 `json:"base"`
	Limite uint32 `json:"limite"`
}

type ContextoEjecucion struct {
	Tcb       Tcb
	Registros Registros
}

var ColaNew []NewProc = []NewProc{}
var ColaReady []*Tcb = []*Tcb{}
var ColaMultiPrio [][]*Tcb = [][]*Tcb{} // ColaMultiPrio [Prioridad][Hilos]
var ColaExec *Tcb
var ColaBlock []*Tcb = []*Tcb{}
var ColaExit []*Tcb = []*Tcb{}
var ContProcesos int = 0

var PrioridadMinima int = 8

type Paquete_Tcb struct {
	Tcb *Tcb `json:"tcb"`
}

//el kernel no envia el hilo completo, sino TID y PID
type Paquete_TidPid struct {
	Tid int `json:"tid"`
	Pid int `json:"pid"`
}

type Paquete_Syscall struct {
	Motivo string `json:"motivo"`
	Tcb    *Tcb   `json:"tcb"`
	Param0 string `json:"param0,omitempty"`
	Param1 string `json:"param1,omitempty"`
	Param2 string `json:"param2,omitempty"`
}

type Paquete_bool struct {
	Param bool `json:"param"`
}
type Paquete_int struct {
	Param int `json:"param"`
}

type Paquete_string struct {
	Param string `json:"param"`
}

type Instruccion struct {
	Instruccion string `json:"instruccion"`
}

type Pedir_instruccion_memoria struct {
	Pid             int    `json:"pid"`
	Tid             int    `json:"tid"`
	Program_counter uint32 `json:"program_counter"`
}

type Path_proceso struct {
	Tid  int    `json:"tid"`
	Path string `json:"path"`
}
