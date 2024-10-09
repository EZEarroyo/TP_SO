package Planificador

/*
import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"github.com/sisoputnfrba/tp-golang/kernel/globals"
	"github.com/sisoputnfrba/tp-golang/utils/commons"
)

func CrearProceso(prioridad int) {
	nuevoProceso := new(globalvar.NewProc)
	nuevoProceso.Pcb.Pid := ContProcesos
	nuevoProceso.Prioridad := prioridad
	globalvar.ContProcesos++
	globalvar.ColaNew = append(globalvar.ColaNew, nuevoProceso
	log.Printf("Se crea el Pid %d en NEW", nuevoProceso.Pcb.pid)
	globals.HayPcbEnColaNew <- 1
}
func planificadorLargoPlazo() {
    for {
        <-globals.HayPcbEnColaNew // Espera a recibir una señal de que hay un PCB en NEW
        fmt.Println("Hay PCBs en NEW, procesando...")

        for len(globalvar.ColaNew) > 0 {
            proceso := globalvar.ColaNew[0]
			globalvar.ColaNew = globalvar.ColaNew[1:]
            if SolicitarMemoria() {
                globals.CrearHilo(0,proceso.Prioridad,proceso.Pcb) // Crear TID 0
                fmt.Printf("Proceso PID %d creado y en READY\n", proceso.Pcb.Pid)
            } else {
                fmt.Println("No hay suficiente memoria, esperando finalización de otro proceso...")
                globalvar.ColaNew = append(globalvar.ColaNew, proceso)
                break
            }
        }
    }
}*/
