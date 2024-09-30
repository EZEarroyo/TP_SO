package globals

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

type ModuleConfig struct {
	IpMemory   string `json:"ip_memory"`
	PortMemory int    `json:"port_memory"`
	IpKernel   string `json:"ip_kernel"`
	PortKernel int    `json:"port_kernel"`
	Port       int    `json:"port"`
	LogLevel   string `json:"log_level"`
}

var Config *ModuleConfig
var Registros *globalvar.Registros

func RecibirHilo(w http.ResponseWriter, r *http.Request) {

	var unHilo globalvar.Tcb

	// Decodifica el hilo enviado por el Kernel
	err := json.NewDecoder(r.Body).Decode(&unHilo)
	if err != nil {
		http.Error(w, "Error al decodificar PID/TID", http.StatusBadRequest)
		return
	}

	// Mostrar los valores recibidos
	fmt.Printf("Recibido TID: %d, PID: %d\n", unHilo.Tid, unHilo.Pcb.Pid)

	//confirmar la recepción
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("TID y PID recibidos correctamente"))

	// Llama a la función para solicitar el contexto de ejecución a la Memoria
	var contexto *globalvar.ContextoEjecucion
	contexto = SolicitarContextoMemoria(unHilo.Pcb.Pid, unHilo.Tid)

	if contexto == nil {
		http.Error(w, "Error al obtener el contexto de memoria", http.StatusInternalServerError)
		return
	}

	CicloDeInstruccion(contexto)

}

func SolicitarContextoMemoria(pid int, tid int) *globalvar.ContextoEjecucion {
	//buscar la próxima instrucción a ejecutar. En este trabajo práctico cada instrucción deberá ser pedida al módulo Memoria utilizando el Program Counter (también llamado Instruction Pointer) que representa el número de instrucción a buscar relativo al hilo en ejecución.

	// Crear la solicitud para la Memoria
	url := fmt.Sprintf("http://memoria:8001/obtenerContexto?tid=%d&pid=%d", tid, pid)
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error enviando mensaje de solicitud de contexto")
		return nil
	}
	defer resp.Body.Close()

	log.Printf("## TID: %d - Solicito Contexto Ejecución", tid)

	//

	var contexto globalvar.ContextoEjecucion
	err = json.NewDecoder(resp.Body).Decode(&contexto)
	if err != nil {

		log.Printf("Error decodificando mensaje de solicitud de contexto")
		return nil
	}

	return &contexto
}

func PedirInstruccionMemoria(pidProceso int, pcProceso uint32) (string, error) {

	pedido := globalvar.Pedir_instruccion_memoria{
		Pid:             pidProceso,
		Program_counter: pcProceso,
	}

	body, err := json.Marshal(pedido)

	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
		return "", err
	}

	url := fmt.Sprintf("http://%s:%d/pedido_instruccion", Config.IpMemory, Config.PortMemory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))

	if err != nil {
		log.Printf("Error enviando mensaje a ip:%s puerto:%d", Config.IpMemory, Config.PortMemory)
		return "", err
	}
	defer resp.Body.Close()

	var instruccionEjecutar globalvar.Instruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccionEjecutar)
	if err != nil {
		log.Printf("Error decodificando respuesta: %s", err.Error())
		return "", err
	}

	return instruccionEjecutar.Instruccion, nil
}

func CicloDeInstruccion(contexto *globalvar.ContextoEjecucion) {

	for {
		// Fetch desde la memoria
		instruccion, err := Fetch(contexto)
		if err != nil {
			log.Println("Error en Fetch:", err)
			break
		}

		// Decode
		log.Printf("Instrucción obtenida: %s", instruccion)

		// Execute
		/*err = EjecutarProceso(contexto, instruccion)
		  //if err != nil {
		      log.Println("Error en la ejecución:", err)
		      break
		  }

		  // Check Interrupt
		  if CheckInterrupt(contexto) {
		      log.Println("Interrupción detectada")
		      break
		  }*/
	}
}

func Fetch(unProceso *globalvar.ContextoEjecucion) (string, error) {

	pid_proceso := unProceso.Tcb.Pcb.Pid
	pc_proceso := unProceso.Registros.PC

	fetch, err := PedirInstruccionMemoria(pid_proceso, pc_proceso)
	if err != nil {
		log.Println("Error al pedir instruccion a memoria")
		return "", err
	}

	// Incrementar el Program Counter después de obtener la instrucción
	unProceso.Registros.PC += 1

	return fetch, nil

}

// EXECUTE
func EjecutarProceso(unProceso *globalvar.ContextoEjecucion) (*globalvar.ContextoEjecucion, error) {

	for {
		instruccion, err := Fetch(unProceso)

		if err != nil {
			log.Println("Error al obtener instruccion")
			return nil, err
		}

		//palabras es un slice con cada palabra de "instruccion" en una celda distinta
		//separadas por el espacio " "
		palabras := strings.Split(instruccion, " ")

		switch palabras[0] {

		case "SET":

		}
	}
	return unProceso, nil
}

func LoadConfig(path string) error {

	// Abre el configFile (path),
	// Si lo abre, configFile contendrá un puntero al archivo abierto y err = nil.
	configFile, err := os.Open(path)

	if err != nil {
		return err
	}

	// Garantizamos que se cierre el configFile, aunque ocurra un error después.
	defer configFile.Close()

	decoder := json.NewDecoder(configFile)
	Config = &ModuleConfig{}

	// Usa el decoder para leer el configFile
	err = decoder.Decode(Config)

	if err != nil {
		return err
	}

	return nil
}
