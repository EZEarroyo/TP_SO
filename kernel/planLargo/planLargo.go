package planLargo

import (
	"fmt"
	"log"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
)

//----------------- PROCESOS ----------------\\

func CrearProceso(path string, tamanio int, prioridad int) {
	nuevoProceso := &globals.Pcb{
		Pid:          globals.ContProcesos,
		ContadorTids: 0,
		Tids:         []*globals.Tcb{},
		Mutexs:       []globals.Mutex_type{},
		Estado:       "NEW",
		Path:         path,
	}
	globals.ContProcesos++

	// Añadir el proceso a la cola PROCESS de forma segura
	globals.Mutex_ColaProcesos.Lock()
	globals.ColaProcesos = append(globals.ColaProcesos, nuevoProceso) // Mover el proceso a la cola READY
	globals.Mutex_ColaProcesos.Unlock()
	globals.LogMin("crearProc", nuevoProceso.Pid, 0, "")

	if len(globals.ColaNew) == 0 {
		if funcs.SolicitarMemoria(tamanio) { // Si hay memoria disponible se crea el hilo, sino se encola el proceso a NEW
			CrearHilo(nuevoProceso, prioridad, nuevoProceso.Path)
			return
		}
	}

	// Añadir el proceso a la cola NEW de forma segura
	x := &globals.NewProc{
		Pcb:            nuevoProceso,
		PrioridadHilo0: prioridad,
		Tamanio:        tamanio,
	}
	globals.Mutex_ColaNew.Lock()
	globals.ColaNew = append(globals.ColaNew, x)
	globals.Mutex_ColaNew.Unlock()

	// Notificar al planificador que hay un nuevo proceso en la cola NEW
	globals.SemaforoColaNew <- struct{}{}
}

func FinalizarProceso(pid int) {
	if funcs.InformarMemoriaProceso(pid) {
		for i, cola := range globals.ColaProcesos {
			if cola.Pid == pid {
				for _, hilo := range globals.ColaProcesos[i].Tids {
					FinalizarHilo(hilo.Pcb.Pid, hilo.Tid)
				}
				globals.Mutex_ColaProcesos.Lock()
				globals.ColaProcesos = append(globals.ColaProcesos[:i], globals.ColaProcesos[i+1:]...)
				globals.Mutex_ColaProcesos.Unlock()
				break
			}
		}
		// Liberar memoria después de mover todos los hilos
		ActualizarNew()
		globals.LogMin("finProc", pid, 0, "")
	}
}

func ActualizarNew() {
	if len(globals.ColaNew) > 0 {
		if funcs.SolicitarMemoria(globals.ColaNew[0].Tamanio) {
			var nuevoProceso *globals.NewProc
			globals.Mutex_ColaNew.Lock()
			nuevoProceso, globals.ColaNew = globals.ColaNew[0], globals.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
			globals.Mutex_ColaNew.Unlock()
			CrearHilo(nuevoProceso.Pcb, nuevoProceso.PrioridadHilo0, nuevoProceso.Pcb.Path)
		}
	}
}

//----------------- HILOS ----------------\\

func CrearHilo(proceso *globals.Pcb, prioridad int, path string) {
	nuevoHilo := &globals.Tcb{
		Tid:       proceso.ContadorTids, // Tid autoincremental dentro del proceso
		Prioridad: prioridad,
		Estado:    "READY",
		Pcb:       proceso, // Referencia al Pcb (proceso) al que pertenece este hilo
		Path:      path,
	}
	proceso.Tids = append(proceso.Tids, nuevoHilo)
	proceso.ContadorTids++
	planCorto.InsertarHiloReady(nuevoHilo)
	globals.LogMin("crearHilo", nuevoHilo.Pcb.Pid, nuevoHilo.Tid, "")
}

func FinalizarHilo(pid int, tid int) {
	// Informar a Memoria la finalización del hilo
	if funcs.InformarMemoriaHilo(pid, tid) {
		var tcbActual *globals.Tcb
		if globals.ColaExec.Tid == tid && globals.ColaExec.Pcb.Pid == pid {
			tcbActual = globals.ColaExec
			if len(globals.ColaExec.HilosBloqueados) > 0 { // Mover A READY todos los hilos bloqueados por ese TID.
				for _, hilo := range globals.ColaExec.HilosBloqueados {
					planCorto.MoverHilo(hilo, "READY")
				}
			}
		} else {
			/*
				var colaActual *[]*globals.Tcb
				colas := []*[]*globals.Tcb{&globals.ColaReady, &globals.ColaBlock}
				for _, cola := range colas {
					tcbActual = funcs.BuscarHiloPorPidYTid(cola, pid, tid)
					if tcbActual != nil {
						colaActual = cola
						break
					}
				}
			*/
			tcbActual = funcs.BuscarHiloPorPidYTid("READY", pid, tid)
			if tcbActual == nil {
				tcbActual = funcs.BuscarHiloPorPidYTid("BLOCK", pid, tid)
			}
			if tcbActual == nil {
				log.Printf("Hilo (%d:%d) no encontrado\n", pid, tid)
				return
			}
			if len(tcbActual.HilosBloqueados) > 0 {
				for _, hilo := range tcbActual.HilosBloqueados {
					planCorto.MoverHilo(hilo, "READY")
				}
			}
		}
		planCorto.MoverHilo(tcbActual, "EXIT")
		globals.LogMin("finHilo", tcbActual.Pcb.Pid, tcbActual.Tid, "")
	}
}

func BloquearHilo(tcb *globals.Tcb, motivo string) {
	globals.LogMin("bloq", tcb.Pcb.Pid, tcb.Tid, motivo)

	globals.ColaBlock = append(globals.ColaBlock, globals.ColaExec)
}

func DesbloquearHilo(tcb *globals.Tcb) {
	fmt.Println("Desencolar de Bloq y pasar a Ready")
}

//----------------- Mutex ----------------\\

func CrearMutex(pcb *globals.Pcb, nombreMutex string) {

}
func MutexLock(pcb *globals.Pcb, nombreMutex string, tid int) {

}
func MutexUnlock(pcb *globals.Pcb, nombreMutex string, tid int) {

}
