package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"auditoria-farmacia/usuarios"
)

// Crea un servidor de prueba con un repositorio de usuarios.
func crearServidorPrueba() *Servidor {
	repositorioUsuarios := usuarios.NuevoRepositorioUsuarios()

	return NuevoServidor(
		repositorioUsuarios,
		nil,
		nil,
		nil,
		nil,
	)
}

// Comprueba que la consulta de usuarios devuelve HTTP 200 y JSON válido.
func TestListarUsuarios(t *testing.T) {
	servidor := crearServidorPrueba()

	solicitud := httptest.NewRequest(
		http.MethodGet,
		"/api/usuarios",
		nil,
	)

	respuesta := httptest.NewRecorder()

	servidor.Handler().ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusOK {
		t.Fatalf(
			"Se esperaba HTTP 200, se recibió %d",
			respuesta.Code,
		)
	}

	var usuarios []UsuarioRespuesta

	err := json.NewDecoder(respuesta.Body).Decode(&usuarios)
	if err != nil {
		t.Fatalf("La respuesta no contiene JSON válido: %v", err)
	}

	if len(usuarios) != 2 {
		t.Errorf(
			"Se esperaban 2 usuarios iniciales, se recibieron %d",
			len(usuarios),
		)
	}
}

// Comprueba que un método HTTP no permitido devuelve HTTP 405.
func TestMetodoNoPermitido(t *testing.T) {
	servidor := crearServidorPrueba()

	solicitud := httptest.NewRequest(
		http.MethodPut,
		"/api/farmacias",
		nil,
	)

	respuesta := httptest.NewRecorder()

	servidor.Handler().ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusMethodNotAllowed {
		t.Errorf(
			"Se esperaba HTTP 405, se recibió %d",
			respuesta.Code,
		)
	}
}

// Comprueba que se puede registrar un usuario correctamente.
func TestRegistrarUsuario(t *testing.T) {
	servidor := crearServidorPrueba()

	cuerpo := `{
		"username": "prueba",
		"nombre": "Usuario de Prueba",
		"password": "prueba123",
		"rol": "Auditor"
	}`

	solicitud := httptest.NewRequest(
		http.MethodPost,
		"/api/usuarios",
		strings.NewReader(cuerpo),
	)
	solicitud.Header.Set("Content-Type", "application/json")

	respuesta := httptest.NewRecorder()

	servidor.Handler().ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusCreated {
		t.Fatalf(
			"Se esperaba HTTP 201, se recibió %d. Respuesta: %s",
			respuesta.Code,
			respuesta.Body.String(),
		)
	}
}

// Comprueba que no se pueden registrar usuarios duplicados.
func TestRegistrarUsuarioDuplicado(t *testing.T) {
	servidor := crearServidorPrueba()

	cuerpo := `{
		"username": "auditor",
		"nombre": "Auditor Duplicado",
		"password": "otra123",
		"rol": "Auditor"
	}`

	solicitud := httptest.NewRequest(
		http.MethodPost,
		"/api/usuarios",
		strings.NewReader(cuerpo),
	)
	solicitud.Header.Set("Content-Type", "application/json")

	respuesta := httptest.NewRecorder()

	servidor.Handler().ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusBadRequest {
		t.Fatalf(
			"Se esperaba HTTP 400, se recibió %d. Respuesta: %s",
			respuesta.Code,
			respuesta.Body.String(),
		)
	}
}

// Comprueba que se pueden registrar 30 usuarios simultáneamente.

func TestRegistroUsuariosConcurrentes(t *testing.T) {
	servidor := crearServidorPrueba()
	handler := servidor.Handler()

	const cantidadUsuarios = 30

	var grupo sync.WaitGroup
	resultados := make([]int, cantidadUsuarios)

	for i := 0; i < cantidadUsuarios; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			cuerpo := `{
				"username": "usuario` + strconv.Itoa(indice) + `",
				"nombre": "Usuario Concurrente",
				"password": "clave123",
				"rol": "Auditor"
			}`

			solicitud := httptest.NewRequest(
				http.MethodPost,
				"/api/usuarios",
				strings.NewReader(cuerpo),
			)
			solicitud.Header.Set("Content-Type", "application/json")

			respuesta := httptest.NewRecorder()
			handler.ServeHTTP(respuesta, solicitud)

			resultados[indice] = respuesta.Code
		}(i)
	}

	grupo.Wait()

	for i, codigo := range resultados {
		if codigo != http.StatusCreated {
			t.Errorf(
				"La solicitud %d devolvió HTTP %d; se esperaba HTTP 201",
				i,
				codigo,
			)
		}
	}

	solicitud := httptest.NewRequest(
		http.MethodGet,
		"/api/usuarios",
		nil,
	)

	respuesta := httptest.NewRecorder()
	handler.ServeHTTP(respuesta, solicitud)

	var usuarios []UsuarioRespuesta

	err := json.NewDecoder(respuesta.Body).Decode(&usuarios)
	if err != nil {
		t.Fatalf("No se pudo leer la lista de usuarios: %v", err)
	}

	if len(usuarios) != cantidadUsuarios+2 {
		t.Errorf(
			"Se esperaban %d usuarios, se encontraron %d",
			cantidadUsuarios+2,
			len(usuarios),
		)
	}
}

// Convierte un número entero a texto para construir nombres únicos.
func jsonNumero(numero int) string {
	return strings.TrimSpace(
		strings.Trim(strings.ReplaceAll(
			strings.TrimSpace(
				json.Number(string(rune('0'+numero%10))).String(),
			),
			" ",
			"",
		), " "),
	)
}
