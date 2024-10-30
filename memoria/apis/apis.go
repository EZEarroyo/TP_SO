package apis

import (
	"net/http"

	"github.com/sisoputnfrba/tp-golang/memoria/cpu"
	"github.com/sisoputnfrba/tp-golang/memoria/kernel"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

func SolicitudContexto(w http.ResponseWriter, r *http.Request) {
	var paquete globalvar.Paquete_PidTid
	err := commons.DecodificarJSON(w, r, &paquete)
	if err != nil {
		return
	}

	go cpu.EnviarContexto(paquete.Pid, paquete.Tid)

	w.WriteHeader(http.StatusOK)
}

func SolicitudEspacio(w http.ResponseWriter, r *http.Request) {

	var req globalvar.Paquete_Tamanio
	if commons.DecodificarJSON(w, r, &req) != nil {
		return
	}

	resp := kernel.ChequearEspacio(req.Tamanio)

	commons.ResponderPost[bool](w, resp)
	w.WriteHeader(http.StatusOK)
}
