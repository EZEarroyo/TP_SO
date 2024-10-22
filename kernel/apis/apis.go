package apis

import (
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
	"github.com/sisoputnfrba/tp-golang/kernel/planLargo"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------------ Recibir Funciones ---------------\\

func RecibirHiloDevuelto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Syscall
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	switch paquete.Motivo {
	case "desalojo":
		planCorto.InsertarHiloReady(globals.ColaExec)
		globals.ColaExec = nil
		planCorto.ReadyToExec()
	}
}

// ---------------------- SYSCALLS ---------------------\\

func HandleProcessCreate(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_PROCESS_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	go planLargo.CrearProceso(req.NombreArchivo, req.Tamanio, req.PrioridadHilo0)
	w.WriteHeader(http.StatusOK)
}

func HandlerProcessExit(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcb := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()

	if tcb.Tid == 0 {
		go planLargo.FinalizarProceso(tcb.Pcb.Pid)
		w.WriteHeader(http.StatusOK)
	} else {
		log.Printf("El Hilo solicitante (%d:%d) no cumple con la condicion de ser Hilo Main (0)", tcb.Pcb.Pid, tcb.Tid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("El Hilo solicitante no cumple con la condicion de ser Hilo Main (0)"))
	}
	w.WriteHeader(http.StatusOK)
}

func HandlerThreadCreate(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_CREATE

	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	globals.Mutex_ColaExec.Lock()
	pcb := globals.ColaExec.Pcb
	globals.Mutex_ColaExec.Unlock()

	planLargo.CrearHilo(pcb, req.Prioridad, req.NombreArchivo)
	w.WriteHeader(http.StatusOK)
}

// ----------
// ----------
// ----------

func HandlerThreadJoin(w http.ResponseWriter, r *http.Request) { // FALTA IMPLEMENTAR
	var req globalvar.Request_THREAD_JOIN
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	var hiloJoin *globals.Tcb
	// Buscar el hilo en el pcb
	for _, hilo := range tcbActual.Pcb.Tids {
		if tcbActual.Tid == req.Tid {
			hiloJoin = hilo
		}
	}
	if hiloJoin == nil {
		log.Printf("## THREAD_JOIN: Hilo %d no encontrado o ya finalizado, hilo %d continúa su ejecución\n", req.Tid, tcbActual.Tid)
		return
	}
	if hiloJoin.Estado == "EXIT" {
		log.Printf("## THREAD_JOIN: Hilo %d ya ha finalizado, hilo %d continúa su ejecución\n", req.Tid, tcbActual.Tid)
		return
	}
	planLargo.BloquearHilo(tcbActual, "bloq")
	hiloJoin.HilosBloqueados = append(hiloJoin.HilosBloqueados, tcbActual)

	w.WriteHeader(http.StatusOK)
}

// ----------
// ----------
// ----------

func HandlerThreadCancel(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_CANCEL
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	go planLargo.FinalizarHilo(tcbActual.Pcb.Pid, req.Tid)
	w.WriteHeader(http.StatusOK)
}
func HandlerThreadExit(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.Mutex_ColaExec.Lock()
	go planLargo.FinalizarHilo(tcbActual.Pcb.Pid, tcbActual.Tid)
	planCorto.ReadyToExec()
	w.WriteHeader(http.StatusOK)

}
