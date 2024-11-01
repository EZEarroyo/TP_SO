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

// NO VA
type PcbAlmacenado struct {
	Pid    int
	Base   uint32
	Limite uint32
	Hilos  []Thread
}

// NO VA
type Thread struct {
	Tid       int
	Registros globalvar.Registros
}

// ------------- MEMORIA SISTEMA --------------\\

type ContextoProceso struct {
	Base   uint32                       `json:"base"`
	Limite uint32                       `json:"limite"`
	Hilos  map[int]*globalvar.Registros // La clave del submapa es el TID
}

// ------------- MEMORIA USUARIO --------------\\

type Type_TablaParticiones struct {
	Pid     int
	Base    uint32 `json:"base"`
	Limite  uint32 `json:"limite"`
	Ocupado bool
}
type Type_MemoriaUsuario struct {
	RAM              []byte
	TablaParticiones []Type_TablaParticiones
}

type Type_EspacioLibre struct {
	Base    uint32 `json:"base"`
	Limite  uint32 `json:"limite"`
	Espacio uint32
	Indice  int
}

// ------------- Variables Globales --------------\\

var Pcbs []PcbAlmacenado = make([]PcbAlmacenado, 0)

var MemoriaDeSistema = make(map[int]*ContextoProceso)

var MemUs Type_MemoriaUsuario

// Map que asocia el tid con nombre de archivo
var InstruccionesHilo = make(map[int]string)
