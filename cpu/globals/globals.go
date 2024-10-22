package globals

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

type ModuleConfig struct {
	IpMemory   string `json:"ip_memory"`
	PortMemory int    `json:"port_memory"`
	IpKernel   string `json:"ip_kernel"`
	PortKernel int    `json:"port_kernel"`
	Port       int    `json:"port"`
	LogLevel   string `json:"log_level"`
}

var Config *ModuleConfig
var Registros *globalvar.Registros

func RecibirHilo(w http.ResponseWriter, r *http.Request) {

	var paquete globalvar.Paquete_TidPid

	// Decodifica el hilo enviado por el Kernel
	err := json.NewDecoder(r.Body).Decode(&paquete)
	if err != nil {
		http.Error(w, "Error al decodificar PID/TID", http.StatusBadRequest)
		return
	}

	// Mostrar los valores recibidos
	fmt.Printf("Recibido TID: %d, PID: %d\n", paquete.Tid, paquete.Pid)

	//confirmar la recepción
	responseMessage := fmt.Sprintf("TID %d y PID %d recibidos correctamente", paquete.Tid, paquete.Pid)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(responseMessage))

	// Llama a la función para solicitar el contexto de ejecución a la Memoria

	log.Printf("## PID: %d - Recibiendo Contexto de ejecucion", paquete.Tid)

	contexto := SolicitarContextoMemoria(paquete.Pid, paquete.Tid)
	if contexto == nil {
		http.Error(w, "Error al obtener el contexto de memoria", http.StatusInternalServerError)
		return
	}
	log.Printf("## PID: %d - Contexto de ejecucion recibido: %+v", paquete.Pid, contexto)

	//CicloDeInstruccion(contexto)

	PedirInstruccionMemoria(paquete.Pid, paquete.Tid, contexto.Registros.PC) //(PARA PROBAR)
	EjecutarProceso(contexto)                                                //(PARA PROBAR)
}

func SolicitarContextoMemoria(pid int, tid int) *globalvar.ContextoEjecucion {

	requestBody, err := json.Marshal(map[string]int{
		"pid": pid,
		"tid": tid,
	})
	if err != nil {
		log.Printf("Error creando el cuerpo de la solicitud")
		return nil
	}

	// Crea la solicitud para la Memoria
	url := fmt.Sprintf("http://%s:%d/devolverContexto", Config.IpMemory, Config.PortMemory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		log.Printf("Error enviando la solicitud de contexto")
		return nil
	}
	defer resp.Body.Close()

	log.Printf("## TID: %d - Solicito Contexto Ejecución", tid)

	var contexto globalvar.ContextoEjecucion
	err = json.NewDecoder(resp.Body).Decode(&contexto)
	if err != nil {
		log.Printf("Error decodificando mensaje de solicitud de contexto")
		return nil
	}

	return &contexto
}

func PedirInstruccionMemoria(pidProceso int, tidProceso int, pcProceso uint32) (string, error) {
	pedido := globalvar.Pedir_instruccion_memoria{
		Pid:             pidProceso,
		Tid:             tidProceso,
		Program_counter: pcProceso,
	}

	body, err := json.Marshal(pedido)
	if err != nil {
		log.Printf("Error codificando mensaje: %s", err.Error())
		return "", err
	}

	url := fmt.Sprintf("http://%s:%d/pedido_instruccion", Config.IpMemory, Config.PortMemory)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("Error enviando mensaje a ip:%s puerto:%d: %s", Config.IpMemory, Config.PortMemory, err.Error())
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error en la respuesta del servidor: %s", resp.Status)
		return "", fmt.Errorf("error en la respuesta del servidor: %s", resp.Status)
	}

	var instruccionEjecutar globalvar.Instruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccionEjecutar)
	if err != nil {
		log.Printf("Error decodificando respuesta: %s", err.Error())
		return "", err
	}

	log.Printf("Instrucción recibida: %s", instruccionEjecutar.Instruccion)
	return instruccionEjecutar.Instruccion, nil
}

