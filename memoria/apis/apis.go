package apis

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/cpu"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

func SolicitudContexto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_TidPid
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}

	go cpu.EnviarContexto(paquete.Pid, paquete.Tid)

	w.WriteHeader(http.StatusOK)
}
