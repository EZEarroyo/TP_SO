package cpu

import (
	"encoding/binary"
	"strings"

	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

func EnviarContexto(pid int, tid int) {

	/*
		// SOLO PARA CHECKPOINT 2, despues de checkpoint 2 usar BUSCAR_EN_PATH
		contexto := funcs.BuscarContexto(pid, tid)
		if contexto == nil {
			contexto := globalvar.PaqueteError{
				Mensaje: "No se encontro el contexto",
			}
			apisSend.EnviarPaquete[globalvar.PaqueteError](contexto, "cpu", "Error")
			return
		}
		apisSend.EnviarPaquete[globalvar.ContextoEjecucion](*contexto, "cpu", "RecibirContexto")
	*/
}

func BuscarInstruccion(pid int, tid int, PC uint32) ([]string, string) {
	i := funcs.BuscarEstructuraProceso(pid)
	if i == -1 {
		return make([]string, 0), "Error: No se a encontrado la estructura del Proceso en Memoria de Sistema"
	}
	j := funcs.BuscarEstructuraHilo(i, tid)
	if j == -1 {
		return make([]string, 0), "Error: No se a encontrado la estructura del Hilo en Memoria de Sistema"
	}
	return strings.Split(globals.MemSis[i].Hilos[j].Pseudocodigo[PC], " "), ""
}

func EscribirEnRAM_Instruccion(pid int, offset uint32, valor uint32) string {
	particion := funcs.BuscarParticionPorPID(pid)
	if particion.Pid == -1 {
		return "Error: No se a encontrado la particion del Proceso"
	}

	bytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(bytes, valor)
	copy(globals.MemUs.RAM[int(particion.Base+offset):int(particion.Base+offset+4)], bytes)

	return ""
}

func LeerRAM_Instruccion(pid int, offset uint32) (uint32, string) {
	bytes := funcs.ContenidoEnRAM(pid)
	if len(bytes) == 0 {
		return 0, "Error: No se a encontrado la particion del Proceso"
	}
	return binary.LittleEndian.Uint32(bytes[int(offset) : int(offset)+4]), ""
}
