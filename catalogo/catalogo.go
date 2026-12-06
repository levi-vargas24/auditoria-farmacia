package catalogo

import (
	"errors"
	"sort"
	"strings"
)

// Producto representa un producto disponible en el catalogo.
// Sus campos privados protegen la informacion de modificaciones directas.
type Producto struct {
	id        int
	codigo    string
	nombre    string
	categoria string
	precio    float64
	activo    bool
}

// Mapa que almacena los productos utilizando su codigo como clave.
// Los punteros permiten modificar los registros originales.
var productosRegistrados = make(map[string]*Producto)

// Contador para generar identificadores internos unicos.
var siguienteID = 1

// NewProducto es el constructor de un producto.
// Valida los datos antes de crear la estructura.
func NewProducto(codigo, nombre, categoria string, precio float64) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)
	categoria = strings.TrimSpace(categoria)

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
		id:        siguienteID,
		codigo:    codigo,
		nombre:    nombre,
		categoria: categoria,
		precio:    precio,
		activo:    true,
	}, nil
}

// RegistrarProducto crea un producto y lo almacena en el mapa.
// No permite registrar dos productos con el mismo codigo.
func RegistrarProducto(codigo, nombre, categoria string, precio float64) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	if _, existe := productosRegistrados[codigo]; existe {
		return nil, errors.New("ya existe un producto con ese codigo")
	}

	producto, err := NewProducto(codigo, nombre, categoria, precio)
	if err != nil {
		return nil, err
	}

	productosRegistrados[codigo] = producto
	siguienteID++

	return producto, nil
}

// ObtenerProducto busca un producto mediante su codigo unico.
func ObtenerProducto(codigo string) (*Producto, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))

	producto, existe := productosRegistrados[codigo]

	if !existe {
		return nil, errors.New("no existe un producto con ese codigo")
	}

	return producto, nil
}

// ListarProductos devuelve los productos registrados en un slice.
// Se ordenan por ID para presentar los resultados de forma organizada.
func ListarProductos() []*Producto {

	lista := make([]*Producto, 0, len(productosRegistrados))

	for _, producto := range productosRegistrados {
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

	p.nombre = nombre
	return nil
}

// SetCategoria modifica la categoria despues de validar el nuevo valor.
func (p *Producto) SetCategoria(categoria string) error {

	categoria = strings.TrimSpace(categoria)

	if categoria == "" {
		return errors.New("la categoria no puede estar vacia")
	}

	p.categoria = categoria
	return nil
}

// SetPrecio modifica el precio despues de validar el nuevo valor.
func (p *Producto) SetPrecio(precio float64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio
	return nil
}

// Desactivar cambia el estado del producto sin eliminar su registro.
func (p *Producto) Desactivar() {
	p.activo = false
}

// Reactivar permite habilitar nuevamente un producto.
func (p *Producto) Reactivar() {
	p.activo = true
}

// Metodos de consulta para acceder a los campos privados.

func (p *Producto) ID() int {
	return p.id
}

func (p *Producto) Codigo() string {
	return p.codigo
}

func (p *Producto) Nombre() string {
	return p.nombre
}

func (p *Producto) Categoria() string {
	return p.categoria
}

func (p *Producto) Precio() float64 {
	return p.precio
}

func (p *Producto) Activo() bool {
	return p.activo
}
