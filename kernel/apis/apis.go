package apis

import (
	"log"
	"net/http"
	"sync"

	"github.com/sisoputnfrba/tp-golang/kernel/apisSend"
	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
	"github.com/sisoputnfrba/tp-golang/kernel/planLargo"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------------ Recibir Funciones ---------------\\
/*
func DesbloqHilo(w http.ResponseWriter, r *http.Request) {
	var paquete globals.Paquete_Tcb
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	go planLargo.DesbloquearHilo(paquete.Tcb)
}
func BloqHilo(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Syscall
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	go planLargo.BloquearHilo(paquete.Tcb, paquete.Motivo)
}
*/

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
/*
// Decodifica el paquete recibido para procesar la Syscall
func RecibirSyscall(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Syscall
	params := make([]string, 0)

	// Decodifica r y la guarda en mensaje
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	if paquete.Param0 != "" {
		params = append(params, paquete.Param0)
	}
	if paquete.Param1 != "" {
		params = append(params, paquete.Param1)
	}
	if paquete.Param2 != "" {
		params = append(params, paquete.Param2)
	}

	go Syscall(paquete.Motivo, paquete.Tcb, params)
}

// Clasifica la Syscall y ejecuta segun corresponda
func Syscall(motivo string, TcbSolicitante *globals.Tcb, params []string) {

	globals.LogMin("syscall", TcbSolicitante.Pcb.Pid, TcbSolicitante.Tid, motivo)
	switch motivo {
	case "PROCESS_CREATE": // params == [nombre del archivo de pseudocodigo , tamaño en memoria, prioridad hilo TID 0]
		// El Kernel creará un nuevo PCB y un TCB asociado con TID 0 y lo dejará en estado NEW.
		//nombreArchivo := params[0]
		espacio := commons.StrToInt(params[1])
		prioridad := commons.StrToInt(params[2])
		planLargo.CrearProceso(espacio, prioridad)
	case "PROCESS_EXIT": // params == ??? 			Esta instrucción sólo será llamada por el TID 0 del proceso y le deberá indicar a la memoria la finalización de dicho proceso.
		// finalizará el PCB correspondiente al TCB que ejecutó la instrucción, enviando todos sus TCBs asociados a la cola de EXIT.
		if TcbSolicitante.Tid == 0 {
			planLargo.FinalizarProceso(TcbSolicitante.Pcb)
		} else {
			log.Println("No se pudo ejecutar la instruccion 'PROCESS_EXIT' ya que el hilo no es el correspondiente para realizar dicha operacion")
		}
	case "THREAD_CREATE":
		//Genera nuevo TCB con un TID autoincremental y lo pone en el estado READY.
		//nombreArchivo := params[0]
		prioridad := commons.StrToInt(params[1])
		planLargo.CrearHilo(len(TcbSolicitante.Pcb.Tid)+1, prioridad, TcbSolicitante.Pcb)
	case "THREAD_JOIN": // esta syscall recibe como parámetro un TID, mueve el hilo que la invocó al estado BLOCK hasta que el TID pasado por parámetro finalice. En caso de que el TID pasado por parámetro no exista o ya haya finalizado, esta syscall no hace nada y el hilo que la invocó continuará su ejecución.
		tid := commons.StrToInt(params[0])
		if funcs.ExisteHilo(tid) {
			// Pasar el TID actual a de EXEC a BLOCK. Y el tid del parametro de READY a EXEC
		}
	case "THREAD_CANCEL": // Recibe un TID de parametro y lo pasa a EXIT
		tid := commons.StrToInt(params[0])
		if funcs.ExisteHilo(tid) {
			// Pasar el TID del parametro a EXIT
		}
	case "THREAD_EXIT": // Pasa el TID solicitante de EXEC a EXIT
		planLargo.FinalizarHilo(TcbSolicitante)
	case "MUTEX_CREATE": // Crea un mutex para el proceso sin asignar a ningun hilo
		funcs.CrearMutex(TcbSolicitante.Pcb)
	case "MUTEX_LOCK": // Verifica si existe el mutex, si existe y no esta tomado lo asigna al hilo. Si esta tomado se bloquea el hilo solicitante
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(TcbSolicitante.Pcb, mutex) {
			planLargo.FinalizarHilo(TcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
			break
		}
		if funcs.EstadoMutex(TcbSolicitante, mutex) == TcbSolicitante.Tid {
			// tomar el mutex para el hilo
		} else {
			// bloquear el hilo
		}
	case "MUTEX_UNLOCK":
		mutex := commons.StrToInt(params[0])
		if !funcs.ExisteMutex(TcbSolicitante.Pcb, mutex) {
			planLargo.FinalizarHilo(TcbSolicitante) // "donde no se cumpla que el recurso exista, se deberá enviar el hilo a EXIT"
		}
		if funcs.EstadoMutex(TcbSolicitante, mutex) == TcbSolicitante.Tid {
			// Si esta tomado por el hilo solicitante, desbloquear el mutex. El hilo solicitante vuelve a ejecutar
		}
		// Si no esta tomado por el hilo solicitante no hace nada por lo q el else no hace falta
	case "DUMP_MEMORY":
		funcs.DumpMemory(TcbSolicitante)
	case "IO": // Simula una IO
		milisegundos := commons.StrToInt(params[0])
		time.Sleep(time.Duration(milisegundos))
	}
}
*/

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
	var req globalvar.Request_PROCESS_EXIT
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}

	if req.Tid != 0 {
		log.Printf("El Hilo solicitante (%d:%d) no cumple con la condicion de ser Hilo Main (0)", req.Pid, req.Tid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("El Hilo solicitante no cumple con la condicion de ser Hilo Main (0)"))
		return
	}
	go planLargo.FinalizarProceso(req.Pid)
	w.WriteHeader(http.StatusOK)
}
func HandlerThreadCreate(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	pcb := funcs.BuscarProcesoPorPid(req.Pid)
	if pcb == nil {
		log.Printf("No se encontro el Proceso '%d' para crear el Hilo\n", req.Pid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("No se encontro el Proceso para crear el Hilo"))
		return
	}
	go planLargo.CrearHilo(pcb, req.Prioridad, req.NombreArchivo)
	w.WriteHeader(http.StatusOK)
}
func HandlerThreadCancel(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_CANCEL
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	go planLargo.FinalizarHilo(req.Pid, req.Tid)
	w.WriteHeader(http.StatusOK)
}
func HandlerThreadExit(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_THREAD_EXIT
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	globals.Mutex_ColaExec.Lock()
	if req.Pid == globals.ColaExec.Pcb.Pid && req.Tid == globals.ColaExec.Tid {
		globals.Mutex_ColaExec.Unlock()
		go planLargo.FinalizarHilo(req.Pid, req.Tid)
		w.WriteHeader(http.StatusOK)
	} else {
		log.Printf("El Hilo recibido (%d:%d) no coincide con el Hilo ejecutando (%d:%d)", req.Pid, req.Tid, globals.ColaExec.Pcb.Pid, globals.ColaExec.Tid)
		globals.Mutex_ColaExec.Unlock()
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("El Hilo recibido no coincide con el Hilo ejecutando"))
	}
}
func HandlerDumpMemory(w http.ResponseWriter, r *http.Request) {
	globals.Mutex_ColaExec.Lock()
	hilo := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()
	paquete := globalvar.Paquete_TidPid{
		Pid: hilo.Pcb.Pid,
		Tid: hilo.Tid,
	}

	var wg sync.WaitGroup
	res := apisSend.EnviarPaquete[globalvar.Paquete_TidPid](paquete, "memoria", "DumpMemory", &wg, true)
	planCorto.MoverHilo(hilo, "BLOCK")
	wg.Wait()
	if res {
		planCorto.MoverHilo(hilo, "READY")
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
	var req globalvar.Request_IO
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	globals.Mutex_ColaExec.Lock()
	hilo := globals.ColaExec
	globals.Mutex_ColaExec.Unlock()

	go planCorto.InsertarIO(hilo, req.Tiempo)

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

func HandlerThreadJoin(w http.ResponseWriter, r *http.Request) { // FALTA IMPLEMENTAR

	w.WriteHeader(http.StatusOK)
}
func HandlerMutexCreate(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_MUTEX_CREATE
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	pcb := funcs.BuscarProcesoPorPid(req.Pid)
	if pcb == nil {
		log.Printf("No se encontro el Proceso '%d' para crear el Mutex\n", req.Pid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("No se encontro el Proceso para crear el Mutex"))
		return
	}
	go planLargo.CrearMutex(pcb, req.NombreMutex)
	w.WriteHeader(http.StatusOK)
}
func HandlerMutexLock(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_MUTEX_LOCK
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	pcb := funcs.BuscarProcesoPorPid(req.Pid)
	if pcb == nil {
		log.Printf("No se encontro el Proceso '%d' para bloquear el Mutex\n", req.Pid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("No se encontro el Proceso para bloquear el Mutex"))
		return
	}
	planLargo.MutexLock(pcb, req.NombreMutex, req.Tid)
	w.WriteHeader(http.StatusOK)
}
func HandlerMutexUnlock(w http.ResponseWriter, r *http.Request) {
	var req globalvar.Request_MUTEX_LOCK
	if commons.DecodificarJSON(w, r, &req) != nil { // Decodifica r y la guarda en req. Si hay un error entra al if
		return
	}
	pcb := funcs.BuscarProcesoPorPid(req.Pid)
	if pcb == nil {
		log.Printf("No se encontro el Proceso '%d' para bloquear el Mutex\n", req.Pid)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("No se encontro el Proceso para bloquear el Mutex"))
		return
	}
	planLargo.MutexUnlock(pcb, req.NombreMutex, req.Tid)
	w.WriteHeader(http.StatusOK)
}

/*
- THREAD_JOIN, esta syscall recibe como parámetro un TID, mueve el hilo que la invocó al estado BLOCK hasta que el TID pasado por parámetro finalice. En caso de que el TID pasado por parámetro no exista o ya haya finalizado, esta syscall no hace nada y el hilo que la invocó continuará su ejecución.
- MUTEX_CREATE, crea un nuevo mutex para el proceso sin asignar a ningún hilo.
- MUTEX_LOCK, se deberá verificar primero que exista el mutex solicitado y en caso de que exista y el mismo no se encuentre tomado se deberá asignar dicho mutex al hilo correspondiente. En caso de que el mutex se encuentre tomado, el hilo que realizó MUTEX_LOCK se bloqueará en la cola de bloqueados correspondiente a dicho mutex.
- MUTEX_UNLOCK, se deberá verificar primero que exista el mutex solicitado y esté tomado por el hilo que realizó la syscall. En caso de que corresponda, se deberá desbloquear al primer hilo de la cola de bloqueados de ese mutex y le asignará el mutex al hilo recién desbloqueado. Una vez hecho esto, se devuelve la ejecución al hilo que realizó la syscall MUTEX_UNLOCK. En caso de que el hilo que realiza la syscall no tenga asignado el mutex, no realizará ningún desbloqueo.
*/
