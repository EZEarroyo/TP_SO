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

func EliminarEstructuraHilo(pid int, tid int) string {
	var i int = -1
	for j, pcb := range globals.MemSis {
		if pcb.Pid == pid {
			i = j
			break
		}
	}
	if i == -1 {
		return "Error: No se a encontrado la estructura en Memoria de Sistema del Proceso"
	}
	for j, tcb := range globals.MemSis[i].Hilos {
		if tcb.Tid == tid {
			if len(globals.MemSis[i].Hilos) == 1 {
				globals.MemSis[i].Hilos = make([]globals.Type_MemSis_Thread, 0)
			} else if len(globals.MemSis[i].Hilos) == j+1 {
				globals.MemSis[i].Hilos = globals.MemSis[i].Hilos[:j]
			} else {
				globals.MemSis[i].Hilos = append(globals.MemSis[i].Hilos[:j], globals.MemSis[i].Hilos[j+1:]...)
			}
			return ""
		}
	}
	return "Error: No se a encontrado la estructura en Memoria de Sistema del Hilo"
}
