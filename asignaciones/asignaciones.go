package asignaciones

import (
	"errors"
	"sort"
	"strings"

	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
)

// Se almacenan los productos asignados a cada farmacia.
// La clave externa es el ID de la farmacia.
// El mapa interno guarda los códigos de los productos.
// struct{} permite representar un conjunto sin almacenar valores adicionales.
var asignacionesPorFarmacia = make(map[int]map[string]struct{})

// AsignarProducto relaciona un producto existente con una farmacia existente.
func AsignarProducto(idFarmacia int, codigoProducto string) error {

	// Comprobamos que la farmacia exista.
	farmacia, err := farmacias.ObtenerFarmacia(idFarmacia)
	if err != nil {
		return err
	}

	// Solo se permiten asignaciones a farmacias activas.
	if !farmacia.Activa() {
		return errors.New("no se puede asignar productos a una farmacia inactiva")
	}

	// Normalizamos el código del producto.
	codigoProducto = strings.ToUpper(strings.TrimSpace(codigoProducto))

	// Comprobamos que el producto exista.
	producto, err := catalogo.ObtenerProducto(codigoProducto)
	if err != nil {
		return err
	}

	// No comprobamos si el producto está activo o inactivo.
	// Ambos estados pueden tener asignaciones.

	// Si la farmacia todavía no tiene asignaciones,
	// creamos su mapa interno.
	if asignacionesPorFarmacia[idFarmacia] == nil {
		asignacionesPorFarmacia[idFarmacia] = make(map[string]struct{})
	}

	// Evitamos asignar dos veces el mismo producto
	// a una misma farmacia.
	if _, existe := asignacionesPorFarmacia[idFarmacia][producto.Codigo()]; existe {
		return errors.New("el producto ya está asignado a esta farmacia")
	}

	// Registramos la asignación.
	asignacionesPorFarmacia[idFarmacia][producto.Codigo()] = struct{}{}

	return nil
}

// RetirarProducto elimina la relación entre un producto y una farmacia.
// No elimina el producto del catálogo.
func RetirarProducto(idFarmacia int, codigoProducto string) error {

	// Comprobamos que la farmacia exista.
	_, err := farmacias.ObtenerFarmacia(idFarmacia)
	if err != nil {
		return err
	}

	// Comprobamos que el producto exista.
	producto, err := catalogo.ObtenerProducto(codigoProducto)
	if err != nil {
		return err
	}

	// Comprobamos que la farmacia tenga asignaciones.
	if asignacionesPorFarmacia[idFarmacia] == nil {
		return errors.New("esta farmacia no tiene productos asignados")
	}

	// Comprobamos que el producto esté asignado.
	if _, existe := asignacionesPorFarmacia[idFarmacia][producto.Codigo()]; !existe {
		return errors.New("el producto no está asignado a esta farmacia")
	}

	// Eliminamos únicamente la asignación.
	delete(asignacionesPorFarmacia[idFarmacia], producto.Codigo())

	return nil
}

// ListarProductosAsignados devuelve todos los productos asignados
// a una farmacia, independientemente de su estado.
func ListarProductosAsignados(idFarmacia int) ([]*catalogo.Producto, error) {

	// Comprobamos que la farmacia exista.
	_, err := farmacias.ObtenerFarmacia(idFarmacia)
	if err != nil {
		return nil, err
	}

	productos := make([]*catalogo.Producto, 0)

	// Obtenemos los códigos asignados a la farmacia.
	for codigo := range asignacionesPorFarmacia[idFarmacia] {

		producto, err := catalogo.ObtenerProducto(codigo)
		if err != nil {
			return nil, err
		}

		productos = append(productos, producto)
	}

	// Ordenamos los productos por su ID para mostrarlos
	// siempre en el mismo orden.
	sort.Slice(productos, func(i, j int) bool {
		return productos[i].ID() < productos[j].ID()
	})

	return productos, nil
}

// ObtenerCodigosAsignados devuelve los códigos de los productos
// relacionados con una farmacia.
func ObtenerCodigosAsignados(idFarmacia int) ([]string, error) {

	// Comprobamos que la farmacia exista.
	_, err := farmacias.ObtenerFarmacia(idFarmacia)
	if err != nil {
		return nil, err
	}

	// Creamos un slice vacío para almacenar los códigos.
	codigos := make([]string, 0)

	// Recorremos las asignaciones de la farmacia.
	for codigo := range asignacionesPorFarmacia[idFarmacia] {
		codigos = append(codigos, codigo)
	}

	// Ordenamos los códigos alfabéticamente.
	sort.Strings(codigos)

	return codigos, nil
}
