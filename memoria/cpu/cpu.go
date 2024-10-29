package cpu

import (
	"github.com/sisoputnfrba/tp-golang/memoria/apisSend"
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

func EnviarContexto(pid int, tid int) {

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
}
