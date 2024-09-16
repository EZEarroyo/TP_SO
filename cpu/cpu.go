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

	InstanciarPaths()

	// Interfaz //

	// Crea un mux HTTP que va a gestionar las solicitudes entrantes
	mux := http.NewServeMux()

	// Cuando el servidor recibe una solicitud POST en la ruta /mensaje,
	// va a ejecutar la función RecibirMensaje
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler) // PARA MANEJAR EL HANDSHAKE

	// Inicio //

	// Obtiene el puerto desde la configuración cargada y lo
	// formatea como una cadena para usarlo en el servidor HTTP.

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)
	log.Printf("El módulo CPU está a la escucha en el puerto %s", port)

	commons.EnviarMensaje("127.0.0.1", 8003, "msj desde cpu")

	// Esperar a que todas las goroutines completen
	wg.Wait()
}

func InstanciarPaths() {
	// Recibe el path relativo
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// Configura la dir donde se guardan los logs
	logs.ConfigurarLogger(filepath.Join(path, "cpu.log"))

	// IniciarConfiguracion: carga config del .json
	globals.Config = configs.IniciarConfiguracion(filepath.Join(path, "config.json"), &globals.ModuleConfig{}).(*globals.ModuleConfig)
	if globals.Config == nil {
		log.Fatalln("Error al cargar la configuración de cpu")
	}
}
