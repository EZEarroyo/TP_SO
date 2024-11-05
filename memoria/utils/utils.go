package utils

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// Map que asocia el tid con nombre de archivo
var InstruccionesHilo = make(map[int]string)

func Buscar_instruccion(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var instruccion globalvar.Pedir_instruccion_memoria

	err := decoder.Decode(&instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar instruccion"))
		return
	}

	instruccionPath, err := Buscar_en_path(instruccion)

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al buscar instruccion"))
		return
	}

	resp := globalvar.Instruccion{
		Instruccion: instruccionPath,
	}

	respuesta, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
	}

	w.WriteHeader(http.StatusOK)
	w.Write(respuesta)

}

func Crear_proceso(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	var proceso globalvar.Path_proceso
	err := decoder.Decode(&proceso)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar pcb"))
		return
	}

	// Asignar el path de instrucciones al hilo
	InstruccionesHilo[proceso.Tid] = proceso.Path

	// Simular un retraso en la respuesta
	time.Sleep(time.Duration(globals.Config.ResponseDelay) * time.Millisecond)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))

}

func Buscar_en_path(instruccion globalvar.Pedir_instruccion_memoria) (string, error) {

	basePath := globals.Config.InstructionPath

	instructions_path := basePath + "/" + InstruccionesHilo[instruccion.Tid]

	objetivo, err := LeerLineaDeArchivo(instructions_path, instruccion.Program_counter)

	if err != nil {
		log.Println("Error al obtener instruccion")
		return "", err
	}

	return objetivo, nil

}

func LeerLineaDeArchivo(filePath string, lineNumber uint32) (string, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	var lineCount uint32
	lineCount = 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				return line, nil
			} else {
				return "", err
			}
		}
		lineCount++
		if lineCount == lineNumber {
			return line, nil
		}
	}

}

func DevolverInstruccionACPU(w http.ResponseWriter, r *http.Request) {
	var requestData struct {
		Tid int `json:"tid"`
		PC  int `json:"pc"`
	}

	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		http.Error(w, "Solicitud invalida", http.StatusBadRequest)
		return
	}

	// SOLO PARA TESTEAR, despues usamos BUSCAR_EN_PATH
	instruccion := "MOV AX, 1" // BuscarInstruccion(requestData.Tid, requestData.PC)
	if instruccion == "" {
		http.Error(w, "Instrucción no encontrada", http.StatusNotFound)
		return
	}

	// Serializa la instrucción a JSON y se envia en la respuesta
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(instruccion)
	if err != nil {
		http.Error(w, "Error serializando JSON", http.StatusInternalServerError)
		return
	}

	log.Printf("## PID: %d - Instrucción devuelta", requestData.Tid)

}
