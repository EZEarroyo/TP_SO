package funcs

import (
	"bufio"
	"log"
	"os"

	"github.com/sisoputnfrba/tp-golang/memoria/globals"
	"github.com/sisoputnfrba/tp-golang/utils/globalvar"
)

// Función para buscar el contexto de ejecución
func BuscarContexto(pid int, tid int) *globalvar.ContextoEjecucion {

	proceso, ok := globals.MemoriaDeSistema[pid]
	if !ok {
		return nil
	}

	registros, ok := proceso.Hilos[tid]
	if !ok {
		return nil
	}
	return &globalvar.ContextoEjecucion{
		Pid: pid,
		Tid: tid,
		Registros: globalvar.Registros{
			Base:   proceso.Base,
			Limite: proceso.Limite,
			AX:     registros.AX,
			BX:     registros.BX,
			CX:     registros.CX,
			DX:     registros.DX,
			EX:     registros.EX,
			FX:     registros.FX,
			GX:     registros.GX,
			HX:     registros.HX,
			PC:     registros.PC,
		},
	}
}

func BuscarPcb(pid int) *globals.PcbAlmacenado {
	for _, Pcb := range globals.Pcbs {
		if Pcb.Pid == pid {
			return &Pcb
		}
	}
	return nil
}

func LeerLineaDeArchivo(filePath string, lineNumber uint32) (string, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	var lineCount uint32 = 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				return line, nil
			} else {
				return "", err
			}
		}
		lineCount++
		if lineCount == lineNumber {
			return line, nil
		}
	}

}

func Buscar_en_path(instruccion globalvar.Pedir_instruccion_memoria) (string, error) {

	basePath := globals.Config.InstructionPath

	instructions_path := basePath + "/" + globals.InstruccionesHilo[instruccion.Tid]

	objetivo, err := LeerLineaDeArchivo(instructions_path, instruccion.Program_counter)

	if err != nil {
		log.Println("Error al obtener instruccion")
		return "", err
	}

	return objetivo, nil

}

// ------------- MANEJO MEMORIA USUARIO --------------\\

func EspaciosDisponibles(limite uint32) []globals.Type_EspacioLibre {
	lista := EspaciosLibres()
	huecosDisponibles := make([]globals.Type_EspacioLibre, 0)
	for _, hueco := range lista {
		if hueco.Espacio >= limite {
			huecosDisponibles = append(huecosDisponibles, hueco)
		}
	}
	return huecosDisponibles
}
func EspaciosLibres() []globals.Type_EspacioLibre {
	lista := make([]globals.Type_EspacioLibre, 0)
	for i, particion := range globals.MemUs.TablaParticiones {
		if !particion.Ocupado {
			lista = append(lista, globals.Type_EspacioLibre{
				Base:    particion.Base,
				Limite:  particion.Limite,
				Espacio: particion.Limite - particion.Base,
				Indice:  i,
			})
		}
	}
	return lista
}
func EspaciosOcupados() []globals.Type_TablaParticiones {
	lista := make([]globals.Type_TablaParticiones, 0)
	for _, particion := range globals.MemUs.TablaParticiones {
		if particion.Ocupado {
			lista = append(lista, particion)
		}
	}
	return lista
}
func EspaciosOcupadosEnRAM(ocupados []globals.Type_TablaParticiones) [][]byte {
	lista := make([][]byte, 0)
	for _, espacio := range ocupados {
		bytes := globals.MemUs.RAM[int(espacio.Base):int(espacio.Limite)]
		lista = append(lista, bytes)
	}
	return lista
}
func MoverRAM(particionNueva globals.Type_TablaParticiones, particionVieja globals.Type_TablaParticiones, bytes_ocupados []byte) {
	copy(globals.MemUs.RAM[int(particionVieja.Base):int(particionVieja.Limite)], make([]byte, int(particionVieja.Limite)-int(particionVieja.Base)))
	copy(globals.MemUs.RAM[int(particionNueva.Base):int(particionNueva.Limite)], bytes_ocupados)
}
func InsertarRAM(particion globals.Type_TablaParticiones, bytes []byte) {
	copy(globals.MemUs.RAM[int(particion.Base):int(particion.Limite)], bytes)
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
