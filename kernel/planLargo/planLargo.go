package planLargo

import (
	"fmt"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
)

var crear_hilo sync.Mutex
var crear_proceso sync.Mutex
var encolar_new sync.Mutex

//----------------- PROCESOS ----------------\\

func CrearProceso(espacio int, prioridad int) {

	crear_proceso.Lock()

	nuevoProceso := &globals.Pcb{
		Pid:   globals.ContProcesos,
		Tid:   make([]int, 0),
		Mutex: make([]sync.Mutex, 0),
	}
	globals.ContProcesos++

	crear_proceso.Unlock()

	globals.LogMin("crearProc", nuevoProceso.Pid, 0, "")

	if len(globals.ColaNew) == 0 {
		if funcs.SolicitarMemoria(espacio) { // Si hay memoria disponible se crea el hilo, sino se encola el proceso a NEW
			CrearHilo(0, prioridad, nuevoProceso)
			return
		}
	}
	encolar_new.Lock()
	x := globals.NewProc{
		Pcb:       nuevoProceso,
		Prioridad: prioridad,
		Espacio:   espacio,
	}
	globals.ColaNew = append(globals.ColaNew, x)
	encolar_new.Unlock()
}
func FinalizarProceso(proceso *globals.Pcb) {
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
func ActualizarNew() {
	if len(globals.ColaNew) > 0 {
		espacio := globals.ColaNew[0].Espacio
		if funcs.SolicitarMemoria(espacio) {
			crear_hilo.Lock()

			var nuevoProceso globals.NewProc
			nuevoProceso, globals.ColaNew = globals.ColaNew[0], globals.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
			CrearHilo(0, nuevoProceso.Prioridad, nuevoProceso.Pcb)
			crear_hilo.Unlock()
		}
	}
}

//----------------- HILOS ----------------\\

func CrearHilo(tid int, prio int, pcb *globals.Pcb) {
	hilo := &globals.Tcb{
		Tid:       tid,
		Prioridad: prio,
		Pcb:       pcb,
	}
	pcb.Tid = append(pcb.Tid, tid)
	globals.LogMin("crearHilo", hilo.Pcb.Pid, hilo.Tid, "")
	if hilo.Prioridad > globals.PrioridadMinima {
		globals.PrioridadMinima = hilo.Prioridad
	}
	planCorto.InsertarHiloReady(hilo)
}
func FinalizarHilo(hilo *globals.Tcb) {
	respuesta := funcs.InformarAMemoria[*globals.Tcb](hilo, "finHilo")
	if respuesta {
		// Pasar de Block a Ready a todos los hilos bloqueados por MUTEX o THREAD_JOIN
	}
	globals.LogMin("finHilo", hilo.Pcb.Pid, hilo.Tid, "")
}
func BloquearHilo(tcb *globals.Tcb, motivo string) {
	globals.LogMin("bloq", tcb.Pcb.Pid, tcb.Tid, motivo)

	globals.ColaBlock = append(globals.ColaBlock, globals.ColaExec)
}

func DesbloquearHilo(tcb *globals.Tcb) {
	fmt.Println("Desencolar de Bloq y pasar a Ready")
}
