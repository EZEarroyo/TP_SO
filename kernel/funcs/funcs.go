package funcs

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//---------------------- MEMORIA ----------------------\\

func InformarMemoriaProceso(pid int) bool {
	var wg sync.WaitGroup
	paquete := globalvar.Paquete_Pid{
		Pid: pid,
	}
	res := apisSend.EnviarPaquete[globalvar.Paquete_Pid](paquete, "memoria", "FinalizarProceso", &wg, true)
	wg.Wait()
	return res
}

func InformarMemoriaHilo(pid int, tid int) bool {
	var wg sync.WaitGroup
	paquete := globalvar.Paquete_TidPid{
		Pid: pid,
		Tid: tid,
	}
	res := apisSend.EnviarPaquete[globalvar.Paquete_TidPid](paquete, "memoria", "FinalizarHilo", &wg, true)
	wg.Wait()
	return res
}

// Pregunta a memoria si tiene espacio disponible
func SolicitarMemoria(tamanio int) bool {
	paquete := globalvar.Paquete_Tamanio{
		Tamanio: tamanio,
	}
	var wg sync.WaitGroup
	res := apisSend.EnviarPaquete[globalvar.Paquete_Tamanio](paquete, "memoria", "SolicitudEspacio", &wg, true)
	wg.Wait()
	return res
}

//---------------------- CPU --------------------------\\

// Prepara paquete para mandar un Hilo a CPU para su ejecucion
func MandarHiloCPU(pid int, tid int) {
	paquete := globalvar.Paquete_TidPid{
		Tid: tid,
		Pid: pid,
	}
	var wg sync.WaitGroup
	apisSend.EnviarPaquete[globalvar.Paquete_TidPid](paquete, "cpu", "RecibirHilo", &wg, false)
	globals.Ejecutando = true
}

// Genera una interrupcion en CPU para q devuelva el hilo en ejecucion. Cuando devuelve, lo hace con motivo de "desalojo"
func DesalojarHilo(motivo string) {
	paquete := globalvar.Paquete_Motivo{
		Motivo: motivo,
	}
	var wg sync.WaitGroup
	apisSend.EnviarPaquete[globalvar.Paquete_Motivo](paquete, "cpu", "Interrupcion", &wg, false)
}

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

// ------------------ Extra Multicolas --------------------\\
func EncontrarColaPrioritaria() int {
	for i := 0; i <= globals.PrioridadMinima; i++ {
		if len(globals.ColaMultiPrio[i]) != 0 {
			return i
		}
	}
	return -1
}

// ------------------ EXTRAS --------------------\\

/*
func BuscarEstadoPorCola(cola *[]*globals.Tcb) string {
	switch cola {
	case &globals.ColaReady:
		return "READY"
	case &globals.ColaBlock:
		return "BLOCKED"
	case &globals.ColaExec:
		return "EXEC"
	case &globals.ColaExit:
		return "EXIT"
	default:
		fmt.Printf("Cola desconocida")
		return ""
	}
}
*/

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

/*
	func BuscarHiloPorPidYTid(cola *[]*globals.Tcb, pid int, Tid int) *globals.Tcb {
		for _, tcb := range *cola {
			if tcb.Pcb.Pid == pid && tcb.Tid == Tid {
				return tcb
			}
		}
		return nil
	}
*/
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
	}
	return nil
}
