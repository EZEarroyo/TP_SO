package manejoMem

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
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
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, globals.Type_TablaParticiones{
			Pid:     -1,
			Base:    0,
			Limite:  uint32(globals.Config.MemorySize) - 1,
			Ocupado: false,
		})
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
		 */
	}
}

func AsignarEspacio(limite uint32, pid int) bool {

	espaciosDisponibles := funcs.EspaciosDisponibles(limite)
	if len(espaciosDisponibles) == 0 {
		compactado := SinEspacioLibre(limite)
		if !compactado {
			return false
		}
		espaciosDisponibles = funcs.EspaciosDisponibles(limite)
	}
	var huecoSeleccionado globals.Type_EspacioLibre
	switch globals.Config.SearchAlgorithm {
	case "FIRST":
		huecoSeleccionado = AsignarFirst(espaciosDisponibles)
	case "BEST":
		huecoSeleccionado = AsignarBest(espaciosDisponibles)
	case "WORST":
		huecoSeleccionado = AsignarWorst(espaciosDisponibles)
	}

	i := huecoSeleccionado.Indice
	if globals.Config.Scheme == "FIJAS" {
		globals.MemUs.TablaParticiones[i].Pid = pid
		globals.MemUs.TablaParticiones[i].Ocupado = true
	} else { // DINAMICAS
		nuevaParticion := globals.Type_TablaParticiones{
			Pid:     pid,
			Base:    huecoSeleccionado.Base,
			Limite:  huecoSeleccionado.Base + limite,
			Ocupado: true,
		}
		if huecoSeleccionado.Espacio > nuevaParticion.Limite-nuevaParticion.Base {
			globals.MemUs.TablaParticiones[i].Base = nuevaParticion.Limite + 1
		}
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, nuevaParticion)
	}

	//funcs.InsertarRAM(nuevaParticion, []bytes)

	/////////////////////////////////////////
	///////// FALTA INSERTAR EN RAM /////////
	/////////////////////////////////////////

	return true
}

func AsignarFirst(espaciosDisponibles []globals.Type_EspacioLibre) globals.Type_EspacioLibre {
	return espaciosDisponibles[0]
}
func AsignarBest(espaciosDisponibles []globals.Type_EspacioLibre) globals.Type_EspacioLibre {
	var huecoSeleccionado globals.Type_EspacioLibre = globals.Type_EspacioLibre{Espacio: uint32(globals.Config.MemorySize)}
	for _, hueco := range espaciosDisponibles {
		if hueco.Espacio < huecoSeleccionado.Espacio {
			huecoSeleccionado = hueco
		}
	}
	return huecoSeleccionado
}
func AsignarWorst(espaciosDisponibles []globals.Type_EspacioLibre) globals.Type_EspacioLibre {
	var huecoSeleccionado globals.Type_EspacioLibre = globals.Type_EspacioLibre{Espacio: 0}
	for _, hueco := range espaciosDisponibles {
		if hueco.Espacio > huecoSeleccionado.Espacio {
			huecoSeleccionado = hueco
		}
	}
	return huecoSeleccionado
}

func SinEspacioLibre(limite uint32) bool {
	if globals.Config.Scheme == "FIJAS" {
		return false
	}
	espaciosLibres := funcs.EspaciosLibres()
	if len(espaciosLibres) < 2 {
		return false
	}
	var huecoTotal uint32 = 0
	for _, hueco := range espaciosLibres {
		huecoTotal = huecoTotal + hueco.Espacio
	}
	if huecoTotal < limite {
		return false
	}
	CompactarMemoria()
	return true
}

func CompactarMemoria() {
	ocupados := funcs.EspaciosOcupados()
	ocupados_bytes := funcs.EspaciosOcupadosEnRAM(ocupados)
	globals.MemUs.TablaParticiones = make([]globals.Type_TablaParticiones, 0)
	for i, espacio := range ocupados {
		reorganizado := globals.Type_TablaParticiones{
			Pid:     espacio.Pid,
			Ocupado: true,
		}
		if i == 0 {
			reorganizado.Base = 0
			reorganizado.Limite = espacio.Limite - espacio.Base
		} else {
			reorganizado.Base = globals.MemUs.TablaParticiones[i-1].Limite + 1
			reorganizado.Limite = reorganizado.Base + (espacio.Limite - espacio.Base)
		}
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, reorganizado)
		funcs.MoverRAM(reorganizado, espacio, ocupados_bytes[i])
	}
	i := len(globals.MemUs.TablaParticiones)
	globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, globals.Type_TablaParticiones{
		Pid:     -1,
		Base:    globals.MemUs.TablaParticiones[i-1].Limite + 1,
		Limite:  uint32(globals.Config.MemorySize) - 1,
		Ocupado: false,
	})
}
