package main

import (
	"fmt"
	"github.com/sisoputnfrba/tp-golang/filesystem/utils"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/sisoputnfrba/tp-golang/filesystem/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/configs"
	"github.com/sisoputnfrba/tp-golang/utils/logs"
)

func main() {
	var wg sync.WaitGroup

	// Obtenemos el directorio actual
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// Crear logger
	logs.ConfigurarLogger(filepath.Join(path, "filesystem.log"))

	// Instanciar config
	configPath := filepath.Join(path, "config.json")
	globals.Config = configs.IniciarConfiguracion(configPath, &globals.ModuleConfig{}).(*globals.ModuleConfig)
	if globals.Config == nil {
		log.Fatalln("Error al cargar la configuración")
	}

	// Inicializar filesystem
	if err := utils.FSInit(); err != nil {
		log.Fatalf("Error inicializando el sistema de archivos: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /mensaje", commons.RecibirMensaje)
	mux.HandleFunc("/handshake", commons.HandshakeHandler)
	mux.HandleFunc("POST /dump", utils.HandleCreateDump)

	port := fmt.Sprintf(":%d", globals.Config.Port)

	go commons.LevantarServidor(port, mux, &wg)
	log.Printf("El módulo fileSystem está a la escucha en el puerto %s", port)

	wg.Wait()
}
