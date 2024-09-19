package funcs

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//----------------- Planificador Corto ----------------\\

func PlanificadorCorto(nuevoHilo *globalvar.Tcb) {
	var encolar_ready sync.Mutex
	encolar_ready.Lock()

	globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	readyAnterior := append(globalvar.ColaReady)
	var aux []*globalvar.Tcb
	globalvar.ColaReady = make([]*globalvar.Tcb, 0)

	// Ordena la colaReady segun la prioridad
	// Cuando se encuentran prioridades iguales se decide por FIFO
	for i := 0; i < globalvar.CantPrioridades; i++ {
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
