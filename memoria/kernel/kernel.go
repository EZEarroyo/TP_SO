package kernel

import (
	"github.com/sisoputnfrba/tp-golang/memoria/funcs"
	"github.com/sisoputnfrba/tp-golang/memoria/globals"
)

func ChequearEspacio(tamanio int) bool {
	return true
}

func LiberarPcb(pid int) bool {
	Pcb := funcs.BuscarPcb(pid)
	for i := 0; i < len(Pcb.Hilos); i++ {
		LiberarEstructurasHilo(pid, i)
	}
	if globals.Config.Scheme == "FIJAS" {

	} else {

	}

	/*
		Finalización de proceso
		- El módulo Memoria, al ser finalizado un proceso, debe liberar su espacio de memoria marcando la partición ocupada por ese proceso como libre.
		No es requerido sobreescribir el contenido de la partición. Así mismo, debe eliminar las estructuras correspondientes de Memoria del Sistema.
		- Solo para el esquema de Particiones Dinámicas, en caso de que la partición liberada tenga particiones libres aledañas,
		las mismas deberán consolidarse en una única nueva partición libre, como se ve en el siguiente ejemplo:

	*/
	return true
}

func LiberarEstructurasHilo(pid int, tid int) bool {

	/*
		Finalización de hilo
			Al momento de recibir la finalización de un hilo, se deben eliminar sus estructuras correspondientes en Memoria del Sistema
			y responder como OK.
	*/
	return true
}
