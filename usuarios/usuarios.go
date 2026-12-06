package usuarios

import (
	"errors"
	"sort"
	"strings"
)

// Usuario representa a una persona que puede ingresar al sistema.
// Sus campos son privados para aplicar encapsulacion.
type Usuario struct {
	username string
	password string
	nombre   string
	rol      string
}

// NewUsuario es el constructor de Usuario.
// Valida los datos antes de permitir la creacion del usuario.
func NewUsuario(username, password, nombre, rol string) (Usuario, error) {

	username = strings.TrimSpace(username)
	nombre = strings.TrimSpace(nombre)
	rol = strings.TrimSpace(rol)

	if username == "" {
		return Usuario{}, errors.New("el nombre de usuario no puede estar vacio")
	}

	if password == "" {
		return Usuario{}, errors.New("la contrasena no puede estar vacia")
	}

	if nombre == "" {
		return Usuario{}, errors.New("el nombre no puede estar vacio")
	}

	if rol != "Administrador" && rol != "Auditor" {
		return Usuario{}, errors.New("el rol indicado no es valido")
	}

	return Usuario{
		username: username,
		password: password,
		nombre:   nombre,
		rol:      rol,
	}, nil
}

// Mapa temporal de usuarios registrados.
// Se utiliza un map porque necesitamos buscar usuarios mediante su username.
var usuariosRegistrados = map[string]Usuario{
	"admin": {
		username: "admin",
		password: "admin123",
		nombre:   "Administrador General",
		rol:      "Administrador",
	},
	"auditor": {
		username: "auditor",
		password: "auditor123",
		nombre:   "Auditor de Farmacia",
		rol:      "Auditor",
	},
}

// Autenticar comprueba las credenciales del usuario.
// Devuelve los datos del usuario o un error si el acceso no es valido.
func Autenticar(username, password string) (Usuario, error) {

	username = strings.TrimSpace(username)

	usuario, existe := usuariosRegistrados[username]

	if !existe {
		return Usuario{}, errors.New("el usuario no existe")
	}

	if usuario.password != password {
		return Usuario{}, errors.New("contrasena incorrecta")
	}

	return usuario, nil
}

// Username permite consultar el nombre de usuario sin modificarlo directamente.
func (u Usuario) Username() string {
	return u.username
}

// Nombre permite consultar el nombre completo del usuario.
func (u Usuario) Nombre() string {
	return u.nombre
}

// Rol permite consultar el rol asignado al usuario.
func (u Usuario) Rol() string {
	return u.rol
}

// SetNombre modifica el nombre del usuario despues de validar el dato.
func (u *Usuario) SetNombre(nombre string) error {

	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	u.nombre = nombre
	return nil
}

// SetPassword modifica la contrasena despues de validar el dato.
func (u *Usuario) SetPassword(password string) error {

	if strings.TrimSpace(password) == "" {
		return errors.New("la contrasena no puede estar vacia")
	}

	u.password = password
	return nil
}

// Perfil define el comportamiento que deben tener
// los diferentes tipos de usuarios del sistema.
type Perfil interface {
	Rol() string
	Permisos() []string
}

// Administrador reutiliza los datos de Usuario
// mediante composicion (embedding).
type Administrador struct {
	Usuario
}

// Auditor tambien reutiliza los datos de Usuario.
type Auditor struct {
	Usuario
}

// Permisos devuelve las operaciones disponibles
// para el administrador.
func (a Administrador) Permisos() []string {
	return []string{
		"Gestionar usuarios",
		"Gestionar farmacias",
		"Gestionar catalogo de productos",
		"Asignar productos",
		"Consultar historial",
		"Consultar reportes",
	}
}

// Permisos devuelve las operaciones disponibles
// para el auditor.
func (a Auditor) Permisos() []string {
	return []string{
		"Realizar auditorias",
		"Consultar catalogo de productos",
	}
}

// NuevoPerfil identifica el rol del usuario y crea
// el tipo de perfil correspondiente.
func NuevoPerfil(usuario Usuario) (Perfil, error) {

	switch usuario.Rol() {
	case "Administrador":
		return Administrador{Usuario: usuario}, nil

	case "Auditor":
		return Auditor{Usuario: usuario}, nil

	default:
		return nil, errors.New("no se puede crear un perfil para este rol")
	}
}

// RegistrarUsuario incorpora un nuevo usuario al sistema.
// Comprueba que el username no se encuentre registrado.
func RegistrarUsuario(username, password, nombre, rol string) error {

	username = strings.TrimSpace(username)

	if _, existe := usuariosRegistrados[username]; existe {
		return errors.New("el nombre de usuario ya esta registrado")
	}

	usuario, err := NewUsuario(username, password, nombre, rol)
	if err != nil {
		return err
	}

	usuariosRegistrados[usuario.Username()] = usuario
	return nil
}

// ListarUsuarios devuelve todos los usuarios registrados.
// Se ordenan alfabeticamente por username.
func ListarUsuarios() []Usuario {

	lista := make([]Usuario, 0, len(usuariosRegistrados))

	for _, usuario := range usuariosRegistrados {
		lista = append(lista, usuario)
	}

	sort.Slice(lista, func(i, j int) bool {
		return lista[i].Username() < lista[j].Username()
	})

	return lista
}

// ObtenerUsuario busca un usuario mediante su username.
func ObtenerUsuario(username string) (Usuario, error) {

	username = strings.TrimSpace(username)

	usuario, existe := usuariosRegistrados[username]
	if !existe {
		return Usuario{}, errors.New("el usuario no existe")
	}

	return usuario, nil
}

// ModificarNombreUsuario actualiza el nombre de un usuario.
// Se utiliza una copia porque el map almacena usuarios por valor.
func ModificarNombreUsuario(username, nuevoNombre string) error {

	usuario, err := ObtenerUsuario(username)
	if err != nil {
		return err
	}

	err = usuario.SetNombre(nuevoNombre)
	if err != nil {
		return err
	}

	usuariosRegistrados[usuario.Username()] = usuario
	return nil
}

// CambiarPasswordUsuario actualiza la contrasena de un usuario.
func CambiarPasswordUsuario(username, nuevaPassword string) error {

	usuario, err := ObtenerUsuario(username)
	if err != nil {
		return err
	}

	err = usuario.SetPassword(nuevaPassword)
	if err != nil {
		return err
	}

	usuariosRegistrados[usuario.Username()] = usuario
	return nil
}
