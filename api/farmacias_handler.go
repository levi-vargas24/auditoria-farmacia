package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// FarmaciaRespuesta representa la informacion publica de una farmacia.
type FarmaciaRespuesta struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	Ciudad    string `json:"ciudad"`
	Activa    bool   `json:"activa"`
}

// FarmaciaSolicitud representa los datos para registrar una farmacia.
type FarmaciaSolicitud struct {
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	Ciudad    string `json:"ciudad"`
}

// listarFarmacias devuelve todas las farmacias registradas.
func (s *Servidor) listarFarmacias(w http.ResponseWriter, r *http.Request) {

	farmaciasRegistradas := s.repositorioFarmacias.Listar()

	respuesta := make([]FarmaciaRespuesta, 0, len(farmaciasRegistradas))

	for _, farmacia := range farmaciasRegistradas {
		respuesta = append(respuesta, FarmaciaRespuesta{
			ID:        farmacia.ID(),
			Nombre:    farmacia.Nombre(),
			Direccion: farmacia.Direccion(),
			Ciudad:    farmacia.Ciudad(),
			Activa:    farmacia.Activa(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

// registrarFarmacia recibe y registra una nueva farmacia.
func (s *Servidor) registrarFarmacia(w http.ResponseWriter, r *http.Request) {

	var solicitud FarmaciaSolicitud

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(&solicitud); err != nil {
		responderError(w, "El JSON recibido no es valido.", http.StatusBadRequest)
		return
	}

	solicitud.Nombre = strings.TrimSpace(solicitud.Nombre)
	solicitud.Direccion = strings.TrimSpace(solicitud.Direccion)
	solicitud.Ciudad = strings.TrimSpace(solicitud.Ciudad)

	if solicitud.Nombre == "" || solicitud.Direccion == "" || solicitud.Ciudad == "" {
		responderError(w, "Todos los campos son obligatorios.", http.StatusBadRequest)
		return
	}

	farmacia, err := s.repositorioFarmacias.Registrar(
		solicitud.Nombre,
		solicitud.Direccion,
		solicitud.Ciudad,
	)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respuesta := FarmaciaRespuesta{
		ID:        farmacia.ID(),
		Nombre:    farmacia.Nombre(),
		Direccion: farmacia.Direccion(),
		Ciudad:    farmacia.Ciudad(),
		Activa:    farmacia.Activa(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(respuesta)
}
