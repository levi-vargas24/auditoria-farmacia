package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// AsignacionSolicitud representa los datos para asignar un producto.
type AsignacionSolicitud struct {
	IDFarmacia int    `json:"idFarmacia"`
	Codigo     string `json:"codigo"`
}

// AsignacionRespuesta representa un producto asignado a una farmacia.
type AsignacionRespuesta struct {
	IDFarmacia int     `json:"idFarmacia"`
	Codigo     string  `json:"codigo"`
	Nombre     string  `json:"nombre"`
	Categoria  string  `json:"categoria"`
	Precio     float64 `json:"precio"`
	Activo     bool    `json:"activo"`
}

// listarAsignaciones consulta los productos asignados a una farmacia.
func (s *Servidor) listarAsignaciones(w http.ResponseWriter, r *http.Request) {

	idFarmacia, err := strconv.Atoi(r.PathValue("idFarmacia"))

	if err != nil || idFarmacia <= 0 {
		responderError(w, "El ID de farmacia no es valido.", http.StatusBadRequest)
		return
	}

	productos, err := s.repositorioAsignaciones.ListarProductos(idFarmacia)

	if err != nil {
		responderError(w, err.Error(), http.StatusNotFound)
		return
	}

	respuesta := make([]AsignacionRespuesta, 0, len(productos))

	for _, producto := range productos {
		respuesta = append(respuesta, AsignacionRespuesta{
			IDFarmacia: idFarmacia,
			Codigo:     producto.Codigo(),
			Nombre:     producto.Nombre(),
			Categoria:  producto.Categoria(),
			Precio:     producto.Precio(),
			Activo:     producto.Activo(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

// asignarProducto registra la asignacion de un producto a una farmacia.
func (s *Servidor) asignarProducto(w http.ResponseWriter, r *http.Request) {

	var solicitud AsignacionSolicitud

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(&solicitud); err != nil {
		responderError(w, "El JSON recibido no es valido.", http.StatusBadRequest)
		return
	}

	solicitud.Codigo = strings.TrimSpace(solicitud.Codigo)

	if solicitud.IDFarmacia <= 0 || solicitud.Codigo == "" {
		responderError(w, "El ID de farmacia y el codigo son obligatorios.", http.StatusBadRequest)
		return
	}

	err := s.repositorioAsignaciones.Asignar(
		solicitud.IDFarmacia,
		solicitud.Codigo,
	)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Producto asignado correctamente.",
	})
}

// retirarProducto elimina la asignacion de un producto a una farmacia.
func (s *Servidor) retirarProducto(w http.ResponseWriter, r *http.Request) {

	idFarmacia, err := strconv.Atoi(r.PathValue("idFarmacia"))

	if err != nil || idFarmacia <= 0 {
		responderError(w, "El ID de farmacia no es valido.", http.StatusBadRequest)
		return
	}

	codigo := strings.TrimSpace(r.PathValue("codigo"))

	if codigo == "" {
		responderError(w, "El codigo del producto es obligatorio.", http.StatusBadRequest)
		return
	}

	err = s.repositorioAsignaciones.Retirar(idFarmacia, codigo)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"mensaje": "Asignacion retirada correctamente.",
	})
}
