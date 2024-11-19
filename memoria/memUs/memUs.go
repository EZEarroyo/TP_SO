package memUs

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
	}
}

// ------------- Asignar Particiones --------------\\

func AsignarParticion(limite uint32, pid int) int {
	espaciosDisponibles := funcs.EspaciosDisponibles(limite)
	if len(espaciosDisponibles) == 0 {
		compactado := SinEspacioLibre(limite)
		if !compactado {
			return -1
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
			Ocupado: true,
			Limite:  huecoSeleccionado.Base + limite,
		}
		if nuevaParticion.Base == 0 {
			nuevaParticion.Limite = nuevaParticion.Limite - 1
		}
		if huecoSeleccionado.Espacio > nuevaParticion.Limite-nuevaParticion.Base {
			globals.MemUs.TablaParticiones[i].Base = nuevaParticion.Limite + 1
		}
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, nuevaParticion)
		i = len(globals.MemUs.TablaParticiones) - 1
	}
	return i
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

// ------------- Finalizar Proceso --------------\\

func DesocuparParticion(pid int) (uint32, bool) {
	espacio := globals.Type_EspacioLibre{Indice: -1}
	//log.Printf("## PID: %d - TablaParticiones Pre  : %v", pid, globals.MemUs.TablaParticiones)
	for i, particion := range globals.MemUs.TablaParticiones {
		if particion.Pid == pid {
			globals.MemUs.TablaParticiones[i].Pid = -1
			globals.MemUs.TablaParticiones[i].Ocupado = false
			espacio.Base = particion.Base
			espacio.Limite = particion.Limite
			espacio.Indice = i
		}
	}
	if espacio.Indice == -1 {
		return 0, false
	}
	limite := espacio.Limite
	if globals.Config.Scheme == "DINAMICAS" {
		//log.Printf("##  Espacio Pre Juntar: %v", espacio)
		//log.Printf("##  TablaParticiones Post Desocupar: %v", globals.MemUs.TablaParticiones)
		JuntarParticiones(espacio)
		/*
			lista := funcs.EspaciosLibres()

				for _, hueco := range lista {
					if hueco.Base == espacio.Limite+1 {
						espacio = JuntarParticiones(hueco, espacio)
						log.Printf("##  hueco.Base == espacio.Limite+1 , Espacio Post Juntar: %v", espacio)
					}
					if hueco.Limite+1 == espacio.Base {
						espacio = JuntarParticiones(hueco, espacio)
						log.Printf("##  hueco.Limite+1 == espacio.Base , Espacio Post Juntar: %v", espacio)
					}
				}
		*/
	}
	return limite, true
}

// ------------- Adicional --------------\\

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

/*
func JuntarParticiones(h1 globals.Type_EspacioLibre, h2 globals.Type_EspacioLibre) globals.Type_EspacioLibre {
	nuevaParticion := globals.Type_TablaParticiones{
		Pid:     -1,
		Ocupado: false,
	}
	if h1.Base < h2.Base {
		nuevaParticion.Base = h1.Base
		nuevaParticion.Limite = h2.Limite
	} else {
		nuevaParticion.Base = h2.Base
		nuevaParticion.Limite = h1.Limite
	}
	if h1.Indice > h2.Indice {
		log.Printf("PreCambio h1: %v -- h2: %v", h1, h2)
		aux := h1
		h1 = h2
		h2 = aux
		log.Printf("PostCambio h1: %v -- h2: %v", h1, h2)
	}
	log.Printf("##  Nueva Particion: %v", nuevaParticion)
	log.Printf(" TablaParticiones 1: %v", globals.MemUs.TablaParticiones)
	globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones[:h1.Indice], globals.MemUs.TablaParticiones[h1.Indice+1:]...)
	log.Printf(" TablaParticiones 2: %v", globals.MemUs.TablaParticiones)
	if h2.Indice > 0 {
		log.Println("h2.Indice > 0")
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones[:h2.Indice-1], globals.MemUs.TablaParticiones[h2.Indice:]...)
	} else {
		log.Println("h2.Indice == 0")
		globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones[:h2.Indice], globals.MemUs.TablaParticiones[h2.Indice+1:]...)
	}
	log.Printf(" TablaParticiones 3: %v", globals.MemUs.TablaParticiones)
	globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, nuevaParticion)
	log.Printf(" TablaParticiones 4: %v", globals.MemUs.TablaParticiones)

	return globals.Type_EspacioLibre{
		Base:    nuevaParticion.Base,
		Limite:  nuevaParticion.Limite,
		Espacio: nuevaParticion.Limite - nuevaParticion.Base,
		Indice:  len(globals.MemUs.TablaParticiones) - 1,
	}
}
*/

func JuntarParticiones(espacio globals.Type_EspacioLibre) {
	nuevaParticion := globals.Type_TablaParticiones{
		Pid:     -1,
		Base:    espacio.Base,
		Limite:  espacio.Limite,
		Ocupado: false,
	}
	globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones[:espacio.Indice], globals.MemUs.TablaParticiones[espacio.Indice+1:]...)
	//log.Printf("## TablaParticiones Sin Espacio: %v", globals.MemUs.TablaParticiones)
	for i := 0; i < len(globals.MemUs.TablaParticiones); i++ {
		if !globals.MemUs.TablaParticiones[i].Ocupado && (globals.MemUs.TablaParticiones[i].Base == nuevaParticion.Limite+1 || globals.MemUs.TablaParticiones[i].Limite+1 == nuevaParticion.Base) {
			if nuevaParticion.Base < globals.MemUs.TablaParticiones[i].Base {
				nuevaParticion.Limite = globals.MemUs.TablaParticiones[i].Limite
			} else {
				nuevaParticion.Base = globals.MemUs.TablaParticiones[i].Base
			}
			//log.Printf("## TablaParticiones Pre-Quite: %v", globals.MemUs.TablaParticiones)
			globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones[:i], globals.MemUs.TablaParticiones[i+1:]...)
			//log.Printf("## TablaParticiones PostQuite: %v", globals.MemUs.TablaParticiones)
			i--
		}
	}
	//log.Printf("##  Nueva Particion: %v", nuevaParticion)
	//log.Printf("## TablaParticiones Pre-Nuev: %v", globals.MemUs.TablaParticiones)
	globals.MemUs.TablaParticiones = append(globals.MemUs.TablaParticiones, nuevaParticion)
	//log.Printf("## TablaParticiones PostNuev: %v", globals.MemUs.TablaParticiones)
}
