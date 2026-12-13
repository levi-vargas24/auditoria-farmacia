package reportes

import (
	"bufio"
	"fmt"
	"strings"

	"auditoria-farmacia/resultados"
)

// MenuReportes permite al administrador consultar los reportes del sistema.
func MenuReportes(
	lector *bufio.Scanner,
	repositorio *resultados.RepositorioResultados,
) {
	for {
		fmt.Println("\n========== MODULO DE REPORTES ==========")
		fmt.Println("1. Resumen general")
		fmt.Println("2. Resultados de auditorias")
		fmt.Println("0. Volver al menu principal")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion := strings.TrimSpace(lector.Text())

		switch opcion {
		case "1":
			mostrarResumenGeneral(repositorio)

		case "2":
			mostrarResultadosAuditorias(repositorio)

		case "0":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// mostrarResumenGeneral presenta los indicadores generales del sistema.
func mostrarResumenGeneral(
	repositorio *resultados.RepositorioResultados,
) {
	estadisticas := GenerarEstadisticas(repositorio)

	fmt.Println("\n========== RESUMEN GENERAL ==========")
	fmt.Printf("Total de auditorias: %d\n", estadisticas.TotalAuditorias())
	fmt.Printf("Farmacias auditadas: %d\n", estadisticas.TotalFarmacias())
	fmt.Printf("Auditores participantes: %d\n", estadisticas.TotalAuditores())
	fmt.Printf("Productos evaluados: %d\n", estadisticas.TotalProductos())
}

// mostrarResultadosAuditorias presenta los resultados de los productos evaluados.
func mostrarResultadosAuditorias(
	repositorio *resultados.RepositorioResultados,
) {
	estadisticas := GenerarEstadisticas(repositorio)

	fmt.Println("\n========== RESULTADOS DE AUDITORIAS ==========")
	fmt.Printf("Productos evaluados: %d\n", estadisticas.TotalProductos())
	fmt.Printf("Productos encontrados: %d\n", estadisticas.Encontrados())
	fmt.Printf("Productos no encontrados: %d\n", estadisticas.NoEncontrados())
	fmt.Printf("Porcentaje de cumplimiento: %.2f%%\n", estadisticas.Porcentaje())
}
