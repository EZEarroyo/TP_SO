package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/sisoputnfrba/tp-golang/cpu/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/configs"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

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

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)

	log.Printf("El módulo kernel está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8001, "msj desde kernel")

	wg.Wait()
}
