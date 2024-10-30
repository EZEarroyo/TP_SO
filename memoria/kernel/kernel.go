package kernel

import "github.com/sisoputnfrba/tp-golang/memoria/globals"

func ChequearEspacio(tamanio int) bool {
	return true
}

func LiberarPcb(pcb *globals.PcbAlmacenado) bool {
	// liberar el pcb en la memoria
	if globals.Config.Scheme == "FIJAS" {

	} else {

	}

	ok := true // Ok vendria a ser si salio todo bien
	return ok

	/*
		Finalización de proceso
		- El módulo Memoria, al ser finalizado un proceso, debe liberar su espacio de memoria marcando la partición ocupada por ese proceso como libre.
			No es requerido sobreescribir el contenido de la partición. Así mismo, debe eliminar las estructuras correspondientes de Memoria del Sistema.
		- Solo para el esquema de Particiones Dinámicas, en caso de que la partición liberada tenga particiones libres aledañas,
			las mismas deberán consolidarse en una única nueva partición libre, como se ve en el siguiente ejemplo:

	*/
}
