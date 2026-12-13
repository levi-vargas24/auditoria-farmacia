package usuarios

import (
	"fmt"
	"sync"
	"testing"
)

// Comprueba la creación correcta de un usuario.
func TestNewUsuario(t *testing.T) {
	usuario, err := NewUsuario(
		" prueba ",
		"clave123",
		" Usuario de Prueba ",
		"Auditor",
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if usuario.Username() != "prueba" {
		t.Errorf("Username incorrecto: %s", usuario.Username())
	}

	if usuario.Nombre() != "Usuario de Prueba" {
		t.Errorf("Nombre incorrecto: %s", usuario.Nombre())
	}

	if usuario.Rol() != "Auditor" {
		t.Errorf("Rol incorrecto: %s", usuario.Rol())
	}
}

// Comprueba que el constructor rechace datos inválidos.
func TestNewUsuarioDatosInvalidos(t *testing.T) {
	pruebas := []struct {
		nombre   string
		username string
		password string
		usuario  string
		rol      string
	}{
		{"Username vacío", "", "clave123", "Usuario", "Auditor"},
		{"Contraseña vacía", "prueba", "", "Usuario", "Auditor"},
		{"Nombre vacío", "prueba", "clave123", "", "Auditor"},
		{"Rol inválido", "prueba", "clave123", "Usuario", "Invitado"},
	}

	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) {
			_, err := NewUsuario(
				prueba.username,
				prueba.password,
				prueba.usuario,
				prueba.rol,
			)

			if err == nil {
				t.Error("Se esperaba un error por datos inválidos")
			}
		})
	}
}

// Comprueba que el repositorio incluya los usuarios iniciales.
func TestNuevoRepositorioUsuarios(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	usuarios := repositorio.ListarUsuarios()

	if len(usuarios) != 2 {
		t.Fatalf("Se esperaban 2 usuarios iniciales, se obtuvieron %d", len(usuarios))
	}

	if _, err := repositorio.ObtenerUsuario("admin"); err != nil {
		t.Error("No se encontró el administrador inicial")
	}

	if _, err := repositorio.ObtenerUsuario("auditor"); err != nil {
		t.Error("No se encontró el auditor inicial")
	}
}

// Comprueba la autenticación con credenciales correctas.
func TestAutenticarUsuario(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	usuario, err := repositorio.Autenticar("admin", "admin123")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if usuario.Rol() != "Administrador" {
		t.Errorf("Rol incorrecto: %s", usuario.Rol())
	}
}

// Comprueba que se rechacen credenciales incorrectas.
func TestAutenticarCredencialesInvalidas(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	_, err := repositorio.Autenticar("admin", "incorrecta")

	if err == nil {
		t.Error("Se esperaba un error por contraseña incorrecta")
	}

	_, err = repositorio.Autenticar("inexistente", "clave123")

	if err == nil {
		t.Error("Se esperaba un error por usuario inexistente")
	}
}

// Comprueba el registro de un usuario nuevo.
func TestRegistrarUsuario(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.RegistrarUsuario(
		"auditor2",
		"Auditor de Prueba",
		"clave123",
		"Auditor",
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	usuario, err := repositorio.ObtenerUsuario("auditor2")

	if err != nil {
		t.Fatal(err)
	}

	if usuario.Nombre() != "Auditor de Prueba" {
		t.Errorf("Nombre incorrecto: %s", usuario.Nombre())
	}
}

// Comprueba que no se permitan usernames duplicados.
func TestRegistrarUsuarioDuplicado(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.RegistrarUsuario(
		"admin",
		"Otro Administrador",
		"clave123",
		"Administrador",
	)

	if err == nil {
		t.Error("Se esperaba un error por username duplicado")
	}
}

// Comprueba que no se registren usuarios con datos inválidos.
func TestRegistrarUsuarioInvalido(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.RegistrarUsuario(
		"nuevo",
		"",
		"clave123",
		"Auditor",
	)

	if err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}

	if len(repositorio.ListarUsuarios()) != 2 {
		t.Error("No debería haberse registrado el usuario inválido")
	}
}

// Comprueba que los usuarios se listen ordenados alfabéticamente.
func TestListarUsuarios(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	repositorio.RegistrarUsuario("zeta", "Usuario Z", "clave123", "Auditor")
	repositorio.RegistrarUsuario("beta", "Usuario B", "clave123", "Auditor")

	usuarios := repositorio.ListarUsuarios()

	for i := 1; i < len(usuarios); i++ {
		if usuarios[i-1].Username() > usuarios[i].Username() {
			t.Error("Los usuarios no están ordenados alfabéticamente")
		}
	}
}

// Comprueba la búsqueda de un usuario con espacios externos.
func TestObtenerUsuario(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	usuario, err := repositorio.ObtenerUsuario(" admin ")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if usuario.Username() != "admin" {
		t.Errorf("Usuario incorrecto: %s", usuario.Username())
	}
}

// Comprueba que se devuelva un error al buscar un usuario inexistente.
func TestObtenerUsuarioInexistente(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	_, err := repositorio.ObtenerUsuario("desconocido")

	if err == nil {
		t.Error("Se esperaba un error por usuario inexistente")
	}
}

