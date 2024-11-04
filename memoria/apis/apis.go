package apis

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/apisSend"
	"github.com/sisoputnfrba/tp-golang/memoria/cpu"
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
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

// FALTA IMPLEMENTAR O DAR OK

// ------------- CPU --------------\\

func SolicitudContexto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_PidTid
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}

	go cpu.EnviarContexto(paquete.Pid, paquete.Tid)

	w.WriteHeader(http.StatusOK)
}

/*
	Perdon pero no entiendo para q esta esta funcion, by Santi

func Crear_proceso(w http.ResponseWriter, r *http.Request) {

	var proceso globalvar.Path_proceso

	err := commons.DecodificarJSON(w, r, proceso)
	if err != nil {
		return
	}

	// Asignar el path de instrucciones al hilo
	globals.InstruccionesHilo[proceso.Tid] = proceso.Path

	// Simular un retraso en la respuesta
	time.Sleep(time.Duration(globals.Config.ResponseDelay) * time.Millisecond)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}
*/
func Buscar_instruccion(w http.ResponseWriter, r *http.Request) {
	var instruccion globalvar.Pedir_instruccion_memoria

	err := commons.DecodificarJSON(w, r, &instruccion)
	if err != nil {
		return
	}

	instruccionPath, err := funcs.Buscar_en_path(instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al buscar instruccion"))
		return
	}

	resp := globalvar.Instruccion{
		Instruccion: instruccionPath,
	}

	respuesta, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
	}

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}
