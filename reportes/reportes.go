package reportes

import "auditoria-farmacia/resultados"

// Estadisticas almacena los indicadores generales del sistema.
// Sus campos son privados para proteger la informacion.
type Estadisticas struct {
	totalAuditorias int
	totalFarmacias  int
	totalAuditores  int
	totalProductos  int
	encontrados     int
	noEncontrados   int
	porcentaje      float64
}

// GenerarEstadisticas obtiene los registros de auditoria
// y calcula los indicadores generales del sistema.
func GenerarEstadisticas(
	repositorio *resultados.RepositorioResultados,
) Estadisticas {

	auditorias := repositorio.ListarAuditorias()

	// Los mapas permiten contar farmacias y auditores unicos.
	farmaciasUnicas := make(map[int]struct{})
	auditoresUnicos := make(map[string]struct{})

	estadisticas := Estadisticas{
		totalAuditorias: len(auditorias),
	}

	for _, auditoria := range auditorias {
		// Registrar la farmacia y el auditor de cada auditoria.
		farmaciasUnicas[auditoria.IDFarmacia()] = struct{}{}
		auditoresUnicos[auditoria.NombreAuditor()] = struct{}{}

		// Recorrer los productos evaluados.
		for _, detalle := range auditoria.Detalles() {
			estadisticas.totalProductos++

			if detalle.Encontrado() {
				estadisticas.encontrados++
			} else {
				estadisticas.noEncontrados++
			}
		}
	}

	estadisticas.totalFarmacias = len(farmaciasUnicas)
	estadisticas.totalAuditores = len(auditoresUnicos)

	// Evitar dividir para cero cuando todavia no existen evaluaciones.
	if estadisticas.totalProductos > 0 {
		estadisticas.porcentaje = float64(estadisticas.encontrados) /
			float64(estadisticas.totalProductos) * 100
	}

	return estadisticas
}

// Getters para consultar las estadisticas sin modificar sus campos.

func (e Estadisticas) TotalAuditorias() int {
	return e.totalAuditorias
}

func (e Estadisticas) TotalFarmacias() int {
	return e.totalFarmacias
}

func (e Estadisticas) TotalAuditores() int {
	return e.totalAuditores
}

func (e Estadisticas) TotalProductos() int {
	return e.totalProductos
}

func (e Estadisticas) Encontrados() int {
	return e.encontrados
}

func (e Estadisticas) NoEncontrados() int {
	return e.noEncontrados
}

func (e Estadisticas) Porcentaje() float64 {
	return e.porcentaje
}
