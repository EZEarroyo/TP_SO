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

	PedirInstruccionMemoria(paquete.Pid, contexto.Registros.PC) //(PARA PROBAR)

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

	log.Printf("## PID: %d - Solicito Contexto Ejecución", pid)

	var contexto globalvar.ContextoEjecucion
	err = json.NewDecoder(resp.Body).Decode(&contexto)
	if err != nil {
		log.Printf("Error decodificando mensaje de solicitud de contexto")
		return nil
	}

	return &contexto
}

func PedirInstruccionMemoria(pidProceso int, pcProceso uint32) (string, error) {

	pedido := globalvar.Pedir_instruccion_memoria{
		Pid:             pidProceso,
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
		log.Printf("Error enviando mensaje a ip:%s puerto:%d", Config.IpMemory, Config.PortMemory)
		return "", err
	}
	defer resp.Body.Close()

	var instruccionEjecutar globalvar.Instruccion
	err = json.NewDecoder(resp.Body).Decode(&instruccionEjecutar)
	if err != nil {
		log.Printf("Error decodificando respuesta: %s", err.Error())
		return "", err
	}

	return instruccionEjecutar.Instruccion, nil
}

func CicloDeInstruccion(contexto *globalvar.ContextoEjecucion) {

	for {
		// Fetch desde la memoria
		instruccion, err := Fetch(contexto)
		if err != nil {
			log.Println("Error en Fetch:", err)
			break
		}

		// Decode
		log.Printf("Instrucción obtenida: %s", instruccion)

		// Execute
		/*err = EjecutarProceso(contexto, instruccion)
		  //if err != nil {
		      log.Println("Error en la ejecución:", err)
		      break
		  }

		  // Check Interrupt
		  if CheckInterrupt(contexto) {
		      log.Println("Interrupción detectada")
		      break
		  }*/
	}
}

func Fetch(unProceso *globalvar.ContextoEjecucion) (string, error) {

	pid_proceso := unProceso.Tcb.Pcb.Pid
	pc_proceso := unProceso.Registros.PC

	fetch, err := PedirInstruccionMemoria(pid_proceso, pc_proceso)
	if err != nil {
		log.Println("Error al pedir instruccion a memoria")
		return "", err
	}

	// Incrementar el Program Counter después de obtener la instrucción
	unProceso.Registros.PC += 1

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

		switch palabras[0] {

		case "SET":

			unProceso.Registros.PC++

			registro := palabras[1]

			valor := strings.TrimRight(palabras[2], "\n") //le saca el espacio a la celda

			log.Printf("PID: %d - Ejecutando: SET - %s %s", unProceso.Tcb.Pcb.Pid, registro, valor)

			valorInt, err := strconv.Atoi(valor) //convierte el tercer valor de "palabras" de string a int

			if err != nil {
				fmt.Println("Error al convertir el string a entero:", err)
				return nil, err
			}

			valorInt32 := uint32(valorInt)

			SetearValorRegistro(registro, unProceso, valorInt32)

			log.Printf("PID: %d - Ejecutado SET - %s = %d", unProceso.Tcb.Pcb.Pid, registro, valorInt32)

		case "SUM":

			unProceso.Registros.PC++

			registroDestino := palabras[1]
			registroOrigen := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: SUM - %s %s", unProceso.Tcb.Pcb.Pid, registroDestino, registroOrigen)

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

			log.Printf("PID: %d - Ejecutado SUM - %s = %d", unProceso.Tcb.Pcb.Pid, registroDestino, suma)

		case "SUB":

			unProceso.Registros.PC++

			registroDestino := palabras[1]
			registroOrigen := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: SUB - %s %s", unProceso.Tcb.Pcb.Pid, registroDestino, registroOrigen)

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

			log.Printf("PID: %d - Ejecutado SUB - %s = %d", unProceso.Tcb.Pcb.Pid, registroDestino, resta)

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

			log.Printf("PID: %d - Ejecutando: JNZ - %s %s", unProceso.Tcb.Pcb.Pid, registro, instruccion)

			if err != nil {
				log.Println("Error al obtener valor de registro")
				return nil, err
			}

			if valorRegistro != 0 {
				unProceso.Registros.PC = valorInt32
				log.Printf("PID: %d - Ejecutado JNZ, se ha actualizado el PC a %d", unProceso.Tcb.Pcb.Pid, valorInt32)
			} else {
				log.Printf("PID: %d - Ejecutado JNZ, el valor del registro es 0, no se ha actualizado el PC", unProceso.Tcb.Pcb.Pid)
				unProceso.Registros.PC++
			}

		case "LOG":

			unProceso.Registros.PC++

			registro := palabras[1]

			log.Printf("PID: %d - Ejecutado LOG, el valor del registro es %s", unProceso.Tcb.Pcb.Pid, registro)

		case "READ_MEM":

			unProceso.Registros.PC++

			registroDatos := palabras[1]
			registroDireccion := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: READ_MEM - %s %s", unProceso.Tcb.Pcb.Pid, registroDatos, registroDireccion)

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

			log.Printf("PID: %d - Ejecutado READ_MEM - %s = %d", unProceso.Tcb.Pcb.Pid, registroDatos, valorMemoria)

		case "WRITE_MEM":

			unProceso.Registros.PC++

			// Obtener los registros de datos y dirección
			registroDatos := palabras[1]
			registroDireccion := strings.TrimRight(palabras[2], "\n")

			log.Printf("PID: %d - Ejecutando: WRITE_MEM - %s %s", unProceso.Tcb.Pcb.Pid, registroDatos, registroDireccion)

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

			log.Printf("PID: %d - Ejecutado WRITE_MEM - Valor %d escrito en la dirección física %d", unProceso.Tcb.Pcb.Pid, valorDatos, direccionFisica)

		}
	}
	return unProceso, nil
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
