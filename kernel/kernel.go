package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/apis"
	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planLargo"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {
	var wg sync.WaitGroup

	// Validar argumentos de línea de comandos
	archivo, tamanio, prioridad, err := commons.ValidateKernelArgs()
	if err != nil {
		log.Fatalf("Error en los argumentos: %v", err)
	}

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler)
	mux.HandleFunc("/NewHandshake", commons.Handler_HandshakeProlijo)

	// Externas
	mux.HandleFunc("POST /DevolverHilo", apis.RecibirHiloDevuelto)

	// Syscalls
	mux.HandleFunc("POST /PROCESS_CREATE", apis.HandleProcessCreate)
	mux.HandleFunc("POST /PROCESS_EXIT", apis.HandlerProcessExit)
	mux.HandleFunc("POST /THREAD_CREATE", apis.HandlerThreadCreate)
	mux.HandleFunc("POST /THREAD_JOIN", apis.HandlerThreadJoin)
	mux.HandleFunc("POST /THREAD_CANCEL", apis.HandlerThreadCancel)
	mux.HandleFunc("POST /THREAD_EXIT", apis.HandlerThreadExit)
	mux.HandleFunc("POST /MUTEX_CREATE", apis.HandlerMutexCreate)
	mux.HandleFunc("POST /MUTEX_LOCK", apis.HandlerMutexLock)
	mux.HandleFunc("POST /MUTEX_UNLOCK", apis.HandlerMutexUnlock)
	mux.HandleFunc("POST /DUMP_MEMORY", apis.HandlerDumpMemory)
	mux.HandleFunc("POST /IO", apis.HandlerIO)

	// Testing
	mux.HandleFunc("GET /mostrarColas", apisSend.MostrarColas)

	// Inicio //
	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EsperarConexion("FS")
	commons.EsperarConexion("CPU")
	commons.EsperarConexion("MEMORIA")

	time.Sleep(2 * time.Second)

	go planLargo.CrearProceso(archivo, tamanio, prioridad)

	wg.Wait()
}
