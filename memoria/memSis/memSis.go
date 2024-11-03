package memSis

import "github.com/sisoputnfrba/tp-golang/memoria/globals"

func CrearEstructuraProceso(particion globals.Type_TablaParticiones) {
	globals.MemSis = append(globals.MemSis, globals.Type_MemSis_Contexto{
		Pid:    particion.Pid,
		Estado: "NEW",
		Base:   particion.Base,
		Limite: particion.Limite,
		Hilos:  make([]globals.Type_MemSis_Thread, 0),
	})
}
