package auditoria

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/resultados"
)

// MenuAuditoria presenta las opciones del modulo de auditoria.
func MenuAuditoria(
	lector *bufio.Scanner,
	nombreAuditor string,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) {

	for {
		fmt.Println("\n========== MODULO DE AUDITORIA ==========")
		fmt.Println("1. Realizar auditoria")
		fmt.Println("0. Volver al menu principal")
		fmt.Println("-----------------------------------------")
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
			realizarAuditoriaMenu(
				lector,
				nombreAuditor,
				repositorioFarmacias,
				repositorioAsignaciones,
				repositorioResultados,
			)

		case 0:
			fmt.Println("Regresando al menu principal...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// realizarAuditoriaMenu controla el proceso de auditoria por consola.
func realizarAuditoriaMenu(
	lector *bufio.Scanner,
	nombreAuditor string,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) {

	fmt.Println("\n========== NUEVA AUDITORIA ==========")

	// Mostramos las farmacias registradas.
	lista := repositorioFarmacias.Listar()

	if len(lista) == 0 {
		fmt.Println("No existen farmacias registradas.")
		return
	}

	fmt.Println("\nFarmacias disponibles:")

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

	// Solicitamos el ID de la farmacia.
	fmt.Print("\nIngrese el ID de la farmacia que desea auditar: ")

	if !lector.Scan() {
		return
	}

	idFarmacia, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

	if err != nil || idFarmacia <= 0 {
		fmt.Println("Debe ingresar un ID de farmacia valido.")
		return
	}

	// Obtenemos los productos activos que deben evaluarse.
	productos, err := ObtenerProductosEvaluables(
		idFarmacia,
		repositorioFarmacias,
		repositorioAsignaciones,
	)

	if err != nil {
		fmt.Println("No se puede realizar la auditoria:", err)
		return
	}

	fmt.Println("\n========================================")
	fmt.Println("          EVALUACION DE PRODUCTOS")
	fmt.Println("========================================")

	fmt.Printf("Auditor: %s\n", nombreAuditor)

	// Creamos un mapa para almacenar las respuestas.
	respuestas := make(map[string]bool)

	// Recorremos los productos que deben auditarse.
	for i, producto := range productos {

		fmt.Println("\n----------------------------------------")
		fmt.Printf("Producto %d de %d\n", i+1, len(productos))
		fmt.Println("Codigo:", producto.Codigo())
		fmt.Println("Nombre:", producto.Nombre())
		fmt.Println("Categoria:", producto.Categoria())
		fmt.Printf("Precio: $%.2f\n", producto.Precio())

		// Solicitamos si el producto fue encontrado.
		for {

			fmt.Print("¿Se encontro el producto? (S/N): ")

			if !lector.Scan() {
				return
			}

			respuesta := strings.ToUpper(strings.TrimSpace(lector.Text()))

			if respuesta == "S" {
				respuestas[producto.Codigo()] = true
				break
			}

			if respuesta == "N" {
				respuestas[producto.Codigo()] = false
				break
			}

			fmt.Println("Respuesta no valida. Ingrese S o N.")
		}
	}

	// Registramos la auditoria con todas las respuestas.
	auditoriaRegistrada, err := RegistrarAuditoria(
		idFarmacia,
		nombreAuditor,
		respuestas,
		repositorioFarmacias,
		repositorioAsignaciones,
		repositorioResultados,
	)

	if err != nil {
		fmt.Println("Error al registrar la auditoria:", err)
		return
	}

	// Mostramos el resumen de la auditoria.
	mostrarResumenAuditoria(auditoriaRegistrada)
}

// mostrarResumenAuditoria presenta los resultados de la auditoria realizada.
func mostrarResumenAuditoria(auditoriaRegistrada *resultados.Auditoria) {

	fmt.Println("\n========================================")
	fmt.Println("          RESUMEN DE AUDITORIA")
	fmt.Println("========================================")

	fmt.Println("ID de auditoria:", auditoriaRegistrada.ID())
	fmt.Println("Farmacia:", auditoriaRegistrada.NombreFarmacia())
	fmt.Println("Auditor:", auditoriaRegistrada.NombreAuditor())
	fmt.Println("Fecha:", auditoriaRegistrada.Fecha().Format("02/01/2006 15:04:05"))

	detalles := auditoriaRegistrada.Detalles()

	encontrados := 0
	noEncontrados := 0

	fmt.Println("\nResultados:")

	for _, detalle := range detalles {

		estado := "No encontrado"

		if detalle.Encontrado() {
			estado = "Encontrado"
			encontrados++
		} else {
			noEncontrados++
		}

		fmt.Printf("- %s | %s | %s\n",
			detalle.Codigo(),
			detalle.Nombre(),
			estado,
		)
	}

	fmt.Println("\n========== ESTADISTICAS ==========")
	fmt.Println("Total evaluados:", len(detalles))
	fmt.Println("Encontrados:", encontrados)
	fmt.Println("No encontrados:", noEncontrados)

	porcentaje := float64(encontrados) / float64(len(detalles)) * 100

	fmt.Printf("Porcentaje de cumplimiento: %.2f%%\n", porcentaje)

	fmt.Println("========================================")
}
