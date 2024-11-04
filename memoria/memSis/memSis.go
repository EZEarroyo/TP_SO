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

func EliminarEstructuraProceso(pid int) bool {
	for i := 0; i < len(globals.MemSis); i++ {
		if globals.MemSis[i].Pid == pid {
			if len(globals.MemSis) == 1 {
				globals.MemSis = make([]globals.Type_MemSis_Contexto, 0)
			} else if len(globals.MemSis) == i+1 {
				globals.MemSis = globals.MemSis[:i]
			} else {
				globals.MemSis = append(globals.MemSis[:i], globals.MemSis[i+1:]...)
			}
			return true
		}
	}
	return false
}
