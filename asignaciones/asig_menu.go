package asignaciones

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
)

// MenuAsignaciones controla la interaccion por consola
// del modulo de asignacion de productos.
func MenuAsignaciones(lector *bufio.Scanner) {

	for {
		fmt.Println("\n========== ASIGNACION DE PRODUCTOS ==========")
		fmt.Println("1. Asignar producto a farmacia")
		fmt.Println("2. Consultar productos asignados")
		fmt.Println("3. Retirar producto de una farmacia")
		fmt.Println("0. Volver al menu principal")
		fmt.Println("---------------------------------------------")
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
			asignarProductoMenu(lector)

		case 2:
			consultarAsignacionesMenu(lector)

		case 3:
			retirarProductoMenu(lector)

		case 0:
			fmt.Println("Regresando al menu principal...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// asignarProductoMenu solicita una farmacia y un producto para relacionarlos.
func asignarProductoMenu(lector *bufio.Scanner) {

	fmt.Println("\n========== ASIGNAR PRODUCTO ==========")

	mostrarFarmaciasDisponibles()
	fmt.Println()
	mostrarProductosDisponibles()

	idFarmacia, correcto := solicitarIDAsignacion(lector)
	if !correcto {
		return
	}

	fmt.Print("Ingrese el codigo del producto: ")

	if !lector.Scan() {
		return
	}

	codigo := strings.TrimSpace(lector.Text())

	err := AsignarProducto(idFarmacia, codigo)

	if err != nil {
		fmt.Println("Error al realizar la asignacion:", err)
		return
	}

	fmt.Println("Producto asignado correctamente.")
}

// consultarAsignacionesMenu presenta los productos de una farmacia.
func consultarAsignacionesMenu(lector *bufio.Scanner) {

	fmt.Println("\n========== CONSULTAR ASIGNACIONES ==========")

	idFarmacia, correcto := solicitarIDAsignacion(lector)
	if !correcto {
		return
	}

	farmacia, err := farmacias.ObtenerFarmacia(idFarmacia)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	codigos, err := ObtenerCodigosAsignados(idFarmacia)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\nFarmacia:", farmacia.Nombre())
	fmt.Println("ID:", farmacia.ID())

	if !farmacia.Activa() {
		fmt.Println("Estado: Inactiva")
	}

	if len(codigos) == 0 {
		fmt.Println("Esta farmacia no tiene productos asignados.")
		return
	}

	fmt.Println("\nProductos asignados:")

	for _, codigo := range codigos {

		producto, err := catalogo.ObtenerProducto(codigo)

		if err != nil {
			fmt.Println("-", codigo, "(producto no disponible en el catalogo)")
			continue
		}

		estado := "Activo"

		if !producto.Activo() {
			estado = "Inactivo"
		}

		fmt.Printf("- %s | %s | $%.2f | %s\n",
			producto.Codigo(),
			producto.Nombre(),
			producto.Precio(),
			estado,
		)
	}
}

// retirarProductoMenu elimina la relacion entre una farmacia y un producto.
func retirarProductoMenu(lector *bufio.Scanner) {

	fmt.Println("\n========== RETIRAR PRODUCTO ==========")

	idFarmacia, correcto := solicitarIDAsignacion(lector)
	if !correcto {
		return
	}

	fmt.Print("Ingrese el codigo del producto que desea retirar: ")

	if !lector.Scan() {
		return
	}

	codigo := strings.TrimSpace(lector.Text())

	err := RetirarProducto(idFarmacia, codigo)

	if err != nil {
		fmt.Println("Error al retirar el producto:", err)
		return
	}

	fmt.Println("Producto retirado de la farmacia correctamente.")
}

// mostrarFarmaciasDisponibles presenta las farmacias registradas.
func mostrarFarmaciasDisponibles() {

	fmt.Println("\n========== FARMACIAS DISPONIBLES ==========")

	lista := farmacias.ListarFarmacias()

	if len(lista) == 0 {
		fmt.Println("No existen farmacias registradas.")
		return
	}

	for _, farmacia := range lista {

		estado := "Activa"

		if !farmacia.Activa() {
			estado = "Inactiva"
		}

		fmt.Printf("ID: %d | %s | %s\n",
			farmacia.ID(),
			farmacia.Nombre(),
			estado,
		)
	}
}

// mostrarProductosDisponibles presenta los productos registrados.
func mostrarProductosDisponibles() {

	fmt.Println("========== PRODUCTOS DEL CATALOGO ==========")

	lista := catalogo.ListarProductos()

	if len(lista) == 0 {
		fmt.Println("No existen productos registrados.")
		return
	}

	for _, producto := range lista {

		estado := "Activo"

		if !producto.Activo() {
			estado = "Inactivo"
		}

		fmt.Printf("%s | %s | $%.2f | %s\n",
			producto.Codigo(),
			producto.Nombre(),
			producto.Precio(),
			estado,
		)
	}
}

// solicitarIDAsignacion solicita el identificador de una farmacia.
func solicitarIDAsignacion(lector *bufio.Scanner) (int, bool) {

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
