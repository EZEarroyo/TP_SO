package manejoMem

import (
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

func InitRAM() {
	globals.MemUs.RAM = make([]byte, globals.Config.MemorySize)
	if globals.Config.Scheme == "FIJAS" {
		globals.MemUs.TablaParticiones = make([]globals.Type_TablaParticiones, len(globals.Config.Partitions))
		var limiteAnterior uint32 = 0
		for i, particion := range globals.Config.Partitions {
			globals.MemUs.TablaParticiones[i].Pid = -1
			globals.MemUs.TablaParticiones[i].Base = limiteAnterior
			globals.MemUs.TablaParticiones[i].Limite = uint32(particion)
			globals.MemUs.TablaParticiones[i].Ocupado = false
			limiteAnterior = limiteAnterior + uint32(particion+1)
		}
	} else { // DINAMICAS
		globals.MemUs.TablaParticiones = make([]globals.Type_TablaParticiones, 0)
		/*
				// Instancia las colas de prioridad en caso de no existir todavia
				// len() devuelve la cantidad de ranuras existentes. Cuenta el 0 como uno mas, si tenemos 7 prioridades, necesitamos 8 ranuras
				// Estando hecho deberia ser: len() == k+1 && globals.PrioridadMinima == k

				if len(globals.MemUs.TablaParticiones) <= globals.PrioridadMinima {
					for i := len(globals.MemUs.TablaParticiones) - 1; i <= globals.PrioridadMinima; i++ {
						if len(globals.MemUs.TablaParticiones) <= i { // Si la cola de prioridad no existe, crea una vacia
						sliceVacio := []*globals.Tcb{}
						globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, sliceVacio)
					}
				}
			}
		*/
		/* Agrega mas particiones a la tabla de particiones:
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, globals.Type_TablaParticiones{
			Base:    0,
			Limite:  uint32(globals.Config.MemorySize) - 1,
			Ocupado: false,
		})
		*/
	}
}

func AsignarEspacio(limite uint32, pid int) {
	if globals.Config.Scheme == "FIJAS" {
		AsignarFijas(limite, pid)
	} else { // DINAMICAS
		switch globals.Config.SearchAlgorithm {
		case "FIRST":
			AsignarFirst(limite, pid)
		case "BEST":
			AsignarBest(limite, pid)
		case "WORST":
			AsignarWorst(limite, pid)
		}
	}

}
func AsignarFijas(limite uint32, pid int) {
	return
}

func AsignarFirst(limite uint32, pid int) {
	return
}

func AsignarBest(limite uint32, pid int) {
	return
}

func AsignarWorst(limite uint32, pid int) {
	return
}
