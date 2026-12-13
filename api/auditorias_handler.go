package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"auditoria-farmacia/auditoria"
	"auditoria-farmacia/resultados"
)

// AuditoriaSolicitud representa los datos para registrar una auditoria.
type AuditoriaSolicitud struct {
	IDFarmacia    int             `json:"idFarmacia"`
	NombreAuditor string          `json:"nombreAuditor"`
	Respuestas    map[string]bool `json:"respuestas"`
}

// DetalleAuditoriaRespuesta representa el resultado de un producto auditado.
type DetalleAuditoriaRespuesta struct {
	Codigo     string `json:"codigo"`
	Nombre     string `json:"nombre"`
	Encontrado bool   `json:"encontrado"`
}

// AuditoriaRespuesta representa una auditoria para transmitir por JSON.
type AuditoriaRespuesta struct {
	ID            int                         `json:"id"`
	IDFarmacia    int                         `json:"idFarmacia"`
	NombreAuditor string                      `json:"nombreAuditor"`
	Fecha         string                      `json:"fecha"`
	Detalles      []DetalleAuditoriaRespuesta `json:"detalles"`
}

// listarAuditorias devuelve todas las auditorias registradas.
func (s *Servidor) listarAuditorias(w http.ResponseWriter, r *http.Request) {

	auditoriasRegistradas := s.repositorioResultados.ListarAuditorias()

	respuesta := make([]AuditoriaRespuesta, 0, len(auditoriasRegistradas))

	for _, auditoriaRegistrada := range auditoriasRegistradas {
		respuesta = append(respuesta, convertirAuditoria(auditoriaRegistrada))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

// obtenerAuditoria consulta una auditoria por su identificador.
func (s *Servidor) obtenerAuditoria(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(w, "El ID de auditoria no es valido.", http.StatusBadRequest)
		return
	}

	auditoriaRegistrada, err := s.repositorioResultados.ObtenerAuditoria(id)

	if err != nil {
		responderError(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(convertirAuditoria(auditoriaRegistrada))
}

// registrarAuditoria recibe las respuestas y registra una auditoria.
func (s *Servidor) registrarAuditoria(w http.ResponseWriter, r *http.Request) {

	var solicitud AuditoriaSolicitud

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(&solicitud); err != nil {
		responderError(w, "El JSON recibido no es valido.", http.StatusBadRequest)
		return
	}

	solicitud.NombreAuditor = strings.TrimSpace(solicitud.NombreAuditor)

	if solicitud.IDFarmacia <= 0 || solicitud.NombreAuditor == "" || solicitud.Respuestas == nil {
		responderError(w, "Los datos de la auditoria son obligatorios.", http.StatusBadRequest)
		return
	}

	auditoriaRegistrada, err := auditoria.RegistrarAuditoria(
		solicitud.IDFarmacia,
		solicitud.NombreAuditor,
		solicitud.Respuestas,
		s.repositorioFarmacias,
		s.repositorioAsignaciones,
		s.repositorioResultados,
	)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(convertirAuditoria(auditoriaRegistrada))
}

// convertirAuditoria transforma la entidad en una respuesta JSON.
func convertirAuditoria(registro *resultados.Auditoria) AuditoriaRespuesta {

	detallesOriginales := registro.Detalles()
	detalles := make([]DetalleAuditoriaRespuesta, 0, len(detallesOriginales))

	for _, detalle := range detallesOriginales {
		detalles = append(detalles, DetalleAuditoriaRespuesta{
			Codigo:     detalle.Codigo(),
			Nombre:     detalle.Nombre(),
			Encontrado: detalle.Encontrado(),
		})
	}

	return AuditoriaRespuesta{
		ID:            registro.ID(),
		IDFarmacia:    registro.IDFarmacia(),
		NombreAuditor: registro.NombreAuditor(),
		Fecha:         registro.Fecha().Format("2006-01-02 15:04:05"),
		Detalles:      detalles,
	}
}
