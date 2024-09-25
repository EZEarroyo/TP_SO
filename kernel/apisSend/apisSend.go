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

func MandarHiloCPU(hilo *globalvar.Tcb) {
	for {
		if commons.Handshake(globals.Config.IpCpu, globals.Config.PortCpu) {
			paquete := globalvar.PaqueteTcb{Tcb: hilo}
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("error codificando mensaje: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/RecibirHilo", globals.Config.IpCpu, globals.Config.PortCpu)
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				log.Printf("Error enviando Hilo a ip:%s puerto:%d", globals.Config.IpCpu, globals.Config.PortCpu)
			}

			log.Printf("Respuesta del servidor sobre el hilo enviado: %s", resp.Status)

			break //funcionó el handshake
		}
		log.Println("Handshake kernel-cpu fallido")
		time.Sleep(time.Duration(globals.Config.Quantum) * time.Millisecond)
	}
}
