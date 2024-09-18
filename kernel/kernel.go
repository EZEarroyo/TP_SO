package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

func main() {
	CrearProceso()
	CrearProceso()

	for i := 0; i < 2; i++ {
		fmt.Println("\nCola New : ", *globalvar.ColaNew[i])
	}
	fmt.Println("\nCola New: ", globalvar.ColaNew)
	for i := 0; i < 6; i++ {
		fmt.Println("\nCola Ready : ", *globalvar.ColaReady[i])
	}
	fmt.Println("\nCola Ready: ", globalvar.ColaReady)

	return
	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	// Agregar más adelante otros handleFunc que hagan falta
	mux.HandleFunc("/handshake", commons.HandshakeHandler)

	// Inicio //

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde kernel")

	//go PlanificadorLargo()
	wg.Wait()
}

func PlanificadorLargo() {

}

func CrearProceso() {
	if PedidoMemoria() == true {
		nuevoProceso := &globalvar.Pcb{
			Pid:   globalvar.ContProcesos,
			Tid:   make([]int, 0), //se crea el TID 0 de ese proceso.
			Mutex: make([]sync.Mutex, 0),
		}

		for i := 0; i < 3; i++ {
			nuevoHilo := CrearHilo(i, i, nuevoProceso)
			globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo) //se lo pasa al estado READY.
		}

		globalvar.ColaNew = append(globalvar.ColaNew, nuevoProceso) //cola llena, va a la cola de NEW

		/*
			if len(globalvar.ColaNew) == 0 {
				globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo) //se lo pasa al estado READY.
			} else {
				globalvar.ColaNew = append(globalvar.ColaNew, nuevoProceso) //cola llena, va a la cola de NEW
			}
		*/
		globalvar.ContProcesos++
	} else {
		//esperar la finalización de otro proceso para volver a intentar inicializarlo.
	}

}
func CrearHilo(tid int, prio int, pcb *globalvar.Pcb) *globalvar.Tcb {
	hilo := &globalvar.Tcb{
		Tid:       tid, //se crea el TID 0 de ese proceso.
		Prioridad: prio,
		Pcb:       pcb,
	}
	pcb.Tid = append(pcb.Tid, tid)
	return hilo
}

func FinalizarHilo(unHilo globalvar.Pcb) {

	if PedidoMemoria() == true {

	}
}

func FinalizarProceso(unProceso globalvar.Pcb) {
	/*
		if InformarAMemoria(unProceso) == true {
			globalvar.colaPidDisponibles = append(globalvar.colaPidDisponibles, unProceso.Pid)
			unProceso.Tcb = nil
			unProceso.Mutex = nil
			unProceso.Pid = *pidEliminado
		}
	*/
	//FALTA LOGICA DE INICIALIZAR PROCESOS EN LA cola "NEW"

}

// FUNCIONES PARA MEMORIA
func PedidoMemoria() bool { //cambiar nombre y agregar funcionalidad!!
	return true
}
func InformarAMemoria(proceso globalvar.Pcb) bool {
	return true
}

func PlanificadorCorto(nuevoHilo globalvar.Tcb) {
	/*
	   globalvar.ColaReady = append(globalvar.ColaReady, nuevoHilo)
	   readyAnterior := append(globalvar.ColaReady)
	   var aux []globalvar.Tcb
	   globalvar.ColaReady = make([]globalvar.Tcb, 0)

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
	   		aux = make([]globalvar.Tcb, 0)
	   	}

	   // Testeado con []int en vez de globalvar.TCB en https://go.dev/tour/moretypes/7

	   	if globalvar.ColaReady[0].Prioridad < globalvar.ColaExec.Prioridad {
	   		DesalojarHilo()
	   	}
	*/
}

func DesalojarHilo() {

}

