package funcs

import (
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// Función para buscar el contexto de ejecución
func BuscarContexto(pid int, tid int) *globalvar.ContextoEjecucion {
	for _, contexto := range globals.Contextos {
		if contexto.Pid == pid && contexto.Tid == tid {
			return &contexto
		}
	}
	return nil
}