func CicloDeInstruccion(contexto *globalvar.ContextoEjecucion) {

	for {
		// Fetch desde la memoria
		instruccion, err := Fetch(contexto)
		if err != nil {
			log.Println("Error en Fetch:", err)
		}

		// Decode
		log.Printf("Instrucción obtenida: %s", instruccion)

		// Execute
		procesoEjecutado, err := EjecutarProceso(contexto)
		if err != nil {
			log.Println("Error en la ejecución:", err)
			break
		}

		// Check Interrupt
		interrupcion, err := CheckInterrupt(procesoEjecutado)
		if interrupcion {
			log.Println("Interrupción detectada")
			break
		}
	}
}

func Fetch(unProceso *globalvar.ContextoEjecucion) (string, error) {

	pid_proceso := unProceso.Pid
	tid_proceso := unProceso.Tid
	pc_proceso := unProceso.Registros.PC

	log.Printf("## TID: %d - FETCH - Program counter: %d", tid_proceso, pc_proceso)

	fetch, err := PedirInstruccionMemoria(pid_proceso, tid_proceso, pc_proceso)
	if err != nil {
		log.Println("Error al pedir instruccion a memoria")
		return "", err
	}

	return fetch, nil

}

// EXECUTE
func EjecutarProceso(unProceso *globalvar.ContextoEjecucion) (*globalvar.ContextoEjecucion, error) {

	for {
		instruccion, err := Fetch(unProceso)

		if err != nil {
			log.Println("Error al obtener instruccion")
			return nil, err
		}

		//palabras es un slice con cada palabra de "instruccion" en una celda distinta
		//separadas por el espacio " "
		palabras := strings.Split(instruccion, " ")
		instruccionEjecutada := false
		switch palabras[0] {

		case "SET":

			unProceso.Registros.PC++

			registro := palabras[1]

			valor := strings.TrimRight(palabras[2], "\n") //le saca el espacio a la celda

			log.Printf("TID: %d - Ejecutando: SET - %s %s", unProceso.Tid, registro, valor)

			valorInt, err := strconv.Atoi(valor) //convierte el tercer valor de "palabras" de string a int

			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}

			valorInt32 := uint32(valorInt)

			SetearValorRegistro(registro, unProceso, valorInt32)

			instruccionEjecutada = true

			log.Printf("Registros: %+v", unProceso.Registros) //BORRAR

			log.Printf("TID: %d - Ejecutado SET - %s = %d", unProceso.Tid, registro, valorInt32)

		case "SUM":

			unProceso.Registros.PC++

			registroDestino := palabras[1]
			registroOrigen := strings.TrimRight(palabras[2], "\n")

			log.Printf("TID: %d - Ejecutando: SUM - %s %s", unProceso.Tid, registroDestino, registroOrigen)

			valorDestino, err := ObtenerValorDeRegistro(registroDestino, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			valorOrigen, err := ObtenerValorDeRegistro(registroOrigen, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			suma := valorDestino + valorOrigen

			SetearValorRegistro(registroDestino, unProceso, suma)
			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado SUM - %s = %d", unProceso.Tid, registroDestino, suma)

		case "SUB":

			unProceso.Registros.PC++

			registroDestino := palabras[1]
			registroOrigen := strings.TrimRight(palabras[2], "\n")

			log.Printf("TID: %d - Ejecutando: SUB - %s %s", unProceso.Tid, registroDestino, registroOrigen)

			var valorDestino, valorOrigen uint32
			var err error

			valorDestino, err = ObtenerValorDeRegistro(registroDestino, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			valorOrigen, err = ObtenerValorDeRegistro(registroOrigen, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			resta := valorDestino - valorOrigen

			SetearValorRegistro(registroDestino, unProceso, resta)
			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado SUB - %s = %d", unProceso.Tid, registroDestino, resta)

		case "JNZ":

			registro := palabras[1]
			instruccion := strings.TrimRight(palabras[2], "\n")

			valorInt, err := strconv.Atoi(instruccion)

			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}

			valorInt32 := uint32(valorInt)

			valorRegistro, err := ObtenerValorDeRegistro(registro, unProceso)

			log.Printf("TID: %d - Ejecutando: JNZ - %s %s", unProceso.Tid, registro, instruccion)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			if valorRegistro != 0 {
				unProceso.Registros.PC = valorInt32
				log.Printf("TID: %d - Ejecutado JNZ, se ha actualizado el PC a %d", unProceso.Tid, valorInt32)
			} else {
				log.Printf("TID: %d - Ejecutado JNZ, el valor del registro es 0, no se ha actualizado el PC", unProceso.Tid)
				unProceso.Registros.PC++
			}
			instruccionEjecutada = true

		case "LOG":

			unProceso.Registros.PC++

			registro := palabras[1]
			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado LOG, el valor del registro es %s", unProceso.Tid, registro)

		case "READ_MEM":

			unProceso.Registros.PC++

			registroDatos := palabras[1]
			registroDireccion := strings.TrimRight(palabras[2], "\n")

			log.Printf("TID: %d - Ejecutando: READ_MEM - %s %s", unProceso.Tid, registroDatos, registroDireccion)

			// Obtener la dirección lógica del registroDireccion
			// (falta verificar si la direccion logica es lo mismo que el valor del registro)
			direccionLogica, err := ObtenerValorDeRegistro(registroDireccion, unProceso)
			if err != nil {
				log.Println("Error al obtener la dirección lógica del registro")
				return nil, err
			}

			// FALTA IMPLEMENTAR MMU
			// convierte la dir logica en una dir fisica de la RAM
			direccionFisica, err := TraducirDireccionLogicaAFisica(direccionLogica)
			if err != nil {
				log.Println("Error al traducir dirección lógica a física")
				return nil, err
			}

			// Busca con la dir fisica de la RAM el valor en la memoria (no ram)
			valorMemoria, err := LeerDeMemoria(direccionFisica)
			if err != nil {
				log.Println("Error al leer memoria")
				return nil, err
			}

			// Almacenar el valor leído en el registro de destino
			err = SetearValorRegistro(registroDatos, unProceso, valorMemoria)
			if err != nil {
				log.Println("Error al setear el valor en el registro")
				return nil, err
			}
			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado READ_MEM - %s = %d", unProceso.Tid, registroDatos, valorMemoria)

		case "WRITE_MEM":

			unProceso.Registros.PC++

			// Obtener los registros de datos y dirección
			registroDatos := palabras[1]
			registroDireccion := strings.TrimRight(palabras[2], "\n")

			log.Printf("TID: %d - Ejecutando: WRITE_MEM - %s %s", unProceso.Tid, registroDatos, registroDireccion)

			direccionLogica, err := ObtenerValorDeRegistro(registroDireccion, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro de direccion")
				return nil, err
			}

			// Traducir la dirección lógica a dirección física de la RAM
			direccionFisica, err := TraducirDireccionLogica(direccionLogica, unProceso)

			if err != nil {
				log.Println("Error al traducir direccion logica a fisica")
				return nil, err
			}

			// Obtener el valor del registro de datos
			valorDatos, err := ObtenerValorDeRegistro(registroDatos, unProceso)

			if err != nil {
				log.Println("Error al obtener valor de registro de datos")
				return nil, err
			}

			// Escribir el valor en la memoria en la dirección física
			err = EscribirMemoria(direccionFisica, valorDatos)

			if err != nil {
				log.Println("Error al escribir en memoria")
				return nil, err
			}
			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado WRITE_MEM - Valor %d escrito en la dirección física %d", unProceso.Tid, valorDatos, direccionFisica)

		case "PROCESS_CREATE":
			unProceso.Registros.PC++
			archivo := palabras[1]
			tamanio, err := strconv.Atoi(palabras[2])
			if err != nil {
				log.Println("Error al convertir el tamaño a entero:", err)
				return nil, err
			}
			prioridad, err := strconv.Atoi(palabras[3])
			if err != nil {
				log.Println("Error al convertir la prioridad a entero:", err)
				return nil, err
			}

			paquete := globalvar.Request_PROCESS_CREATE{
				NombreArchivo:  archivo,
				Tamanio:        tamanio,
				PrioridadHilo0: prioridad,
			}
			EnviarSyscall[globalvar.Request_PROCESS_CREATE](paquete, "PROCESS_CREATE")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado PROCESS_CREATE - El archivo es %s, el tamaño es %d y la prioridad es %d", unProceso.Tid, archivo, tamanio, prioridad)

		case "PROCESS_EXIT":
			unProceso.Registros.PC++

			paquete := globalvar.Request_PROCESS_EXIT{}
			EnviarSyscall[globalvar.Request_PROCESS_EXIT](paquete, "PROCESS_EXIT")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado PROCESS_EXIT", unProceso.Tid)
		case "THREAD_CREATE":
			unProceso.Registros.PC++
			archivo := palabras[1]
			prioridad, err := strconv.Atoi(palabras[2])
			if err != nil {
				log.Println("Error al convertir la prioridad a entero:", err)
				return nil, err
			}

			paquete := globalvar.Request_THREAD_CREATE{
				NombreArchivo: archivo,
				Prioridad:     prioridad,
			}
			EnviarSyscall[globalvar.Request_THREAD_CREATE](paquete, "THREAD_CREATE")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado THREAD_CREATE - El archivo es %s y la prioridad es %d", unProceso.Tid, archivo, prioridad)

		case "THREAD_JOIN":
			unProceso.Registros.PC++
			tid, err := strconv.Atoi(palabras[1])
			if err != nil {
				log.Println("Error al convertir el TID a entero:", err)
				return nil, err
			}

			paquete := globalvar.Request_THREAD_JOIN{
				Tid: tid,
			}
			EnviarSyscall[globalvar.Request_THREAD_JOIN](paquete, "THREAD_JOIN")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado THREAD_JOIN - El TID es %d", unProceso.Tid, tid)

		case "THREAD_CANCEL":
			unProceso.Registros.PC++
			tid, err := strconv.Atoi(palabras[1])
			if err != nil {
				log.Println("Error al convertir el TID a entero:", err)
				return nil, err
			}

			paquete := globalvar.Request_THREAD_CANCEL{
				Tid: tid,
			}
			EnviarSyscall[globalvar.Request_THREAD_CANCEL](paquete, "THREAD_CANCEL")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado THREAD_CANCEL - El TID es %d", unProceso.Tid, tid)

		case "THREAD_EXIT":
			unProceso.Registros.PC++

			paquete := globalvar.Request_THREAD_EXIT{}
			EnviarSyscall[globalvar.Request_THREAD_EXIT](paquete, "THREAD_EXIT")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado THREAD_EXIT", unProceso.Tid)

		case "MUTEX_CREATE":
			unProceso.Registros.PC++
			recurso := palabras[1]

			paquete := globalvar.Request_MUTEX_CREATE{
				Recurso: recurso,
			}
			EnviarSyscall[globalvar.Request_MUTEX_CREATE](paquete, "MUTEX_CREATE")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado MUTEX_CREATE - El recurso es %s", unProceso.Tid, recurso)

		case "MUTEX_LOCK":
			unProceso.Registros.PC++
			recurso := palabras[1]

			paquete := globalvar.Request_MUTEX_LOCK{
				Recurso: recurso,
			}
			EnviarSyscall[globalvar.Request_MUTEX_LOCK](paquete, "MUTEX_LOCK")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado MUTEX_LOCK - El recurso es %s", unProceso.Tid, recurso)

		case "MUTEX_UNLOCK":
			unProceso.Registros.PC++
			recurso := palabras[1]

			paquete := globalvar.Request_MUTEX_UNLOCK{
				Recurso: recurso,
			}
			EnviarSyscall[globalvar.Request_MUTEX_UNLOCK](paquete, "MUTEX_UNLOCK")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado MUTEX_UNLOCK - El recurso es %s", unProceso.Tid, recurso)

		case "DUMP_MEMORY":
			unProceso.Registros.PC++

			paquete := globalvar.Request_DUMP_MEMORY{}
			EnviarSyscall[globalvar.Request_DUMP_MEMORY](paquete, "DUMP_MEMORY")

			instruccionEjecutada = true

			log.Printf("TID: %d - Ejecutado DUMP_MEMORY", unProceso.Tid)

		case "IO":
			unProceso.Registros.PC++
			tiempo, err := strconv.Atoi(palabras[1])
			if err != nil {
				log.Println("Error al convertir el tiempo a entero:", err)
				return nil, err
			}
			log.Printf("TID: %d - Ejecutando: IO - El valor del tiempo es %s", unProceso.Tid, palabras[1])

			paquete := globalvar.Request_IO{
				Tiempo: tiempo,
			}
			EnviarSyscall[globalvar.Request_IO](paquete, "IO")

			log.Printf("TID: %d - Ejecutado IO - El valor del tiempo es %d", unProceso.Tid, tiempo)

		}
		if instruccionEjecutada {
			log.Printf("## TID: %d - Actualizo contexto de ejecucion", unProceso.Tid)

			return nil, err
		}

	}
	return unProceso, nil
}

func CheckInterrupt(unProceso *globalvar.ContextoEjecucion) (bool, error) {

	respuesta, err1 := PedirInterrupcionAKernel(unProceso.Tid)

	if err1 != nil {
		log.Printf("Error al codificar la solicitud JSON: %v", err1)
		return false, err1
	}

	log.Printf("PID: %d, TID: %d - Verificando si hay interrupción", unProceso.Pid, unProceso.Tid)

	if respuesta {
		log.Printf("PID: %d, TID: %d - Se ha detectado una interrupción", unProceso.Pid, unProceso.Tid)

		// Guardar el contexto de ejecución en memoria
		err := GuardarContextoEnMemoria(unProceso)
		if err != nil {
			log.Println("Error al guardar el contexto en memoria")
			return false, err
		}

		err2 := DevolverTIDAlKernel(unProceso.Tid, "Interrupción detectada")

		if err2 != nil {
			log.Println("Error al guardar el contexto en memoria")
			return false, err2
		}

		log.Printf("PID: %d, TID: %d - Contexto guardado y devuelto al Kernel", unProceso.Pid, unProceso.Tid)

		return true, nil
	}

	//No hay interrupción, continuar con la ejecución
	log.Printf("PID: %d, TID: %d - No se ha detectado interrupción", unProceso.Pid, unProceso.Tid)

	// Retornar false indicando que no hubo interrupción
	return false, nil

}

func PedirInterrupcionAKernel(tid int) (bool, error) {

	// Crear el cuerpo de la solicitud con el TID
	solicitud := map[string]int{"TID": tid}
	solicitudJSON, err := json.Marshal(solicitud)
	if err != nil {
		log.Printf("Error al codificar la solicitud JSON: %v", err)
		return false, err
	}

	// Realizar la solicitud POST al Kernel
	//TODO: endpoint check-interrupt
	url := fmt.Sprintf("http://%s:%d/check-interrupt", Config.IpKernel, Config.PortKernel)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(solicitudJSON))
	if err != nil {
		log.Printf("Error al realizar la solicitud HTTP: %v", err)
		return false, err
	}
	defer resp.Body.Close()

	// Verificar si la respuesta del Kernel es válida
	if resp.StatusCode != http.StatusOK {
		log.Printf("Respuesta no exitosa del Kernel: %s", resp.Status)
		return false, fmt.Errorf("respuesta no exitosa del Kernel: %s", resp.Status)
	}

	// Decodificar la respuesta JSON del Kernel
	var respuesta string
	err = json.NewDecoder(resp.Body).Decode(&respuesta)
	if err != nil {
		log.Printf("Error al decodificar la respuesta del Kernel: %v", err)
		return false, err
	}

	// Retornar si hay o no interrupción

	if respuesta == "desalojo" {
		return true, nil
	} else {
		return false, nil
	}
}

func DevolverTIDAlKernel(tid int, msj string) error {
	// Crear el cuerpo de la solicitud con el TID y el contexto de ejecución (actualizado)
	solicitud := map[string]interface{}{
		"TID":     tid,
		"mensaje": msj,
	}

	solicitudJSON, err := json.Marshal(solicitud)
	if err != nil {
		log.Printf("Error al codificar la solicitud JSON: %v", err)
		return err
	}

	// Realizar la solicitud POST al Kernel
	//TODO: realizar funcion desde kernel que lo recibe
	url := fmt.Sprintf("http://%s:%d/recibirTIDDeCPU", Config.IpKernel, Config.PortKernel)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(solicitudJSON))
	if err != nil {
		log.Printf("Error al realizar la solicitud HTTP: %v", err)
		return err
	}
	defer resp.Body.Close()

	// Verificar si la respuesta del Kernel fue exitosa
	if resp.StatusCode != http.StatusOK {
		log.Printf("Respuesta no exitosa del Kernel: %s", resp.Status)
		return fmt.Errorf("respuesta no exitosa del Kernel: %s", resp.Status)
	}

	log.Printf("TID %d devuelto al Kernel exitosamente.", tid)
	return nil
}

