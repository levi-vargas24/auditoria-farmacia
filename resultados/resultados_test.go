package resultados

import (
	"strconv"
	"sync"
	"testing"
)

// Prepara detalles de prueba para una auditoría.
func crearDetallesPrueba(t *testing.T) []DetalleResultado {
	t.Helper()

	detalle, err := NuevoDetalleResultado("MED001", "Paracetamol", true)
	if err != nil {
		t.Fatal(err)
	}

	detalle2, err := NuevoDetalleResultado("MED002", "Ibuprofeno", false)
	if err != nil {
		t.Fatal(err)
	}

	return []DetalleResultado{detalle, detalle2}
}

// Comprueba la creación y normalización de un detalle.
func TestNuevoDetalleResultado(t *testing.T) {
	detalle, err := NuevoDetalleResultado(" med001 ", " Paracetamol ", true)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if detalle.Codigo() != "MED001" {
		t.Errorf("Código incorrecto: %s", detalle.Codigo())
	}

	if detalle.Nombre() != "Paracetamol" {
		t.Errorf("Nombre incorrecto: %s", detalle.Nombre())
	}

	if !detalle.Encontrado() {
		t.Error("El producto debería estar marcado como encontrado")
	}
}

// Comprueba que no se creen detalles con datos vacíos.
func TestNuevoDetalleResultadoInvalido(t *testing.T) {
	pruebas := []struct {
		nombre   string
		codigo   string
		producto string
	}{
		{"Código vacío", "", "Paracetamol"},
		{"Nombre vacío", "MED001", ""},
	}

	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) {
			_, err := NuevoDetalleResultado(
				prueba.codigo,
				prueba.producto,
				true,
			)

			if err == nil {
				t.Error("Se esperaba un error por datos vacíos")
			}
		})
	}
}

// Comprueba que se pueda registrar una auditoría correctamente.
func TestRegistrarAuditoria(t *testing.T) {
	repositorio := NuevoRepositorioResultados()
	detalles := crearDetallesPrueba(t)

	auditoria, err := repositorio.RegistrarAuditoria(
		1,
		"Farmacia Central",
		"Auditor de Prueba",
		detalles,
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if auditoria.ID() != 1 {
		t.Errorf("Se esperaba ID 1, se obtuvo %d", auditoria.ID())
	}

	if auditoria.IDFarmacia() != 1 {
		t.Errorf("ID de farmacia incorrecto: %d", auditoria.IDFarmacia())
	}

	if auditoria.NombreFarmacia() != "Farmacia Central" {
		t.Errorf("Nombre de farmacia incorrecto: %s", auditoria.NombreFarmacia())
	}

	if auditoria.NombreAuditor() != "Auditor de Prueba" {
		t.Errorf("Nombre de auditor incorrecto: %s", auditoria.NombreAuditor())
	}

	if len(auditoria.Detalles()) != 2 {
		t.Errorf("Se esperaban 2 detalles, se obtuvieron %d", len(auditoria.Detalles()))
	}

	if auditoria.Fecha().IsZero() {
		t.Error("La fecha de auditoría no debería estar vacía")
	}
}

// Comprueba que el registro rechace datos inválidos.
func TestRegistrarAuditoriaDatosInvalidos(t *testing.T) {
	repositorio := NuevoRepositorioResultados()
	detalles := crearDetallesPrueba(t)

	pruebas := []struct {
		nombre         string
		idFarmacia     int
		nombreFarmacia string
		nombreAuditor  string
		detalles       []DetalleResultado
	}{
		{"ID inválido", 0, "Farmacia Central", "Auditor", detalles},
		{"Nombre de farmacia vacío", 1, "", "Auditor", detalles},
		{"Nombre de auditor vacío", 1, "Farmacia Central", "", detalles},
		{"Sin detalles", 1, "Farmacia Central", "Auditor", nil},
	}

	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) {
			_, err := repositorio.RegistrarAuditoria(
				prueba.idFarmacia,
				prueba.nombreFarmacia,
				prueba.nombreAuditor,
				prueba.detalles,
			)

			if err == nil {
				t.Error("Se esperaba un error por datos inválidos")
			}
		})
	}

	if len(repositorio.ListarAuditorias()) != 0 {
		t.Error("No deberían existir auditorías después de registros inválidos")
	}
}

// Comprueba que los espacios externos se eliminen de los nombres.
func TestNormalizacionDatosAuditoria(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	auditoria, err := repositorio.RegistrarAuditoria(
		1,
		"  Farmacia Central  ",
		"  Auditor de Prueba  ",
		crearDetallesPrueba(t),
	)

	if err != nil {
		t.Fatal(err)
	}

	if auditoria.NombreFarmacia() != "Farmacia Central" {
		t.Error("El nombre de farmacia no se normalizó")
	}

	if auditoria.NombreAuditor() != "Auditor de Prueba" {
		t.Error("El nombre del auditor no se normalizó")
	}
}

