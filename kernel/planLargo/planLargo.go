package planLargo

import (
	"fmt"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

var crear_hilo sync.Mutex
var crear_proceso sync.Mutex
var encolar_new sync.Mutex

//----------------- PROCESOS ----------------\\

func CrearProceso(espacio int, prioridad int) {

	crear_proceso.Lock()

	nuevoProceso := &globalvar.Pcb{
		Pid:   globalvar.ContProcesos,
		Tid:   make([]int, 0),
		Mutex: make([]sync.Mutex, 0),
	}
	globalvar.ContProcesos++

	crear_proceso.Unlock()

	globals.LogMin("crearProc", nuevoProceso.Pid, 0, "")

	if len(globalvar.ColaNew) == 0 {
		if funcs.SolicitarMemoria(espacio) { // Si hay memoria disponible se crea el hilo, sino se encola el proceso a NEW
			CrearHilo(0, prioridad, nuevoProceso)
			return
		}
	}
	encolar_new.Lock()
	x := globalvar.NewProc{
		Pcb:       nuevoProceso,
		Prioridad: prioridad,
		Espacio:   espacio,
	}
	globalvar.ColaNew = append(globalvar.ColaNew, x)
	encolar_new.Unlock()
}
func FinalizarProceso(proceso *globalvar.Pcb) {
	//INFORMAR A MEMORIA -> faltaimplementar
	respuesta := funcs.InformarAMemoria[*globalvar.Pcb](proceso, "finProc")
	if respuesta {
		colas := []*[]*globalvar.Tcb{&globalvar.ColaReady, &globalvar.ColaBlock}
		for _, cola := range colas {
			for j := 0; j < len(*cola); j++ {
				if (*cola)[j].Pcb.Pid == proceso.Pid {
					globalvar.ColaExit = append(globalvar.ColaExit, (*cola)[j])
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
	if len(globalvar.ColaNew) > 0 {
		espacio := globalvar.ColaNew[0].Espacio
		if funcs.SolicitarMemoria(espacio) {
			crear_hilo.Lock()

			var nuevoProceso globalvar.NewProc
			nuevoProceso, globalvar.ColaNew = globalvar.ColaNew[0], globalvar.ColaNew[1:] // El primer elemento lo saca de ColaNew y lo pone en NuevoProceso
			CrearHilo(0, nuevoProceso.Prioridad, nuevoProceso.Pcb)
			crear_hilo.Unlock()
		}
	}
}

//----------------- HILOS ----------------\\

func CrearHilo(tid int, prio int, pcb *globalvar.Pcb) {
	hilo := &globalvar.Tcb{
		Tid:       tid,
		Prioridad: prio,
		Pcb:       pcb,
	}
	pcb.Tid = append(pcb.Tid, tid)
	globals.LogMin("crearHilo", hilo.Pcb.Pid, hilo.Tid, "")
	if hilo.Prioridad > globalvar.PrioridadMinima {
		globalvar.PrioridadMinima = hilo.Prioridad
	}
	planCorto.InsertarHiloReady(hilo)
}
func FinalizarHilo(hilo *globalvar.Tcb) {
	respuesta := funcs.InformarAMemoria[*globalvar.Tcb](hilo, "finHilo")
	if respuesta {
		// Pasar de Block a Ready a todos los hilos bloqueados por MUTEX o THREAD_JOIN
	}
	globals.LogMin("finHilo", hilo.Pcb.Pid, hilo.Tid, "")
}
func BloquearHilo(tcb *globalvar.Tcb, motivo string) {
	globals.LogMin("bloq", tcb.Pcb.Pid, tcb.Tid, motivo)

	globalvar.ColaBlock = append(globalvar.ColaBlock, globalvar.ColaExec)
}

func DesbloquearHilo(tcb *globalvar.Tcb) {
	fmt.Println("Desencolar de Bloq y pasar a Ready")
}
