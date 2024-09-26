package apisSend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// url == ruta a llegar ----
// destino == "cpu" / "memoria"
func EnviarPaquete[tipoPaquete any](paquete tipoPaquete, url string, destino string) string {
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

			return resp.Status
		}
		log.Println("Handshake kernel-" + destino + " fallido")
		time.Sleep(time.Duration(globals.Config.Quantum) * time.Millisecond)
	}
}

// ---------------------- Mandar Paquetes --------------------\\
func MandarHiloCPU(hilo *globalvar.Tcb) {
	paquete := globalvar.Paquete_Tcb{Tcb: hilo}
	EnviarPaquete[globalvar.Paquete_Tcb](paquete, "RecibirHilo", "cpu")
}
func SendDumpMemory(tcb *globalvar.Tcb) {
	paquete := globalvar.Paquete_TidPid{
		Tid: tcb.Tid,
		Pid: tcb.Pcb.Pid,
	}
	res := EnviarPaquete[globalvar.Paquete_TidPid](paquete, "DumpMemory", "memoria")
	println(res)
	/* VER COMO HACER Q NO SE GENEREN CICLOS DE IMPORTS

	go planCorto.BloquearHilo(tcb, "DumpMemory")
	if res == "OK" {
		planCorto.BlockToReady(tcb)
	} else {
		planLargo.FinalizarHilo(tcb)
	}
	*/
	//En este apartado solamente se tendrá la instrucción DUMP_MEMORY. Esta syscall le solicita a la memoria, junto al PID y TID que lo solicitó, que haga un Dump del proceso.
	//Esta syscall bloqueará al hilo que la invocó hasta que el módulo memoria confirme la finalización de la operación, en caso de error, el proceso se enviará a EXIT. Caso contrario, el hilo se desbloquea normalmente pasando a READY.
}
