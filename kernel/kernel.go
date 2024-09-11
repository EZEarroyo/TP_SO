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

var colaNew []globals.Pcb
var colaReady []globals.Pcb
var colaExec []globals.Pcb
var colaBlock []globals.Pcb
var colaFinish []globals.Pcb
var contProcesos int = 1
var colaPidDisponibles []int
var pidEliminado *int = nil

func main() {
	var wg sync.WaitGroup

	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	lofFilePath := filepath.Join(path, "kernel.log")
	logs.ConfigurarLogger(lofFilePath)

	configFilePath := filepath.Join(path, "config.json")
	globals.Config = configs.IniciarConfiguracion(configFilePath, &globals.ModuleConfig{}).(*globals.ModuleConfig)
	if globals.Config == nil {
		log.Fatalln("Error al cargar la configuración de kernel")
	}

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	// Agregar más adelante otros handleFunc que hagan falta
	mux.HandleFunc("/handshake", commons.HandshakeHandler)

	// Inicio //

	port := fmt.Sprintf(":%d", globals.Config.PortCpu)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde kernel")

	wg.Wait()

	go PlanificadorLargo()

}
func PlanificadorLargo() {

}

func crearProceso() {
	var proceso globals.Pcb

	if pedidoMemoria() == true {
		asignarPid(proceso)
		if len(colaNew) == 0 {

			proceso.Tid = append(proceso.Tid, 0)   //se crea el TID 0 de ese proceso.
			colaReady = append(colaReady, proceso) //se lo pasa al estado READY.
		} else {
			colaNew = append(colaNew, proceso)
		}
	} else {
		//esperar la finalización de otro proceso para volver a intentar inicializarlo.
	}

}
func crearHilo() {
	if pedidoMemoria() == true {

	}
	//Para la creación de hilos, el Kernel deberá informar a la Memoria y luego ingresarlo directamente
	//a la cola de READY correspondiente, según su nivel de prioridad.
}

func finalizarProceso(proceso globals.Pcb) {
	if informarAMemoria(proceso) == true {
		colaPidDisponibles = append(colaPidDisponibles, proceso.Pid)
		proceso.Tid = nil
		proceso.Mutex = nil
		proceso.Pid = *pidEliminado
	}

}

func asignarPid(proceso globals.Pcb) {
	if len(colaPidDisponibles) == 0 {
		proceso.Pid = contProcesos
		contProcesos++
	} else {
		proceso.Pid = colaPidDisponibles[0]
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
