package reportes

import (
	"testing"

	"auditoria-farmacia/resultados"
)

// crearRepositorioPrueba prepara un historial con varias auditorías.
func crearRepositorioPrueba(t *testing.T) *resultados.RepositorioResultados {
	t.Helper()

	repositorio := resultados.NuevoRepositorioResultados()

	// Primera auditoría: 2 productos encontrados y 1 no encontrado.
	detalles1 := []resultados.DetalleResultado{}

	d1, err := resultados.NuevoDetalleResultado("MED001", "Paracetamol", true)
	if err != nil {
		t.Fatal(err)
	}
	detalles1 = append(detalles1, d1)

	d2, err := resultados.NuevoDetalleResultado("MED002", "Ibuprofeno", false)
	if err != nil {
		t.Fatal(err)
	}
	detalles1 = append(detalles1, d2)

	d3, err := resultados.NuevoDetalleResultado("MED003", "Aspirina", true)
	if err != nil {
		t.Fatal(err)
	}
	detalles1 = append(detalles1, d3)

	_, err = repositorio.RegistrarAuditoria(
		1,
		"Farmacia Norte",
		"Auditor Uno",
		detalles1,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Segunda auditoría: misma farmacia y auditor, 1 producto encontrado.
	detalles2 := []resultados.DetalleResultado{}

	d4, err := resultados.NuevoDetalleResultado("MED004", "Loratadina", true)
	if err != nil {
		t.Fatal(err)
	}
	detalles2 = append(detalles2, d4)

	_, err = repositorio.RegistrarAuditoria(
		1,
		"Farmacia Norte",
		"Auditor Uno",
		detalles2,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Tercera auditoría: otra farmacia y otro auditor.
	detalles3 := []resultados.DetalleResultado{}

	d5, err := resultados.NuevoDetalleResultado("MED005", "Omeprazol", false)
	if err != nil {
		t.Fatal(err)
	}
	detalles3 = append(detalles3, d5)

	_, err = repositorio.RegistrarAuditoria(
		2,
		"Farmacia Sur",
		"Auditor Dos",
		detalles3,
	)
	if err != nil {
		t.Fatal(err)
	}

	return repositorio
}

// Comprueba que un historial vacío genere estadísticas en cero.
func TestGenerarEstadisticasVacias(t *testing.T) {
	repositorio := resultados.NuevoRepositorioResultados()

	estadisticas := GenerarEstadisticas(repositorio)

	if estadisticas.TotalAuditorias() != 0 {
		t.Error("El total de auditorías debería ser cero")
	}

	if estadisticas.TotalFarmacias() != 0 {
		t.Error("El total de farmacias debería ser cero")
	}

	if estadisticas.TotalAuditores() != 0 {
		t.Error("El total de auditores debería ser cero")
	}

	if estadisticas.TotalProductos() != 0 {
		t.Error("El total de productos debería ser cero")
	}

	if estadisticas.Porcentaje() != 0 {
		t.Error("El porcentaje debería ser cero")
	}
}

// Comprueba los indicadores generales del historial.
func TestGenerarEstadisticas(t *testing.T) {
	repositorio := crearRepositorioPrueba(t)

	estadisticas := GenerarEstadisticas(repositorio)

	if estadisticas.TotalAuditorias() != 3 {
		t.Errorf("Se esperaban 3 auditorías, se obtuvieron %d",
			estadisticas.TotalAuditorias())
	}

	if estadisticas.TotalFarmacias() != 2 {
		t.Errorf("Se esperaban 2 farmacias únicas, se obtuvieron %d",
			estadisticas.TotalFarmacias())
	}

	if estadisticas.TotalAuditores() != 2 {
		t.Errorf("Se esperaban 2 auditores únicos, se obtuvieron %d",
			estadisticas.TotalAuditores())
	}

	if estadisticas.TotalProductos() != 5 {
		t.Errorf("Se esperaban 5 productos, se obtuvieron %d",
			estadisticas.TotalProductos())
	}

	if estadisticas.Encontrados() != 3 {
		t.Errorf("Se esperaban 3 productos encontrados, se obtuvieron %d",
			estadisticas.Encontrados())
	}

	if estadisticas.NoEncontrados() != 2 {
		t.Errorf("Se esperaban 2 productos no encontrados, se obtuvieron %d",
			estadisticas.NoEncontrados())
	}

	if estadisticas.Porcentaje() != 60 {
		t.Errorf("Se esperaba un porcentaje de 60, se obtuvo %.2f",
			estadisticas.Porcentaje())
	}
}

// Comprueba que el porcentaje sea cero cuando no hay productos.
func TestPorcentajeSinProductos(t *testing.T) {
	repositorio := resultados.NuevoRepositorioResultados()

	estadisticas := GenerarEstadisticas(repositorio)

	if estadisticas.Porcentaje() != 0 {
		t.Errorf("Se esperaba 0, se obtuvo %.2f", estadisticas.Porcentaje())
	}
}
