#!/bin/bash

# Función para mostrar el menú principal
show_menu() {
    clear
    echo "==================================="
    echo "       Menu de Compilación"
    echo "==================================="
    echo "1. Compilar módulos"
    echo "2. Ejecutar pruebas"
    echo "0. Salir"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para mostrar el menú de pruebas
show_tests_menu() {
    clear
    echo "==================================="
    echo "       Menu de Pruebas"
    echo "==================================="
    echo "1. Planificación"
    echo "2. Race condition"
    echo "3. Particiones fijas"
    echo "4. Particiones dinámicas"
    echo "5. Fibonacci sequence"
    echo "6. Stress"
    echo "0. Volver"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para mostrar el menú de planificación
show_planning_menu() {
    clear
    echo "==================================="
    echo "    Algoritmos de Planificación"
    echo "==================================="
    echo "1. FIFO"
    echo "2. PRIORIDADES"
    echo "3. CMN"
    echo "0. Volver"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para mostrar el menú de race condition
show_race_menu() {
    clear
    echo "==================================="
    echo "        Race Condition"
    echo "==================================="
    echo "1. QUANTUM 3750"
    echo "2. QUANTUM 750"
    echo "0. Volver"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para mostrar el menú de particiones fijas
show_fixed_partitions_menu() {
    clear
    echo "==================================="
    echo "       Particiones Fijas"
    echo "==================================="
    echo "1. FIRST"
    echo "2. BEST"
    echo "3. WORST"
    echo "0. Volver"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para compilar un módulo específico
compile_module() {
    local module=$1
    echo "Compilando módulo $module..."
    cd $module
    go build
    if [ $? -eq 0 ]; then
        echo "✓ Módulo $module compilado exitosamente"
    else
        echo "✗ Error compilando módulo $module"
        exit 1
    fi
    cd ..
}

# Función para compilar todos los módulos
compile_all_modules() {
    echo "Iniciando compilación de todos los módulos..."
    echo

    for module in cpu filesystem kernel memoria; do
        compile_module $module
    done

    echo
    echo "Compilación completada."
    echo "Los ejecutables se encuentran en el directorio de cada módulo."
    echo
    read -p "Presione Enter para continuar..."
}

# Función para ejecutar módulos en nuevas terminales
run_modules() {
    local test_name=$1
    local kernel_args=$2
    local memoria_variant=$3

    # Filesystem
    gnome-terminal -- bash -c "cd filesystem && ./filesystem $test_name; exec bash"
    sleep 1

    # Memoria
    if [ -n "$memoria_variant" ]; then
        gnome-terminal -- bash -c "cd memoria && ./memoria $test_name $memoria_variant; exec bash"
    else
        gnome-terminal -- bash -c "cd memoria && ./memoria $test_name; exec bash"
    fi
    sleep 1

    # CPU
    gnome-terminal -- bash -c "cd cpu && ./cpu $test_name; exec bash"
    sleep 1

    # Kernel
    gnome-terminal -- bash -c "cd kernel && ./kernel $kernel_args; exec bash"
}

# Función para manejar la planificación
handle_planning() {
    while true; do
        show_planning_menu
        read opt
        case $opt in
            1)
                run_modules "planificacion" "PLANI_PROC 32 0 planificacion FIFO"
                ;;
            2)
                run_modules "planificacion" "PLANI_PROC 32 0 planificacion PRIORIDADES"
                ;;
            3)
                run_modules "planificacion" "PLANI_PROC 32 0 planificacion CMN"
                ;;
            0)
                return
                ;;
            *)
                echo "Opción inválida"
                read -p "Presione Enter para continuar..."
                ;;
        esac
    done
}

# Función para manejar race condition
handle_race_condition() {
    while true; do
        show_race_menu
        read opt
        case $opt in
            1)
                run_modules "race_condition" "RECURSOS_MUTEX_PROC 32 0 race_condition Q3750"
                ;;
            2)
                run_modules "race_condition" "RECURSOS_MUTEX_PROC 32 0 race_condition Q750"
                ;;
            0)
                return
                ;;
            *)
                echo "Opción inválida"
                read -p "Presione Enter para continuar..."
                ;;
        esac
    done
}

# Función para manejar particiones fijas
handle_fixed_partitions() {
    while true; do
        show_fixed_partitions_menu
        read opt
        case $opt in
            1)
                run_modules "particiones_fijas" "MEM_FIJA_BASE 12 0 particiones_fijas" "FIRST"
                ;;
            2)
                run_modules "particiones_fijas" "MEM_FIJA_BASE 12 0 particiones_fijas" "BEST"
                ;;
            3)
                run_modules "particiones_fijas" "MEM_FIJA_BASE 12 0 particiones_fijas" "WORST"
                ;;
            0)
                return
                ;;
            *)
                echo "Opción inválida"
                read -p "Presione Enter para continuar..."
                ;;
        esac
    done
}

# Función para manejar el menú de pruebas
handle_tests() {
    while true; do
        show_tests_menu
        read opt
        case $opt in
            1)
                handle_planning
                ;;
            2)
                handle_race_condition
                ;;
            3)
                handle_fixed_partitions
                ;;
            4)
                run_modules "particiones_dinamicas" "MEM_DINAMICA_BASE 128 0 particiones_dinamicas"
                ;;
            5)
                run_modules "fs_fibonacci" "PRUEBA_FS 0 0 fs_fibonacci"
                ;;
            6)
                run_modules "stress" "THE_EMPTINESS_MACHINE 16 0 stress"
                ;;
            0)
                return
                ;;
            *)
                echo "Opción inválida"
                read -p "Presione Enter para continuar..."
                ;;
        esac
    done
}

# Bucle principal del menú
while true; do
    show_menu
    read opt

    case $opt in
        1)
            compile_all_modules
            ;;
        2)
            handle_tests
            ;;
        0)
            echo "Saliendo..."
            exit 0
            ;;
        *)
            echo "Opción inválida"
            read -p "Presione Enter para continuar..."
            ;;
    esac
done