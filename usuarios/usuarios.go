package usuarios

import "fmt"

// Struct que representa a cada usuario del sistema.
// Una estructura permite agrupar datos relacionados.
type Usuario struct {
	Username string
	Password string
	Nombre   string
	Rol      string
}

// Mapa temporal de usuarios registrados.
// La clave permite buscar un usuario mediante su nombre de usuario.
var usuariosRegistrados = map[string]Usuario{
	"admin": {
		Username: "admin",
		Password: "admin123",
		Nombre:   "Administrador General",
		Rol:      "Administrador",
	},
	"auditor": {
		Username: "auditor",
		Password: "auditor123",
		Nombre:   "Auditor de Farmacia",
		Rol:      "Auditor",
	},
}

// Autenticar comprueba si el usuario existe y si su contraseña es correcta.
// Retorna los datos del usuario y un valor booleano que indica si el ingreso fue valido.
func Autenticar(username, password string) (Usuario, bool) {
	usuario, existe := usuariosRegistrados[username]

	if !existe || usuario.Password != password {
		return Usuario{}, false
	}

	return usuario, true
}

// MostrarMensaje presenta el acceso al modulo de gestion de usuarios.
// Esta funcion sera llamada desde el menu del administrador.
func MostrarMensaje() {
	fmt.Println("\n========================================")
	fmt.Println("       MODULO DE GESTION DE USUARIOS")
	fmt.Println("========================================")
	fmt.Println("Aqui se administraran los usuarios del sistema.")
	fmt.Println("Podras registrar, consultar, modificar y eliminar usuarios.")
	fmt.Println("========================================")
}
