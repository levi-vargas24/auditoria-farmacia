package api

import (
	"net/http"

	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/resultados"
	"auditoria-farmacia/usuarios"
)

// Servidor contiene las dependencias necesarias para ofrecer
// los servicios web del sistema de auditorias.
type Servidor struct {
	repositorioUsuarios     *usuarios.RepositorioUsuarios
	repositorioFarmacias    *farmacias.RepositorioFarmacias
	repositorioCatalogo     *catalogo.RepositorioCatalogo
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones
	repositorioResultados   *resultados.RepositorioResultados
}

// NuevoServidor crea una instancia del servidor API.
func NuevoServidor(
	repositorioUsuarios *usuarios.RepositorioUsuarios,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) *Servidor {

	return &Servidor{
		repositorioUsuarios:     repositorioUsuarios,
		repositorioFarmacias:    repositorioFarmacias,
		repositorioCatalogo:     repositorioCatalogo,
		repositorioAsignaciones: repositorioAsignaciones,
		repositorioResultados:   repositorioResultados,
	}
}

// Handler devuelve el manejador HTTP con todas las rutas registradas.
func (s *Servidor) Handler() http.Handler {
	return s.registrarRutas()
}

// Iniciar pone en funcionamiento el servidor HTTP.
func (s *Servidor) Iniciar(direccion string) error {
	return http.ListenAndServe(direccion, s.Handler())
}
