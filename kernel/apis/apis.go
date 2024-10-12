package apis

import (
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/funcs"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/kernel/planCorto"
	"github.com/sisoputnfrba/tp-golang/kernel/planLargo"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// ------------------ Recibir Funciones ---------------\\

func DesbloqHilo(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Tcb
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

func RecibirHiloDevuelto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_Syscall
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}
	w.WriteHeader(http.StatusOK)

	switch paquete.Motivo {
	case "desalojo":
		planCorto.InsertarHiloReady(globalvar.ColaExec)
		globalvar.ColaExec = nil
		planCorto.ReadyToExec()
	}
}

// ---------------------- SYSCALLS ---------------------\\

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
func Syscall(motivo string, TcbSolicitante *globalvar.Tcb, params []string) {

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
