package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

var colaNew []globals.Tcb
var colaReady []globals.Tcb
var colaExec globals.Tcb
var colaBlock []globals.Tcb
var colaFinish []globals.Tcb
var contProcesos int = 1
var colaPidDisponibles []int
var pidEliminado *int = nil

var cantPrioridades int = 8

func main() {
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

func crearProceso() {
	var proceso globals.Pcb

	if pedidoMemoria() == true {
		asignarPid(proceso)

		proceso.Tcb[0].Tid = 0 //se crea el TID 0 de ese proceso.
		proceso.Tcb[0].Prioridad = 0

		if len(colaNew) == 0 {
			colaReady = append(colaReady, proceso.Tcb[0]) //se lo pasa al estado READY.
		} else {
			colaNew = append(colaNew, proceso.Tcb[0]) //cola llena, va a la cola de NEW
		}
	} else {
		//esperar la finalización de otro proceso para volver a intentar inicializarlo.
	}

}
func crearHilo(unProceso globals.Pcb) {
	if pedidoMemoria() == true {

		unProceso.Tcb = append(unProceso.Tcb, globals.Tcb{})                                  // Agrega un nuevo TCB al slice
		unProceso.Tcb[len(unProceso.Tcb)-1].Tid = unProceso.Tcb[len(unProceso.Tcb)-2].Tid + 1 //asigna el TID inmediatamente siguiente al TID del TCB que acabamos de crear
		//FALTA DEFINIR PRIORIDADES Y LOGICA COLA READY
	}

}

func finalizarHilo(unHilo globals.Pcb) {

	if pedidoMemoria() == true {

	}
}

func finalizarProceso(unProceso globals.Pcb) {
	if informarAMemoria(unProceso) == true {
		colaPidDisponibles = append(colaPidDisponibles, unProceso.Pid)
		unProceso.Tcb = nil
		unProceso.Mutex = nil
		unProceso.Pid = *pidEliminado
	}
	//FALTA LOGICA DE INICIALIZAR PROCESOS EN LA COLA "NEW"

}

func asignarPid(unProceso globals.Pcb) {
	if len(colaPidDisponibles) == 0 {
		unProceso.Pid = contProcesos
		contProcesos++
	} else {
		unProceso.Pid = colaPidDisponibles[0]
		colaPidDisponibles = colaPidDisponibles[1:]
	}
}

// FUNCIONES PARA MEMORIA
func pedidoMemoria() bool { //cambiar nombre y agregar funcionalidad!!
	return true
}
func informarAMemoria(proceso globals.Pcb) bool {
	return true
}

func PlanificadorCorto(nuevoHilo globals.Tcb) {

	colaReady = append(colaReady, nuevoHilo)
	readyAnterior := append(colaReady)
	var aux []globals.Tcb
	colaReady = make([]globals.Tcb, 0)

	// Ordena la colaReady segun la prioridad
	// Cuando se encuentran prioridades iguales se decide por FIFO
	for i := 0; i < cantPrioridades; i++ {
		for j := 0; j < len(readyAnterior); j++ {
			if readyAnterior[j].Prioridad == i {
				aux = append(aux, readyAnterior[j])
				readyAnterior = append(readyAnterior[:j], readyAnterior[j+1:]...)
				j--
			}
		}
		colaReady = append(colaReady, aux...)
		aux = make([]globals.Tcb, 0)
	}
	// Testeado con []int en vez de globals.TCB en https://go.dev/tour/moretypes/7
	if colaReady[0].Prioridad < colaExec.Prioridad {
		desalojarHilo()
	}
}

func desalojarHilo() {

}

func Syscall(name string, PcbSolicitante globals.Pcb, params []string) {
	switch name {
	case "PROCESS_CREATE": // params == [nombre del archivo de pseudocodigo , tamaño en memoria, prioridad hilo TID 0]
		// El Kernel creará un nuevo PCB y un TCB asociado con TID 0 y lo dejará en estado NEW.
	case "PROCESS_EXIT": // params == ??? 			Esta instrucción sólo será llamada por el TID 0 del proceso y le deberá indicar a la memoria la finalización de dicho proceso.
		// finalizará el PCB correspondiente al TCB que ejecutó la instrucción, enviando todos sus TCBs asociados a la cola de EXIT.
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
		finalizarHilo(PcbSolicitante)
	case "MUTEX_CREATE": // Crea un mutex para el proceso sin asignar a ningun hilo
		CrearMutex(PcbSolicitante)
	case "MUTEX_LOCK": // Verifica si existe el mutex, si existe y no esta tomado lo asigna al hilo. Si esta tomado se bloquea el hilo solicitante
		mutex, err := strconv.Atoi(params[0])
		if err != nil {
			log.Fatal(err)
		}
		if !ExisteMutex(PcbSolicitante, mutex) {
			finalizarHilo(PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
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
			finalizarHilo(PcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
		}
		if EstadoMutex(PcbSolicitante, mutex) {
			// Si esta tomado por el hilo solicitante, desbloquear el mutex. El hilo solicitante vuelve a ejecutar
		}
		// Si no esta tomado por el hilo solicitante no hace nada por lo q el else no hace falta
	}

	/*
		Las syscalls que puede atender el kernel referidas a threads son 3: MUTEX_CREATE , MUTEX_LOCK, MUTEX_UNLOCK. Para las operaciones de MUTEX_LOCK y MUTEX_UNLOCK donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT.
		MUTEX_CREATE, crea un nuevo mutex para el proceso sin asignar a ningún hilo.
		MUTEX_LOCK, se deberá verificar primero que exista el mutex solicitado y en caso de que exista y el mismo no se encuentre tomado se deberá asignar dicho mutex al hilo correspondiente. En caso de que el mutex se encuentre tomado, el hilo que realizó MUTEX_LOCK se bloqueará en la cola de bloqueados correspondiente a dicho mutex.
		MUTEX_UNLOCK, se deberá verificar primero que exista el mutex solicitado y esté tomado por el hilo que realizó la syscall. En caso de que corresponda, se deberá desbloquear al primer hilo de la cola de bloqueados de ese mutex y le asignará el mutex al hilo recién desbloqueado. Una vez hecho esto, se devuelve la ejecución al hilo que realizó la syscall MUTEX_UNLOCK. En caso de que el hilo que realiza la syscall no tenga asignado el mutex, no realizará ningún desbloqueo.
		Memory
		En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
		Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
		Entrada Salida
		Para la implementación de este trabajo práctico, el módulo Kernel simulará la existencia de un único dispositivo de Entrada Salida, el cual atenderá las peticiones bajo el algoritmo FIFO. Para "utilizar" esta interfaz, se dispone de la syscall IO. Esta syscall recibe como parámetro la cantidad de milisegundos que el hilo va a permanecer haciendo la operación de entrada/salida.
	*/
}

func ExisteHilo(tid int) bool {
	for i := 0; i < len(colaReady); i++ {
		if colaReady[i].Tid == tid {
			return true
		}
	}
	return false
}
func CrearMutex(pcb globals.Pcb) {

}
func ExisteMutex(pcb globals.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
func EstadoMutex(pcb globals.Pcb, mutexBuscado int) bool {
	// mutexBuscado debe ser comparado con mutex.sema
	return true
}
