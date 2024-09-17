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

func CicloInstruccion() {
	Fetch()
	Decode()
	Execute("SET", []string{"3", "4"})
	CheckInterrupt()
}

func Fetch() {
	// Solicitar a memoria la siguiente instrucción

	/*La primera etapa del ciclo consiste en buscar la próxima instrucción a ejecutar.
	En este trabajo práctico cada instrucción deberá ser pedida al módulo Memoria utilizando el Program Counter (también llamado Instruction Pointer)
	que representa el número de instrucción a buscar relativo al hilo en ejecución. 	*/
}

func Decode() {
	// Decodificar la instruccion. Ej:
	// MUTEX_CREATE RECURSO_1
	// instruccion = MUTEX_CREATE
	// params = RECURSO_1

	/*Esta etapa consiste en interpretar qué instrucción es la que se va a ejecutar
	y si la misma requiere de una traducción de dirección lógica a dirección física.*/
}

func Execute(instruccion string, params []string) {
	var aux string
	switch instruccion {
	case "SET":
		aux = params[0]
		log.Println(aux)
	default:
		break
	}
	/*
		En este paso se deberá ejecutar lo correspondiente a cada instrucción:
			- SET (Registro, Valor): Asigna al registro el valor pasado como parámetro.
			- READ_MEM (Registro Datos, Registro Dirección): Lee el valor de memoria correspondiente a la Dirección Lógica que se encuentra en el Registro Dirección y lo almacena en el Registro Datos.
			- WRITE_MEM (Registro Dirección, Registro Datos): Lee el valor del Registro Datos y lo escribe en la dirección física de memoria obtenida a partir de la Dirección Lógica almacenada en el Registro Dirección.
			- SUM (Registro Destino, Registro Origen): Suma al Registro Destino el Registro Origen y deja el resultado en el Registro Destino.
			- SUB (Registro Destino, Registro Origen): Resta al Registro Destino el Registro Origen y deja el resultado en el Registro Destino.
			- JNZ (Registro, Instrucción): Si el valor del registro es distinto de cero, actualiza el program counter al número de instrucción pasada por parámetro.
			- LOG (Registro): Escribe en el archivo de log el valor del registro.
		Las siguientes instrucciones se considerarán Syscalls ya que se deberá actualizar el contexto de ejecución en el módulo Memoria y se le deberá devolver el control al Kernel para que este actúe en consecuencia.
			- DUMP_MEMORY
			- IO (Tiempo)
			- PROCESS_CREATE (Archivo de instrucciones, Tamaño, Prioridad del TID 0)
			- THREAD_CREATE (Archivo de instrucciones, Prioridad)
			- THREAD_JOIN (TID)
			- THREAD_CANCEL (TID)
			- MUTEX_CREATE (Recurso)
			- MUTEX_LOCK (Recurso)
			- MUTEX_UNLOCK (Recurso)
			- THREAD_EXIT
			- PROCESS_EXIT
		Es importante tener en cuenta las siguientes aclaraciones:
			+ Los registros utilizados en las operaciones siempre tendrán un valor previamente asignado con la instrucción SET.
			+ Al finalizar el ciclo, el PC deberá ser actualizado sumándole 1 en caso de que éste no haya sido modificado por la instrucción.

	*/
}

func CheckInterrupt() {
	/*	En este momento, se deberá chequear si el Kernel nos envió una interrupción al TID que se está ejecutando, en caso afirmativo, se actualiza el Contexto de Ejecución en la Memoria y se devuelve el TID al Kernel con motivo de la interrupción. Caso contrario, se descarta la interrupción. */

}
