package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// UsuarioRespuesta define los datos de usuario que puede mostrar la API.
// No incluye la contrasena por seguridad.
type UsuarioRespuesta struct {
	Username string `json:"username"`
	Nombre   string `json:"nombre"`
	Rol      string `json:"rol"`
}

// UsuarioSolicitud representa los datos recibidos para registrar un usuario.
type UsuarioSolicitud struct {
	Username string `json:"username"`
	Nombre   string `json:"nombre"`
	Password string `json:"password"`
	Rol      string `json:"rol"`
}

// listarUsuarios devuelve todos los usuarios registrados.
func (s *Servidor) listarUsuarios(w http.ResponseWriter, r *http.Request) {

	usuariosRegistrados := s.repositorioUsuarios.ListarUsuarios()

	respuesta := make([]UsuarioRespuesta, 0, len(usuariosRegistrados))

	for _, usuario := range usuariosRegistrados {
		respuesta = append(respuesta, UsuarioRespuesta{
			Username: usuario.Username(),
			Nombre:   usuario.Nombre(),
			Rol:      usuario.Rol(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

// registrarUsuario recibe y registra un nuevo usuario.
func (s *Servidor) registrarUsuario(w http.ResponseWriter, r *http.Request) {

	var solicitud UsuarioSolicitud

	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	if err := decodificador.Decode(&solicitud); err != nil {
		responderError(w, "El JSON recibido no es valido.", http.StatusBadRequest)
		return
	}

	// Evitamos registrar datos vacios.
	solicitud.Username = strings.TrimSpace(solicitud.Username)
	solicitud.Nombre = strings.TrimSpace(solicitud.Nombre)
	solicitud.Rol = strings.TrimSpace(solicitud.Rol)

	if solicitud.Username == "" || solicitud.Nombre == "" ||
		solicitud.Password == "" || solicitud.Rol == "" {
		responderError(w, "Todos los campos son obligatorios.", http.StatusBadRequest)
		return
	}

	// Registramos el usuario mediante el repositorio.
	err := s.repositorioUsuarios.RegistrarUsuario(
		solicitud.Username,
		solicitud.Nombre,
		solicitud.Password,
		solicitud.Rol,
	)

	if err != nil {
		responderError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respuesta := UsuarioRespuesta{
		Username: solicitud.Username,
		Nombre:   solicitud.Nombre,
		Rol:      solicitud.Rol,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(respuesta)
}