// Comprueba la consulta de una auditoría por su identificador.
func TestObtenerAuditoria(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	registrada, err := repositorio.RegistrarAuditoria(
		1, "Farmacia Central", "Auditor", crearDetallesPrueba(t),
	)
	if err != nil {
		t.Fatal(err)
	}

	auditoria, err := repositorio.ObtenerAuditoria(registrada.ID())

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if auditoria.ID() != registrada.ID() {
		t.Error("Se obtuvo una auditoría diferente")
	}
}

// Comprueba que se devuelva un error al buscar una auditoría inexistente.
func TestObtenerAuditoriaInexistente(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	_, err := repositorio.ObtenerAuditoria(999)

	if err == nil {
		t.Error("Se esperaba un error por auditoría inexistente")
	}
}

// Comprueba que las auditorías se listen ordenadas por ID.
func TestListarAuditorias(t *testing.T) {
	repositorio := NuevoRepositorioResultados()
	detalles := crearDetallesPrueba(t)

	repositorio.RegistrarAuditoria(1, "Farmacia 1", "Auditor", detalles)
	repositorio.RegistrarAuditoria(2, "Farmacia 2", "Auditor", detalles)
	repositorio.RegistrarAuditoria(3, "Farmacia 3", "Auditor", detalles)

	auditorias := repositorio.ListarAuditorias()

	if len(auditorias) != 3 {
		t.Fatalf("Se esperaban 3 auditorías, se obtuvieron %d", len(auditorias))
	}

	for i, auditoria := range auditorias {
		idEsperado := i + 1

		if auditoria.ID() != idEsperado {
			t.Errorf("Se esperaba ID %d, se obtuvo %d", idEsperado, auditoria.ID())
		}
	}
}

// Comprueba que el listado vacío no genere errores.
func TestListarAuditoriasVacio(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	auditorias := repositorio.ListarAuditorias()

	if len(auditorias) != 0 {
		t.Errorf("Se esperaba una lista vacía, se obtuvieron %d registros", len(auditorias))
	}
}

// Comprueba que modificar la lista original no altere los datos guardados.
func TestCopiaDetallesAlRegistrar(t *testing.T) {
	repositorio := NuevoRepositorioResultados()
	detalles := crearDetallesPrueba(t)

	auditoria, err := repositorio.RegistrarAuditoria(
		1, "Farmacia Central", "Auditor", detalles,
	)
	if err != nil {
		t.Fatal(err)
	}

	detalles[0], _ = NuevoDetalleResultado("MED999", "Producto Modificado", false)

	detallesGuardados := auditoria.Detalles()

	if detallesGuardados[0].Codigo() != "MED001" {
		t.Error("La auditoría fue modificada desde la lista original")
	}
}

// Comprueba que modificar la copia obtenida no altere la auditoría.
func TestDetallesDevuelveCopia(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	auditoria, err := repositorio.RegistrarAuditoria(
		1, "Farmacia Central", "Auditor", crearDetallesPrueba(t),
	)
	if err != nil {
		t.Fatal(err)
	}

	copia := auditoria.Detalles()
	copia[0], _ = NuevoDetalleResultado("MED999", "Producto Modificado", false)

	originales := auditoria.Detalles()

	if originales[0].Codigo() != "MED001" {
		t.Error("La copia modificó los detalles originales")
	}
}

// Comprueba el registro simultáneo de varias auditorías.
func TestRegistroAuditoriasConcurrentes(t *testing.T) {
	repositorio := NuevoRepositorioResultados()

	const cantidad = 30

	var grupo sync.WaitGroup
	errores := make([]string, cantidad)

	for i := 0; i < cantidad; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			_, err := repositorio.RegistrarAuditoria(
				indice+1,
				"Farmacia "+strconv.Itoa(indice+1),
				"Auditor Concurrente",
				crearDetallesPrueba(t),
			)

			if err != nil {
				errores[indice] = err.Error()
			}
		}(i)
	}

	grupo.Wait()

	for i, mensaje := range errores {
		if mensaje != "" {
			t.Errorf("Error en auditoría %d: %s", i+1, mensaje)
		}
	}

	auditorias := repositorio.ListarAuditorias()

	if len(auditorias) != cantidad {
		t.Errorf("Se esperaban %d auditorías, se obtuvieron %d",
			cantidad, len(auditorias))
	}

	// Comprueba que los identificadores sean únicos.
	ids := make(map[int]bool)

	for _, auditoria := range auditorias {
		if ids[auditoria.ID()] {
			t.Errorf("Se encontró un ID duplicado: %d", auditoria.ID())
		}

		ids[auditoria.ID()] = true
	}
}
