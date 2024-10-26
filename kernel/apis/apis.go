package apis

import (
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
	"github.com/sisoputnfrba/tp-golang/kernel/planLargo"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------------ Recibir Funciones ---------------\\

func RecibirHiloDevuelto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Motivo
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	globals.Ejecutando = false

	globals.Mutex_ColaExec.Lock()
	hilo := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()

	switch paquete.Motivo {
	case "FinHilo":
		planCorto.MoverHilo(hilo, "EXIT")
	case "IO":
		planCorto.MoverHilo(hilo, "BLOCK")
	case "Mutex":
		planCorto.MoverHilo(hilo, "BLOCK")
	case "Join":
		planCorto.MoverHilo(hilo, "BLOCK")
	case "Quantum":
		globals.LogMin("quantum", hilo.Pcb.Pid, hilo.Tid, "")
		planCorto.MoverHilo(hilo, "READY")
	case "Prioridad":
		planCorto.MoverHilo(hilo, "READY")
	}

	planCorto.ReadyToExec()
}

// ---------------------- SYSCALLS ---------------------\\

func HandleProcessCreate(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	if tcbActual == nil {
		globals.LogMin("syscall", 0, 0, "PROCESS_CREATE")
	} else {
		globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "PROCESS_CREATE")
	}

	var req globalvar.Request_PROCESS_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	go planLargo.CrearProceso(req.NombreArchivo, req.Tamanio, req.PrioridadHilo0)
	w.WriteHeader(http.StatusOK)
}

func HandlerProcessExit(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "PROCESS_EXIT")

	if tcbActual.Tid == 0 {
		go planLargo.FinalizarProceso(tcbActual.Pcb.Pid)
		w.WriteHeader(http.StatusOK)
	} else {
		log.Printf("El Hilo solicitante (%d:%d) no cumple con la condicion de ser Hilo Main (0)", tcbActual.Pcb.Pid, tcbActual.Tid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("El Hilo solicitante no cumple con la condicion de ser Hilo Main (0)"))
	}
	w.WriteHeader(http.StatusOK)
}

func HandlerThreadCreate(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "THREAD_CREATE")

	var req globalvar.Request_THREAD_CREATE

	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}

	go planLargo.CrearHilo(tcbActual.Pcb, req.Prioridad, req.NombreArchivo)

	w.WriteHeader(http.StatusOK)
}

func HandlerThreadJoin(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_JOIN
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "THREAD_JOIN")

	var hiloJoin *globals.Tcb
	for _, hilo := range tcbActual.Pcb.Tids {
		if hilo.Tid == req.Tid {
			hiloJoin = hilo
			break
		}
	}
	if hiloJoin == nil {
		log.Printf("## THREAD_JOIN: Hilo %d no encontrado, hilo %d continúa su ejecución\n", req.Tid, tcbActual.Tid)
		return
	}
	if hiloJoin.Estado == "EXIT" {
		log.Printf("## THREAD_JOIN: Hilo %d ya ha finalizado, hilo %d continúa su ejecución\n", req.Tid, tcbActual.Tid)
		return
	}
	planCorto.BloquearHilo(tcbActual, "THREAD_JOIN")
	hiloJoin.HilosBloqueados = append(hiloJoin.HilosBloqueados, tcbActual)

	w.WriteHeader(http.StatusOK)
}

func HandlerThreadCancel(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "THREAD_CANCEL")

	var req globalvar.Request_THREAD_CANCEL
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}
	go planLargo.FinalizarHilo(tcbActual.Pcb.Pid, req.Tid)

	w.WriteHeader(http.StatusOK)
}
func HandlerThreadExit(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "THREAD_EXIT")

	go planLargo.FinalizarHilo(tcbActual.Pcb.Pid, tcbActual.Tid)
	planCorto.ReadyToExec()

	w.WriteHeader(http.StatusOK)
}
func HandlerDumpMemory(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "DUMP_MEMORY")

	paquete := globalvar.Paquete_TidPid{
		Pid: tcbActual.Pcb.Pid,
		Tid: tcbActual.Tid,
	}

	var wg sync.WaitGroup
	res := apisSend.EnviarPaquete[globalvar.Paquete_TidPid](paquete, "memoria", "DumpMemory", &wg, true)
	planCorto.MoverHilo(tcbActual, "BLOCK")
	wg.Wait()
	if res {
		planCorto.MoverHilo(tcbActual, "READY")
	} else {
		planLargo.FinalizarProceso(paquete.Pid)
	}
	/*
		En este apartado solamente se tendrá la instrucción DUMP_MEMORY.
		Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
		Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación,
			- En caso de error, el proceso se enviará a EXIT.
			- Caso contrario, el hilo se desbloquea normalmente pasando a READY.
	*/

	w.WriteHeader(http.StatusOK)
}
func HandlerIO(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "IO")

	var req globalvar.Request_IO
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}

	go planCorto.InsertarIO(tcbActual, req.Tiempo)

	planCorto.ReadyToExec()

	w.WriteHeader(http.StatusOK)
}

// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// -------------------------------------------\\
// ---------------------- FALTA IMPLEMENTAR ---------------------\\

func HandlerMutexCreate(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "MUTEX_CREATE")

	var req globalvar.Request_MUTEX_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	go planLargo.CrearMutex(tcbActual.Pcb, req.Recurso)
	w.WriteHeader(http.StatusOK)
}
func HandlerMutexLock(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "MUTEX_LOCK")

	var req globalvar.Request_MUTEX_LOCK
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	planLargo.MutexLock(tcbActual.Pcb, req.Recurso, tcbActual.Tid)
	w.WriteHeader(http.StatusOK)
}
func HandlerMutexUnlock(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	tcbActual := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	globals.LogMin("syscall", tcbActual.Pcb.Pid, tcbActual.Tid, "MUTEX_UNLOCK")

	var req globalvar.Request_MUTEX_LOCK
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	planLargo.MutexUnlock(tcbActual.Pcb, req.Recurso, tcbActual.Tid)
	w.WriteHeader(http.StatusOK)
}

/*
- THREAD_JOIN, esta syscall recibe como parámetro un TID, mueve el hilo que la invocó al estado BLOCK hasta que el TID pasado por parámetro finalice. En caso de que el TID pasado por parámetro no exista o ya haya finalizado, esta syscall no hace nada y el hilo que la invocó continuará su ejecución.
- MUTEX_CREATE, crea un nuevo mutex para el proceso sin asignar a ningún hilo.
- MUTEX_LOCK, se deberá verificar primero que exista el mutex solicitado y en caso de que exista y el mismo no se encuentre tomado se deberá asignar dicho mutex al hilo correspondiente. En caso de que el mutex se encuentre tomado, el hilo que realizó MUTEX_LOCK se bloqueará en la cola de bloqueados correspondiente a dicho mutex.
- MUTEX_UNLOCK, se deberá verificar primero que exista el mutex solicitado y esté tomado por el hilo que realizó la syscall. En caso de que corresponda, se deberá desbloquear al primer hilo de la cola de bloqueados de ese mutex y le asignará el mutex al hilo recién desbloqueado. Una vez hecho esto, se devuelve la ejecución al hilo que realizó la syscall MUTEX_UNLOCK. En caso de que el hilo que realiza la syscall no tenga asignado el mutex, no realizará ningún desbloqueo.
*/
