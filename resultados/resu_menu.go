package resultados

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// MenuHistorial permite al administrador consultar las auditorias registradas.
func MenuHistorial(
	lector *bufio.Scanner,
	repositorio *RepositorioResultados,
) {
	for {
		fmt.Println("\n========== HISTORIAL DE AUDITORIAS ==========")
		fmt.Println("1. Listar auditorias")
		fmt.Println("2. Consultar detalle de auditoria")
		fmt.Println("0. Volver al menu principal")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion := strings.TrimSpace(lector.Text())

		switch opcion {
		case "1":
			mostrarHistorial(repositorio)

		case "2":
			consultarDetalleAuditoria(lector, repositorio)

		case "0":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// mostrarHistorial presenta todas las auditorias registradas.
func mostrarHistorial(repositorio *RepositorioResultados) {
	auditorias := repositorio.ListarAuditorias()

	if len(auditorias) == 0 {
		fmt.Println("\nNo existen auditorias registradas.")
		return
	}

	fmt.Println("\n========== AUDITORIAS REGISTRADAS ==========")

	for _, auditoria := range auditorias {
		fmt.Printf("\nID: %d\n", auditoria.ID())
		fmt.Printf("Farmacia: %s\n", auditoria.NombreFarmacia())
		fmt.Printf("Auditor: %s\n", auditoria.NombreAuditor())
		fmt.Printf("Fecha: %s\n", auditoria.Fecha().Format("02/01/2006 15:04:05"))
		fmt.Printf("Productos evaluados: %d\n", len(auditoria.Detalles()))
	}
}

// consultarDetalleAuditoria permite consultar una auditoria por su ID.
func consultarDetalleAuditoria(
	lector *bufio.Scanner,
	repositorio *RepositorioResultados,
) {
	fmt.Print("\nIngrese el ID de la auditoria: ")

	if !lector.Scan() {
		return
	}

	id, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

	if err != nil || id <= 0 {
		fmt.Println("Debe ingresar un ID valido.")
		return
	}

	auditoria, err := repositorio.ObtenerAuditoria(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	mostrarDetalleAuditoria(auditoria)
}

// mostrarDetalleAuditoria presenta los resultados individuales.
func mostrarDetalleAuditoria(auditoria *Auditoria) {
	fmt.Println("\n========== DETALLE DE AUDITORIA ==========")
	fmt.Printf("ID: %d\n", auditoria.ID())
	fmt.Printf("Farmacia: %s\n", auditoria.NombreFarmacia())
	fmt.Printf("Auditor: %s\n", auditoria.NombreAuditor())
	fmt.Printf("Fecha: %s\n", auditoria.Fecha().Format("02/01/2006 15:04:05"))

	detalles := auditoria.Detalles()

	encontrados := 0
	noEncontrados := 0

	fmt.Println("\n---------- PRODUCTOS EVALUADOS ----------")

	for _, detalle := range detalles {
		if detalle.Encontrado() {
			fmt.Printf("%s - %s: ENCONTRADO\n",
				detalle.Codigo(), detalle.Nombre())
			encontrados++
		} else {
			fmt.Printf("%s - %s: NO ENCONTRADO\n",
				detalle.Codigo(), detalle.Nombre())
			noEncontrados++
		}
	}

	total := len(detalles)

	fmt.Println("\n---------- RESUMEN ----------")
	fmt.Printf("Total evaluados: %d\n", total)
	fmt.Printf("Encontrados: %d\n", encontrados)
	fmt.Printf("No encontrados: %d\n", noEncontrados)

	if total > 0 {
		porcentaje := float64(encontrados) / float64(total) * 100
		fmt.Printf("Cumplimiento: %.2f%%\n", porcentaje)
	}
}
