package apis

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

func RecibirSyscall(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.PaqueteSyscall
	params := make([]string, 0)

	// Decodifica r y la guarda en mensaje
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}

	if paquete.Param0 != "" {
		params = append(params, paquete.Param0)
	}
	if paquete.Param1 != "" {
		params = append(params, paquete.Param1)
	}
	if paquete.Param2 != "" {
		params = append(params, paquete.Param2)
	}

	go globals.Syscall(paquete.Motivo, paquete.Tcb, params)

	w.WriteHeader(http.StatusOK)
}
