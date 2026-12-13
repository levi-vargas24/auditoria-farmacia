package farmacias

import (
	"sync"
	"testing"
)

// Comprueba el registro y la consulta de una farmacia.
func TestRegistrarYObtenerFarmacia(t *testing.T) {
	repositorio := NuevoRepositorioFarmacias()

	farmacia, err := repositorio.Registrar(
		"Farmacia Central",
		"Av. Amazonas",
		"Quito",
	)

	if err != nil {
		t.Fatalf("No se pudo registrar la farmacia: %v", err)
	}

	if farmacia.ID() != 1 {
		t.Errorf("Se esperaba ID 1, se obtuvo %d", farmacia.ID())
	}

	consultada, err := repositorio.Obtener(1)
	if err != nil {
		t.Fatalf("No se pudo obtener la farmacia: %v", err)
	}

	if consultada.Nombre() != "Farmacia Central" {
		t.Errorf("Nombre incorrecto: %s", consultada.Nombre())
	}

	if !consultada.Activa() {
		t.Error("La farmacia debería estar activa inicialmente")
	}
}

// Comprueba las validaciones, modificaciones y estados.
func TestValidacionesYModificacionesFarmacia(t *testing.T) {
	_, err := NewFarmacia(0, "Farmacia", "Av. Amazonas", "Quito")
	if err == nil {
		t.Error("Se esperaba un error por identificador inválido")
	}

	repositorio := NuevoRepositorioFarmacias()

	farmacia, err := repositorio.Registrar(
		"Farmacia Norte",
		"Av. 10 de Agosto",
		"Quito",
	)
	if err != nil {
		t.Fatalf("Error al registrar farmacia: %v", err)
	}

	if err := farmacia.SetNombre(""); err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}

	if err := farmacia.SetNombre("Farmacia Sur"); err != nil {
		t.Fatalf("No se pudo modificar el nombre: %v", err)
	}

	if farmacia.Nombre() != "Farmacia Sur" {
		t.Error("El nombre no se actualizó correctamente")
	}

	farmacia.Desactivar()
	if farmacia.Activa() {
		t.Error("La farmacia debería estar desactivada")
	}

	farmacia.Reactivar()
	if !farmacia.Activa() {
		t.Error("La farmacia debería estar reactivada")
	}
}

// Comprueba que el repositorio admite registros simultáneos.
func TestRegistroConcurrenteFarmacias(t *testing.T) {
	repositorio := NuevoRepositorioFarmacias()

	const cantidad = 30

	var grupo sync.WaitGroup
	errores := make([]error, cantidad)

	for i := 0; i < cantidad; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			_, err := repositorio.Registrar(
				"Farmacia de Prueba",
				"Direccion de Prueba",
				"Quito",
			)

			errores[indice] = err
		}(i)
	}

	grupo.Wait()

	for i, err := range errores {
		if err != nil {
			t.Errorf("Error en el registro %d: %v", i, err)
		}
	}

	lista := repositorio.Listar()

	if len(lista) != cantidad {
		t.Fatalf(
			"Se esperaban %d farmacias y se encontraron %d",
			cantidad,
			len(lista),
		)
	}

	// Comprueba que los identificadores sean únicos y consecutivos.
	for i, farmacia := range lista {
		idEsperado := i + 1

		if farmacia.ID() != idEsperado {
			t.Errorf(
				"Se esperaba el ID %d y se obtuvo %d",
				idEsperado,
				farmacia.ID(),
			)
		}
	}
}
