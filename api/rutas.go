package api

import "net/http"

// registrarRutas configura todos los endpoints de la API.
func (s *Servidor) registrarRutas() http.Handler {

	mux := http.NewServeMux()

	// ==============================
	// SERVICIOS DE USUARIOS
	// ==============================
	mux.HandleFunc("GET /api/usuarios", s.listarUsuarios)
	mux.HandleFunc("POST /api/usuarios", s.registrarUsuario)

	// ==============================
	// SERVICIOS DE FARMACIAS
	// ==============================
	mux.HandleFunc("GET /api/farmacias", s.listarFarmacias)
	mux.HandleFunc("POST /api/farmacias", s.registrarFarmacia)

	// ==============================
	// SERVICIOS DE PRODUCTOS
	// ==============================
	mux.HandleFunc("GET /api/productos", s.listarProductos)
	mux.HandleFunc("POST /api/productos", s.registrarProducto)

	// ==============================
	// SERVICIOS DE ASIGNACIONES
	// ==============================
	mux.HandleFunc("GET /api/asignaciones/{idFarmacia}", s.listarAsignaciones)
	mux.HandleFunc("POST /api/asignaciones", s.asignarProducto)
	mux.HandleFunc("DELETE /api/asignaciones/{idFarmacia}/{codigo}", s.retirarProducto)

	// ==============================
	// SERVICIOS DE AUDITORIAS
	// ==============================
	mux.HandleFunc("GET /api/auditorias", s.listarAuditorias)
	mux.HandleFunc("GET /api/auditorias/{id}", s.obtenerAuditoria)
	mux.HandleFunc("POST /api/auditorias", s.registrarAuditoria)

	// ==============================
	// SERVICIOS DE REPORTES
	// ==============================
	mux.HandleFunc("GET /api/reportes/resumen", s.obtenerResumen)

	return mux
}
