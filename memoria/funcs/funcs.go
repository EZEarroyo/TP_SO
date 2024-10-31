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

func EspaciosDisponibles(limite uint32) []globals.Type_EspacioLibre {

	/// CHEQUEAR TAMBIEN LAS PARTICIONES QUE TIENEN OCUPADO EN FALSE

	var lista []globals.Type_EspacioLibre = make([]globals.Type_EspacioLibre, 0)
	for i := 0; i < len(globals.MemUs.TablaParticiones)-1; i++ {

		// El IF chequea si tienen mas de 1 byte de espacio. Ej, SigBase 1002 ActLim 1000
		if int(globals.MemUs.TablaParticiones[i+1].Base)-int(globals.MemUs.TablaParticiones[i].Limite)-2 >= int(limite) {
			lista = append(lista, globals.Type_EspacioLibre{
				Base:    globals.MemUs.TablaParticiones[i].Limite + 1,
				Limite:  globals.MemUs.TablaParticiones[i+1].Base - 1,
				Espacio: globals.MemUs.TablaParticiones[i+1].Base - globals.MemUs.TablaParticiones[i].Limite - 2,
			})
		}
	}
	if globals.Config.Scheme == "DINAMICAS" {
		i := len(globals.MemUs.TablaParticiones) - 1
		if globals.Config.MemorySize-int(globals.MemUs.TablaParticiones[i].Limite)+1 > int(limite) {
			lista = append(lista, globals.Type_EspacioLibre{
				Base:    globals.MemUs.TablaParticiones[i].Limite + 1,
				Limite:  uint32(globals.Config.MemorySize),
				Espacio: uint32(globals.Config.MemorySize) - (globals.MemUs.TablaParticiones[i].Limite + 1),
			})
		}
	}
	return lista
}

func EspaciosLibres() []globals.Type_EspacioLibre {
	var lista []globals.Type_EspacioLibre = make([]globals.Type_EspacioLibre, 0)
	for i := 0; i < len(globals.MemUs.TablaParticiones)-1; i++ {

		// El IF chequea si tienen mas de 1 byte de espacio. Ej, SigBase 1002 ActLim 1000
		if int(globals.MemUs.TablaParticiones[i+1].Base)-int(globals.MemUs.TablaParticiones[i].Limite)-2 > 0 {
			lista = append(lista, globals.Type_EspacioLibre{
				Base:    globals.MemUs.TablaParticiones[i].Limite + 1,
				Limite:  globals.MemUs.TablaParticiones[i+1].Base - 1,
				Espacio: globals.MemUs.TablaParticiones[i+1].Base - globals.MemUs.TablaParticiones[i].Limite - 2,
			})
		}
	}
	if globals.Config.Scheme == "DINAMICAS" {
		i := len(globals.MemUs.TablaParticiones) - 1
		if globals.Config.MemorySize-int(globals.MemUs.TablaParticiones[i].Limite)+1 > 0 {
			lista = append(lista, globals.Type_EspacioLibre{
				Base:    globals.MemUs.TablaParticiones[i].Limite + 1,
				Limite:  uint32(globals.Config.MemorySize),
				Espacio: uint32(globals.Config.MemorySize) - (globals.MemUs.TablaParticiones[i].Limite + 1),
			})
		}
	}
	return lista
}