/*
	func Syscall(name string, PcbSolicitante *globalvar.Pcb, params []string) {
		switch name {
		case "PROCESS_CREATE": // params == [nombre del archivo de pseudocodigo , tamaño en memoria, prioridad hilo TID 0]
			// El Kernel creará un nuevo PCB y un TCB asociado con TID 0 y lo dejará en estado NEW.
		case "PROCESS_EXIT": // params == ??? 			Esta instrucción sólo será llamada por el TID 0 del proceso y le deberá indicar a la memoria la finalización de dicho proceso.
			// finalizará el PCB correspondiente al TCB que ejecutó la instrucción, enviando todos sus TCBs asociados a la globalvar.cola de EXIT.
		case "THREAD_CREATE": // params == [nombre pseudocodigo del hilo, prioridad del hilo]
			//Al momento de crear el nuevo hilo, deberá generar el nuevo TCB con un TID autoincremental y poner al mismo en el estado READY.
			crearHilo(PcbSolicitante) // No deberia ser parametro con referencia en Crear Hilo??
		case "THREAD_JOIN": // esta syscall recibe como parámetro un TID, mueve el hilo que la invocó al estado BLOCK hasta que el TID pasado por parámetro finalice. En caso de que el TID pasado por parámetro no exista o ya haya finalizado, esta syscall no hace nada y el hilo que la invocó continuará su ejecución.
			tid, err := strconv.Atoi(params[0])
			if err != nil {
				log.Fatal(err)
			}
			if ExisteHilo(tid) {
				// Pasar el TID actual a de EXEC a BLOCK. Y el tid del parametro de READY a EXEC
			}
		case "THREAD_CANCEL": // Recibe un TID de parametro y lo pasa de READY a EXIT
			tid, err := strconv.Atoi(params[0])
			if err != nil {
				log.Fatal(err)
			}
			if ExisteHilo(tid) {
				// Pasar el TID del parametro de READY a EXIT
			}
		case "THREAD_EXIT": // Pasa el TID solicitante de EXEC a EXIT
			finalizarHilo(*PcbSolicitante)
		case "MUTEX_CREATE": // Crea un mutex para el proceso sin asignar a ningun hilo
			CrearMutex(PcbSolicitante)
		case "MUTEX_LOCK": // Verifica si existe el mutex, si existe y no esta tomado lo asigna al hilo. Si esta tomado se bloquea el hilo solicitante
			mutex, err := strconv.Atoi(params[0])
			if err != nil {
				log.Fatal(err)
			}
			if !ExisteMutex(PcbSolicitante, mutex) {
				finalizarHilo(*PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
				break
			}
			if EstadoMutex(PcbSolicitante, mutex) {
				// tomar el mutex para el hilo
			} else {
				// bloquear el hilo
			}
		case "MUTEX_UNLOCK":
			mutex, err := strconv.Atoi(params[0])
			if err != nil {
				log.Fatal(err)
			}
			if !ExisteMutex(PcbSolicitante, mutex) {
				finalizarHilo(*PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
			}
			if EstadoMutex(PcbSolicitante, mutex) {
				// Si esta tomado por el hilo solicitante, desbloquear el mutex. El hilo solicitante vuelve a ejecutar
			}
			// Si no esta tomado por el hilo solicitante no hace nada por lo q el else no hace falta
		}

		/*
			Las syscalls que puede atender el kernel referidas a threads son 3: MUTEX_CREATE , MUTEX_LOCK, MUTEX_UNLOCK. Para las operaciones de MUTEX_LOCK y MUTEX_UNLOCK donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT.
			MUTEX_CREATE, crea un nuevo mutex para el proceso sin asignar a ningún hilo.
			MUTEX_LOCK, se deberá verificar primero que exista el mutex solicitado y en caso de que exista y el mismo no se encuentre tomado se deberá asignar dicho mutex al hilo correspondiente. En caso de que el mutex se encuentre tomado, el hilo que realizó MUTEX_LOCK se bloqueará en la globalvar.cola de bloqueados correspondiente a dicho mutex.
			MUTEX_UNLOCK, se deberá verificar primero que exista el mutex solicitado y esté tomado por el hilo que realizó la syscall. En caso de que corresponda, se deberá desbloquear al primer hilo de la globalvar.cola de bloqueados de ese mutex y le asignará el mutex al hilo recién desbloqueado. Una vez hecho esto, se devuelve la ejecución al hilo que realizó la syscall MUTEX_UNLOCK. En caso de que el hilo que realiza la syscall no tenga asignado el mutex, no realizará ningún desbloqueo.
			Memory
			En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
			Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
			Entrada Salida
			Para la implementación de este trabajo práctico, el módulo Kernel simulará la existencia de un único dispositivo de Entrada Salida, el cual atenderá las peticiones bajo el algoritmo FIFO. Para "utilizar" esta interfaz, se dispone de la syscall IO. Esta syscall recibe como parámetro la cantidad de milisegundos que el hilo va a permanecer haciendo la operación de entrada/salida.

}
*/
func ExisteHilo(tid int) bool {
	/*	for i := 0; i < len(globalvar.colaReady); i++ {
			if globalvar.colaReady[i].Tid == tid {
				return true
			}
		}
	*/
	return false
}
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
