package apis

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/apisSend"
	"github.com/sisoputnfrba/tp-golang/memoria/cpu"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/memoria/memSis"
	"github.com/sisoputnfrba/tp-golang/memoria/memUs"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------- Kernel --------------\\

func Handler_InicializarProceso(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_Tamanio
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	i := memUs.AsignarParticion(uint32(req.Tamanio), req.Pid)

	if i == -1 {
		commons.ResponderError(w, "Error: No se ha podido asignar una particion al proceso")
		return
	}

	memSis.CrearEstructuraProceso(globals.MemUs.TablaParticiones[i])

	w.WriteHeader(http.StatusOK)
}

func Handler_FinalizarProceso(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_Pid
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	limite, resp := memUs.DesocuparParticion(req.Pid)
	if !resp {
		commons.ResponderError(w, "Error: No se a encontrado la Particion del Proceso")
		return
	}

	resp = memSis.EliminarEstructuraProceso(req.Pid)
	if !resp {
		commons.ResponderError(w, "Error: No se a encontrado la estructura del Proceso en Memoria de Sistema")
		memUs.AsignarParticion(limite, req.Pid)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func Handler_InicializarHilo(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_CrearHilo
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}
	res := memSis.CrearEstructuraHilo(req.Pid, req.Tid, req.Prioridad, req.Filename)

	if res != "" {
		commons.ResponderError(w, res)
		return
	}
	log.Println("Se creo la estructura del hilo %d, pid %d", req.Tid, req.Pid)
	w.WriteHeader(http.StatusOK)
}

func Handler_FinalizarHilo(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_PidTid
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	res := memSis.EliminarEstructuraHilo(req.Pid, req.Tid)
	if res != "" {
		commons.ResponderError(w, res)
		return
	}

	w.WriteHeader(http.StatusOK)
}
func Handler_DumpMemory(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_PidTid
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	// LogMin
	log.Printf("## Memory Dump solicitado - (PID:TID) - (%d:%d)", req.Pid, req.Tid)

	res := apisSend.EnviarDumpAFileSystem(req.Pid, req.Tid)

	if res != "" {
		commons.ResponderError(w, res)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// ------------- CPU --------------\\

func Handler_SolicitudContexto(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_PidTid
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	contexto, err := cpu.DevolverContexto(req.Pid, req.Tid)
	if err != "" {
		commons.ResponderError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
	commons.ResponderPost[globalvar.ContextoEjecucion](w, contexto)
}

func Handler_SolicitudInstruccion(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Pedir_instruccion_memoria
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	instruccion, err2 := cpu.BuscarInstruccion(req.Pid, req.Tid, req.Program_counter)

	if len(instruccion) == 0 {
		commons.ResponderError(w, err2)
		return
	}
	paquete := globalvar.Paquete_Instruccion{
		Instruccion: instruccion,
	}
	w.WriteHeader(http.StatusOK)
	commons.ResponderPost[globalvar.Paquete_Instruccion](w, paquete)
}

func Handler_LeerMemoria(w http.ResponseWriter, r *http.Request) {
	var req globalvar.LeerMemoriaRequest
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	valor, err := cpu.LeerRAM_Instruccion(req.Pid, req.Direccion)
	if err != "" {
		commons.ResponderError(w, err)
		return
	}
	paquete := globalvar.LeerMemoriaResponse{Valor: valor}

	w.WriteHeader(http.StatusOK)
	commons.ResponderPost[globalvar.LeerMemoriaResponse](w, paquete)
}

func Handler_EscribirMemoria(w http.ResponseWriter, r *http.Request) {
	var req globalvar.EscribirMemoriaRequest
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	res := cpu.EscribirEnRAM_Instruccion(req.Pid, req.Direccion, req.Valor)

	if res != "" {
		commons.ResponderError(w, res)
		return
	}
	w.WriteHeader(http.StatusOK)
}
