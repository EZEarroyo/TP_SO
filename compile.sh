#!/bin/bash

# Función para obtener las IPs necesarias para un módulo
get_module_ips() {
    local module=$1
    declare -A ips

    case $module in
        "cpu")
            read -p "Ingrese IP de memoria [127.0.0.1]: " ip_memory
            read -p "Ingrese IP de kernel [127.0.0.1]: " ip_kernel

            ips["ip_memory"]=${ip_memory:-"127.0.0.1"}
            ips["ip_kernel"]=${ip_kernel:-"127.0.0.1"}
            ;;

        "filesystem")
            read -p "Ingrese IP de memoria [127.0.0.1]: " ip_memory
            ips["ip_memory"]=${ip_memory:-"127.0.0.1"}
            ;;

        "kernel")
            read -p "Ingrese IP de memoria [127.0.0.1]: " ip_memory
            read -p "Ingrese IP de CPU [127.0.0.1]: " ip_cpu

            ips["ip_memory"]=${ip_memory:-"127.0.0.1"}
            ips["ip_cpu"]=${ip_cpu:-"127.0.0.1"}
            ;;

        "memoria")
            read -p "Ingrese IP de kernel [127.0.0.1]: " ip_kernel
            read -p "Ingrese IP de CPU [127.0.0.1]: " ip_cpu
            read -p "Ingrese IP de filesystem [127.0.0.1]: " ip_filesystem

            ips["ip_kernel"]=${ip_kernel:-"127.0.0.1"}
            ips["ip_cpu"]=${ip_cpu:-"127.0.0.1"}
            ips["ip_filesystem"]=${ip_filesystem:-"127.0.0.1"}
            ;;
    esac

    echo "declare -A ips=($(for k in "${!ips[@]}"; do echo "[$k]='${ips[$k]}'"; done))"
}

# Función para actualizar un archivo de configuración con las IPs proporcionadas
update_config_file() {
    local module=$1
    local file=$2
    local ips_str=$3
    eval "$ips_str"

    echo "Actualizando $file"

    case $module in
        "cpu")
            sed -i "s/\"ip_memory\": \"[^\"]*\"/\"ip_memory\": \"${ips["ip_memory"]}\"/" "$file"
            sed -i "s/\"ip_kernel\": \"[^\"]*\"/\"ip_kernel\": \"${ips["ip_kernel"]}\"/" "$file"
            ;;

        "filesystem")
            sed -i "s/\"ip_memory\": \"[^\"]*\"/\"ip_memory\": \"${ips["ip_memory"]}\"/" "$file"
            ;;

        "kernel")
            sed -i "s/\"ip_memory\": \"[^\"]*\"/\"ip_memory\": \"${ips["ip_memory"]}\"/" "$file"
            sed -i "s/\"ip_cpu\": \"[^\"]*\"/\"ip_cpu\": \"${ips["ip_cpu"]}\"/" "$file"
            ;;

        "memoria")
            sed -i "s/\"ip_kernel\": \"[^\"]*\"/\"ip_kernel\": \"${ips["ip_kernel"]}\"/" "$file"
            sed -i "s/\"ip_cpu\": \"[^\"]*\"/\"ip_cpu\": \"${ips["ip_cpu"]}\"/" "$file"
            sed -i "s/\"ip_filesystem\": \"[^\"]*\"/\"ip_filesystem\": \"${ips["ip_filesystem"]}\"/" "$file"
            ;;
    esac
}

# Función para modificar todas las configuraciones de un módulo
update_all_configs() {
    local module=$1

    # Obtener las IPs una sola vez
    local ips_str
    ips_str=$(get_module_ips "$module")

    # Actualizar config.json principal
    if [ -f "$module/config.json" ]; then
        update_config_file "$module" "$module/config.json" "$ips_str"
    fi

    # Actualizar todos los archivos de configuración en /configs
    if [ -d "$module/configs" ]; then
        for config_file in "$module/configs"/*.config.json; do
            if [ -f "$config_file" ]; then
                update_config_file "$module" "$config_file" "$ips_str"
            fi
        done
    fi
}

# Función para compilar un módulo específico
compile_module() {
    local module=$1
    echo "Compilando módulo $module..."

    # Verificar que el directorio existe
    if [ ! -d "$module" ]; then
        echo "Error: No se encuentra el directorio $module"
        return 1
    fi

    update_all_configs "$module"
    cd "$module" || return 1

    # Verificar que existe go.mod
    if [ ! -f "go.mod" ]; then
        echo "Error: No se encuentra go.mod en $module"
        cd ..
        return 1
    fi

    go build
    local build_status=$?

    if [ $build_status -eq 0 ]; then
        echo "✓ Módulo $module compilado exitosamente"
    else
        echo "✗ Error compilando módulo $module"
    fi

    cd ..
    return $build_status
}

# Función para mostrar el menú de compilación
show_compile_menu() {
    clear
    echo "==================================="
    echo "       Menu de Compilación"
    echo "==================================="
    echo "1. Compilar CPU"
    echo "2. Compilar KERNEL"
    echo "3. Compilar MEMORIA"
    echo "4. Compilar FILESYSTEM"
    echo "0. Volver"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Función para manejar las opciones de compilación
handle_compile() {
    while true; do
        show_compile_menu
        read -r opt
        case $opt in
            1)
                compile_module "cpu"
                read -p "Presione Enter para continuar..."
                ;;
            2)
                compile_module "kernel"
                read -p "Presione Enter para continuar..."
                ;;
            3)
                compile_module "memoria"
                read -p "Presione Enter para continuar..."
                ;;
            4)
                compile_module "filesystem"
                read -p "Presione Enter para continuar..."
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
        read -r opt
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
        read -r opt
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
        read -r opt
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
        read -r opt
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

# Función para mostrar el menú principal
show_menu() {
    clear
    echo "==================================="
    echo "       Menu Principal"
    echo "==================================="
    echo "1. Compilar módulos"
    echo "2. Ejecutar pruebas"
    echo "0. Salir"
    echo "==================================="
    echo -n "Seleccione una opción: "
}

# Bucle principal del menú
while true; do
    show_menu
    read -r opt
    case $opt in
        1)
            handle_compile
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