# Sistema de Gestión de Auditorías de Farmacias

**Evaluación final – Generación de Servicios Web del Sistema**  
**Lenguaje:** Go 1.27.3  
**Repositorio:** https://github.com/levi-vargas24/auditoria-farmacia

## 1. Descripción del proyecto

Sistema desarrollado en Go para administrar farmacias, productos y asignaciones, realizar auditorías y consultar sus resultados mediante una aplicación de consola y servicios web REST que intercambian información en formato JSON.

La aplicación cuenta con dos perfiles:

- **Administrador:** gestiona usuarios, farmacias, catálogo de productos y asignaciones. También puede consultar el historial y los reportes.
- **Auditor:** realiza auditorías sobre los productos activos asignados previamente a una farmacia y puede consultar el catálogo.

El proyecto utiliza una arquitectura modular basada en paquetes y repositorios, separando la lógica de negocio, el almacenamiento en memoria y la comunicación mediante HTTP.

## 2. Objetivos

- Administrar usuarios, farmacias, productos y auditorías.
- Aplicar programación orientada a objetos mediante estructuras, métodos, constructores, encapsulación y composición.
- Implementar repositorios para centralizar el almacenamiento y acceso a los datos.
- Desarrollar servicios web mediante `net/http`.
- Intercambiar información mediante JSON utilizando `encoding/json`.
- Proteger el acceso concurrente a los datos mediante mecanismos de sincronización.
- Implementar pruebas unitarias, pruebas de integración HTTP y pruebas de concurrencia.

## 3. Tecnologías utilizadas

| Tecnología | Uso |
|---|---|
| Go 1.27.3 | Lenguaje de programación |
| `net/http` | Servidor y servicios web HTTP |
| `encoding/json` | Codificación y decodificación JSON |
| `sync` | Protección de acceso concurrente |
| `net/http/httptest` | Pruebas de servicios HTTP |
| Visual Studio Code | Entorno de desarrollo |
| Git | Control de versiones |
| GitHub | Repositorio del proyecto |

## 4. Estructura del proyecto

```text
auditoria-farmacia/
│
├── api/
│   ├── servidor.go
│   ├── rutas.go
│   ├── respuestas.go
│   ├── usuarios_handler.go
│   ├── farmacias_handler.go
│   ├── productos_handler.go
│   ├── asignaciones_handler.go
│   ├── auditorias_handler.go
│   ├── reportes_handler.go
│   └── servidor_test.go
│
├── usuarios/
├── farmacias/
├── catalogo/
├── asignaciones/
├── auditoria/
├── resultados/
├── reportes/
│
├── main.go
├── go.mod
└── README.md
```

Los paquetes principales contienen las entidades, repositorios y operaciones de cada módulo. Los archivos de menú gestionan la interacción por consola.

El paquete `api` contiene el servidor HTTP, las rutas, los controladores de cada servicio, las respuestas JSON y las pruebas de los endpoints.

`main.go` funciona como punto de entrada y coordina la inicialización de los repositorios y la ejecución del sistema.

## 5. Descripción de los módulos

| Módulo | Funcionalidad |
|---|---|
| **Usuarios** | Administra cuentas, autentica y diferencia los perfiles de administrador y auditor. |
| **Farmacias** | Registra, consulta, modifica, desactiva y reactiva establecimientos. |
| **Catálogo** | Administra productos, categorías, precios y estados. |
| **Asignaciones** | Relaciona productos con farmacias y permite asignarlos o retirarlos. |
| **Auditoría** | Obtiene los productos evaluables y registra las respuestas del auditor. |
| **Resultados** | Almacena las auditorías, sus fechas y los detalles de cada evaluación. |
| **Reportes** | Calcula estadísticas generales sobre las auditorías realizadas. |
| **API** | Expone las funcionalidades del sistema mediante servicios web HTTP y JSON. |

## 6. Arquitectura y decisiones de diseño

### Estructuras y métodos

Se utilizaron `struct` para representar las entidades principales: `Usuario`, `Farmacia`, `Producto`, `Auditoria` y `DetalleResultado`, entre otras.

Cada estructura cuenta con métodos y constructores que permiten crear, consultar o modificar sus datos mediante operaciones controladas.

### Repositorios

Se implementaron repositorios para centralizar la administración de los registros:

- `RepositorioUsuarios`
- `RepositorioFarmacias`
- `RepositorioCatalogo`
- `RepositorioAsignaciones`
- `RepositorioResultados`

Los repositorios encapsulan las estructuras de almacenamiento y proporcionan métodos para registrar, consultar, modificar y listar información.

Esto permite separar las operaciones de almacenamiento de la lógica de negocio y facilita que la aplicación de consola y la API compartan los mismos datos durante la ejecución.

### Maps y slices

Se seleccionaron las estructuras de datos según la operación requerida:

