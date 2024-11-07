package funcs

import (
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
)

//---------------------- HILOS ------------------------\\

func ExisteHilo(tid int) bool {
	/*	for i := 0; i < len(globals.colaReady); i++ {
			if globals.colaReady[i].Tid == tid {
				return true
			}
		}
	*/
	return false
}

//---------------------- MUTEX ------------------------\\

func CrearMutex(pcb *globals.Pcb) {

}
func ExisteMutex(pcb *globals.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
func EstadoMutex(pcb *globals.Tcb, mutexBuscado int) int { // devuelve el hilo que tiene el mutex tomado. en caso de estar libre devolver -1
	// mutexBuscado debe ser comparado con mutex.sema
	return 0
}

// ------------------ BUSQUEDA --------------------\\

func BuscarProcesoPorPid(pid int) *globals.Pcb {
	globals.Mutex_ColaProcesos.Lock()
	for _, proceso := range globals.ColaProcesos {
		if proceso.Pid == pid {
			globals.Mutex_ColaProcesos.Unlock()
			return proceso
		}
	}
	globals.Mutex_ColaProcesos.Unlock()
	return nil
}

func BuscarHiloPorPidYTid(cola string, pid int, Tid int) *globals.Tcb {
	switch cola {
	case "READY":
		if globals.Config.SchedulerAlgorithm == "CMN" {
			globals.Mutex_Multicola.Lock()
			for _, cola := range globals.ColaMultiPrio {
				for _, hilo := range cola {
					if hilo.Pcb.Pid == pid && hilo.Tid == Tid {
						globals.Mutex_Multicola.Unlock()
						return hilo
					}
				}
			}
			globals.Mutex_Multicola.Unlock()
		} else {
			globals.Mutex_ColaReady.Lock()
			for _, tcb := range globals.ColaReady {
				if tcb.Pcb.Pid == pid && tcb.Tid == Tid {
					globals.Mutex_ColaReady.Unlock()
					return tcb
				}
			}
			globals.Mutex_ColaReady.Unlock()
		}
	case "BLOCK":
		globals.Mutex_ColaBlock.Lock()
		for _, tcb := range globals.ColaBlock {
			if tcb.Pcb.Pid == pid && tcb.Tid == Tid {
				globals.Mutex_ColaBlock.Unlock()
				return tcb
			}
		}
		globals.Mutex_ColaBlock.Unlock()
	case "EXIT":
		globals.Mutex_ColaExit.Lock()
		for _, tcb := range globals.ColaExit {
			if tcb.Pcb.Pid == pid && tcb.Tid == Tid {
				globals.Mutex_ColaExit.Unlock()
				return tcb
			}
		}
		globals.Mutex_ColaExit.Unlock()
	}
	return nil
}

func ChequearSeguirFuncionando() bool {
	if len(globals.ColaReady) > 0 {
		return true
	}
	if len(globals.ColaBlock) > 0 {
		return true
	}
	if len(globals.ColaNew) > 0 {
		return true
	}
	//apisSend.MostrarColasLocal()
	return false
}
