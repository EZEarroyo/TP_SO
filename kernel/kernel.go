package main

import (
	"fmt"
	"log"
	"net/http"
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