| Estructura | Justificación |
|---|---|
| `map[string]Usuario` | Buscar usuarios por username. |
| `map[int]*Farmacia` | Consultar farmacias por ID. |
| `map[string]*Producto` | Buscar productos por código. |
| `map[int]map[string]struct{}` | Relacionar farmacias con productos y evitar duplicados. |
| `map[int]*Auditoria` | Consultar auditorías por identificador. |
| `[]DetalleResultado` | Almacenar los productos evaluados en una auditoría. |

Los mapas facilitan las búsquedas mediante claves, mientras que los slices permiten manejar colecciones de tamaño variable.

### Encapsulación

Los atributos de las estructuras se declararon con nombres en minúscula para impedir su modificación directa desde otros paquetes.

Se implementaron getters para consultar información y setters para modificarla mediante validaciones.

### Composición, interfaces y polimorfismo

En el módulo de usuarios se implementó la interfaz `Perfil`, que define los métodos `Rol()` y `Permisos()`.

Las estructuras `Administrador` y `Auditor` incorporan `Usuario` mediante embedding y proporcionan implementaciones diferentes del método `Permisos()`.

Esto permite trabajar con ambos perfiles mediante una interfaz común, aplicando composición y polimorfismo.

### Concurrencia

Se utilizaron mecanismos de sincronización mediante `sync.RWMutex` en los repositorios y estructuras que requieren protección de acceso compartido.

Los bloqueos de lectura permiten realizar consultas concurrentes, mientras que los bloqueos de escritura protegen las operaciones que modifican los registros.

Esto ayuda a evitar condiciones de carrera y modificaciones simultáneas inconsistentes.

### Manejo de errores

Las operaciones que pueden fallar devuelven valores de tipo `error`.

La API valida los datos recibidos, los métodos HTTP y las operaciones solicitadas. Las respuestas de error se generan en formato JSON mediante una función común, acompañadas del código HTTP correspondiente.

## 7. Servicios web disponibles

La API utiliza el paquete `net/http` para ofrecer 13 endpoints que permiten interactuar con las funcionalidades principales del sistema. Los servicios reciben solicitudes HTTP y utilizan `encoding/json` para procesar los datos y generar respuestas en formato JSON.

### 7.1. Endpoints implementados

| N.º | Método | Endpoint | Funcionalidad | Respuesta exitosa | Errores posibles |
|---:|---|---|---|---|---|
| 1 | GET | `/api/usuarios` | Consultar usuarios registrados. | 200 OK | 405 |
| 2 | POST | `/api/usuarios` | Registrar un usuario. | 201 Created | 400, 405 |
| 3 | GET | `/api/farmacias` | Consultar farmacias registradas. | 200 OK | 405 |
| 4 | POST | `/api/farmacias` | Registrar una farmacia. | 201 Created | 400, 405 |
| 5 | GET | `/api/productos` | Consultar productos del catálogo. | 200 OK | 405 |
| 6 | POST | `/api/productos` | Registrar un producto. | 201 Created | 400, 405 |
| 7 | GET | `/api/asignaciones/{idFarmacia}` | Consultar productos asignados a una farmacia. | 200 OK | 400, 404, 405 |
| 8 | POST | `/api/asignaciones` | Asignar un producto a una farmacia. | 201 Created | 400, 405 |
| 9 | DELETE | `/api/asignaciones/{idFarmacia}/{codigo}` | Retirar una asignación. | 200 OK | 400, 405 |
| 10 | GET | `/api/auditorias` | Consultar el historial de auditorías. | 200 OK | 405 |
| 11 | GET | `/api/auditorias/{id}` | Consultar una auditoría por identificador. | 200 OK | 400, 404, 405 |
| 12 | POST | `/api/auditorias` | Registrar una auditoría. | 201 Created | 400, 405 |
| 13 | GET | `/api/reportes/resumen` | Consultar estadísticas generales. | 200 OK | 405 |

### 7.2. Códigos de respuesta HTTP

Los servicios utilizan los siguientes códigos para identificar el resultado de las solicitudes:

- **200 OK:** la operación se realizó correctamente.
- **201 Created:** se creó un nuevo registro o se realizó una asignación.
- **400 Bad Request:** los datos enviados son inválidos o la operación solicitada no puede realizarse.
- **404 Not Found:** no se encontró el recurso solicitado.
- **405 Method Not Allowed:** se utilizó un método HTTP no permitido para la ruta.

Las respuestas de error generadas por los handlers utilizan un objeto JSON con el campo `error`. Las rutas también restringen los métodos HTTP permitidos.

### 7.3. Ejemplos de solicitudes y respuestas JSON

**Ejemplo 1. Registrar una farmacia (POST)**

Endpoint: `/api/farmacias`

Solicitud:

```json
{
  "nombre": "Farmacia Central",
  "direccion": "Av. Amazonas y Naciones Unidas",
  "ciudad": "Quito"
}
```

Respuesta exitosa (201 Created):