func GuardarContextoEnMemoria(unProceso *globalvar.ContextoEjecucion) error {

	solicitud := map[string]interface{}{
		"CONTEXTO": unProceso,
	}

	solicitudJSON, err := json.Marshal(solicitud)
	if err != nil {
		log.Printf("Error al codificar la solicitud JSON: %v", err)
		return err
	}

	url := "http://localhost:8004/memoria/interrupt"
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(solicitudJSON))
	if err != nil {
		log.Printf("Error al realizar la solicitud HTTP: %v", err)
		return err
	}
	defer resp.Body.Close()

	// Verificar si la respuesta de memoria fue exitosa
	if resp.StatusCode != http.StatusOK {
		log.Printf("Respuesta no exitosa de memoria: %s", resp.Status)
		return fmt.Errorf("respuesta no exitosa de memoria: %s", resp.Status)
	}

	log.Printf("contexto de ejecucion del PID %d devuelto a memoria exitosamente.", unProceso.Pid)
	return nil

}

func LoadConfig(path string) error {

	// Abre el configFile (path),
	// Si lo abre, configFile contendrá un puntero al archivo abierto y err = nil.
	configFile, err := os.Open(path)

	if err != nil {
		return err
	}

	// Garantizamos que se cierre el configFile, aunque ocurra un error después.
	defer configFile.Close()

	decoder := json.NewDecoder(configFile)
	Config = &ModuleConfig{}

	// Usa el decoder para leer el configFile
	err = decoder.Decode(Config)

	if err != nil {
		return err
	}

	return nil
}

