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
func MenuAsignaciones(
	lector *bufio.Scanner,
	repositorio *RepositorioAsignaciones,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
) {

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
			asignarProductoMenu(
				lector,
				repositorio,
				repositorioFarmacias,
				repositorioCatalogo,
			)

		case 2:
			consultarAsignacionesMenu(
				lector,
				repositorio,
				repositorioFarmacias,
				repositorioCatalogo,
			)

		case 3:
			retirarProductoMenu(lector, repositorio)

		case 0:
			fmt.Println("Regresando al menu principal...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// asignarProductoMenu solicita una farmacia y un producto.
func asignarProductoMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioAsignaciones,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
) {

	fmt.Println("\n========== ASIGNAR PRODUCTO ==========")

	mostrarFarmaciasDisponibles(repositorioFarmacias)
	fmt.Println()
	mostrarProductosDisponibles(repositorioCatalogo)

	idFarmacia, correcto := solicitarIDAsignacion(lector)
	if !correcto {
		return
	}

	fmt.Print("Ingrese el codigo del producto: ")

	if !lector.Scan() {
		return
	}

	codigo := strings.TrimSpace(lector.Text())

	err := repositorio.Asignar(idFarmacia, codigo)

	if err != nil {
		fmt.Println("Error al realizar la asignacion:", err)
		return
	}

	fmt.Println("Producto asignado correctamente.")
}

// consultarAsignacionesMenu presenta los productos de una farmacia.
func consultarAsignacionesMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioAsignaciones,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
) {

	fmt.Println("\n========== CONSULTAR ASIGNACIONES ==========")

	idFarmacia, correcto := solicitarIDAsignacion(lector)
	if !correcto {
		return
	}

	farmacia, err := repositorioFarmacias.Obtener(idFarmacia)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	codigos, err := repositorio.ListarCodigos(idFarmacia)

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

		producto, err := repositorioCatalogo.Obtener(codigo)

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

// retirarProductoMenu elimina la relacion entre farmacia y producto.
func retirarProductoMenu(
	lector *bufio.Scanner,
	repositorio *RepositorioAsignaciones,
) {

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

	err := repositorio.Retirar(idFarmacia, codigo)

	if err != nil {
		fmt.Println("Error al retirar el producto:", err)
		return
	}

	fmt.Println("Producto retirado de la farmacia correctamente.")
}

// mostrarFarmaciasDisponibles presenta las farmacias registradas.
func mostrarFarmaciasDisponibles(repositorio *farmacias.RepositorioFarmacias) {

	fmt.Println("\n========== FARMACIAS DISPONIBLES ==========")

	lista := repositorio.Listar()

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
func mostrarProductosDisponibles(repositorioCatalogo *catalogo.RepositorioCatalogo) {

	fmt.Println("========== PRODUCTOS DEL CATALOGO ==========")

	lista := repositorioCatalogo.Listar()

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
