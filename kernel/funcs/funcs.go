package funcs

import (
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//----------------- Planificador Corto ----------------\\

func PlanificadorCorto(nuevoHilo *globalvar.Tcb) {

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
func InformarAMemoria(proceso globalvar.Pcb) bool {
	return true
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
func EstadoMutex(pcb *globalvar.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
