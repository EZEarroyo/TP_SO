package funcs

import (
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//---------------------- MEMORIA ----------------------\\

func PedidoMemoria() bool { //cambiar nombre y agregar funcionalidad!!
	return true
}
func InformarAMemoria(proceso globalvar.Pcb) bool {
	return true
}

//---------------------- HILOS ------------------------\\

func CrearHilo(tid int, prio int, pcb *globalvar.Pcb) *globalvar.Tcb {
	hilo := &globalvar.Tcb{
		Tid:       tid, //se crea el TID 0 de ese proceso.
		Prioridad: prio,
		Pcb:       pcb,
	}
	pcb.Tid = append(pcb.Tid, tid)
	return hilo
}
func FinalizarHilo(unHilo globalvar.Pcb) {
	if PedidoMemoria() == true {

	}
}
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
func EstadoMutex(pcb *globalvar.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
