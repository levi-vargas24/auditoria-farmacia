package auditoria

import (
	"testing"

	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/resultados"
)

// prepararEntornoPrueba crea los repositorios y datos necesarios
// para probar las operaciones de auditoría.
func prepararEntornoPrueba(t *testing.T) (
	*farmacias.RepositorioFarmacias,
	*catalogo.RepositorioCatalogo,
	*asignaciones.RepositorioAsignaciones,
	*resultados.RepositorioResultados,
	int,
) {
	t.Helper()

	repoFarmacias := farmacias.NuevoRepositorioFarmacias()
	repoCatalogo := catalogo.NuevoRepositorioCatalogo()
	repoResultados := resultados.NuevoRepositorioResultados()

	repoAsignaciones := asignaciones.NuevoRepositorioAsignaciones(
		repoFarmacias,
		repoCatalogo,
	)

	farmacia, err := repoFarmacias.Registrar(
		"Farmacia de Prueba",
		"Av. Principal",
		"Quito",
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repoCatalogo.Registrar(
		"MED001",
		"Paracetamol",
		"Analgésicos",
		2.50,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repoCatalogo.Registrar(
		"MED002",
		"Ibuprofeno",
		"Antiinflamatorios",
		3.50,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := repoAsignaciones.Asignar(farmacia.ID(), "MED001"); err != nil {
		t.Fatal(err)
	}

	if err := repoAsignaciones.Asignar(farmacia.ID(), "MED002"); err != nil {
		t.Fatal(err)
	}

	return repoFarmacias, repoCatalogo, repoAsignaciones,
		repoResultados, farmacia.ID()
}

// Comprueba que se obtengan los productos activos asignados.
func TestObtenerProductosEvaluables(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, _, id := prepararEntornoPrueba(t)

	productos, err := ObtenerProductosEvaluables(
		id,
		repoFarmacias,
		repoAsignaciones,
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if len(productos) != 2 {
		t.Fatalf("Se esperaban 2 productos, se obtuvieron %d", len(productos))
	}
}

// Comprueba que los productos inactivos no sean evaluados.
func TestObtenerProductosExcluyeInactivos(t *testing.T) {
	repoFarmacias, repoCatalogo, repoAsignaciones, _, id := prepararEntornoPrueba(t)

	producto, err := repoCatalogo.Obtener("MED002")
	if err != nil {
		t.Fatal(err)
	}

	producto.Desactivar()

	productos, err := ObtenerProductosEvaluables(
		id,
		repoFarmacias,
		repoAsignaciones,
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if len(productos) != 1 {
		t.Fatalf("Se esperaba 1 producto activo, se obtuvieron %d", len(productos))
	}

	if productos[0].Codigo() != "MED001" {
		t.Errorf("Producto inesperado: %s", productos[0].Codigo())
	}
}

// Comprueba que no se puedan obtener productos de una farmacia inexistente.
func TestObtenerProductosFarmaciaInexistente(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, _, _ := prepararEntornoPrueba(t)

	_, err := ObtenerProductosEvaluables(
		999,
		repoFarmacias,
		repoAsignaciones,
	)

	if err == nil {
		t.Error("Se esperaba un error por farmacia inexistente")
	}
}

// Comprueba que no se puedan evaluar productos en una farmacia inactiva.
func TestObtenerProductosFarmaciaInactiva(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, _, id := prepararEntornoPrueba(t)

	farmacia, err := repoFarmacias.Obtener(id)
	if err != nil {
		t.Fatal(err)
	}

	farmacia.Desactivar()

	_, err = ObtenerProductosEvaluables(
		id,
		repoFarmacias,
		repoAsignaciones,
	)

	if err == nil {
		t.Error("Se esperaba un error por farmacia inactiva")
	}
}

// Comprueba que se rechace una farmacia sin productos activos asignados.
func TestObtenerProductosSinActivos(t *testing.T) {
	repoFarmacias, repoCatalogo, repoAsignaciones, _, id := prepararEntornoPrueba(t)

	producto1, _ := repoCatalogo.Obtener("MED001")
	producto2, _ := repoCatalogo.Obtener("MED002")

	producto1.Desactivar()
	producto2.Desactivar()

	_, err := ObtenerProductosEvaluables(
		id,
		repoFarmacias,
		repoAsignaciones,
	)

	if err == nil {
		t.Error("Se esperaba un error por no tener productos activos")
	}
}

// Comprueba el registro correcto de una auditoría.
func TestRegistrarAuditoria(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, repoResultados, id := prepararEntornoPrueba(t)

	respuestas := map[string]bool{
		"MED001": true,
		"MED002": false,
	}

	auditoria, err := RegistrarAuditoria(
		id,
		"Auditor de Prueba",
		respuestas,
		repoFarmacias,
		repoAsignaciones,
		repoResultados,
	)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if auditoria == nil {
		t.Fatal("La auditoría no debería ser nil")
	}

	if len(auditoria.Detalles()) != 2 {
		t.Errorf("Se esperaban 2 detalles, se obtuvieron %d", len(auditoria.Detalles()))
	}

	historial := repoResultados.ListarAuditorias()

	if len(historial) != 1 {
		t.Errorf("Se esperaba 1 auditoría en el historial, se obtuvieron %d", len(historial))
	}
}

// Comprueba que sea obligatorio indicar el nombre del auditor.
func TestRegistrarAuditoriaSinNombre(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, repoResultados, id := prepararEntornoPrueba(t)

	_, err := RegistrarAuditoria(
		id,
		" ",
		map[string]bool{"MED001": true, "MED002": false},
		repoFarmacias,
		repoAsignaciones,
		repoResultados,
	)

	if err == nil {
		t.Error("Se esperaba un error por nombre de auditor vacío")
	}
}

// Comprueba que no se registre una auditoría para una farmacia inexistente.
func TestRegistrarAuditoriaFarmaciaInexistente(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, repoResultados, _ := prepararEntornoPrueba(t)

	_, err := RegistrarAuditoria(
		999,
		"Auditor de Prueba",
		map[string]bool{},
		repoFarmacias,
		repoAsignaciones,
		repoResultados,
	)

	if err == nil {
		t.Error("Se esperaba un error por farmacia inexistente")
	}
}

// Comprueba que no se registre una auditoría en una farmacia inactiva.
func TestRegistrarAuditoriaFarmaciaInactiva(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, repoResultados, id := prepararEntornoPrueba(t)

	farmacia, err := repoFarmacias.Obtener(id)
	if err != nil {
		t.Fatal(err)
	}

	farmacia.Desactivar()

	_, err = RegistrarAuditoria(
		id,
		"Auditor de Prueba",
		map[string]bool{"MED001": true, "MED002": false},
		repoFarmacias,
		repoAsignaciones,
		repoResultados,
	)

	if err == nil {
		t.Error("Se esperaba un error por farmacia inactiva")
	}
}

// Comprueba que se rechace una auditoría con respuestas incompletas.
func TestRegistrarAuditoriaRespuestaIncompleta(t *testing.T) {
	repoFarmacias, _, repoAsignaciones, repoResultados, id := prepararEntornoPrueba(t)

	_, err := RegistrarAuditoria(
		id,
		"Auditor de Prueba",
		map[string]bool{"MED001": true},
		repoFarmacias,
		repoAsignaciones,
		repoResultados,
	)

	if err == nil {
		t.Error("Se esperaba un error por faltar la respuesta de MED002")
	}

	if len(repoResultados.ListarAuditorias()) != 0 {
		t.Error("No debería guardarse una auditoría con respuestas incompletas")
	}
}
