package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// ProductoRespuesta representa la informacion publica de un producto.
type ProductoRespuesta struct {
	ID        int     `json:"id"`
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Activo    bool    `json:"activo"`
}

// ProductoSolicitud representa los datos para registrar un producto.
type ProductoSolicitud struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
}

// listarProductos devuelve todos los productos del catalogo.
func (s *Servidor) listarProductos(w http.ResponseWriter, r *http.Request) {

	productosRegistrados := s.repositorioCatalogo.Listar()

	respuesta := make([]ProductoRespuesta, 0, len(productosRegistrados))

	for _, producto := range productosRegistrados {
		respuesta = append(respuesta, ProductoRespuesta{
			ID:        producto.ID(),
			Codigo:    producto.Codigo(),
			Nombre:    producto.Nombre(),
			Categoria: producto.Categoria(),
			Precio:    producto.Precio(),
			Activo:    producto.Activo(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

// registrarProducto recibe y registra un nuevo producto.
func (s *Servidor) registrarProducto(w http.ResponseWriter, r *http.Request) {

	var solicitud ProductoSolicitud

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(&solicitud); err != nil {
		responderError(w, "El JSON recibido no es valido.", http.StatusBadRequest)
		return
	}

	solicitud.Codigo = strings.TrimSpace(solicitud.Codigo)
	solicitud.Nombre = strings.TrimSpace(solicitud.Nombre)
	solicitud.Categoria = strings.TrimSpace(solicitud.Categoria)

	if solicitud.Codigo == "" || solicitud.Nombre == "" || solicitud.Categoria == "" {
		responderError(w, "Todos los campos son obligatorios.", http.StatusBadRequest)
		return
	}

	if solicitud.Precio <= 0 {
		responderError(w, "El precio debe ser mayor que cero.", http.StatusBadRequest)
		return
	}

	producto, err := s.repositorioCatalogo.Registrar(
		solicitud.Codigo,
		solicitud.Nombre,
		solicitud.Categoria,
		solicitud.Precio,
	)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respuesta := ProductoRespuesta{
		ID:        producto.ID(),
		Codigo:    producto.Codigo(),
		Nombre:    producto.Nombre(),
		Categoria: producto.Categoria(),
		Precio:    producto.Precio(),
		Activo:    producto.Activo(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(respuesta)
}
