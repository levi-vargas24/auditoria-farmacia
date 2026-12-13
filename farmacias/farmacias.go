package farmacias

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

// Farmacia representa un establecimiento registrado.
// Sus campos privados protegen la informacion de modificaciones directas.
type Farmacia struct {
	mu        sync.RWMutex
	id        int
	nombre    string
	direccion string
	ciudad    string
	activa    bool
}

// RepositorioFarmacias administra las farmacias registradas.
// El mutex protege el mapa y el contador de identificadores.
type RepositorioFarmacias struct {
	mu          sync.RWMutex
	registros   map[int]*Farmacia
	siguienteID int
}

// NuevoRepositorioFarmacias crea un repositorio vacio.
func NuevoRepositorioFarmacias() *RepositorioFarmacias {
	return &RepositorioFarmacias{
		registros:   make(map[int]*Farmacia),
		siguienteID: 1,
	}
}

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

// Registrar crea una farmacia y la almacena en el repositorio.
func (r *RepositorioFarmacias) Registrar(nombre, direccion, ciudad string) (*Farmacia, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	farmacia, err := NewFarmacia(r.siguienteID, nombre, direccion, ciudad)
	if err != nil {
		return nil, err
	}

	r.registros[r.siguienteID] = farmacia
	r.siguienteID++

	return farmacia, nil
}

// Obtener busca una farmacia mediante su identificador.
func (r *RepositorioFarmacias) Obtener(id int) (*Farmacia, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	farmacia, existe := r.registros[id]
	if !existe {
		return nil, errors.New("no existe una farmacia con ese identificador")
	}

	return farmacia, nil
}

// Listar devuelve las farmacias registradas ordenadas por ID.
func (r *RepositorioFarmacias) Listar() []*Farmacia {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]*Farmacia, 0, len(r.registros))

	for _, farmacia := range r.registros {
		lista = append(lista, farmacia)
	}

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

	f.mu.Lock()
	defer f.mu.Unlock()

	f.nombre = nombre
	return nil
}

// SetDireccion modifica la direccion de la farmacia.
func (f *Farmacia) SetDireccion(direccion string) error {
	direccion = strings.TrimSpace(direccion)

	if direccion == "" {
		return errors.New("la direccion no puede estar vacia")
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.direccion = direccion
	return nil
}

// SetCiudad modifica la ciudad de la farmacia.
func (f *Farmacia) SetCiudad(ciudad string) error {
	ciudad = strings.TrimSpace(ciudad)

	if ciudad == "" {
		return errors.New("la ciudad no puede estar vacia")
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.ciudad = ciudad
	return nil
}

// Desactivar cambia el estado sin eliminar el registro.
func (f *Farmacia) Desactivar() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.activa = false
}

// Reactivar permite habilitar nuevamente una farmacia.
func (f *Farmacia) Reactivar() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.activa = true
}

// Los getters utilizan RLock porque solamente leen información.

func (f *Farmacia) ID() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.id
}

func (f *Farmacia) Nombre() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.nombre
}

func (f *Farmacia) Direccion() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.direccion
}

func (f *Farmacia) Ciudad() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.ciudad
}

func (f *Farmacia) Activa() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.activa
}
