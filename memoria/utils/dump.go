package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

type DumpRequest struct {
	PID int `json:"pid"`
	TID int `json:"tid"`
}

type FSRequest struct {
	PID     int    `json:"pid"`
	TID     int    `json:"tid"`
	Size    int    `json:"size"`
	Content []byte `json:"content"`
}

func HandleDumpMemory(w http.ResponseWriter, r *http.Request) {
	var request DumpRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decodificando solicitud de dump: %v", err)
		http.Error(w, "Error decodificando solicitud", http.StatusBadRequest)
		return
	}

	log.Printf("## Memory Dump solicitado - (PID:TID) - (%d:%d)", request.PID, request.TID)

	content, size, err := obtenerContenidoMemoria(request.PID)
	if err != nil {
		log.Printf("Error obteniendo contenido de memoria: %v", err)
		http.Error(w, "Error interno obteniendo memoria", http.StatusInternalServerError)
		return
	}

	// Preparar solicitud para FileSystem
	fsRequest := FSRequest{
		PID:     request.PID,
		TID:     request.TID,
		Size:    size,
		Content: content,
	}

	// Enviar solicitud al FileSystem
	err = enviarDumpAFileSystem(fsRequest)
	if err != nil {
		log.Printf("Error enviando dump a FileSystem: %v", err)
		http.Error(w, "Error enviando dump", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func obtenerContenidoMemoria(pid int) ([]byte, int, error) {
	// TODO: Implementar lógica para obtener contenido de memoria. Por ahora, devolvemos un contenido fijo.
	contenido := []byte("contenido de la memoria")
	tamaño := len(contenido)

	return contenido, tamaño, nil
}

func enviarDumpAFileSystem(request FSRequest) error {
	// Preparar el cuerpo de la solicitud
	body, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("error serializando solicitud: %v", err)
	}

	// Envio de solicitud a FileSystem
	url := fmt.Sprintf("http://%s:%d/dump", globals.Config.IpFilesystem, globals.Config.PortFilesystem)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando solicitud a FileSystem: %v", err)
	}
	defer resp.Body.Close()

	// Validar respuesta
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FileSystem respondió con estado: %d", resp.StatusCode)
	}

	return nil
}
