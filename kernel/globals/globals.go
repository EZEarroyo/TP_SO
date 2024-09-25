package globals

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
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
}
var HayPcbEnColaNew = make(chan int)

var Config *ModuleConfig

//----------------- PROCESOS ----------------\\

func CrearProceso(prioridad int) {
	var crear_proceso sync.Mutex
	var encolar_new sync.Mutex
	crear_proceso.Lock()

	nuevoProceso := &globalvar.Pcb{
		Pid:   globalvar.ContProcesos,
		Tid:   make([]int, 0),
		Mutex: make([]sync.Mutex, 0),
	}
	globalvar.ContProcesos++

	crear_proceso.Unlock()

	funcs.LogMin("crearProc", nuevoProceso.Pid, 0, "")

	if funcs.PedidoMemoria() { // Si hay memoria disponible se crea el hilo, sino se encola el proceso a NEW
		CrearHilo(0, prioridad, nuevoProceso)
	} else {
		encolar_new.Lock()
		x := globalvar.NewProc{
			Pcb:       nuevoProceso,
			Prioridad: prioridad,
		}
		globalvar.ColaNew = append(globalvar.ColaNew, x)
		encolar_new.Unlock()
	}
}
func FinalizarProceso(proceso *globalvar.Pcb) {
	/*
		if InformarAMemoria(proceso) == true {
			globalvar.colaPidDisponibles = append(globalvar.colaPidDisponibles, proceso.Pid)
			proceso.Tcb = nil
			proceso.Mutex = nil
			proceso.Pid = *pidEliminado
		}
	*/
	respuesta := funcs.InformarAMemoria[*globalvar.Pcb](proceso, "finProc")
	if respuesta {
		// finalizar todos los hilos y el proceso
	}

	funcs.LogMin("finProc", proceso.Pid, 0, "")
	ActualizarNew()
}
func ActualizarNew() {
	var crear_hilo sync.Mutex
	if funcs.PedidoMemoria() {
		crear_hilo.Lock()

		var nuevoProceso globalvar.NewProc
		nuevoProceso, globalvar.ColaNew = globalvar.ColaNew[0], globalvar.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
		CrearHilo(0, nuevoProceso.Prioridad, nuevoProceso.Pcb)
		crear_hilo.Unlock()
	}
}

//----------------- HILOS ----------------\\

func CrearHilo(tid int, prio int, pcb *globalvar.Pcb) {
	hilo := &globalvar.Tcb{
		Tid:       tid,
		Prioridad: prio,
		Pcb:       pcb,
	}
	pcb.Tid = append(pcb.Tid, tid)
	InsertarHiloReady(hilo)
}
func FinalizarHilo(hilo *globalvar.Tcb) {
	respuesta := funcs.InformarAMemoria[*globalvar.Tcb](hilo, "finHilo")
	if respuesta {
		// Pasar de Block a Ready a todos los hilos bloqueados por MUTEX o THREAD_JOIN
	}
	funcs.LogMin("finHilo", hilo.Pcb.Pid, hilo.Tid, "")
}
func InsertarHiloReady(hilo *globalvar.Tcb) {
	switch Config.SchedulerAlgorithm {
	case "FIFO":
		funcs.InsertarFifo(hilo)
	case "PRIORIDADES":
		funcs.InsertarPrioridades(hilo)
	case "CMN":
		funcs.InsertarMulticolas(hilo)
	}
	funcs.LogMin("crearHilo", hilo.Pcb.Pid, hilo.Tid, "")
}
func BloquearHilo(motivo string) {
	globalvar.ColaBlock = append(globalvar.ColaBlock, globalvar.ColaExec)
}

// ---------------------- Ejecucion --------------------\\
func ReadyToExec(hilo *globalvar.Tcb) {
	globalvar.ColaExec = globalvar.ColaReady[0]
	if len(globalvar.ColaReady) > 1 {
		globalvar.ColaReady = append(globalvar.ColaReady[:0], globalvar.ColaReady[1:]...)
	} else {
		globalvar.ColaReady = make([]*globalvar.Tcb, 0)
	}
	MandarHiloCPU(globalvar.ColaExec)
}
func MandarHiloCPU(hilo *globalvar.Tcb) {
	for {
		if commons.Handshake(Config.IpCpu, Config.PortCpu) {
			paquete := globalvar.PaqueteTcb{Tcb: hilo}
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("error codificando mensaje: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/RecibirHilo", Config.IpCpu, Config.PortCpu)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("Error enviando Hilo a ip:%s puerto:%d", Config.IpCpu, Config.PortCpu)
			}

			log.Printf("Respuesta del servidor sobre el hilo enviado: %s", resp.Status)

			break //funcionó el handshake
		}
		log.Println("Handshake kernel-cpu fallido")
		time.Sleep(time.Duration(Config.Quantum) * time.Millisecond)
	}
}

