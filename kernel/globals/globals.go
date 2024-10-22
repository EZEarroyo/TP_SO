package globals

import (
	"log"
	"strconv"
	"sync"
)

type ModuleConfig struct {
	IpMemory           string `json:"ip_memory"`
	PortMemory         int    `json:"port_memory"`
	IpCpu              string `json:"ip_cpu"`
	PortCpu            int    `json:"port_cpu"`
	SchedulerAlgorithm string `json:"scheduler_algorithm"`
	Quantum            int    `json:"quantum"`
	LogLevel           string `json:"log_level"`
	Port               int    `json:"port"`
	Ip                 string `json:"ip"`
}

var HayPcbEnColaNew = make(chan int)

var Config *ModuleConfig

// ------------- Structs --------------\\

type Pcb struct {
	Pid          int          // Identificador único del proceso.
	ContadorTids int          // Contador autoincremental para los hilos de este proceso.
	Tids         []*Tcb       // Lista de hilos (TCBs) asociados al proceso.
	Mutexs       []Mutex_type // Lista de mutexes creados por el proceso.
	Estado       string       // Estado del proceso: NEW, READY, EXEC, BLOCKED, EXIT.
	Path         string       // Path del archivo ejecutable.
}
type Mutex_type struct {
	Mutex       sync.Mutex
	NombreMutex string
	idTcb       int
}
type NewProc struct {
	Pcb            *Pcb
	PrioridadHilo0 int
	Tamanio        int
}
type Tcb struct {
	Tid             int    `json:"tid"` // Identificador único del hilo.
	Prioridad       int    `json:"prioridad"`
	Estado          string `json:"estado"` // Estado del hilo: READY, EXEC, BLOCKED, EXIT.
	Pcb             *Pcb   `json:"pid"`    // Referencia al PCB (proceso) al que pertenece este hilo.
	Path            string `json:"path"`   // Path del archivo ejecutable.
	HilosBloqueados []*Tcb `json:"hilosbloqueados"`
}
type IO_type struct {
	Tcb    *Tcb `json:"tcb"`
	Tiempo int  `json:"tiempo"`
}

type Paquete_Tcb struct {
	Tcb *Tcb `json:"tcb"`
}

type Paquete_bool struct {
	Param bool `json:"param"`
}
type Paquete_int struct {
	Param int `json:"param"`
}

// ------------- Colas --------------\\

var ColaNew []*NewProc = []*NewProc{}
var ColaReady []*Tcb = []*Tcb{}
var ColaProcesos []*Pcb = []*Pcb{}      // Procesos en estado READY
var ColaMultiPrio [][]*Tcb = [][]*Tcb{} // ColaMultiPrio [Prioridad][Hilos]
// var ColaExec []*Tcb = []*Tcb{} /// Lo pase a una unica instancia para eliminar errores, Hay q charlarlo y ver como lo dejamos
var ColaExec *Tcb = nil
var ColaBlock []*Tcb = []*Tcb{}
var ColaExit []*Tcb = []*Tcb{}
var ColaIO []*IO_type = []*IO_type{}

// ------------- Variables Globales --------------\\

// Variables globales para manejar procesos y hilos
var ContProcesos int = 0
var PrioridadMinima int = 0

// ------------- Mutex --------------\\

// Mutex para proteger el acceso a las colas de procesos y hilos
var Mutex_ColaNew sync.Mutex
var Mutex_ColaProcesos sync.Mutex
var Mutex_ColaReady sync.Mutex
var Mutex_ColaExec sync.Mutex
var Mutex_ColaBlock sync.Mutex
var Mutex_ColaExit sync.Mutex
var Mutex_ColaIO sync.Mutex

// Canal utilizado como semáforo para despertar al planificador
var SemaforoColaNew = make(chan struct{}, 1)   // Semáforo para NEW queue
var SemaforoColaReady = make(chan struct{}, 1) // Semáforo para READY queue

// ------------- Logs Minimos y Obligatorios --------------\\

// MOTIVOS: "syscall" -- "crearProc" -- "crearHilo" -- "bloq" -- "finIO" -- "finQuantum" -- "finProc" --  "finHilo"
// __________ syscall y bloq tiene param string
func LogMin(motivo string, pidInt int, tidInt int, param string) {
	pid := strconv.Itoa(pidInt)
	var str string
	if motivo == "finProc" {
		str = "## Finaliza el proceso " + pid
	} else {
		tid := strconv.Itoa(tidInt)
		str = "## (" + pid + ":" + tid + ") "
		switch motivo {
		case "syscall":
			str += "- Solicitó syscall: " + param
		case "crearProc":
			str += "Se crea el proceso - Estado: NEW"
		case "crearHilo":
			str += "Se crea el Hilo - Estado: Ready"
		case "bloq": // "Motivo de bloqueo"
			str += "- Bloqueado por: " + param // <PTHREAD_JOIN / MUTEX / IO / DUMP_MEMORY>
		case "finIO":
			str += "Finalizó IO y pasa a READY"
		case "finQuantum":
			str += "- Desalojado por fin de Quantum"
		case "finHilo":
			str += "Finaliza el hilo"
		}
	}
	log.Println(str)
}
