package cpu

import (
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
