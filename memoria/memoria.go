package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/memoria/apis"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/memoria/memUs"
	"github.com/sisoputnfrba/tp-golang/memoria/utils"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func main() {

	var wg sync.WaitGroup

	// Inicializa el log y el config
	globals.Config = commons.InstanciarPaths[globals.ModuleConfig]()

	// Interfaz //
	mux := http.NewServeMux()
	mux.HandleFunc("/mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler) // PARA MANEJAR EL HANDSHAKE

	//DevolverContexto
	//mux.HandleFunc("/devolverContexto", utils.DevolverContexto)
	//mux.HandleFunc("POST /SegmentationFault", utils.DevolverContexto)

	// Instrucciones
	mux.HandleFunc("/pedido_instruccion", utils.DevolverInstruccionACPU) //cambiar a pedido_instruccion

	// CPU
	mux.HandleFunc("POST /SolicitudContexto", apis.Handler_SolicitudContexto)
	mux.HandleFunc("POST /ActualizarContexto", apis.Handler_ActualizarContexto)
	mux.HandleFunc("POST /SegmentationFault", apis.Handler_ActualizarContexto)
	mux.HandleFunc("POST /SolicitudInstruccion", apis.Handler_SolicitudInstruccion)
	mux.HandleFunc("POST /LeerMemoria", apis.Handler_LeerMemoria)
	mux.HandleFunc("POST /EscribirMemoria", apis.Handler_EscribirMemoria)

	// Kernel
	mux.HandleFunc("POST /InicializarProceso", apis.Handler_InicializarProceso)
	mux.HandleFunc("POST /FinalizarProceso", apis.Handler_FinalizarProceso)
	mux.HandleFunc("POST /InicializarHilo", apis.Handler_InicializarHilo)
	mux.HandleFunc("POST /FinalizarHilo", apis.Handler_FinalizarHilo)
	mux.HandleFunc("POST /DUMP_MEMORY", apis.Handler_DumpMemory)

	// Inicio //
	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo memoria está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde memoria")
	memUs.InitRAM()

	wg.Wait()

}
