package farmacias

import (
	"errors"
	"sort"
	"strings"
)

// Farmacia representa un establecimiento registrado en el sistema.
// Sus campos privados protegen la informacion de modificaciones directas.
type Farmacia struct {
	id        int
	nombre    string
	direccion string
	ciudad    string
	activa    bool
}

// Mapa que almacena las farmacias utilizando su ID como clave.
// Se utilizan punteros para poder modificar los registros originales.
var farmaciasRegistradas = make(map[int]*Farmacia)

// Contador para generar identificadores unicos.
var siguienteID = 1

// NewFarmacia es el constructor de una farmacia.
// Valida los datos antes de crear la estructura.
func NewFarmacia(id int, nombre, direccion, ciudad string) (*Farmacia, error) {

	nombre = strings.TrimSpace(nombre)
	direccion = strings.TrimSpace(direccion)
	ciudad = strings.TrimSpace(ciudad)

	if id <= 0 {
		return nil, errors.New("el identificador debe ser mayor que cero")
	}

	if nombre == "" {
		return nil, errors.New("el nombre de la farmacia es obligatorio")
	}

	if direccion == "" {
		return nil, errors.New("la direccion de la farmacia es obligatoria")
	}

	if ciudad == "" {
		return nil, errors.New("la ciudad de la farmacia es obligatoria")
	}

	return &Farmacia{
		id:        id,
		nombre:    nombre,
		direccion: direccion,
		ciudad:    ciudad,
		activa:    true,
	}, nil
}

// RegistrarFarmacia crea una farmacia y la almacena en el mapa.
func RegistrarFarmacia(nombre, direccion, ciudad string) (*Farmacia, error) {

	farmacia, err := NewFarmacia(siguienteID, nombre, direccion, ciudad)
	if err != nil {
		return nil, err
	}

	farmaciasRegistradas[siguienteID] = farmacia
	siguienteID++

	return farmacia, nil
}

// ObtenerFarmacia busca una farmacia mediante su identificador.
func ObtenerFarmacia(id int) (*Farmacia, error) {

	farmacia, existe := farmaciasRegistradas[id]

	if !existe {
		return nil, errors.New("no existe una farmacia con ese identificador")
	}

	return farmacia, nil
}

// ListarFarmacias devuelve las farmacias registradas en un slice.
// Se ordenan por ID para presentar los resultados de forma organizada.
func ListarFarmacias() []*Farmacia {

	lista := make([]*Farmacia, 0, len(farmaciasRegistradas))

	for _, farmacia := range farmaciasRegistradas {
		lista = append(lista, farmacia)
	}

	// Ordenamos el slice por identificador.
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})

	return lista
}

// SetNombre modifica el nombre despues de validar el nuevo valor.
func (f *Farmacia) SetNombre(nombre string) error {

	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacio")
	}

	f.nombre = nombre
	return nil
}

// SetDireccion modifica la direccion de la farmacia.
func (f *Farmacia) SetDireccion(direccion string) error {

	direccion = strings.TrimSpace(direccion)

	if direccion == "" {
		return errors.New("la direccion no puede estar vacia")
	}

	f.direccion = direccion
	return nil
}

// SetCiudad modifica la ciudad de la farmacia.
func (f *Farmacia) SetCiudad(ciudad string) error {

	ciudad = strings.TrimSpace(ciudad)

	if ciudad == "" {
		return errors.New("la ciudad no puede estar vacia")
	}

	f.ciudad = ciudad
	return nil
}

// Desactivar cambia el estado de la farmacia sin eliminar su registro.
// Esto permite conservar su identificador para futuras referencias.
func (f *Farmacia) Desactivar() {
	f.activa = false
}

// Reactivar permite habilitar nuevamente una farmacia.
func (f *Farmacia) Reactivar() {
	f.activa = true
}

// Metodos de consulta para acceder a los campos privados.

func (f *Farmacia) ID() int {
	return f.id
}

func (f *Farmacia) Nombre() string {
	return f.nombre
}

func (f *Farmacia) Direccion() string {
	return f.direccion
}

func (f *Farmacia) Ciudad() string {
	return f.ciudad
}

func (f *Farmacia) Activa() bool {
	return f.activa
}
