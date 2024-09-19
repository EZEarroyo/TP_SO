package globals

import (
	"sync"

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

var Config *ModuleConfig

//----------------- PROCESOS ----------------\\

func CrearProceso(prioridad int) {
	nuevoProceso := &globalvar.Pcb{
		Pid:   globalvar.ContProcesos,
		Tid:   make([]int, 0),
		Mutex: make([]sync.Mutex, 0),
	}
	globalvar.ContProcesos++

	if funcs.PedidoMemoria() { // Si hay memoria disponible se crea el hilo, sino se encola el proceso a NEW
		CrearHilo(0, prioridad, nuevoProceso)
	} else {
		x := globalvar.NewPros{
			Pcb:       nuevoProceso,
			Prioridad: prioridad,
		}
		globalvar.ColaNew = append(globalvar.ColaNew, x)
	}
}
func FinalizarProceso(unProceso globalvar.Pcb) {
	/*
		if InformarAMemoria(unProceso) == true {
			globalvar.colaPidDisponibles = append(globalvar.colaPidDisponibles, unProceso.Pid)
			unProceso.Tcb = nil
			unProceso.Mutex = nil
			unProceso.Pid = *pidEliminado
		}
	*/
	//FALTA LOGICA DE INICIALIZAR PROCESOS EN LA cola "NEW"
	ActualizarNew()
}
func ActualizarNew() {
	if funcs.PedidoMemoria() {
		var nuevoProceso globalvar.NewPros
		nuevoProceso, globalvar.ColaNew = globalvar.ColaNew[0], globalvar.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
		CrearHilo(0, nuevoProceso.Prioridad, nuevoProceso.Pcb)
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
	funcs.PlanificadorCorto(hilo)
}
func FinalizarHilo(unHilo globalvar.Pcb) {
	if funcs.PedidoMemoria() {

	}
}

//---------------------- SYSCALLS ---------------------\\

func Syscall(name string, PcbSolicitante *globalvar.Pcb, params []string) {
	switch name {
	case "PROCESS_CREATE": // params == [nombre del archivo de pseudocodigo , tamaño en memoria, prioridad hilo TID 0]
		// El Kernel creará un nuevo PCB y un TCB asociado con TID 0 y lo dejará en estado NEW.
		prioridad := commons.StrToInt(params[2])
		CrearProceso(prioridad)
	case "PROCESS_EXIT": // params == ??? 			Esta instrucción sólo será llamada por el TID 0 del proceso y le deberá indicar a la memoria la finalización de dicho proceso.
		// finalizará el PCB correspondiente al TCB que ejecutó la instrucción, enviando todos sus TCBs asociados a la globalvar.cola de EXIT.
	case "THREAD_CREATE": // params == [nombre pseudocodigo del hilo, prioridad del hilo]
		//Genera nuevo TCB con un TID autoincremental y lo pone en el estado READY.
		prioridad := commons.StrToInt(params[1])
		CrearHilo(len(PcbSolicitante.Tid)+1, prioridad, PcbSolicitante)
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
		FinalizarHilo(*PcbSolicitante)
	case "MUTEX_CREATE": // Crea un mutex para el proceso sin asignar a ningun hilo
		funcs.CrearMutex(PcbSolicitante)
	case "MUTEX_LOCK": // Verifica si existe el mutex, si existe y no esta tomado lo asigna al hilo. Si esta tomado se bloquea el hilo solicitante
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(PcbSolicitante, mutex) {
			FinalizarHilo(*PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
			break
		}
		if funcs.EstadoMutex(PcbSolicitante, mutex) {
			// tomar el mutex para el hilo
		} else {
			// bloquear el hilo
		}
	case "MUTEX_UNLOCK":
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(PcbSolicitante, mutex) {
			FinalizarHilo(*PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
		}
		if funcs.EstadoMutex(PcbSolicitante, mutex) {
			// Si esta tomado por el hilo solicitante, desbloquear el mutex. El hilo solicitante vuelve a ejecutar
		}
		// Si no esta tomado por el hilo solicitante no hace nada por lo q el else no hace falta
	}

	/*
		Las syscalls que puede atender el kernel referidas a threads son 3: MUTEX_CREATE , MUTEX_LOCK, MUTEX_UNLOCK. Para las operaciones de MUTEX_LOCK y MUTEX_UNLOCK donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT.
		MUTEX_CREATE, crea un nuevo mutex para el proceso sin asignar a ningún hilo.
		MUTEX_LOCK, se deberá verificar primero que exista el mutex solicitado y en caso de que exista y el mismo no se encuentre tomado se deberá asignar dicho mutex al hilo correspondiente. En caso de que el mutex se encuentre tomado, el hilo que realizó MUTEX_LOCK se bloqueará en la globalvar.cola de bloqueados correspondiente a dicho mutex.
		MUTEX_UNLOCK, se deberá verificar primero que exista el mutex solicitado y esté tomado por el hilo que realizó la syscall. En caso de que corresponda, se deberá desbloquear al primer hilo de la globalvar.cola de bloqueados de ese mutex y le asignará el mutex al hilo recién desbloqueado. Una vez hecho esto, se devuelve la ejecución al hilo que realizó la syscall MUTEX_UNLOCK. En caso de que el hilo que realiza la syscall no tenga asignado el mutex, no realizará ningún desbloqueo.
		Memory
		En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
		Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
		Entrada Salida
		Para la implementación de este trabajo práctico, el módulo Kernel simulará la existencia de un único dispositivo de Entrada Salida, el cual atenderá las peticiones bajo el algoritmo FIFO. Para "utilizar" esta interfaz, se dispone de la syscall IO. Esta syscall recibe como parámetro la cantidad de milisegundos que el hilo va a permanecer haciendo la operación de entrada/salida.
	*/
}
