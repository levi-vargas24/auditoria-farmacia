package main

import (
	"bufio"   //nos permite recibir información desde el teclado
	"fmt"     //mostrar mensajes y resuktados en pantalla
	"os"      //nos permite leer la informacion ingresada
	"strconv" //conversor de datos para interpretar las opciones del menú como numeros
	"strings" //manipulacion de textos que nos permite que se escriba accidentalmente espacios al inicio y final

	// y provoquen problemas
	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/auditoria"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/reportes"
	"auditoria-farmacia/resultados"
	"auditoria-farmacia/usuarios"
)

// Funcion principal del sistema.
// Primero solicita las credenciales y despues dirige al usuario segun su rol.

func main() {
	lector := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n========================================")
		fmt.Println("       SISTEMA DE AUDITORIAS")
		fmt.Println("             FARMACEUTICAS")
		fmt.Println("========================================")
		fmt.Println("             INICIO DE SESION")
		fmt.Println("----------------------------------------")
		fmt.Println("1. Iniciar sesion")
		fmt.Println("0. Salir del sistema")
		fmt.Println("----------------------------------------")
		fmt.Print("Seleccione una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			iniciarSesion(lector)

		case 0:
			fmt.Println("\nGracias por utilizar el sistema.")
			fmt.Println("Cerrando programa...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func iniciarSesion(lector *bufio.Scanner) {
	fmt.Println("\n========== INICIO DE SESION ==========")

	fmt.Print("Usuario: ")
	if !lector.Scan() {
		return
	}
	username := strings.TrimSpace(lector.Text())

	fmt.Print("Contrasena: ")
	if !lector.Scan() {
		return
	}
	password := lector.Text()

	usuario, valido := usuarios.Autenticar(username, password)

	if !valido {
		fmt.Println("\nCredenciales incorrectas.")
		return
	}

	fmt.Println("\nAcceso autorizado.")
	fmt.Println("Bienvenido:", usuario.Nombre)

	switch usuario.Rol {
	case "Administrador":
		menuAdministrador(lector)

	case "Auditor":
		menuAuditor(lector)

	default:
		fmt.Println("El usuario no tiene un rol valido.")
	}
}

// Lee una opcion de la consola y la convierte a numero entero.
func leerOpcion(lector *bufio.Scanner) int {
	if !lector.Scan() {
		return 0
	}

	opcion, err := strconv.Atoi(strings.TrimSpace(lector.Text()))
	if err != nil {
		return -1
	}

	return opcion
}

// Menu del administrador.
func menuAdministrador(lector *bufio.Scanner) {
	for {
		fmt.Println("\n========== MENU ADMINISTRADOR ==========")
		fmt.Println("1. Gestion de usuarios")
		fmt.Println("2. Gestion de farmacias")
		fmt.Println("3. Gestion del catalogo de productos")
		fmt.Println("4. Asignacion de productos")
		fmt.Println("5. Historial de auditorias")
		fmt.Println("6. Reportes")
		fmt.Println("0. Cerrar sesion")
		fmt.Println("----------------------------------------")
		fmt.Print("Ingrese una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			usuarios.MostrarMensaje()
		case 2:
			farmacias.MostrarMensaje()
		case 3:
			catalogo.MostrarMensaje()
		case 4:
			asignaciones.MostrarMensaje()
		case 5:
			resultados.MostrarMensaje()
		case 6:
			reportes.MostrarMensaje()
		case 0:
			fmt.Println("Cerrando sesion...")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// Menu del auditor.
func menuAuditor(lector *bufio.Scanner) {
	for {
		fmt.Println("\n========== MENU AUDITOR ==========")
		fmt.Println("1. Realizar auditoria")
		fmt.Println("2. Consultar catalogo de productos")
		fmt.Println("0. Cerrar sesion")
		fmt.Println("----------------------------------")
		fmt.Print("Ingrese una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			auditoria.MostrarMensaje()
		case 2:
			catalogo.MostrarMensaje()
		case 0:
			fmt.Println("Cerrando sesion...")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
