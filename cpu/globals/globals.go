package globals

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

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

	// Crear la solicitud para la Memoria
	url := fmt.Sprintf("http://memoria:8001/obtenerContexto?tid=%d&pid=%d", tid, pid)
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("error enviando mensaje de solicitud de contexto")
		return nil
	}
	defer resp.Body.Close()

	var contexto globalvar.ContextoEjecucion
	err = json.NewDecoder(resp.Body).Decode(&contexto)
	if err != nil {

		return nil
	}

	return &contexto
}

func CicloDeInstruccion(contexto *globalvar.ContextoEjecucion)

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
