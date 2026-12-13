package catalogo

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Comprueba que el constructor cree correctamente un producto.
func TestNewProducto(t *testing.T) {
	producto, err := NewProducto(1, " med001 ", "Paracetamol", "Analgesicos", 2.50)

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if producto.Codigo() != "MED001" {
		t.Errorf("Se esperaba MED001, se obtuvo %s", producto.Codigo())
	}

	if producto.Nombre() != "Paracetamol" {
		t.Errorf("Nombre incorrecto: %s", producto.Nombre())
	}

	if !producto.Activo() {
		t.Error("El producto debería estar activo inicialmente")
	}
}

// Comprueba que el constructor rechace datos inválidos.
func TestNewProductoDatosInvalidos(t *testing.T) {
	pruebas := []struct {
		nombre    string
		id        int
		codigo    string
		producto  string
		categoria string
		precio    float64
	}{
		{"ID inválido", 0, "MED001", "Paracetamol", "Analgesicos", 2.5},
		{"Código vacío", 1, "", "Paracetamol", "Analgesicos", 2.5},
		{"Nombre vacío", 1, "MED001", "", "Analgesicos", 2.5},
		{"Categoría vacía", 1, "MED001", "Paracetamol", "", 2.5},
		{"Precio cero", 1, "MED001", "Paracetamol", "Analgesicos", 0},
		{"Precio negativo", 1, "MED001", "Paracetamol", "Analgesicos", -2},
	}

	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) {
			producto, err := NewProducto(
				prueba.id,
				prueba.codigo,
				prueba.producto,
				prueba.categoria,
				prueba.precio,
			)

			if err == nil {
				t.Error("Se esperaba un error por datos inválidos")
			}

			if producto != nil {
				t.Error("No debería crearse un producto inválido")
			}
		})
	}
}

// Comprueba el registro y la normalización del código.
func TestRegistrarProducto(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	producto, err := repositorio.Registrar(
		" med001 ",
		"Paracetamol",
		"Analgesicos",
		2.50,
	)

	if err != nil {
		t.Fatalf("Error al registrar producto: %v", err)
	}

	if producto.Codigo() != "MED001" {
		t.Errorf("Se esperaba MED001, se obtuvo %s", producto.Codigo())
	}

	if producto.ID() != 1 {
		t.Errorf("Se esperaba ID 1, se obtuvo %d", producto.ID())
	}
}

// Comprueba que no se permitan códigos duplicados.
func TestRegistrarProductoDuplicado(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	_, err := repositorio.Registrar("MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatalf("No se esperaba un error inicial: %v", err)
	}

	_, err = repositorio.Registrar("med001", "Otro producto", "General", 3.0)

	if err == nil {
		t.Error("Se esperaba un error por código duplicado")
	}
}

// Comprueba que no se registren productos con datos inválidos.
func TestRegistrarProductoInvalido(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	_, err := repositorio.Registrar("", "Paracetamol", "Analgesicos", 2.5)

	if err == nil {
		t.Error("Se esperaba un error por código vacío")
	}

	if len(repositorio.Listar()) != 0 {
		t.Error("No debería haberse registrado ningún producto")
	}
}

// Comprueba la búsqueda por código sin importar mayúsculas o espacios.
func TestObtenerProducto(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	_, err := repositorio.Registrar("MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatal(err)
	}

	producto, err := repositorio.Obtener(" med001 ")

	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	if producto.Nombre() != "Paracetamol" {
		t.Errorf("Producto incorrecto: %s", producto.Nombre())
	}
}

// Comprueba que la búsqueda de un producto inexistente devuelva error.
func TestObtenerProductoInexistente(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	_, err := repositorio.Obtener("MED999")

	if err == nil {
		t.Error("Se esperaba un error por producto inexistente")
	}
}

// Comprueba que los productos se listen ordenados por ID.
func TestListarProductos(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	repositorio.Registrar("MED003", "Producto 3", "General", 3)
	repositorio.Registrar("MED001", "Producto 1", "General", 1)
	repositorio.Registrar("MED002", "Producto 2", "General", 2)

	productos := repositorio.Listar()

	if len(productos) != 3 {
		t.Fatalf("Se esperaban 3 productos, se obtuvieron %d", len(productos))
	}

	for i, producto := range productos {
		idEsperado := i + 1

		if producto.ID() != idEsperado {
			t.Errorf("Posición %d: se esperaba ID %d, se obtuvo %d",
				i, idEsperado, producto.ID())
		}
	}
}

