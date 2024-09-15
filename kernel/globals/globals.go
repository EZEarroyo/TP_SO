package globals

import "sync"

type ModuleConfig struct {
	IpMemory           string `json:"ip_memory"`
	PortMemory         int    `json:"port_memory"`
	IpCpu              string `json:"ip_cpu"`
	PortCpu            int    `json:"port_cpu"`
	SchedulerAlgorithm string `json:"scheduler_algorithm"`
	Quantum            int    `json:"quantum"`
	LogLevel           string `json:"log_level"`
	Port               int    `json:"port"`
}
type Pcb struct {
	Pid   int
	Tid   []int
	Mutex []sync.Mutex
}
type Tcb struct {
	Tid       int
	Prioridad int
}

var Config *ModuleConfig
var Pcbvar *Pcb
