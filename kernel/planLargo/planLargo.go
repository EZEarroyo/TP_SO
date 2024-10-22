package planLargo

import (
	"fmt"
	"log"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
)

var crear_hilo sync.Mutex
var crear_proceso sync.Mutex
var encolar_new sync.Mutex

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

/*
unc FinalizarProceso(proceso *globals.Pcb) {
	//INFORMAR A MEMORIA -> faltaimplementar
	respuesta := funcs.InformarAMemoria[*globals.Pcb](proceso, "finProc")
	if respuesta {
		colas := []*[]*globals.Tcb{&globals.ColaReady, &globals.ColaBlock}
		for _, cola := range colas {
			for j := 0; j < len(*cola); j++ {
				if (*cola)[j].Pcb.Pid == proceso.Pid {
					globals.ColaExit = append(globals.ColaExit, (*cola)[j])
					*cola = append((*cola)[:j], (*cola)[j+1:]...)
					j--
				}
			}
		}
	}
	globals.LogMin("finProc", proceso.Pid, 0, "")
	ActualizarNew()
}
*/

// FINALIZAR_PROCESO
func FinalizarProceso(pid int) {
	// colas que deben ser revisadas
	if apisSend.InformarMemoriaProceso(pid) {
		for i, cola := range globals.ColaProcesos {
			if cola.Pid == pid {
				for _, hilo := range globals.ColaProcesos[i].Tids {
					FinalizarHilo(hilo.Pcb.Pid, hilo.Tid)
				}
				globals.ColaProcesos = append(globals.ColaProcesos[:i], globals.ColaProcesos[i+1:]...)
				break
			}
		}
		// Liberar memoria después de mover todos los hilos
		ActualizarNew()
		fmt.Printf("## Finaliza el proceso %d y se libera memoria\n", pid)
		globals.LogMin("finProc", pid, 0, "")
	}
}

func ActualizarNew() {
	if len(globals.ColaNew) > 0 {
		if funcs.SolicitarMemoria(globals.ColaNew[0].Tamanio) {
			crear_hilo.Lock()

			var nuevoProceso *globals.NewProc
			nuevoProceso, globals.ColaNew = globals.ColaNew[0], globals.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
			CrearHilo(0, nuevoProceso.PrioridadHilo0, nuevoProceso.Pcb)

			crear_hilo.Unlock()
		}
	}
}

//----------------- HILOS ----------------\\

// CREAR_HILO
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

// FINALIZAR_HILO
func FinalizarHilo(pid int, Tid int) {
	// Informar a Memoria la finalización del hilo
	if funcs.InformarMemoria(pid, Tid) {

		var tcbActual *globals.Tcb
		var colaActual *[]*globals.Tcb
		//if globals.ColaExec
		colas := []*[]*globals.Tcb{&globals.ColaReady, &globals.ColaBlock, &globals.ColaExec}
		for _, cola := range colas {
			tcbActual = funcs.BuscarHiloPorPidYTid(cola, pid, Tid)
			if tcbActual != nil {
				colaActual = cola
				break
			}
		}
		if tcbActual == nil {
			log.Printf("Hilo (%d:%d) no encontrado\n", pid, Tid)
			return
		}
		// Mover el hilo a ColaExit
		planCorto.MoverHilo(tcbActual, colaActual, &globals.ColaExit)
		planCorto.DesbloquearHilosBloqueados() // FALTA!!
		fmt.Printf("## (%d:%d) Hilo finalizado - Estado: EXIT\n", tcbActual.Pcb.Pid, tcbActual.Tid)
	}
}

func BloquearHilo(tcb *globals.Tcb, motivo string) {
	globals.LogMin("bloq", tcb.Pcb.Pid, tcb.Tid, motivo)

	globals.ColaBlock = append(globals.ColaBlock, globals.ColaExec)
}

func DesbloquearHilo(tcb *globals.Tcb) {
	fmt.Println("Desencolar de Bloq y pasar a Ready")
}