func SetearValorRegistro(registro string, unProceso *globalvar.ContextoEjecucion, unValor uint32) error {

	//cambia el valor de un registro por el pasado por parametro

	switch registro {
	case "PC":
		unProceso.Registros.PC = unValor
	case "AX":
		unProceso.Registros.AX = unValor
	case "BX":
		unProceso.Registros.BX = unValor
	case "CX":
		unProceso.Registros.CX = unValor
	case "DX":
		unProceso.Registros.DX = unValor
	case "EX":
		unProceso.Registros.EX = unValor
	case "FX":
		unProceso.Registros.FX = unValor
	case "GX":
		unProceso.Registros.GX = unValor
	case "HX":
		unProceso.Registros.HX = unValor
	default:
		return fmt.Errorf("registro no válido: %s", registro)
	}

	return nil
}

func ObtenerValorDeRegistro(registro string, unProceso *globalvar.ContextoEjecucion) (uint32, error) {

	//establece en una variable de tipo UINT32 el valor de un registro y lo retorna

	var valor uint32

	switch registro {
	case "PC":
		valor = unProceso.Registros.PC
	case "AX":
		valor = unProceso.Registros.AX
	case "BX":
		valor = unProceso.Registros.BX
	case "CX":
		valor = unProceso.Registros.CX
	case "DX":
		valor = unProceso.Registros.DX
	case "EX":
		valor = unProceso.Registros.EX
	case "FX":
		valor = unProceso.Registros.FX
	case "GX":
		valor = unProceso.Registros.GX
	case "HX":
		valor = unProceso.Registros.HX
	default:
		return 0, fmt.Errorf("registro no válido: %s", registro)
	}

	return valor, nil
}

