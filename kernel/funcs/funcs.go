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
	paquete := globals.Paquete_int{
		Param: pid,
	}
	res := apisSend.EnviarPaquete[globals.Paquete_int](paquete, "memoria", "FinalizarProceso", &wg, true)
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
	return true
	//Seteamos en treu para testear
	//ANDA falta implementar la comunicacion con memoria
	paquete := globalvar.Paquete_int{
		Param: tamanio,
	}
	var wg sync.WaitGroup
	res := apisSend.EnviarPaquete[globalvar.Paquete_int](paquete, "memoria", "SolicitudEspacio", &wg, true)
	wg.Wait()
	return res
}

// Notifica a Memoria que debe hacer un DumpMemory sobre el proceso
func DumpMemory(hilo *globals.Tcb) {
	paquete := globalvar.Paquete_TidPid{
		Tid: hilo.Tid,
		Pid: hilo.Pcb.Pid,
	}
	var wg sync.WaitGroup
	res := apisSend.EnviarPaquete[globalvar.Paquete_TidPid](paquete, "memoria", "DumpMemory", &wg, true)
	apisSend.GenerarBloqHilo(hilo)
	wg.Wait()
	if res {
		apisSend.GenerarDesbloqHilo(hilo)
	} else {
		apisSend.GenerarSyscall("THREAD_CANCEL", hilo, make([]string, 3)) // Finalizar Hilo
	}
	/*
		En este apartado solamente se tendrá la instrucción DUMP_MEMORY.
		Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
		Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación,
			- En caso de error, el proceso se enviará a EXIT.
			- Caso contrario, el hilo se desbloquea normalmente pasando a READY.
	*/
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
}

// Genera una interrupcion en CPU para q devuelva el hilo en ejecucion. Cuando devuelve, lo hace con motivo de "desalojo"
func DesalojarHilo() {
	paquete := globalvar.Paquete_bool{
		Param: true,
	}
	var wg sync.WaitGroup
	apisSend.EnviarPaquete[globalvar.Paquete_bool](paquete, "cpu", "Interrupcion", &wg, false)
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
	for _, proceso := range globals.ColaProcesos {
		if proceso.Pid == pid {
			return proceso
		}
	}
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
		globals.Mutex_ColaReady.Lock()
		for _, tcb := range globals.ColaReady {
			if tcb.Pcb.Pid == pid && tcb.Tid == Tid {
				globals.Mutex_ColaReady.Unlock()
				return tcb
			}
		}
		globals.Mutex_ColaReady.Unlock()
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
