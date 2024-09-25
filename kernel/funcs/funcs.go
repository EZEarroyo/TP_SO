package funcs

import (
	"log"
	"strconv"
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//----------------- Planificador Corto ----------------\\

func InsertarFifo(nuevoHilo *globalvar.Tcb) {
	var encolar_ready sync.Mutex
	encolar_ready.Lock()
	globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	encolar_ready.Unlock()
}

func InsertarPrioridades(nuevoHilo *globalvar.Tcb) { //Inserta un hilo nuevo y ordena la cola
	var encolar_ready sync.Mutex
	encolar_ready.Lock()

	globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	readyAnterior := append(globalvar.ColaReady[:0:0], globalvar.ColaReady...)
	var aux []*globalvar.Tcb
	globalvar.ColaReady = make([]*globalvar.Tcb, 0)

	// Ordena la colaReady segun la prioridad
	// Cuando se encuentran prioridades iguales se decide por FIFO
	for i := 0; i < globalvar.PrioridadMinima; i++ {
		for j := 0; j < len(readyAnterior); j++ {
			if readyAnterior[j].Prioridad == i {
				aux = append(aux, readyAnterior[j])
				readyAnterior = append(readyAnterior[:j], readyAnterior[j+1:]...)
				j--
			}
		}
		globalvar.ColaReady = append(globalvar.ColaReady, aux...)
		aux = make([]*globalvar.Tcb, 0)
	}

	encolar_ready.Unlock()
	/*
		if globalvar.ColaReady[0].Prioridad < globalvar.ColaExec.Prioridad {
			DesalojarHilo()
		}
	*/
}
func InsertarMulticolas(nuevoHilo *globalvar.Tcb) {
	// Instancia las colas de prioridad en caso de no existir todavia
	// len() devuelve la cantidad de ranuras existentes. Cuenta el 0 como uno mas, si tenemos 7 prioridades, necesitamos 8 ranuras
	// Estando hecho deberia ser: len() == k+1 && globalvar.PrioridadMinima == k
	if len(globalvar.ColaMultiPrio) <= globalvar.PrioridadMinima {
		for i := len(globalvar.ColaMultiPrio) - 1; i < globalvar.PrioridadMinima; i++ {
			if len(globalvar.ColaMultiPrio) <= i { // Si la cola de prioridad no existe, crea una vacia
				sliceVacio := []*globalvar.Tcb{}
				globalvar.ColaMultiPrio = append(globalvar.ColaMultiPrio, sliceVacio)
			}
		}
	}
	// Inserta el hilo en la cola de prioridad correspondiente
	globalvar.ColaMultiPrio[nuevoHilo.Prioridad] = append(globalvar.ColaMultiPrio[nuevoHilo.Prioridad], nuevoHilo)
}

//---------------------- MEMORIA ----------------------\\

func PedidoMemoria() bool { //cambiar nombre y agregar funcionalidad!!
	return true
}
func InformarAMemoria[t any](instancia any, mensaje string) bool {
	// instancia puede ser un TCB o un PCB
	// Informar a memoria sobre el mensaje
	// Recibir la respuesta de memoria
	var respuesta bool = true
	return respuesta
}

//---------------------- HILOS ------------------------\\

func DesalojarHilo() {

}
func ExisteHilo(tid int) bool {
	/*	for i := 0; i < len(globalvar.colaReady); i++ {
			if globalvar.colaReady[i].Tid == tid {
				return true
			}
		}
	*/
	return false
}

//---------------------- MUTEX ------------------------\\

func CrearMutex(pcb *globalvar.Pcb) {

}
func ExisteMutex(pcb *globalvar.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
func EstadoMutex(pcb *globalvar.Tcb, mutexBuscado int) int { // devuelve el hilo que tiene el mutex tomado. en caso de estar libre devolver -1
	// mutexBuscado debe ser comparado con mutex.sema
	return 0
}

// ---------------------- MEMORIA ------------------------\\
func DumpProcess(tcb *globalvar.Tcb) {
	//En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
	//Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
}

// ------------------ Extra Multicolas --------------------\\
func EncontrarColaPrioritaria() int {
	for i := 0; i <= globalvar.PrioridadMinima; i++ {
		if len(globalvar.ColaMultiPrio[i]) != 0 {
			return i
		}
	}
	return -1
}
func RRMulticola() {

}

// ------------- Logs Minimos y Obligatorios --------------\\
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
		case "block": // "Motivo de bloqueo"
			str += "- Bloqueado por: " + param // <PTHREAD_JOIN / MUTEX / IO>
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

/*
	Consigna Multicolas:
	Se elegirá al siguiente hilo a ejecutar según el siguiente esquema de colas multinivel:
		- Se tendrá una cola por cada nivel de prioridad existente entre los hilos del sistema.
		- El algoritmo entre colas es de prioridades con desalojo (mismo funcionamiento anteriormente explicado).
		- Cada cola implementará un algoritmo Round Robin con un quantum (Q) definido por archivo de configuración.
		- Al llegar un hilo a ready se posiciona siempre al final de la cola que le corresponda. Esto aplica también al desalojo entre colas, es decir, al desalojar un hilo por la llegada de otro de más prioridad, se pondrá al final de su respectiva cola (al igual que si hubiera sido desalojado por quantum).

	Cuando esta ejecutando una cola de prioridad se maneja por Round Robin dentro de esa cola
	Si llega una cola de mayor prioridad, se desaloja y ejecuta la cola de mayor prioridad
*/
