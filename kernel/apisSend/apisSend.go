package apisSend

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

//---------------------- MEMORIA ----------------------\\

func FinalizarProcesoMem(pid int) bool {
	paquete := globalvar.Paquete_Pid{
		Pid: pid,
	}
	res := commons.EnviarPaqueteYEsperarOK[globalvar.Paquete_Pid](paquete, "MEMORIA", "FinalizarProceso")
	return res
}

func FinalizarHiloMem(pid int, tid int) bool {
	paquete := globalvar.Paquete_PidTid{
		Pid: pid,
		Tid: tid,
	}
	res := commons.EnviarPaqueteYEsperarOK[globalvar.Paquete_PidTid](paquete, "MEMORIA", "FinalizarHilo")
	return res
}

func InicializarProcesoMem(tamanio int, pid int) bool {
	paquete := globalvar.Paquete_Tamanio{
		Tamanio: tamanio,
		Pid:     pid,
	}
	res := commons.EnviarPaqueteYEsperarOK[globalvar.Paquete_Tamanio](paquete, "MEMORIA", "InicializarProceso")
	return res
}
func InicializarHiloMem(hilo globals.Tcb) bool {
	paquete := globalvar.Paquete_CrearHilo{
		Pid:       hilo.Pcb.Pid,
		Tid:       hilo.Tid,
		Prioridad: hilo.Prioridad,
		Filename:  hilo.Filename,
	}
	res := commons.EnviarPaqueteYEsperarOK[globalvar.Paquete_CrearHilo](paquete, "MEMORIA", "InicializarHilo")
	return res
}

//---------------------- CPU --------------------------\\

func MandarHiloCPU(pid int, tid int) {
	paquete := globalvar.Paquete_PidTid{
		Tid: tid,
		Pid: pid,
	}
	globals.Ejecutando = true
	log.Printf("## (%d:%d) Siendo enviado a CPU", pid, tid)
	commons.EnviarPaquete[globalvar.Paquete_PidTid](paquete, "CPU", "RecibirHilo")
}

func DesalojarHilo(motivo string) {
	paquete := globalvar.Paquete_Motivo{
		Motivo: motivo,
	}
	globals.Ejecutando = false
	log.Printf("## (%d:%d) - Desalojado por %s", globals.ColaExec.Pcb.Pid, globals.ColaExec.Tid, motivo)
	commons.EnviarPaquete[globalvar.Paquete_Motivo](paquete, "CPU", "Interrupcion")
}

// TESTING
type MostrarColas_ struct {
	New      int `json:"new"`
	Ready    int `json:"ready"`
	Blocked  int `json:"blocked"`
	Finished int `json:"finished"`
}

func MostrarColas(w http.ResponseWriter, r *http.Request) {
	colas := MostrarColas_{
		New:      len(globals.ColaNew),
		Ready:    len(globals.ColaReady),
		Blocked:  len(globals.ColaBlock),
		Finished: len(globals.ColaExit),
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta, err := json.Marshal(colas)
	if err != nil {
		http.Error(w, "Error al codificar los datos como JSON", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(respuesta); err != nil {
		log.Printf("Error al escribir la respuesta: %v", err)
		return
	}

	log.Printf("ColaNew: %d", len(globals.ColaNew))
	log.Printf("ColaReady: %d", len(globals.ColaReady))
	log.Printf("ColaBlock: %d", len(globals.ColaBlock))
	log.Printf("ColaExit: %d", len(globals.ColaExit))
	log.Printf("ColaExec: %v", globals.ColaExec)
}

func MostrarColasLocal() {

	new := make([]globals.NewProc, 0)
	for _, hilo := range globals.ColaNew {
		new = append(new, *hilo)
	}
	ready := make([]globals.Tcb, 0)
	for _, hilo := range globals.ColaReady {
		ready = append(ready, *hilo)
	}
	block := make([]globals.Tcb, 0)
	for _, hilo := range globals.ColaBlock {
		block = append(block, *hilo)
	}
	exit := make([]globals.Tcb, 0)
	for _, hilo := range globals.ColaExit {
		exit = append(exit, *hilo)
	}
	multi := globals.ColaMultiPrio
	log.Println("############")
	log.Printf("ColaNew[%d]: %v", len(globals.ColaNew), new)
	log.Printf("ColaReady[%d]: %v", len(globals.ColaReady), ready)
	log.Printf("MultiPrio[%d]: %v", len(multi), multi)
	for i, cola := range multi {
		log.Printf("## Prioridad [%d]: (", i)
		for _, hilo := range cola {
			fmt.Printf("%v", *hilo)
		}
		fmt.Printf(")")
	}
	log.Printf("ColaBlock[%d]: %v", len(globals.ColaBlock), block)
	log.Printf("ColaExit[%d]: %v", len(globals.ColaExit), exit)
	log.Printf("ColaExec: %v", globals.ColaExec)
	log.Println("############")
}

/*
type Respuesta struct {
	IP        string
	Port      int
	Lista     []int
	Encolados []string
}

func Respondiendo(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_PROCESS_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	fmt.Println(req)
	fmt.Println("Llego aca")

	respuesta := Respuesta{
		IP:        "127.0.0.1",
		Port:      64,
		Lista:     []int{1, 3, 5, 7, 9},
		Encolados: []string{"Hilo 1", "Hilo 2", "Hilo 3"},
	}
	commons.ResponderPost(w, respuesta)
	w.WriteHeader(http.StatusOK)
}

func TestingRespuestas() {
	paquete := globalvar.Request_PROCESS_CREATE{
		NombreArchivo:  "Archivo",
		Tamanio:        256,
		PrioridadHilo0: 5,
	}

	respuesta, err := commons.EnviarPaqueteYEsperar[globalvar.Request_PROCESS_CREATE, Respuesta](paquete, "KERNEL", "Respondiendo")
	if err != nil {
		log.Println("ERROR")
	}

	log.Println("Respuesta: ")
	log.Println(respuesta)

}
*/
