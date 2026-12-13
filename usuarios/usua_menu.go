package usuarios

import (
	"bufio"
	"fmt"
	"strings"
)

// MenuUsuarios presenta las opciones de gestion de usuarios.
func MenuUsuarios(
	lector *bufio.Scanner,
	repositorio *RepositorioUsuarios,
) {

	for {
		fmt.Println("\n========== GESTION DE USUARIOS ==========")
		fmt.Println("1. Registrar usuario")
		fmt.Println("2. Listar usuarios")
		fmt.Println("3. Consultar usuario")
		fmt.Println("4. Modificar nombre")
		fmt.Println("5. Cambiar contrasena")
		fmt.Println("0. Volver al menu principal")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion := strings.TrimSpace(lector.Text())

		switch opcion {
		case "1":
			registrarUsuarioMenu(lector, repositorio)

		case "2":
			mostrarUsuarios(repositorio)

		case "3":
			consultarUsuarioMenu(lector, repositorio)

		case "4":
			modificarNombreMenu(lector, repositorio)

		case "5":
			cambiarPasswordMenu(lector, repositorio)

		case "0":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// registrarUsuarioMenu solicita los datos para crear un usuario.
func registrarUsuarioMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioUsuarios,
) {

	fmt.Println("\n========== REGISTRAR USUARIO ==========")

	fmt.Print("Nombre de usuario: ")
	if !lector.Scan() {
		return
	}
	username := strings.TrimSpace(lector.Text())

	fmt.Print("Contrasena: ")
	if !lector.Scan() {
		return
	}
	password := lector.Text()

	fmt.Print("Nombre completo: ")
	if !lector.Scan() {
		return
	}
	nombre := lector.Text()

	fmt.Println("\nRoles disponibles:")
	fmt.Println("1. Administrador")
	fmt.Println("2. Auditor")
	fmt.Print("Seleccione el rol: ")

	if !lector.Scan() {
		return
	}

	var rol string

	switch strings.TrimSpace(lector.Text()) {
	case "1":
		rol = "Administrador"
	case "2":
		rol = "Auditor"
	default:
		fmt.Println("El rol seleccionado no es valido.")
		return
	}

	err := repositorio.RegistrarUsuario(username, password, nombre, rol)

	if err != nil {
		fmt.Println("Error al registrar usuario:", err)
		return
	}

	fmt.Println("Usuario registrado correctamente.")
}

// mostrarUsuarios presenta los usuarios sin mostrar sus contrasenas.
func mostrarUsuarios(repositorio *RepositorioUsuarios) {

	lista := repositorio.ListarUsuarios()

	fmt.Println("\n========== USUARIOS REGISTRADOS ==========")

	for _, usuario := range lista {
		fmt.Printf("\nUsuario: %s\n", usuario.Username())
		fmt.Printf("Nombre: %s\n", usuario.Nombre())
		fmt.Printf("Rol: %s\n", usuario.Rol())
	}

	fmt.Printf("\nTotal de usuarios: %d\n", len(lista))
}

// consultarUsuarioMenu busca y muestra un usuario especifico.
func consultarUsuarioMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioUsuarios,
) {

	fmt.Print("\nIngrese el nombre de usuario: ")

	if !lector.Scan() {
		return
	}

	username := lector.Text()

	usuario, err := repositorio.ObtenerUsuario(username)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\n========== DATOS DEL USUARIO ==========")
	fmt.Printf("Usuario: %s\n", usuario.Username())
	fmt.Printf("Nombre: %s\n", usuario.Nombre())
	fmt.Printf("Rol: %s\n", usuario.Rol())
}

// modificarNombreMenu permite actualizar el nombre de un usuario.
func modificarNombreMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioUsuarios,
) {

	fmt.Print("\nIngrese el nombre de usuario: ")

	if !lector.Scan() {
		return
	}

	username := lector.Text()

	fmt.Print("Ingrese el nuevo nombre completo: ")

	if !lector.Scan() {
		return
	}

	nuevoNombre := lector.Text()

	err := repositorio.ModificarNombreUsuario(username, nuevoNombre)

	if err != nil {
		fmt.Println("Error al modificar el nombre:", err)
		return
	}

	fmt.Println("Nombre actualizado correctamente.")
}

// cambiarPasswordMenu permite actualizar la contrasena.
func cambiarPasswordMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioUsuarios,
) {

	fmt.Print("\nIngrese el nombre de usuario: ")

	if !lector.Scan() {
		return
	}

	username := lector.Text()

	fmt.Print("Ingrese la nueva contrasena: ")

	if !lector.Scan() {
		return
	}

	nuevaPassword := lector.Text()

	err := repositorio.CambiarPasswordUsuario(username, nuevaPassword)

	if err != nil {
		fmt.Println("Error al cambiar la contrasena:", err)
		return
	}

	fmt.Println("Contrasena actualizada correctamente.")
}
