package asignaciones

import (
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"fmt"
	"sync"
	"testing"
)

// Prepara los repositorios y los registros necesarios para las pruebas.
func prepararAsignaciones(t *testing.T) (
	*farmacias.RepositorioFarmacias,
	*catalogo.RepositorioCatalogo,
	*RepositorioAsignaciones,
) {
	t.Helper()

	repoFarmacias := farmacias.NuevoRepositorioFarmacias()
	repoCatalogo := catalogo.NuevoRepositorioCatalogo()

	_, err := repoFarmacias.Registrar("Farmacia Central", "Av. Principal", "Quito")
	if err != nil {
		t.Fatal(err)
	}

	_, err = repoFarmacias.Registrar("Farmacia Norte", "Av. Norte", "Quito")
	if err != nil {
		t.Fatal(err)
	}

	_, err = repoCatalogo.Registrar("MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repoCatalogo.Registrar("MED002", "Ibuprofeno", "Antiinflamatorios", 3.5)
	if err != nil {
		t.Fatal(err)
	}

	repoAsignaciones := NuevoRepositorioAsignaciones(repoFarmacias, repoCatalogo)

	return repoFarmacias, repoCatalogo, repoAsignaciones
}

// Comprueba que se pueda asignar un producto existente.
func TestAsignarProducto(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Asignar(1, "MED001")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != 1 || codigos[0] != "MED001" {
		t.Errorf("Asignación incorrecta: %v", codigos)
	}
}

// Comprueba que se rechace una farmacia inexistente.
func TestAsignarFarmaciaInexistente(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Asignar(999, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por farmacia inexistente")
	}
}

// Comprueba que se rechace un producto inexistente.
func TestAsignarProductoInexistente(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Asignar(1, "MED999")

	if err == nil {
		t.Error("Se esperaba un error por producto inexistente")
	}
}

// Comprueba que no se asignen productos a farmacias inactivas.
func TestAsignarFarmaciaInactiva(t *testing.T) {
	repoFarmacias, _, repositorio := prepararAsignaciones(t)

	farmacia, err := repoFarmacias.Obtener(1)
	if err != nil {
		t.Fatal(err)
	}

	farmacia.Desactivar()

	err = repositorio.Asignar(1, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por farmacia inactiva")
	}
}

// Comprueba que no se permita asignar dos veces el mismo producto.
func TestAsignarProductoDuplicado(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	if err := repositorio.Asignar(1, "MED001"); err != nil {
		t.Fatal(err)
	}

	err := repositorio.Asignar(1, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por asignación duplicada")
	}
}

// Comprueba que un producto pueda asignarse a farmacias diferentes.
func TestAsignarProductoVariasFarmacias(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	if err := repositorio.Asignar(1, "MED001"); err != nil {
		t.Fatal(err)
	}

	if err := repositorio.Asignar(2, "MED001"); err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}
}

// Comprueba que se normalicen los códigos con espacios y minúsculas.
func TestAsignarCodigoNormalizado(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Asignar(1, " med001 ")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != 1 || codigos[0] != "MED001" {
		t.Errorf("Código normalizado incorrectamente: %v", codigos)
	}
}

// Comprueba que se pueda retirar un producto asignado.
func TestRetirarProducto(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	if err := repositorio.Asignar(1, "MED001"); err != nil {
		t.Fatal(err)
	}

	err := repositorio.Retirar(1, "MED001")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != 0 {
		t.Errorf("Se esperaba una lista vacía, se obtuvo %v", codigos)
	}
}

// Comprueba que no se pueda retirar un producto no asignado.
func TestRetirarProductoNoAsignado(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Retirar(1, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por producto no asignado")
	}
}

// Comprueba que se informe cuando la farmacia no tiene asignaciones.
func TestRetirarSinAsignaciones(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Retirar(1, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por falta de asignaciones")
	}
}

// Comprueba que se rechace retirar productos de una farmacia inexistente.
func TestRetirarFarmaciaInexistente(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	err := repositorio.Retirar(999, "MED001")

	if err == nil {
		t.Error("Se esperaba un error por farmacia inexistente")
	}
}

// Comprueba que los códigos se devuelvan ordenados.
func TestListarCodigos(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	repositorio.Asignar(1, "MED002")
	repositorio.Asignar(1, "MED001")

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != 2 {
		t.Fatalf("Se esperaban 2 códigos, se obtuvieron %d", len(codigos))
	}

	if codigos[0] != "MED001" || codigos[1] != "MED002" {
		t.Errorf("Los códigos no están ordenados: %v", codigos)
	}
}

// Comprueba que se devuelvan los productos asignados ordenados por ID.
func TestListarProductos(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	repositorio.Asignar(1, "MED002")
	repositorio.Asignar(1, "MED001")

	productos, err := repositorio.ListarProductos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(productos) != 2 {
		t.Fatalf("Se esperaban 2 productos, se obtuvieron %d", len(productos))
	}

	if productos[0].ID() > productos[1].ID() {
		t.Error("Los productos no están ordenados por ID")
	}
}

// Comprueba que se puedan listar las asignaciones de una farmacia vacía.
func TestListarSinAsignaciones(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != 0 {
		t.Errorf("Se esperaba una lista vacía: %v", codigos)
	}
}

// Comprueba que no se puedan listar asignaciones de una farmacia inexistente.
func TestListarFarmaciaInexistente(t *testing.T) {
	_, _, repositorio := prepararAsignaciones(t)

	_, err := repositorio.ListarCodigos(999)

	if err == nil {
		t.Error("Se esperaba un error por farmacia inexistente")
	}
}

// Comprueba que se puedan realizar varias asignaciones simultáneas.
func TestAsignacionesConcurrentes(t *testing.T) {
	repoFarmacias, repoCatalogo, repositorio := prepararAsignaciones(t)

	const cantidad = 30

	// Registramos productos diferentes para asignarlos simultáneamente.
	for i := 3; i <= cantidad; i++ {
		_, err := repoCatalogo.Registrar(
			fmt.Sprintf("MED%03d", i),
			"Producto Concurrente",
			"General",
			2.5,
		)

		if err != nil {
			t.Fatal(err)
		}
	}

	// Confirmamos que la farmacia utilizada está activa.
	farmacia, err := repoFarmacias.Obtener(1)
	if err != nil {
		t.Fatal(err)
	}

	if !farmacia.Activa() {
		t.Fatal("La farmacia debería estar activa")
	}

	var grupo sync.WaitGroup
	errores := make([]string, cantidad)

	for i := 1; i <= cantidad; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			codigo := fmt.Sprintf("MED%03d", indice)

			if err := repositorio.Asignar(1, codigo); err != nil {
				errores[indice-1] = err.Error()
			}
		}(i)
	}

	grupo.Wait()

	for i, mensaje := range errores {
		if mensaje != "" {
			t.Errorf("Error en asignación %d: %s", i+1, mensaje)
		}
	}

	codigos, err := repositorio.ListarCodigos(1)
	if err != nil {
		t.Fatal(err)
	}

	if len(codigos) != cantidad {
		t.Errorf("Se esperaban %d asignaciones, se obtuvieron %d",
			cantidad, len(codigos))
	}
}