// Comprueba que los setters permitan modificar datos válidos.
func TestModificarProducto(t *testing.T) {
	producto, err := NewProducto(1, "MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatal(err)
	}

	if err := producto.SetNombre("Ibuprofeno"); err != nil {
		t.Fatal(err)
	}

	if err := producto.SetCategoria("Antiinflamatorios"); err != nil {
		t.Fatal(err)
	}

	if err := producto.SetPrecio(3.5); err != nil {
		t.Fatal(err)
	}

	if producto.Nombre() != "Ibuprofeno" {
		t.Error("No se modificó correctamente el nombre")
	}

	if producto.Categoria() != "Antiinflamatorios" {
		t.Error("No se modificó correctamente la categoría")
	}

	if producto.Precio() != 3.5 {
		t.Error("No se modificó correctamente el precio")
	}
}

// Comprueba que los setters rechacen valores inválidos.
func TestModificarProductoDatosInvalidos(t *testing.T) {
	producto, err := NewProducto(1, "MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatal(err)
	}

	if producto.SetNombre(" ") == nil {
		t.Error("Se esperaba error por nombre vacío")
	}

	if producto.SetCategoria(" ") == nil {
		t.Error("Se esperaba error por categoría vacía")
	}

	if producto.SetPrecio(0) == nil {
		t.Error("Se esperaba error por precio cero")
	}

	if producto.SetPrecio(-1) == nil {
		t.Error("Se esperaba error por precio negativo")
	}
}

// Comprueba la desactivación y reactivación del producto.
func TestEstadoProducto(t *testing.T) {
	producto, err := NewProducto(1, "MED001", "Paracetamol", "Analgesicos", 2.5)
	if err != nil {
		t.Fatal(err)
	}

	producto.Desactivar()

	if producto.Activo() {
		t.Error("El producto debería estar desactivado")
	}

	producto.Reactivar()

	if !producto.Activo() {
		t.Error("El producto debería estar activo nuevamente")
	}
}

// Comprueba el registro de varios productos simultáneamente.
func TestRegistroProductosConcurrentes(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	const cantidadProductos = 30

	var grupo sync.WaitGroup
	errores := make([]string, cantidadProductos)

	for i := 0; i < cantidadProductos; i++ {
		grupo.Add(1)

		go func(indice int) {
			defer grupo.Done()

			codigo := "MED" + strconv.Itoa(indice+1)

			_, err := repositorio.Registrar(
				codigo,
				"Producto Concurrente",
				"General",
				2.5,
			)

			if err != nil {
				errores[indice] = err.Error()
			}
		}(i)
	}

	grupo.Wait()

	for i, mensaje := range errores {
		if mensaje != "" {
			t.Errorf("Error al registrar producto %d: %s", i, mensaje)
		}
	}

	productos := repositorio.Listar()

	if len(productos) != cantidadProductos {
		t.Errorf("Se esperaban %d productos, se obtuvieron %d",
			cantidadProductos, len(productos))
	}

	// Comprueba que los identificadores sean únicos.
	ids := make(map[int]bool)

	for _, producto := range productos {
		if ids[producto.ID()] {
			t.Errorf("Se encontró un ID duplicado: %d", producto.ID())
		}

		ids[producto.ID()] = true
	}
}

// Comprueba que los códigos registrados no contengan espacios externos.
func TestNormalizacionCodigo(t *testing.T) {
	repositorio := NuevoRepositorioCatalogo()

	producto, err := repositorio.Registrar(
		"  med010  ",
		"Producto de prueba",
		"General",
		2.5,
	)

	if err != nil {
		t.Fatal(err)
	}

	if producto.Codigo() != strings.ToUpper(strings.TrimSpace(producto.Codigo())) {
		t.Error("El código no se normalizó correctamente")
	}
}
