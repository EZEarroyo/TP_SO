package globals

import (
	"encoding/json"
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

func RecibirContexto(w http.ResponseWriter, r *http.Request) {

	var pcb struct {
		Pid int `json:"pid"`
		Tid int `json:"tid"`
	}

	// Decodifica el PID y TID enviados por el Kernel
	err := json.NewDecoder(r.Body).Decode(&pcb)
	if err != nil {
		http.Error(w, "Error al decodificar PID/TID", http.StatusBadRequest)
		return
	}

	// Llama a la función para solicitar el contexto de ejecución a la Memoria
	contexto := SolicitarContextoMemoria(pcb.Pid, pcb.Tid)

	if contexto == nil {
		http.Error(w, "Error al obtener el contexto de memoria", http.StatusInternalServerError)
		return
	}

	CicloDeInstruccion(contexto)

	// Responder al Kernel después de ejecutar o tras una interrupción
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Proceso ejecutado correctamente"))
}

func CicloDeInstruccion(contexto int)
func SolicitarContextoMemoria(a int, b int)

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
