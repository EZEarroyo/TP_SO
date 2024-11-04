package funcs

import (
	"bufio"
	"log"
	"os"
	"strings"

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

func ContenidoEnRAM(pid int) []byte {
	particion := BuscarParticionPorPID(pid)
	if particion.Pid == -1 {
		return make([]byte, 0)
	}
	return globals.MemUs.RAM[int(particion.Base):int(particion.Limite)]
}
func BuscarParticionPorPID(pid int) globals.Type_TablaParticiones {
	for _, particion := range globals.MemUs.TablaParticiones {
		if particion.Pid == pid {
			return particion
		}
	}
	return globals.Type_TablaParticiones{
		Pid: -1,
	}
}

// ------------- MANEJO MEMORIA SISTEMA --------------\\

func BuscarEstructuraProceso(pid int) int {
	for i, pcb := range globals.MemSis {
		if pcb.Pid == pid {
			return i
		}
	}
	return -1
}
func BuscarEstructuraHilo(i int, tid int) int {
	for j, tcb := range globals.MemSis[i].Hilos {
		if tcb.Tid == tid {
			return j
		}
	}
	return -1
}

func LeerArchivoPseudocodigo(filename string) []string {
	log.Println("Buscando archivo en: '../the-last-of-c-pruebas-main/" + filename + "'")
	bytes, err := os.ReadFile("../the-last-of-c-pruebas-main/" + filename)
	if err != nil {
		log.Println("Buscando archivo en: '/the-last-of-c-pruebas-main/" + filename + "'")
		bytes, err = os.ReadFile("/the-last-of-c-pruebas-main/" + filename)
		if err != nil {
			log.Println("Buscando archivo en: 'the-last-of-c-pruebas-main/" + filename + "'")
			bytes, err = os.ReadFile("the-last-of-c-pruebas-main/" + filename)
			if err != nil {
				log.Println("Buscando archivo en: Ruta Local Completa '")
				bytes, err = os.ReadFile("/home/utnso/tp-2024-2c-Sabados-cosmicos/the-last-of-c-pruebas-main/" + filename)

			}
		}
	}
	if err != nil {
		bytes = []byte("SET DX 0\nSET AX 1\nTHREAD_CREATE PLANI_THREAD 6\nSUM DX AX\nTHREAD_CREATE PLANI_THREAD 5\nSUM DX AX\nTHREAD_CREATE PLANI_THREAD 5\nSUM DX AX\nTHREAD_CREATE PLANI_THREAD 6\nSUM DX AX\nTHREAD_JOIN 4\nPROCESS_EXIT")
	}
	content := string(bytes)
	return strings.Split(content, "\n")
}
