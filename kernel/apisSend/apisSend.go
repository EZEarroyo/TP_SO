package apisSend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// url == ruta a llegar ---
// destino == "cpu" / "memoria" ---
// wg se debe mandar si o si. Esperar define si se esta esperando la respuesta del servidor (true) o si no importa (false)
func EnviarPaquete[tipoPaquete any](paquete tipoPaquete, url string, destino string, wg *sync.WaitGroup, esperar bool) string {
	if esperar {
		wg.Add(1)
	}
	var ip string
	var port int
	if destino == "cpu" {
		ip = globals.Config.IpCpu
		port = globals.Config.PortCpu
	} else {
		ip = globals.Config.IpMemory
		port = globals.Config.PortMemory
	}

	for {
		if commons.Handshake(ip, port) {
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("Error al formatear el paquete: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/%s", ip, port, url)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("Error enviando paquete a ip:%s puerto:%d", ip, port)
			}
			log.Printf("Respuesta sobre el paquete enviado: %s", resp.Status)

			if esperar {
				wg.Done()
			}
			return resp.Status
		}
		log.Println("Handshake kernel-" + destino + " fallido")
		time.Sleep(time.Duration(globals.Config.Quantum) * time.Millisecond)
	}
}

// ---------------------- Mandar Paquetes --------------------\\

// Prepara paquete para mandar un Hilo a CPU para su ejecucion
func MandarHiloCPU(hilo *globalvar.Tcb) {
	paquete := globalvar.Paquete_Tcb{Tcb: hilo}
	var wg sync.WaitGroup
	EnviarPaquete[globalvar.Paquete_Tcb](paquete, "RecibirHilo", "cpu", &wg, false)
}

// Notifica a Memoria que debe hacer un DumpMemory sobre el proceso
func SendDumpMemory(hilo *globalvar.Tcb) {
	paquete := globalvar.Paquete_TidPid{
		Tid: hilo.Tid,
		Pid: hilo.Pcb.Pid,
	}
	var wg sync.WaitGroup
	res := EnviarPaquete[globalvar.Paquete_TidPid](paquete, "DumpMemory", "memoria", &wg, true)
	GenerarBloqHilo(hilo)
	wg.Wait()
	if res == "OK" {
		GenerarDesbloqHilo(hilo)
	} else {
		GenerarSyscall("THREAD_CANCEL", hilo, make([]string, 3)) // Finalizar Hilo
	}
	//En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
	//Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
}

// ----------------- Mensajes a Kernel ----------------\\

// Generar una Syscall propia para ejecutar funciones simultaneamente al programa actual
func GenerarSyscall(name string, tcb *globalvar.Tcb, params []string) {
	paquete := globalvar.Paquete_Syscall{
		Motivo: name,
		Tcb:    tcb,
		Param0: params[0],
		Param1: params[1],
		Param2: params[2],
	}
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("Error al formatear el paquete: %s", err.Error())
	}
	url := fmt.Sprintf("http://%s:%d/%s", globals.Config.Ip, globals.Config.Port, "Syscall")
	http.Post(url, "application/json", bytes.NewBuffer(body))
	/*resp, err :=
	if err != nil {
		log.Printf("Error enviando paquete a ip:%s puerto:%d", globals.Config.Ip, globals.Config.Port)
	}
	*/
}

// Bloquear un Hilo simultaneamente al programa actual
func GenerarBloqHilo(tcb *globalvar.Tcb) {
	paquete := globalvar.Paquete_Tcb{
		Tcb: tcb,
	}
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("Error al formatear el paquete: %s", err.Error())
	}
	url := fmt.Sprintf("http://%s:%d/%s", globals.Config.Ip, globals.Config.Port, "BloqHilo")
	http.Post(url, "application/json", bytes.NewBuffer(body))
}

// Desbloquear un Hilo simultaneamente al programa actual
func GenerarDesbloqHilo(tcb *globalvar.Tcb) {
	paquete := globalvar.Paquete_Tcb{
		Tcb: tcb,
	}
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("Error al formatear el paquete: %s", err.Error())
	}
	url := fmt.Sprintf("http://%s:%d/%s", globals.Config.Ip, globals.Config.Port, "DesbloqHilo")
	http.Post(url, "application/json", bytes.NewBuffer(body))
}
