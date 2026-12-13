package asignaciones

import (
	"errors"
	"sort"
	"strings"
	"sync"

	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
)

// RepositorioAsignaciones administra las relaciones entre farmacias
// y productos. El mutex protege el mapa ante accesos simultaneos.
type RepositorioAsignaciones struct {
	mu                      sync.RWMutex
	asignacionesPorFarmacia map[int]map[string]struct{}
	repositorioFarmacias    *farmacias.RepositorioFarmacias
	repositorioCatalogo     *catalogo.RepositorioCatalogo
}

// NuevoRepositorioAsignaciones crea un repositorio de asignaciones.
func NuevoRepositorioAsignaciones(
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
) *RepositorioAsignaciones {
	return &RepositorioAsignaciones{
		asignacionesPorFarmacia: make(map[int]map[string]struct{}),
		repositorioFarmacias:    repositorioFarmacias,
		repositorioCatalogo:     repositorioCatalogo,
	}
}

// Asignar relaciona un producto existente con una farmacia existente.
func (r *RepositorioAsignaciones) Asignar(
	idFarmacia int,
	codigoProducto string,
) error {

	// Comprobamos que la farmacia exista.
	farmacia, err := r.repositorioFarmacias.Obtener(idFarmacia)
	if err != nil {
		return err
	}

	// Solo se permiten asignaciones a farmacias activas.
	if !farmacia.Activa() {
		return errors.New("no se puede asignar productos a una farmacia inactiva")
	}

	// Normalizamos el codigo del producto.
	codigoProducto = strings.ToUpper(strings.TrimSpace(codigoProducto))

	// Comprobamos que el producto exista en el catalogo.
	producto, err := r.repositorioCatalogo.Obtener(codigoProducto)
	if err != nil {
		return err
	}

	// Los productos activos e inactivos pueden tener asignaciones.
	r.mu.Lock()
	defer r.mu.Unlock()

	// Creamos el mapa interno si es la primera asignacion.
	if r.asignacionesPorFarmacia[idFarmacia] == nil {
		r.asignacionesPorFarmacia[idFarmacia] = make(map[string]struct{})
	}

	// Evitamos duplicar una asignacion.
	if _, existe := r.asignacionesPorFarmacia[idFarmacia][producto.Codigo()]; existe {
		return errors.New("el producto ya está asignado a esta farmacia")
	}

	r.asignacionesPorFarmacia[idFarmacia][producto.Codigo()] = struct{}{}

	return nil
}

// Retirar elimina la relacion entre un producto y una farmacia.
func (r *RepositorioAsignaciones) Retirar(
	idFarmacia int,
	codigoProducto string,
) error {

	// Comprobamos que la farmacia exista.
	_, err := r.repositorioFarmacias.Obtener(idFarmacia)
	if err != nil {
		return err
	}

	// Comprobamos que el producto exista.
	producto, err := r.repositorioCatalogo.Obtener(
		strings.ToUpper(strings.TrimSpace(codigoProducto)),
	)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Comprobamos que existan asignaciones para la farmacia.
	if r.asignacionesPorFarmacia[idFarmacia] == nil {
		return errors.New("esta farmacia no tiene productos asignados")
	}

	// Comprobamos que el producto este asignado.
	if _, existe := r.asignacionesPorFarmacia[idFarmacia][producto.Codigo()]; !existe {
		return errors.New("el producto no está asignado a esta farmacia")
	}

	delete(r.asignacionesPorFarmacia[idFarmacia], producto.Codigo())

	return nil
}

// ListarCodigos devuelve los codigos asignados a una farmacia.
func (r *RepositorioAsignaciones) ListarCodigos(idFarmacia int) ([]string, error) {

	// Comprobamos que la farmacia exista.
	_, err := r.repositorioFarmacias.Obtener(idFarmacia)
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	codigos := make([]string, 0)

	for codigo := range r.asignacionesPorFarmacia[idFarmacia] {
		codigos = append(codigos, codigo)
	}

	sort.Strings(codigos)

	return codigos, nil
}

// ListarProductos devuelve los productos asignados a una farmacia.
func (r *RepositorioAsignaciones) ListarProductos(idFarmacia int) ([]*catalogo.Producto, error) {

	codigos, err := r.ListarCodigos(idFarmacia)
	if err != nil {
		return nil, err
	}

	productos := make([]*catalogo.Producto, 0, len(codigos))

	for _, codigo := range codigos {
		producto, err := r.repositorioCatalogo.Obtener(codigo)
		if err != nil {
			return nil, err
		}

		productos = append(productos, producto)
	}

	sort.Slice(productos, func(i, j int) bool {
		return productos[i].ID() < productos[j].ID()
	})

	return productos, nil
}