//Manejo de syscalls

func EnviarSyscall[tipoPaquete any](paquete tipoPaquete, destino string) bool {

	ip := Config.IpKernel
	port := Config.PortKernel
	for {
		if commons.Handshake(ip, port) {
			body, err := json.Marshal(paquete)
			if err != nil {
				log.Printf("Error al formatear el paquete: %s", err.Error())
			}

			url := fmt.Sprintf("http://%s:%d/%s", ip, port, destino)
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
		log.Println("Handshake cpu-kernel fallido")
		time.Sleep(time.Duration(1000) * time.Millisecond)
	}
}

/*
	func enviarSyscallRequest(paquete globalvar.Paquete_Syscall) error {
		url := fmt.Sprintf("http://%s:%d/Syscall", Config.IpKernel, Config.PortKernel)

		log.Printf("Enviando syscall al Kernel: %+v", paquete)
		requestBody, err := json.Marshal(paquete)
		if err != nil {
			return err
		}

		resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
		if err != nil {
			return fmt.Errorf("error enviando solicitud al kernel: %v", err)
		}
		defer resp.Body.Close()

		log.Printf("Respuesta del Kernel: %v", resp)
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("kernel returned status code %d", resp.StatusCode)
		}

		return nil
	}

	func Syscall(motivo string, TcbSolicitante *globalvar.Tcb, params []string) {
		paquete := globalvar.Paquete_Syscall{
			Motivo: motivo,
			Tcb:    TcbSolicitante,
		}

		if len(params) > 0 {
			paquete.Param0 = params[0]
		}
		if len(params) > 1 {
			paquete.Param1 = params[1]
		}
		if len(params) > 2 {
			paquete.Param2 = params[2]
		}

		err := enviarSyscallRequest(paquete)
		if err != nil {
			log.Printf("Error enviando syscall al Kernel: %v", err)
			return
		}
	}

	func ProcessCreate(TcbSolicitante *globalvar.Tcb, archivo string, tamanio int, prioridad int) {
		Syscall("PROCESS_CREATE", TcbSolicitante, []string{archivo, fmt.Sprintf("%d", tamanio), fmt.Sprintf("%d", prioridad)})
	}

	func DumpMemory(TcbSolicitante *globalvar.Tcb) {
		Syscall("DUMP_MEMORY", TcbSolicitante, []string{})
	}

	func IO(TcbSolicitante *globalvar.Tcb, tiempo int) {
		Syscall("IO", TcbSolicitante, []string{fmt.Sprintf("%d", tiempo)})
	}

	func ThreadCreate(TcbSolicitante *globalvar.Tcb, archivo string, prioridad int) {
		Syscall("THREAD_CREATE", TcbSolicitante, []string{archivo, fmt.Sprintf("%d", prioridad)})
	}

	func ThreadJoin(TcbSolicitante *globalvar.Tcb, tid int) {
		Syscall("THREAD_JOIN", TcbSolicitante, []string{fmt.Sprintf("%d", tid)})
	}

	func ThreadCancel(TcbSolicitante *globalvar.Tcb, tid int) {
		Syscall("THREAD_CANCEL", TcbSolicitante, []string{fmt.Sprintf("%d", tid)})
	}

	func MutexCreate(TcbSolicitante *globalvar.Tcb, recurso string) {
		Syscall("MUTEX_CREATE", TcbSolicitante, []string{recurso})
	}

	func MutexLock(TcbSolicitante *globalvar.Tcb, recurso string) {
		Syscall("MUTEX_LOCK", TcbSolicitante, []string{recurso})
	}

	func MutexUnlock(TcbSolicitante *globalvar.Tcb, recurso string) {
		Syscall("MUTEX_UNLOCK", TcbSolicitante, []string{recurso})
	}

	func ThreadExit(TcbSolicitante *globalvar.Tcb) {
		Syscall("THREAD_EXIT", TcbSolicitante, []string{})
	}

	func ProcessExit(TcbSolicitante *globalvar.Tcb) {
		Syscall("PROCESS_EXIT", TcbSolicitante, []string{})
	}
*/
func LeerDeMemoria(direccionFisica uint32) (uint32, error) {
	// FALTA IMPLEMENTAR
	return 0, nil
}

func EscribirMemoria(direccionFisica uint32, valor uint32) error {
	// FALTA IMPLEMENTAR
	return nil
}

func TraducirDireccionLogica(direccionLogica uint32, unProceso *globalvar.ContextoEjecucion) (uint32, error) {
	// FALTA IMPLEMENTAR
	return 0, nil
}

func TraducirDireccionLogicaAFisica(direccionLogica uint32) (uint32, error) {
	// FALTA IMPLEMENTAR
	return 0, nil
}
