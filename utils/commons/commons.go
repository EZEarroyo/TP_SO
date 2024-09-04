package commons

import (
	"encoding/json"
	"log"
	"net/http"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Registers struct {
	PC uint32 `json:"pc"`
	AX uint32 `json:"ax"`
	BX uint32 `json:"bx"`
	CX uint32 `json:"cx"`
	DX uint32 `json:"dx"`
	EX uint32 `json:"ex"`
	FX uint32 `json:"fx"`
	GX uint32 `json:"gx"`
	HX uint32 `json:"hx"`
}

// w envia una respuesta HTTP al cliente
// r contiene la solicitud enviada por el cliente (body, headers)
func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	var mensaje Mensaje

	// Decodifica r y la guarda en mensaje
	err := DecodificarJSON(w, r, &mensaje)
	if err != nil {
		return
	}

	log.Printf("Mensaje recibido %+v\n", mensaje)

	w.WriteHeader(http.StatusOK)

	// w.Write devuelve el número de bytes escritos y un error,
	// acá las ignoramos (_, _) porque no las necesitamos.
	_, _ = w.Write([]byte("Mensaje recibido"))
}

func DecodificarJSON(w http.ResponseWriter, r *http.Request, requestStruct interface{}) error {
	err := json.NewDecoder(r.Body).Decode(requestStruct)

	if err != nil {
		log.Printf("Error al decodificar JSON: %s\n", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Error al decodificar JSON"))
	}
	return err
}
