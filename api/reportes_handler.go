package api

import (
	"encoding/json"
	"net/http"

	"auditoria-farmacia/reportes"
)

// ReporteRespuesta representa las estadisticas generales del sistema.
type ReporteRespuesta struct {
	TotalAuditorias int     `json:"totalAuditorias"`
	TotalFarmacias  int     `json:"totalFarmacias"`
	TotalAuditores  int     `json:"totalAuditores"`
	TotalProductos  int     `json:"totalProductos"`
	Encontrados     int     `json:"encontrados"`
	NoEncontrados   int     `json:"noEncontrados"`
	Porcentaje      float64 `json:"porcentajeEncontrados"`
}

// obtenerResumen genera y devuelve las estadisticas del sistema.
func (s *Servidor) obtenerResumen(w http.ResponseWriter, r *http.Request) {

	// Calculamos las estadisticas utilizando el repositorio de resultados.
	estadisticas := reportes.GenerarEstadisticas(s.repositorioResultados)

	// Convertimos las estadisticas a una estructura compatible con JSON.
	respuesta := ReporteRespuesta{
		TotalAuditorias: estadisticas.TotalAuditorias(),
		TotalFarmacias:  estadisticas.TotalFarmacias(),
		TotalAuditores:  estadisticas.TotalAuditores(),
		TotalProductos:  estadisticas.TotalProductos(),
		Encontrados:     estadisticas.Encontrados(),
		NoEncontrados:   estadisticas.NoEncontrados(),
		Porcentaje:      estadisticas.Porcentaje(),
	}

	// Enviamos la respuesta al cliente.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(respuesta)
}
