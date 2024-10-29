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

// TESTING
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
