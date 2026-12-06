package farmacias

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// MenuFarmacias controla la interaccion por consola
// del modulo de gestion de farmacias.
func MenuFarmacias(lector *bufio.Scanner) {

	for {
		fmt.Println("\n========== GESTION DE FARMACIAS ==========")
		fmt.Println("1. Registrar farmacia")
		fmt.Println("2. Consultar farmacias")
		fmt.Println("3. Modificar farmacia")
		fmt.Println("4. Desactivar farmacia")
		fmt.Println("5. Reactivar farmacia")
		fmt.Println("0. Volver al menu principal")
		fmt.Println("------------------------------------------")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

		if err != nil {
			fmt.Println("Debe ingresar una opcion numerica.")
			continue
		}

		switch opcion {
		case 1:
			registrarFarmaciaMenu(lector)

		case 2:
			mostrarFarmacias()

		case 3:
			modificarFarmaciaMenu(lector)

		case 4:
			cambiarEstadoFarmacia(lector, false)

		case 5:
			cambiarEstadoFarmacia(lector, true)

		case 0:
			fmt.Println("Regresando al menu principal...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// registrarFarmaciaMenu solicita los datos y registra una farmacia.
func registrarFarmaciaMenu(lector *bufio.Scanner) {

	fmt.Println("\n========== REGISTRAR FARMACIA ==========")

	fmt.Print("Nombre: ")
	if !lector.Scan() {
		return
	}
	nombre := strings.TrimSpace(lector.Text())

	fmt.Print("Direccion: ")
	if !lector.Scan() {
		return
	}
	direccion := strings.TrimSpace(lector.Text())

	fmt.Print("Ciudad: ")
	if !lector.Scan() {
		return
	}
	ciudad := strings.TrimSpace(lector.Text())

	farmacia, err := RegistrarFarmacia(nombre, direccion, ciudad)

	if err != nil {
		fmt.Println("Error al registrar la farmacia:", err)
		return
	}

	fmt.Println("\nFarmacia registrada correctamente.")
	fmt.Println("Identificador asignado:", farmacia.ID())
}

// mostrarFarmacias presenta todas las farmacias registradas.
func mostrarFarmacias() {

	fmt.Println("\n========== FARMACIAS REGISTRADAS ==========")

	lista := ListarFarmacias()

	if len(lista) == 0 {
		fmt.Println("No existen farmacias registradas.")
		return
	}

	for _, farmacia := range lista {

		estado := "Activa"

		if !farmacia.Activa() {
			estado = "Inactiva"
		}

		fmt.Println("------------------------------------------")
		fmt.Println("ID:", farmacia.ID())
		fmt.Println("Nombre:", farmacia.Nombre())
		fmt.Println("Direccion:", farmacia.Direccion())
		fmt.Println("Ciudad:", farmacia.Ciudad())
		fmt.Println("Estado:", estado)
	}

	fmt.Println("------------------------------------------")
}

// modificarFarmaciaMenu permite actualizar los datos de una farmacia.
func modificarFarmaciaMenu(lector *bufio.Scanner) {

	fmt.Println("\n========== MODIFICAR FARMACIA ==========")

	id, correcto := solicitarIDFarmacia(lector)
	if !correcto {
		return
	}

	farmacia, err := ObtenerFarmacia(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Deje un campo vacio si desea conservar su valor actual.")

	fmt.Println("Nombre actual:", farmacia.Nombre())
	fmt.Print("Nuevo nombre: ")

	if !lector.Scan() {
		return
	}
	nombre := strings.TrimSpace(lector.Text())

	fmt.Println("Direccion actual:", farmacia.Direccion())
	fmt.Print("Nueva direccion: ")

	if !lector.Scan() {
		return
	}
	direccion := strings.TrimSpace(lector.Text())

	fmt.Println("Ciudad actual:", farmacia.Ciudad())
	fmt.Print("Nueva ciudad: ")

	if !lector.Scan() {
		return
	}
	ciudad := strings.TrimSpace(lector.Text())

	// Solo modificamos los campos que recibieron un nuevo valor.
	if nombre != "" {
		if err := farmacia.SetNombre(nombre); err != nil {
			fmt.Println("Error al modificar el nombre:", err)
			return
		}
	}

	if direccion != "" {
		if err := farmacia.SetDireccion(direccion); err != nil {
			fmt.Println("Error al modificar la direccion:", err)
			return
		}
	}

	if ciudad != "" {
		if err := farmacia.SetCiudad(ciudad); err != nil {
			fmt.Println("Error al modificar la ciudad:", err)
			return
		}
	}

	if nombre == "" && direccion == "" && ciudad == "" {
		fmt.Println("No se realizaron cambios.")
		return
	}

	fmt.Println("Datos de la farmacia actualizados correctamente.")
}

// cambiarEstadoFarmacia permite desactivar o reactivar una farmacia.
func cambiarEstadoFarmacia(lector *bufio.Scanner, reactivar bool) {

	id, correcto := solicitarIDFarmacia(lector)
	if !correcto {
		return
	}

	farmacia, err := ObtenerFarmacia(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if reactivar {
		if farmacia.Activa() {
			fmt.Println("La farmacia ya se encuentra activa.")
			return
		}

		farmacia.Reactivar()
		fmt.Println("Farmacia reactivada correctamente.")

	} else {
		if !farmacia.Activa() {
			fmt.Println("La farmacia ya se encuentra desactivada.")
			return
		}

		farmacia.Desactivar()
		fmt.Println("Farmacia desactivada correctamente.")
	}
}

// solicitarIDFarmacia solicita y valida el identificador ingresado.
func solicitarIDFarmacia(lector *bufio.Scanner) (int, bool) {

	fmt.Print("Ingrese el ID de la farmacia: ")

	if !lector.Scan() {
		return 0, false
	}

	id, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

	if err != nil || id <= 0 {
		fmt.Println("Debe ingresar un identificador numerico valido.")
		return 0, false
	}

	return id, true
}
