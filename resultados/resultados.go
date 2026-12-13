package resultados

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

// DetalleResultado representa el resultado de revisar un producto.
type DetalleResultado struct {
	codigo     string
	nombre     string
	encontrado bool
}

// NuevoDetalleResultado crea un resultado individual para un producto.
func NuevoDetalleResultado(codigo, nombre string, encontrado bool) (DetalleResultado, error) {

	codigo = strings.ToUpper(strings.TrimSpace(codigo))
	nombre = strings.TrimSpace(nombre)

	if codigo == "" {
		return DetalleResultado{}, errors.New("el codigo del producto no puede estar vacio")
	}

	if nombre == "" {
		return DetalleResultado{}, errors.New("el nombre del producto no puede estar vacio")
	}

	return DetalleResultado{
		codigo:     codigo,
		nombre:     nombre,
		encontrado: encontrado,
	}, nil
}

// Getters de DetalleResultado.

func (d DetalleResultado) Codigo() string {
	return d.codigo
}

func (d DetalleResultado) Nombre() string {
	return d.nombre
}

func (d DetalleResultado) Encontrado() bool {
	return d.encontrado
}

// Auditoria representa una auditoria completa realizada en una farmacia.
type Auditoria struct {
	id             int
	idFarmacia     int
	nombreFarmacia string
	nombreAuditor  string
	fecha          time.Time
	detalles       []DetalleResultado
}

// RepositorioResultados almacena el historial de auditorias.
// Utiliza un mutex para proteger el acceso concurrente.
type RepositorioResultados struct {
	mu          sync.RWMutex
	auditorias  map[int]*Auditoria
	siguienteID int
}

// NuevoRepositorioResultados crea un repositorio vacio.
func NuevoRepositorioResultados() *RepositorioResultados {
	return &RepositorioResultados{
		auditorias:  make(map[int]*Auditoria),
		siguienteID: 1,
	}
}

// RegistrarAuditoria almacena una auditoria completa.
func (r *RepositorioResultados) RegistrarAuditoria(
	idFarmacia int,
	nombreFarmacia string,
	nombreAuditor string,
	detalles []DetalleResultado,
) (*Auditoria, error) {

	nombreFarmacia = strings.TrimSpace(nombreFarmacia)
	nombreAuditor = strings.TrimSpace(nombreAuditor)

	if idFarmacia <= 0 {
		return nil, errors.New("el ID de la farmacia debe ser positivo")
	}

	if nombreFarmacia == "" {
		return nil, errors.New("el nombre de la farmacia es obligatorio")
	}

	if nombreAuditor == "" {
		return nil, errors.New("el nombre del auditor es obligatorio")
	}

	if len(detalles) == 0 {
		return nil, errors.New("la auditoria debe contener al menos un producto")
	}

	// Copiamos los detalles para conservar los datos originales.
	detallesGuardados := make([]DetalleResultado, len(detalles))
	copy(detallesGuardados, detalles)

	// Protegemos la creacion y almacenamiento del registro.
	r.mu.Lock()
	defer r.mu.Unlock()

	// Creamos el registro de auditoria.
	nuevaAuditoria := &Auditoria{
		id:             r.siguienteID,
		idFarmacia:     idFarmacia,
		nombreFarmacia: nombreFarmacia,
		nombreAuditor:  nombreAuditor,
		fecha:          time.Now(),
		detalles:       detallesGuardados,
	}

	// Guardamos la auditoria en el mapa.
	r.auditorias[r.siguienteID] = nuevaAuditoria

	r.siguienteID++

	return nuevaAuditoria, nil
}

// ObtenerAuditoria busca una auditoria por su ID.
func (r *RepositorioResultados) ObtenerAuditoria(id int) (*Auditoria, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	auditoria, existe := r.auditorias[id]

	if !existe {
		return nil, errors.New("no existe una auditoria con ese ID")
	}

	return auditoria, nil
}

// ListarAuditorias devuelve todas las auditorias registradas.
func (r *RepositorioResultados) ListarAuditorias() []*Auditoria {

	r.mu.RLock()
	defer r.mu.RUnlock()

	lista := make([]*Auditoria, 0, len(r.auditorias))

	for _, auditoria := range r.auditorias {
		lista = append(lista, auditoria)
	}

	// Ordenamos por ID para mantener un orden de consulta.
	sort.Slice(lista, func(i, j int) bool {
		return lista[i].ID() < lista[j].ID()
	})

	return lista
}

// Getters de Auditoria.

func (a *Auditoria) ID() int {
	return a.id
}

func (a *Auditoria) IDFarmacia() int {
	return a.idFarmacia
}

func (a *Auditoria) NombreFarmacia() string {
	return a.nombreFarmacia
}

func (a *Auditoria) NombreAuditor() string {
	return a.nombreAuditor
}

func (a *Auditoria) Fecha() time.Time {
	return a.fecha
}

func (a *Auditoria) Detalles() []DetalleResultado {
	// Devolvemos una copia para evitar modificaciones externas.
	copia := make([]DetalleResultado, len(a.detalles))
	copy(copia, a.detalles)

	return copia
}
