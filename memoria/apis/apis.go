package apis

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/apisSend"
	"github.com/sisoputnfrba/tp-golang/memoria/cpu"
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
	"github.com/sisoputnfrba/tp-golang/memoria/kernel"
	"github.com/sisoputnfrba/tp-golang/memoria/memSis"
	"github.com/sisoputnfrba/tp-golang/memoria/memUs"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------- Kernel --------------\\

func Handler_InicializarProceso(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_Tamanio
	if commons.DecodificarJSON(w, r, &req) != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	res := memUs.AsignarParticion(uint32(req.Tamanio), req.Pid)

	if !res {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	res = memSis.CrearEstructura(req.Pid)

	if !res {
		w.WriteHeader(http.StatusInternalServerError)
		//memUs.BorrarProceso
		// Seria revertir los cambios hechos en AsignarParticion
		return
	}

	w.WriteHeader(http.StatusOK)
}

func Handler_FinalizarProceso(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_Pid
	if commons.DecodificarJSON(w, r, &req) != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := memUs.FinalizarProceso(req.Pid)

	if !resp {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Borra Memoria en sistema (Parte HILOS)

	w.WriteHeader(http.StatusOK)
}

func Handler_DumpMemory(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_PidTid
	if commons.DecodificarJSON(w, r, &req) != nil {
		w.WriteHeader(http.StatusInternalServerError)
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

// FALTA IMPLEMENTAR

func Handler_FinalizarHilo(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Paquete_PidTid
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	resp := kernel.LiberarEstructurasHilo(req.Pid, req.Tid)

	if resp {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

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
