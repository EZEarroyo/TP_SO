package globals

import (
	"sync"

	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

type ModuleConfig struct {
	Port            int    `json:"port"`
	MemorySize      int    `json:"memory_size"`
	InstructionPath string `json:"instruction_path"`
	ResponseDelay   int    `json:"response_delay"`
	IpKernel        string `json:"ip_kernel"`
	PortKernel      int    `json:"port_kernel"`
	IpCpu           string `json:"ip_cpu"`
	PortCpu         int    `json:"port_cpu"`
	IpFilesystem    string `json:"ip_filesystem"`
	PortFilesystem  int    `json:"port_filesystem"`
	Scheme          string `json:"scheme"`           // FIJAS / DINAMICAS
	SearchAlgorithm string `json:"search_algorithm"` // FIRST / BEST / WORST
	Partitions      []int  `json:"partitions"`
	LogLevel        string `json:"log_level"`
}

var Config *ModuleConfig

// ------------- Structs--------------\\

type ContentFile struct {
	Mutex            sync.Mutex
	InstruccionesPCB map[int][]string
}

type Pagina struct {
	Numero int
	Marco  int
}

type PcbAlmacenado struct {
	Pid    int
	Base   uint32
	Limite uint32
	Hilos  []Thread
}
type Thread struct {
	Tid       int
	Registros globalvar.Registros
}

// ------------- Variables Globales --------------\\

var Pcbs []PcbAlmacenado = make([]PcbAlmacenado, 0)

// Map que asocia el tid con nombre de archivo
var InstruccionesHilo = make(map[int]string)

////////////////// Funciones solo para testear //////////////////////

var Contextos = []globalvar.ContextoEjecucion{
	{
		Tid: 1,
		Pid: 100,
		Registros: globalvar.Registros{
			PC:     0,
			AX:     1,
			BX:     2,
			CX:     3,
			DX:     4,
			EX:     5,
			FX:     6,
			GX:     7,
			HX:     8,
			Base:   1000,
			Limite: 2000,
		},
	},
}

/*

// testing
type ContextoProceso struct {
	Base   uint32                       `json:"base"`
	Limite uint32                       `json:"limite"`
	Hilos  map[int]*globalvar.Registros // La clave del submapa es el TID
}
type ContextoProceso2 struct {
	Pid       int    `json:"pid"`
	Base      uint32 `json:"base"`
	Limite    uint32 `json:"limite"`
	Registros []globalvar.Registros
}

var ColaContextosProcesos []ContextoProceso2 = []ContextoProceso2{}

var Cola2 []ContextoProceso2 = make([]ContextoProceso2, 0)

// Función para buscar el contexto de ejecución
func BuscarContexto(pid int, tid int) *globalvar.ContextoEjecucion {

	var contexto globalvar.ContextoEjecucion
	contexto.Pid = pid
	contexto.Tid = tid

	for _, contextoGuardado := range ColaContextosProcesos {
		if contextoGuardado.Pid == pid {
			contexto.Registros = contextoGuardado.Registros[tid]
		}
	}

	return &contexto
}

*/
