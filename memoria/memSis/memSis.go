package memSis

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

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
	i := funcs.BuscarEstructuraProceso(pid)
	if i == -1 {
		return false
	}
	if len(globals.MemSis) == 1 {
		globals.MemSis = make([]globals.Type_MemSis_Contexto, 0)
	} else if len(globals.MemSis) == i+1 {
		globals.MemSis = globals.MemSis[:i]
	} else {
		globals.MemSis = append(globals.MemSis[:i], globals.MemSis[i+1:]...)
	}
	return false
}

func CrearEstructuraHilo(pid int, tid int, prio int, pseudo string) string {
	/*
		globals.MemSis = append(globals.MemSis, globals.Type_MemSis_Contexto{
			Pid:    particion.Pid,
			Estado: "NEW",
			Base:   particion.Base,
			Limite: particion.Limite,
			Hilos:  make([]globals.Type_MemSis_Thread, 0),
		})
	*/
	i := funcs.BuscarEstructuraProceso(pid)
	if i == -1 {
		return "Error: No se a encontrado la estructura en Memoria de Sistema del Proceso"
	}
	globals.MemSis[i].Hilos = append(globals.MemSis[i].Hilos, globals.Type_MemSis_Thread{
		Tid:       tid,
		Estado:    "READY",
		Prioridad: prio,
	})
	return ""
}

func EliminarEstructuraHilo(pid int, tid int) string {
	i := funcs.BuscarEstructuraProceso(pid)
	if i == -1 {
		return "Error: No se a encontrado la estructura en Memoria de Sistema del Proceso"
	}
	j := funcs.BuscarEstructuraHilo(i, tid)
	if j == -1 {
		return "Error: No se a encontrado la estructura en Memoria de Sistema del Hilo"
	}
	if len(globals.MemSis[i].Hilos) == 1 {
		globals.MemSis[i].Hilos = make([]globals.Type_MemSis_Thread, 0)
	} else if len(globals.MemSis[i].Hilos) == j+1 {
		globals.MemSis[i].Hilos = globals.MemSis[i].Hilos[:j]
	} else {
		globals.MemSis[i].Hilos = append(globals.MemSis[i].Hilos[:j], globals.MemSis[i].Hilos[j+1:]...)
	}
	return ""
}
