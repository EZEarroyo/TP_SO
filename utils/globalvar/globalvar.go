package globalvar

type ContextoEjecucion struct {
	Tid       int
	Pid       int
	Registros Registros
}
type Registros struct {
	PC     uint32 `json:"pc"`
	AX     uint32 `json:"ax"`
	BX     uint32 `json:"bx"`
	CX     uint32 `json:"cx"`
	DX     uint32 `json:"dx"`
	EX     uint32 `json:"ex"`
	FX     uint32 `json:"fx"`
	GX     uint32 `json:"gx"`
	HX     uint32 `json:"hx"`
	Base   uint32 `json:"base"`
	Limite uint32 `json:"limite"`
}

// el kernel no envia el hilo completo, sino TID y PID
type Paquete_TidPid struct {
	Tid int `json:"tid"`
	Pid int `json:"pid"`
}

type Paquete_Syscall struct {
	Motivo string `json:"motivo"`
	//Tcb    *Tcb   `json:"tcb"` 			// ACTUALIZAR SYSCALLS
	Param0 string `json:"param0,omitempty"`
	Param1 string `json:"param1,omitempty"`
	Param2 string `json:"param2,omitempty"`
}

type Paquete_bool struct {
	Param bool `json:"param"`
}
type Paquete_int struct {
	Param int `json:"param"`
}

type Paquete_string struct {
	Param string `json:"param"`
}

type Instruccion struct {
	Instruccion string `json:"instruccion"`
}

type Pedir_instruccion_memoria struct {
	Pid             int    `json:"pid"`
	Tid             int    `json:"tid"`
	Program_counter uint32 `json:"program_counter"`
}

type Path_proceso struct {
	Tid  int    `json:"tid"`
	Path string `json:"path"`
}

//----------------- Structs para Syscalls ----------------\\

type Request_PROCESS_CREATE struct {
	NombreArchivo  string `json:"archivo"`
	Tamanio        int    `json:"tamanio"`
	PrioridadHilo0 int    `json:"prioridad"`
}

type Request_PROCESS_EXIT struct {
	Pid int `json:"pid"`
	Tid int `json:"tid"`
}

type Request_THREAD_CREATE struct {
	Pid           int    `json:"pid"`
	NombreArchivo string `json:"archivo"`
	Prioridad     int    `json:"prioridad"`
}

type Request_THREAD_JOIN struct {
	PidInvocador int `json:"pidInvocador"`
	TidInvocador int `json:"tidInvocador"`
	PidBuscado   int `json:"pidBuscado"`
	TidBuscado   int `json:"tidBuscado"`
}

type Request_THREAD_CANCEL struct {
	Pid int `json:"pid"`
	Tid int `json:"tid"`
}

type Request_THREAD_EXIT struct {
	Pid int `json:"pid"`
	Tid int `json:"tid"`
}

type Request_MUTEX_CREATE struct {
	Pid         int    `json:"pid"`
	NombreMutex string `json:"nombreMutex"`
}

type Request_MUTEX_LOCK struct {
	Pid         int    `json:"pid"`
	Tid         int    `json:"tid"`
	NombreMutex string `json:"nombreMutex"`
}

type Request_MUTEX_UNLOCK struct {
	Pid         int    `json:"pid"`
	Tid         int    `json:"tid"`
	NombreMutex string `json:"nombreMutex"`
}

type Request_DUMP_MEMORY struct {
	Dump bool `json:"dump"`
}

type Request_IO struct {
	Tiempo int `json:"tiempo"`
}
