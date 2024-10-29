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
	/*
		CONFIG VIEJO

		Port            int    `json:"port"`
		IpMemory        string `json:"ip_memory"`
		PortMemory      int    `json:"port_memory"`
		MountDir        string `json:"mount_dir"`
		BlockSize       int    `json:"block_size"`
		BlockCount      int    `json:"block_count"`
		BlockAccesDelay int    `json:"block_access_delay"`
		LogLevel        string `json:"log_level"`
		InstructionPath string `json:"instruction_path"`
		ResponseDelay   int    `json:"response_delay"`
	*/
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

// ------------- Variables Globales --------------\\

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
