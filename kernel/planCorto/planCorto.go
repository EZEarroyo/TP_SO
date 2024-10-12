package planCorto

import (
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

var encolar_ready sync.Mutex

//----------------- Planificador Corto ----------------\\

// Se debe pasar el tipo de algoritmo por parametro para no generar un buble de dependencias
func InsertarHiloReady(hilo *globalvar.Tcb) {
	switch globals.Config.SchedulerAlgorithm {
	case "FIFO":
		InsertarFifo(hilo)
	case "PRIORIDADES":
		InsertarPrioridades(hilo)
	case "CMN":
		InsertarMulticolas(hilo)
	}
}

func InsertarFifo(nuevoHilo *globalvar.Tcb) {

	encolar_ready.Lock()
	globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	encolar_ready.Unlock()
}

func InsertarPrioridades(nuevoHilo *globalvar.Tcb) { //Inserta un hilo nuevo y ordena la cola

	encolar_ready.Lock()

	globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	readyAnterior := append(globalvar.ColaReady[:0:0], globalvar.ColaReady...)
	var aux []*globalvar.Tcb
	globalvar.ColaReady = make([]*globalvar.Tcb, 0)

	// Ordena la colaReady segun la prioridad
	// Cuando se encuentran prioridades iguales se decide por FIFO
	for i := 0; i < globalvar.PrioridadMinima; i++ {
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

	encolar_ready.Unlock()
	if len(globalvar.ColaReady) > 0 && globalvar.ColaExec != nil {
		if globalvar.ColaReady[0].Prioridad < globalvar.ColaExec.Prioridad {
			funcs.DesalojarHilo()
		}
	}
}
func InsertarMulticolas(nuevoHilo *globalvar.Tcb) {
	// Instancia las colas de prioridad en caso de no existir todavia
	// len() devuelve la cantidad de ranuras existentes. Cuenta el 0 como uno mas, si tenemos 7 prioridades, necesitamos 8 ranuras
	// Estando hecho deberia ser: len() == k+1 && globalvar.PrioridadMinima == k
	if len(globalvar.ColaMultiPrio) <= globalvar.PrioridadMinima {
		for i := len(globalvar.ColaMultiPrio) - 1; i <= globalvar.PrioridadMinima; i++ {
			if len(globalvar.ColaMultiPrio) <= i { // Si la cola de prioridad no existe, crea una vacia
				sliceVacio := []*globalvar.Tcb{}
				globalvar.ColaMultiPrio = append(globalvar.ColaMultiPrio, sliceVacio)
			}
		}
	}
	// Inserta el hilo en la cola de prioridad correspondiente
	globalvar.ColaMultiPrio[nuevoHilo.Prioridad] = append(globalvar.ColaMultiPrio[nuevoHilo.Prioridad], nuevoHilo)
	ChequearDesalojo()
}
func ChequearDesalojo() {
	for i := 0; i <= globalvar.PrioridadMinima; i++ {
		if len(globalvar.ColaMultiPrio[i]) != 0 && i < globalvar.ColaExec.Prioridad {
			interrupcion = true
			break // o return
		}
	}
}

func SeleccionarColaPrioritaria() {
	/*
		for i := 0; i <= globalvar.PrioridadMinima; i++ {
			if len(globalvar.ColaMultiPrio[i]) != 0 {
				interrupcion = true
				time.Sleep(300 * time.Millisecond)
				RRMulticola(i)
				break // o return
			}
		}
	*/
}

var quantumCompletado bool = false
var interrupcion bool = false

func RRMulticola(i int) {
	var wgQuantum sync.WaitGroup
	for {

		funcs.MandarHiloCPU(0, 0)
		//esperamos el quantum
		go WaitQuantum(&wgQuantum)
		for {
			if interrupcion {
				funcs.DesalojarHilo()
				interrupcion = false
				wgQuantum.Done()
				break
			}
			if quantumCompletado {
				quantumCompletado = false
				globals.LogMin("finQuantum", globalvar.ColaExec.Pcb.Pid, globalvar.ColaExec.Tid, "")
				funcs.DesalojarHilo()
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		wgQuantum.Wait()
	}
}
func WaitQuantum(wgQuantum *sync.WaitGroup) {
	wgQuantum.Add(1)
	time.Sleep(time.Duration(globals.Config.Quantum))
	//if wgQuantum != 0 {

	/// USAR UN CHANNEL

	quantumCompletado = true
	//}
	wgQuantum.Done()
}

/*
	Consigna Multicolas:
	Se elegirá al siguiente hilo a ejecutar según el siguiente esquema de colas multinivel:
		- Se tendrá una cola por cada nivel de prioridad existente entre los hilos del sistema.
		- El algoritmo entre colas es de prioridades con desalojo (mismo funcionamiento anteriormente explicado).
		- Cada cola implementará un algoritmo Round Robin con un quantum (Q) definido por archivo de configuración.
		- Al llegar un hilo a ready se posiciona siempre al final de la cola que le corresponda. Esto aplica también al desalojo entre colas, es decir, al desalojar un hilo por la llegada de otro de más prioridad, se pondrá al final de su respectiva cola (al igual que si hubiera sido desalojado por quantum).

	Cuando esta ejecutando una cola de prioridad se maneja por Round Robin dentro de esa cola
	Si llega una cola de mayor prioridad, se desaloja y ejecuta la cola de mayor prioridad
*/

// ---------------------- Ejecucion --------------------\\

func ReadyToExec() {
	if globals.Config.SchedulerAlgorithm == "CMN" {
		SeleccionarColaPrioritaria()
	} else { // FIFO o PRIORIDADES
		if len(globalvar.ColaReady) != 0 {
			globalvar.ColaExec = globalvar.ColaReady[0]
			if len(globalvar.ColaReady) > 1 {
				globalvar.ColaReady = append(globalvar.ColaReady[:0], globalvar.ColaReady[1:]...)
			} else {
				globalvar.ColaReady = make([]*globalvar.Tcb, 0)
			}
			funcs.MandarHiloCPU(globalvar.ColaExec.Tid, globalvar.ColaExec.Pcb.Pid)
		}
	}
}

/*
func BloquearHilo(hilo *globalvar.Tcb, motivo string) {

	globalvar.ColaBlock = append(globalvar.ColaBlock, globalvar.ColaExec)
}
func BlockToReady(hilo *globalvar.Tcb) {

}
*/