//---------------------- SYSCALLS ---------------------\\

func Syscall(motivo string, TcbSolicitante *globalvar.Tcb, params []string) {

	funcs.LogMin("syscall", TcbSolicitante.Pcb.Pid, TcbSolicitante.Tid, motivo)
	switch motivo {
	case "PROCESS_CREATE": // params == [nombre del archivo de pseudocodigo , tamaño en memoria, prioridad hilo TID 0]
		// El Kernel creará un nuevo PCB y un TCB asociado con TID 0 y lo dejará en estado NEW.
		prioridad := commons.StrToInt(params[2])
		CrearProceso(prioridad)
	case "PROCESS_EXIT": // params == ??? 			Esta instrucción sólo será llamada por el TID 0 del proceso y le deberá indicar a la memoria la finalización de dicho proceso.
		// finalizará el PCB correspondiente al TCB que ejecutó la instrucción, enviando todos sus TCBs asociados a la cola de EXIT.
		if TcbSolicitante.Tid == 0 {
			FinalizarProceso(TcbSolicitante.Pcb)
		} else {
			log.Println("No se pudo ejecutar la instruccion 'PROCESS_EXIT' ya que el hilo no es el correspondiente para realizar dicha operacion")
		}
	case "THREAD_CREATE": // params == [nombre pseudocodigo del hilo, prioridad del hilo]
		//Genera nuevo TCB con un TID autoincremental y lo pone en el estado READY.
		prioridad := commons.StrToInt(params[1])
		CrearHilo(len(TcbSolicitante.Pcb.Tid)+1, prioridad, TcbSolicitante.Pcb)
	case "THREAD_JOIN": // esta syscall recibe como parámetro un TID, mueve el hilo que la invocó al estado BLOCK hasta que el TID pasado por parámetro finalice. En caso de que el TID pasado por parámetro no exista o ya haya finalizado, esta syscall no hace nada y el hilo que la invocó continuará su ejecución.
		tid := commons.StrToInt(params[0])
		if funcs.ExisteHilo(tid) {
			// Pasar el TID actual a de EXEC a BLOCK. Y el tid del parametro de READY a EXEC
		}
	case "THREAD_CANCEL": // Recibe un TID de parametro y lo pasa de READY a EXIT
		tid := commons.StrToInt(params[0])
		if funcs.ExisteHilo(tid) {
			// Pasar el TID del parametro de READY a EXIT
		}
	case "THREAD_EXIT": // Pasa el TID solicitante de EXEC a EXIT
		FinalizarHilo(TcbSolicitante)
	case "MUTEX_CREATE": // Crea un mutex para el proceso sin asignar a ningun hilo
		funcs.CrearMutex(TcbSolicitante.Pcb)
	case "MUTEX_LOCK": // Verifica si existe el mutex, si existe y no esta tomado lo asigna al hilo. Si esta tomado se bloquea el hilo solicitante
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(TcbSolicitante.Pcb, mutex) {
			FinalizarHilo(TcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
			break
		}
		if funcs.EstadoMutex(TcbSolicitante, mutex) == TcbSolicitante.Tid {
			// tomar el mutex para el hilo
		} else {
			// bloquear el hilo
		}
	case "MUTEX_UNLOCK":
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(TcbSolicitante.Pcb, mutex) {
			FinalizarHilo(TcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
		}
		if funcs.EstadoMutex(TcbSolicitante, mutex) == TcbSolicitante.Tid {
			// Si esta tomado por el hilo solicitante, desbloquear el mutex. El hilo solicitante vuelve a ejecutar
		}
		// Si no esta tomado por el hilo solicitante no hace nada por lo q el else no hace falta
	case "DUMP_MEMORY":
		funcs.DumpProcess(TcbSolicitante)
	case "IO": // Simula una IO
		milisegundos := commons.StrToInt(params[0])
		time.Sleep(time.Duration(milisegundos))
	}
}
