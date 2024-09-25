package funcs

import (
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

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
