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

	// Obtiene el directorio
	path, err := os.Getwd()

	if err != nil {
		panic(err)
	}

	// Configuro log para que los logs se guarden en el archivo "cpu.log"
	logs.ConfigurarLogger(filepath.Join(path, "cpu.log"))

	configFile := "config.json"

	// Si se pasa un argumento al ejecutar el programa (por ejemplo, una ruta a un archivo de configuración diferente)
	// se usa ese archivo en lugar de 'config.json'
	if len(os.Args) > 1 {
		configFile = os.Args[1]
	}

	// IniciarConfiguracion: carga config del json(configFile, config.json)
	// filepath.Join(path, configFile): combina el directorio de trabajo con el nombre del configFile
	globals.Config = configs.IniciarConfiguracion(filepath.Join(path, configFile),
		&globals.ModuleConfig{}).(*globals.ModuleConfig)

	if globals.Config == nil {
		log.Fatalln("Error al cargar la configuración")
	}

	// Interfaz //

	// Crea un mux HTTP que va a gestionar las solicitudes entrantes
	mux := http.NewServeMux()

	// Cuando el servidor recibe una solicitud POST en la ruta /mensaje,
	// va a ejecutar la función RecibirMensaje
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)

	// Inicio //

	// Obtiene el puerto desde la configuración cargada y lo
	// formatea como una cadena para usarlo en el servidor HTTP.
	port := fmt.Sprintf(":%d", globals.Config.Port)

	log.Printf("El módulo cpu está a la escucha en el puerto %s", port)

	//println("llego hasta aca")
	wg.Add(1)
	go servidor(port, mux)

	commons.EnviarMensaje("127.0.0.1", 8003, "msj desde cpu")

	// Esperar a que todas las goroutines completen
	wg.Wait()
}

func servidor(port string, mux http.Handler) {
	var err = http.ListenAndServe(port, mux)
	if err != nil {
		panic(err)
	}
}
