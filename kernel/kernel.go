package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/configs"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

var colaNew []globals.Tcb
var colaReady []globals.Tcb
var colaExec []globals.Tcb
var colaBlock []globals.Tcb
var colaFinish []globals.Tcb
var contProcesos int = 1
var colaPidDisponibles []int
var pidEliminado *int = nil

func main() {
	var wg sync.WaitGroup

	InstanciarPaths()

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

func InstanciarPaths() {
	// Recibe el path relativo
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// Configura la dir donde se guardan los logs
	logs.ConfigurarLogger(filepath.Join(path, "kernel.log"))

	// IniciarConfiguracion: carga config del .json
	globals.Config = configs.IniciarConfiguracion(filepath.Join(path, "config.json"), &globals.ModuleConfig{}).(*globals.ModuleConfig)
	if globals.Config == nil {
		log.Fatalln("Error al cargar la configuración de kernel")
	}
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
