package apisSend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

// url == endpoint == ruta a llegar ---
// destino == "cpu" / "fs" / "kernel" ---
// wg se debe mandar si o si. Esperar define si se esta esperando la respuesta del servidor (true) o si no importa (false)
func EnviarPaquete[tipoPaquete any](paquete tipoPaquete, destino string, url string) bool {
	var ip string
	var port int
	if destino == "cpu" {
		ip = globals.Config.IpCpu
		port = globals.Config.PortCpu
	} else if destino == "kernel" {
		ip = globals.Config.IpKernel
		port = globals.Config.PortKernel
	} else {
		ip = globals.Config.IpFilesystem
		port = globals.Config.PortFilesystem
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
			if resp.Status == "200 OK" {
				return true
			} else {
				return false
			}
		}
		log.Println("Handshake memoria-" + destino + " fallido")
		time.Sleep(time.Duration(1000) * time.Millisecond)
	}
}
