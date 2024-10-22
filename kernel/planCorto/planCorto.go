package planCorto

import (
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
)

//----------------- Planificador Corto ----------------\\

func InsertarHiloReady(hilo *globals.Tcb) {
	switch globals.Config.SchedulerAlgorithm {
	case "FIFO":
		InsertarFifo(hilo)
	case "PRIORIDADES":
		InsertarPrioridades(hilo)
	case "CMN":
		InsertarMulticolas(hilo)
	}
}

func InsertarFifo(nuevoHilo *globals.Tcb) {
	globals.Mutex_ColaReady.Lock()
	globals.ColaReady = append(globals.ColaReady, nuevoHilo)
	globals.Mutex_ColaReady.Unlock()
}

func InsertarPrioridades(nuevoHilo *globals.Tcb) { //Inserta un hilo nuevo y ordena la cola

	globals.Mutex_ColaReady.Lock()

	globals.ColaReady = append(globals.ColaReady, nuevoHilo)
	readyAnterior := append(globals.ColaReady[:0:0], globals.ColaReady...)
	var aux []*globals.Tcb
	globals.ColaReady = make([]*globals.Tcb, 0)

	// Ordena la colaReady segun la prioridad
	// Cuando se encuentran prioridades iguales se decide por FIFO
	for i := 0; i < globals.PrioridadMinima; i++ {
		for j := 0; j < len(readyAnterior); j++ {
			if readyAnterior[j].Prioridad == i {
				aux = append(aux, readyAnterior[j])
				readyAnterior = append(readyAnterior[:j], readyAnterior[j+1:]...)
				j--
			}
		}
		globals.ColaReady = append(globals.ColaReady, aux...)
		aux = make([]*globals.Tcb, 0)
	}

	globals.Mutex_ColaExec.Lock()
	if len(globals.ColaReady) > 0 && globals.ColaExec != nil {
		if globals.ColaReady[0].Prioridad < globals.ColaExec.Prioridad {
			globals.Mutex_ColaReady.Unlock()
			globals.Mutex_ColaExec.Unlock()
			funcs.DesalojarHilo()
		}
	}
	globals.Mutex_ColaReady.Unlock()
	globals.Mutex_ColaExec.Unlock()
}
func InsertarMulticolas(nuevoHilo *globals.Tcb) {
	// Instancia las colas de prioridad en caso de no existir todavia
	// len() devuelve la cantidad de ranuras existentes. Cuenta el 0 como uno mas, si tenemos 7 prioridades, necesitamos 8 ranuras
	// Estando hecho deberia ser: len() == k+1 && globals.PrioridadMinima == k
	if len(globals.ColaMultiPrio) <= globals.PrioridadMinima {
		for i := len(globals.ColaMultiPrio) - 1; i <= globals.PrioridadMinima; i++ {
			if len(globals.ColaMultiPrio) <= i { // Si la cola de prioridad no existe, crea una vacia
				sliceVacio := []*globals.Tcb{}
				globals.ColaMultiPrio = append(globals.ColaMultiPrio, sliceVacio)
			}
		}
	}
	// Inserta el hilo en la cola de prioridad correspondiente
	globals.ColaMultiPrio[nuevoHilo.Prioridad] = append(globals.ColaMultiPrio[nuevoHilo.Prioridad], nuevoHilo)
	ChequearDesalojo()
}
func ChequearDesalojo() {
	for i := 0; i <= globals.PrioridadMinima; i++ {
		if len(globals.ColaMultiPrio[i]) != 0 && i < globals.ColaExec.Prioridad {
			interrupcion = true
			break // o return
		}
	}
}

