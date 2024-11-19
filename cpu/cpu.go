package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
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
	mux.HandleFunc("/NewHandshake", commons.Handler_HandshakeProlijo)
	mux.HandleFunc("/RecibirHilo", globals.RecibirHilo)           // Recibe TID y PID de KERNEL
	mux.HandleFunc("POST /Interrupcion", globals.UpdateInterrupt) // Recibe la interrupcion de kernel

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)
	log.Printf("El módulo CPU está a la escucha en el puerto %s", port)

	commons.EsperarConexion("MEMORIA")

	wg.Wait()
}
