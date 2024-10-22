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
func EnviarPaquete[tipoPaquete any](paquete tipoPaquete, destino string, url string, wg *sync.WaitGroup, esperar bool) bool {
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
			if resp.Status == "200 OK" {
				return true
			} else {
				return false
			}
		}
		log.Println("Handshake kernel-" + destino + " fallido")
		time.Sleep(time.Duration(globals.Config.Quantum) * time.Millisecond)
	}
}

// ----------------- Mensajes a Kernel ----------------\\

// Generar una Syscall propia para ejecutar funciones simultaneamente al programa actual
func GenerarSyscall(name string, tcb *globals.Tcb, params []string) {
	paquete := globalvar.Paquete_Syscall{
		Motivo: name,
		//Tcb:    tcb,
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
func GenerarBloqHilo(tcb *globals.Tcb) {
	paquete := globals.Paquete_Tcb{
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
func GenerarDesbloqHilo(tcb *globals.Tcb) {
	paquete := globals.Paquete_Tcb{
		Tcb: tcb,
	}
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("Error al formatear el paquete: %s", err.Error())
	}
	url := fmt.Sprintf("http://%s:%d/%s", globals.Config.Ip, globals.Config.Port, "DesbloqHilo")
	http.Post(url, "application/json", bytes.NewBuffer(body))
}

// EXTRAS
func MostrarColas(w http.ResponseWriter, r *http.Request) {
	respuesta, err := json.Marshal(map[string]interface{}{
		"ready":    globals.ColaReady,
		"blocked":  globals.ColaBlock,
		"running":  globals.ColaExec,
		"finished": globals.ColaExit,
	})
	if err != nil {
		http.Error(w, "Error al codificar los datos como JSON", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)
	log.Printf("ColaNew: %d", len(globals.ColaNew))
	log.Printf("ColaReady: %d", len(globals.ColaReady))
	log.Printf("ColaBlock: %d", len(globals.ColaBlock))
	log.Printf("ColaExit: %d", len(globals.ColaExit))

}

func InformarMemoriaProceso(pid int) bool {
	var wg sync.WaitGroup
	paquete := globals.Paquete_int{
		Param: pid,
	}
	res := EnviarPaquete[globals.Paquete_int](paquete, "memoria", "FinalizarProceso", &wg, true)
	wg.Wait()
	return res
}

func InformarMemoriaHilo(pid int, tid int) bool {
	var wg sync.WaitGroup
	paquete := globalvar.Paquete_TidPid{
		Pid: pid,
		Tid: tid,
	}
	res := EnviarPaquete[globalvar.Paquete_TidPid](paquete, "memoria", "FinalizarHilo", &wg, true)
	wg.Wait()
	return res
}