func SeleccionarColaPrioritaria() {
	/*
		for i := 0; i <= globals.PrioridadMinima; i++ {
			if len(globals.ColaMultiPrio[i]) != 0 {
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
				globals.LogMin("finQuantum", globals.ColaExec.Pcb.Pid, globals.ColaExec.Tid, "")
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
		globals.Mutex_ColaReady.Lock()
		if len(globals.ColaReady) != 0 {
			globals.Mutex_ColaExec.Lock()
			globals.ColaExec = globals.ColaReady[0]
			if len(globals.ColaReady) > 1 {
				globals.ColaReady = append(globals.ColaReady[:0], globals.ColaReady[1:]...)
			} else {
				globals.ColaReady = make([]*globals.Tcb, 0)
			}
			globals.Mutex_ColaExec.Unlock()
			globals.Mutex_ColaReady.Unlock()
			funcs.MandarHiloCPU(globals.ColaExec.Tid, globals.ColaExec.Pcb.Pid)
		}
	}
}

/*
func BloquearHilo(hilo *globals.Tcb, motivo string) {

	globals.ColaBlock = append(globals.ColaBlock, globals.ColaExec)
}
func BlockToReady(hilo *globals.Tcb) {

}
*/

func MoverHilo(hilo *globals.Tcb, destino string) {
	SacarHiloDeCola(hilo)
	hilo.Estado = destino
	switch destino { //READY, EXEC, BLOCKED, EXIT
	case "READY":
		globals.Mutex_ColaReady.Lock()
		InsertarHiloReady(hilo)
		globals.Mutex_ColaReady.Unlock()
	case "BLOCK":
		globals.Mutex_ColaBlock.Lock()
		globals.ColaBlock = append(globals.ColaBlock, hilo)
		globals.Mutex_ColaBlock.Unlock()
	case "EXIT":
		globals.Mutex_ColaExit.Lock()
		globals.ColaExit = append(globals.ColaExit, hilo)
		globals.Mutex_ColaExit.Unlock()
		/*
			case "EXEC":
				globals.Mutex_ColaExec.Lock()
				globals.ColaExec = hilo
				funcs.MandarHiloCPU(hilo.Pcb.Pid, hilo.Tid)
				globals.Mutex_ColaExec.Unlock()
		*/
	}
}
func SacarHiloDeCola(hilo *globals.Tcb) {
	switch hilo.Estado {
	case "READY":
		globals.Mutex_ColaReady.Lock()
		for i, encolado := range globals.ColaReady {
			if encolado.Tid == hilo.Tid && encolado.Pcb.Pid == hilo.Pcb.Pid {
				globals.ColaReady = append(globals.ColaReady[:i], globals.ColaReady[i+1:]...)
				break
			}
		}
		globals.Mutex_ColaReady.Unlock()
	case "BLOCKED":
		globals.Mutex_ColaBlock.Lock()
		for i, encolado := range globals.ColaBlock {
			if encolado.Tid == hilo.Tid && encolado.Pcb.Pid == hilo.Pcb.Pid {
				globals.ColaBlock = append(globals.ColaBlock[:i], globals.ColaBlock[i+1:]...)
				break
			}
		}
		globals.Mutex_ColaBlock.Unlock()
	case "EXEC":
		globals.Mutex_ColaExec.Lock()
		if globals.ColaExec.Tid == hilo.Tid && globals.ColaExec.Pcb.Pid == hilo.Pcb.Pid {
			globals.ColaExec = nil
		}
		globals.Mutex_ColaExec.Unlock()
		go ReadyToExec()
	}
}

/*
func MoverHilo(tcb *globals.Tcb, colaActual *[]*globals.Tcb, nuevaCola *[]*globals.Tcb) {
	nuevoEstado := funcs.BuscarEstadoPorCola(nuevaCola)
	tcb.Estado = nuevoEstado
	SacarHiloDeCola(colaActual, tcb.Pcb.Pid, tcb.Tid)
	if nuevoEstado == "READY" {
		InsertarHiloReady(tcb)
	} else {
		*nuevaCola = append(*nuevaCola, tcb)
	}
	fmt.Printf("## (%d:%d) Hilo pasa a %s\n", tcb.Pcb.Pid, tcb.Tid, nuevoEstado)
}

func SacarHiloDeCola(cola *[]*globals.Tcb, pid int, Tid int) bool {
	for i, hilo := range *cola {
		if hilo.Pcb.Pid == pid && hilo.Tid == Tid {
			*cola = append((*cola)[:i], (*cola)[i+1:]...)
			fmt.Printf("## (%d:%d) Hilo eliminado\n", pid, Tid)
			return true
		}
	}
	fmt.Printf("## (%d:%d) Hilo no encontrado\n", pid, Tid)
	return false
}
*/

func InsertarIO(hilo *globals.Tcb, tiempo int) {
	globals.Mutex_ColaIO.Lock()
	globals.ColaIO = append(globals.ColaIO, &globals.IO_type{Tcb: hilo, Tiempo: tiempo})
	globals.Mutex_ColaIO.Unlock()
}
func IO() {
	var hilo *globals.IO_type
	globals.Mutex_ColaIO.Lock()
	hilo, globals.ColaIO = globals.ColaIO[0], globals.ColaIO[1:]
	globals.Mutex_ColaIO.Unlock()

	time.Sleep(time.Duration(hilo.Tiempo))
	/*
	   	Kernel simulará la existencia de un único dispositivo de Entrada Salida
	    	- El cual atenderá las peticiones bajo el algoritmo FIFO.
	     	- Esta syscall recibe como parámetro la cantidad de milisegundos que el hilo va a permanecer haciendo la operación de entrada/salida.
	*/
}