// Comprueba la modificación del nombre de un usuario.
func TestModificarNombreUsuario(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.ModificarNombreUsuario(
		"admin",
		"Administrador Actualizado",
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	usuario, err := repositorio.ObtenerUsuario("admin")
	if err != nil {
		t.Fatal(err)
	}

	if usuario.Nombre() != "Administrador Actualizado" {
		t.Errorf("Nombre incorrecto: %s", usuario.Nombre())
	}
}

// Comprueba que no se permitan nombres vacíos.
func TestModificarNombreInvalido(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.ModificarNombreUsuario("admin", " ")

	if err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}
}

// Comprueba que no se pueda modificar un usuario inexistente.
func TestModificarUsuarioInexistente(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.ModificarNombreUsuario("desconocido", "Nuevo Nombre")

	if err == nil {
		t.Error("Se esperaba un error por usuario inexistente")
	}
}

// Comprueba el cambio de contraseña.
func TestCambiarPasswordUsuario(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.CambiarPasswordUsuario("admin", "nuevaClave123")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	_, err = repositorio.Autenticar("admin", "nuevaClave123")

	if err != nil {
		t.Error("La nueva contraseña no permite autenticar al usuario")
	}

	_, err = repositorio.Autenticar("admin", "admin123")

	if err == nil {
		t.Error("La contraseña anterior todavía permite el acceso")
	}
}

// Comprueba que no se permitan contraseñas vacías.
func TestCambiarPasswordInvalida(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.CambiarPasswordUsuario("admin", " ")

	if err == nil {
		t.Error("Se esperaba un error por contraseña vacía")
	}
}

// Comprueba que no se cambie la contraseña de un usuario inexistente.
func TestCambiarPasswordUsuarioInexistente(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	err := repositorio.CambiarPasswordUsuario("desconocido", "nuevaClave123")

	if err == nil {
		t.Error("Se esperaba un error por usuario inexistente")
	}
}

// Comprueba la modificación directa de datos de un usuario.
func TestSettersUsuario(t *testing.T) {
	usuario, err := NewUsuario("prueba", "clave123", "Nombre Inicial", "Auditor")
	if err != nil {
		t.Fatal(err)
	}

	if err := usuario.SetNombre("Nombre Nuevo"); err != nil {
		t.Fatal(err)
	}

	if err := usuario.SetPassword("claveNueva"); err != nil {
		t.Fatal(err)
	}

	if usuario.Nombre() != "Nombre Nuevo" {
		t.Error("No se modificó correctamente el nombre")
	}

	if err := usuario.SetNombre(" "); err == nil {
		t.Error("Se esperaba error por nombre vacío")
	}

	if err := usuario.SetPassword(" "); err == nil {
		t.Error("Se esperaba error por contraseña vacía")
	}
}

// Comprueba que se cree correctamente el perfil de administrador.
func TestNuevoPerfilAdministrador(t *testing.T) {
	usuario, err := NewUsuario("admin2", "clave123", "Administrador", "Administrador")
	if err != nil {
		t.Fatal(err)
	}

	perfil, err := NuevoPerfil(usuario)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	administrador, ok := perfil.(Administrador)

	if !ok {
		t.Fatal("Se esperaba un perfil de tipo Administrador")
	}

	if administrador.Rol() != "Administrador" {
		t.Error("El rol del perfil es incorrecto")
	}

	if len(administrador.Permisos()) == 0 {
		t.Error("El administrador debería tener permisos")
	}
}

// Comprueba que se cree correctamente el perfil de auditor.
func TestNuevoPerfilAuditor(t *testing.T) {
	usuario, err := NewUsuario("auditor2", "clave123", "Auditor", "Auditor")
	if err != nil {
		t.Fatal(err)
	}

	perfil, err := NuevoPerfil(usuario)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	auditor, ok := perfil.(Auditor)

	if !ok {
		t.Fatal("Se esperaba un perfil de tipo Auditor")
	}

	if auditor.Rol() != "Auditor" {
		t.Error("El rol del perfil es incorrecto")
	}

	if len(auditor.Permisos()) == 0 {
		t.Error("El auditor debería tener permisos")
	}
}

// Comprueba el registro simultáneo de usuarios diferentes.
func TestRegistroUsuariosConcurrentes(t *testing.T) {
	repositorio := NuevoRepositorioUsuarios()

	const cantidad = 30

	var grupo sync.WaitGroup
	errores := make([]string, cantidad)

	for i := 0; i < cantidad; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			username := fmt.Sprintf("usuario%d", indice)

			err := repositorio.RegistrarUsuario(
				username,
				"Usuario Concurrente",
				"clave123",
				"Auditor",
			)

			if err != nil {
				errores[indice] = err.Error()
			}
		}(i)
	}

	grupo.Wait()

	for i, mensaje := range errores {
		if mensaje != "" {
			t.Errorf("Error al registrar usuario %d: %s", i, mensaje)
		}
	}

	usuarios := repositorio.ListarUsuarios()

	if len(usuarios) != cantidad+2 {
		t.Errorf("Se esperaban %d usuarios, se obtuvieron %d",
			cantidad+2, len(usuarios))
	}
}