```json
{
  "id": 6,
  "nombre": "Farmacia Central",
  "direccion": "Av. Amazonas y Naciones Unidas",
  "ciudad": "Quito",
  "activa": true
}
```

El identificador es generado por el sistema y el valor mostrado es ilustrativo.

**Ejemplo 2. Asignar un producto (POST)**

Endpoint: `/api/asignaciones`

Solicitud:

```json
{
  "idFarmacia": 1,
  "codigo": "MED001"
}
```

Respuesta exitosa (201 Created):

```json
{
  "mensaje": "Producto asignado correctamente."
}
```

**Ejemplo 3. Registrar una auditoría (POST)**

Endpoint: `/api/auditorias`

Solicitud:

```json
{
  "idFarmacia": 1,
  "nombreAuditor": "auditor",
  "respuestas": {
    "MED001": true,
    "MED002": false
  }
}
```

Respuesta exitosa (201 Created):

```json
{
  "id": 1,
  "idFarmacia": 1,
  "nombreAuditor": "auditor",
  "fecha": "2026-12-13 10:30:00",
  "detalles": [
    {
      "codigo": "MED001",
      "nombre": "Producto de ejemplo",
      "encontrado": true
    },
    {
      "codigo": "MED002",
      "nombre": "Otro producto de ejemplo",
      "encontrado": false
    }
  ]
}
```

Los identificadores, fechas y nombres de productos dependen de los registros existentes. Los valores de este ejemplo son ilustrativos.

### 7.4. Formato de los errores

Cuando una solicitud no cumple las validaciones del servicio, la API devuelve una respuesta JSON con el mensaje correspondiente.

Ejemplo de respuesta de error (400 Bad Request):

```json
{
  "error": "Todos los campos son obligatorios."
}
```

De esta manera, los clientes pueden identificar si una operación fue exitosa o si deben corregir los datos enviados.
## 8. Instalación y ejecución

**Requisito:** tener Go instalado.

Clonar el repositorio:

```bash
git clone https://github.com/levi-vargas24/auditoria-farmacia.git
```

Ingresar al proyecto:

```bash
cd auditoria-farmacia
```

Comprobar la compilación:

```bash
go build ./...
```

Ejecutar:

```bash
go run .
```

La API se encuentra disponible en:

```text
http://localhost:8080
```

Los servicios pueden probarse mediante herramientas como PowerShell, Postman o cualquier cliente HTTP compatible con JSON.

## 9. Datos de prueba y funcionalidades

El programa carga cinco farmacias y cinco productos de prueba al iniciar. Las asignaciones entre productos y farmacias se realizan desde el menú correspondiente.

**Credenciales iniciales:**

| Usuario | Contraseña | Perfil |
|---|---|---|
| admin | admin123 | Administrador |
| auditor | auditor123 | Auditor |

**Principales funcionalidades:**

- Autenticación y diferenciación de permisos.
- Gestión de farmacias y productos.
- Asignación y retiro de productos.
- Evaluación de productos encontrados y no encontrados.
- Exclusión de productos inactivos durante la auditoría.
- Registro y consulta de resultados.
- Consulta de estadísticas generales.
- Acceso a las funcionalidades mediante servicios web.

## 10. Pruebas y validación

Se implementaron pruebas automatizadas para comprobar el comportamiento de los principales módulos y la API.

Las pruebas incluyen:

- Validación de constructores y métodos.
- Registro, consulta y modificación de entidades.
- Rechazo de datos inválidos y registros duplicados.
- Validación de asignaciones y auditorías.
- Cálculo de estadísticas y reportes.
- Pruebas HTTP mediante `net/http/httptest`.
- Pruebas de concurrencia con múltiples operaciones simultáneas.

**Comandos utilizados para la validación:**

Ejecutar todas las pruebas:

```bash
go test -count=1 ./...
```

Ejecutar las pruebas con el detector de condiciones de carrera:

```bash
go test -race -count=1 ./...
```

Comprobar la compilación:

```bash
go build ./...
```

Las pruebas generales y las pruebas con `-race` finalizaron correctamente en el entorno de desarrollo utilizado.

## 11. Alcance, limitaciones y conclusiones

El proyecto implementa una aplicación funcional de gestión de auditorías de farmacias mediante consola y servicios web.

La arquitectura basada en repositorios permite centralizar los datos y compartir las operaciones entre ambas formas de interacción. La sincronización mediante mutex protege el acceso concurrente a las estructuras de almacenamiento.

Los datos se almacenan temporalmente en memoria mediante mapas y slices, por lo que no se conservan al cerrar el programa.

Entre las posibles mejoras futuras se encuentran la incorporación de una base de datos persistente, almacenamiento seguro de contraseñas, autenticación y autorización específicas para los servicios web, evidencias fotográficas y una interfaz web o móvil.

El desarrollo permitió aplicar los fundamentos de programación orientada a objetos en Go, construir servicios web funcionales, organizar el código por responsabilidades y trabajar con mecanismos de concurrencia y pruebas automatizadas.