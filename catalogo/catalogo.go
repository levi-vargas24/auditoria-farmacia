package catalogo

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

// Producto representa un producto disponible en el catalogo.
// Sus campos privados protegen la informacion de modificaciones directas.
type Producto struct {
	mu        sync.RWMutex
	id        int
	codigo    string
	nombre    string
	categoria string
	precio    float64
	activo    bool
}

// RepositorioCatalogo administra los productos registrados.
// El mutex protege el mapa y el contador de identificadores.
type RepositorioCatalogo struct {
	mu          sync.RWMutex
	registros   map[string]*Producto
	siguienteID int
}

// NuevoRepositorioCatalogo crea un repositorio vacio.
func NuevoRepositorioCatalogo() *RepositorioCatalogo {
	return &RepositorioCatalogo{
		registros:   make(map[string]*Producto),
		siguienteID: 1,
	}
}

// NewProducto es el constructor de un producto.
// Valida los datos antes de crear la estructura.
func NewProducto(id int, codigo, nombre, categoria string, precio float64) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)
	categoria = strings.TrimSpace(categoria)

	if id <= 0 {
		return nil, errors.New("el identificador debe ser mayor que cero")
	}

	if codigo == "" {
		return nil, errors.New("el codigo del producto es obligatorio")
	}

	if nombre == "" {
		return nil, errors.New("el nombre del producto es obligatorio")
	}

	if categoria == "" {
		return nil, errors.New("la categoria del producto es obligatoria")
	}

	if precio <= 0 {
		return nil, errors.New("el precio debe ser mayor que cero")
	}

	return &Producto{
		id:        id,
		codigo:    codigo,
		nombre:    nombre,
		categoria: categoria,
		precio:    precio,
		activo:    true,
	}, nil
}

// Registrar crea un producto y lo almacena en el repositorio.
func (r *RepositorioCatalogo) Registrar(
	codigo, nombre, categoria string,
	precio float64,
) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, existe := r.registros[codigo]; existe {
		return nil, errors.New("ya existe un producto con ese codigo")
	}

	producto, err := NewProducto(
		r.siguienteID,
		codigo,
		nombre,
		categoria,
		precio,
	)
	if err != nil {
		return nil, err
	}

	r.registros[codigo] = producto
	r.siguienteID++

	return producto, nil
}

// Obtener busca un producto mediante su codigo unico.
func (r *RepositorioCatalogo) Obtener(codigo string) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	r.mu.RLock()
	defer r.mu.RUnlock()

	producto, existe := r.registros[codigo]

	if !existe {
		return nil, errors.New("no existe un producto con ese codigo")
	}

	return producto, nil
}

// Listar devuelve los productos registrados ordenados por ID.
func (r *RepositorioCatalogo) Listar() []*Producto {

	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]*Producto, 0, len(r.registros))

	for _, producto := range r.registros {
		lista = append(lista, producto)
	}

	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})

	return lista
}

// SetNombre modifica el nombre despues de validar el nuevo valor.
func (p *Producto) SetNombre(nombre string) error {

	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.nombre = nombre
	return nil
}

// SetCategoria modifica la categoria despues de validarla.
func (p *Producto) SetCategoria(categoria string) error {

	categoria = strings.TrimSpace(categoria)

	if categoria == "" {
		return errors.New("la categoria no puede estar vacia")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.categoria = categoria
	return nil
}

// SetPrecio modifica el precio despues de validarlo.
func (p *Producto) SetPrecio(precio float64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.precio = precio
	return nil
}

// Desactivar cambia el estado sin eliminar el registro.
func (p *Producto) Desactivar() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.activo = false
}

// Reactivar permite habilitar nuevamente un producto.
func (p *Producto) Reactivar() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.activo = true
}

// Los getters utilizan RLock porque solamente leen informacion.

func (p *Producto) ID() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.id
}

func (p *Producto) Codigo() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.codigo
}

func (p *Producto) Nombre() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.nombre
}

func (p *Producto) Categoria() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.categoria
}

func (p *Producto) Precio() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.precio
}

func (p *Producto) Activo() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.activo
}
