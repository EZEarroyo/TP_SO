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
