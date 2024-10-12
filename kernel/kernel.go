package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {
	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	// Agregar más adelante otros handleFunc que hagan falta
	mux.HandleFunc("/handshake", commons.HandshakeHandler)

	// Externas
	mux.HandleFunc("POST /Syscall", apis.RecibirSyscall)
	mux.HandleFunc("POST /DevolverHilo", apis.RecibirHiloDevuelto)

	// Internas
	mux.HandleFunc("POST /BloqHilo", apis.BloqHilo)
	mux.HandleFunc("POST /DesbloqHilo", apis.DesbloqHilo)
	//development
	mux.HandleFunc("GET /mostrarColas", apisSend.MostrarColas)

	//mux.HandleFunc("POST /recibirTIDDeCPU", //agregarFuncionQueRecibe)


	// Inicio //

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde kernel")
	commons.EnviarMensaje("127.0.0.1", 8004, "msj desde kernel")

	//go PlanificadorLargo()
	wg.Wait()
}
