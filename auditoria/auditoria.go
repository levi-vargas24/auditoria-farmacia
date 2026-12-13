package auditoria

import (
	"errors"
	"strings"

	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/resultados"
)

// ObtenerProductosEvaluables devuelve los productos activos
// asignados a una farmacia.
func ObtenerProductosEvaluables(
	idFarmacia int,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
) ([]*catalogo.Producto, error) {

	// Comprobamos que la farmacia exista.
	farmacia, err := repositorioFarmacias.Obtener(idFarmacia)
	if err != nil {
		return nil, err
	}

	// No se pueden realizar auditorias en farmacias inactivas.
	if !farmacia.Activa() {
		return nil, errors.New("no se puede realizar una auditoria en una farmacia inactiva")
	}

	// Obtenemos todos los productos asignados.
	productosAsignados, err := repositorioAsignaciones.ListarProductos(idFarmacia)
	if err != nil {
		return nil, err
	}

	// Creamos un slice para almacenar solamente
	// los productos que deben ser evaluados.
	productosEvaluables := make([]*catalogo.Producto, 0)

	for _, producto := range productosAsignados {

		// Los productos inactivos no participan en la auditoria.
		if producto.Activo() {
			productosEvaluables = append(productosEvaluables, producto)
		}
	}

	if len(productosEvaluables) == 0 {
		return nil, errors.New("la farmacia no tiene productos activos asignados para auditar")
	}

	return productosEvaluables, nil
}

// RegistrarAuditoria guarda los resultados de una auditoria.
// El mapa respuestas relaciona el codigo del producto
// con su resultado: true = encontrado, false = no encontrado.
func RegistrarAuditoria(
	idFarmacia int,
	nombreAuditor string,
	respuestas map[string]bool,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) (*resultados.Auditoria, error) {

	nombreAuditor = strings.TrimSpace(nombreAuditor)

	if nombreAuditor == "" {
		return nil, errors.New("el nombre del auditor es obligatorio")
	}

	// Obtenemos la farmacia.
	farmacia, err := repositorioFarmacias.Obtener(idFarmacia)
	if err != nil {
		return nil, err
	}

	// Verificamos que la farmacia siga activa.
	if !farmacia.Activa() {
		return nil, errors.New("la farmacia se encuentra inactiva")
	}

	// Obtenemos los productos que deben evaluarse.
	productos, err := ObtenerProductosEvaluables(
		idFarmacia,
		repositorioFarmacias,
		repositorioAsignaciones,
	)
	if err != nil {
		return nil, err
	}

	// Preparamos los detalles de la auditoria.
	detalles := make([]resultados.DetalleResultado, 0, len(productos))

	for _, producto := range productos {

		codigo := producto.Codigo()

		// Comprobamos que exista una respuesta para cada producto.
		encontrado, respondido := respuestas[codigo]

		if !respondido {
			return nil, errors.New("falta registrar el resultado del producto: " + codigo)
		}

		// Creamos el resultado individual del producto.
		detalle, err := resultados.NuevoDetalleResultado(
			codigo,
			producto.Nombre(),
			encontrado,
		)

		if err != nil {
			return nil, err
		}

		detalles = append(detalles, detalle)
	}

	// Registramos la auditoria completa en el historial.
	nuevaAuditoria, err := repositorioResultados.RegistrarAuditoria(
		farmacia.ID(),
		farmacia.Nombre(),
		nombreAuditor,
		detalles,
	)

	if err != nil {
		return nil, err
	}

	return nuevaAuditoria, nil
}
