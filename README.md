# Sistema de Gestión de Auditorías de Farmacias

**Aprendizaje Autónomo 2 – Programación Orientada a Objetos**  
**Lenguaje:** Go 1.27.3

## 1. Descripción del proyecto

Sistema desarrollado en Go para administrar farmacias, productos y asignaciones, realizar auditorías y consultar sus resultados.

La aplicación cuenta con dos perfiles:

- **Administrador:** gestiona usuarios, farmacias, catálogo de productos y asignaciones. También puede consultar el historial y los reportes.
- **Auditor:** realiza auditorías sobre los productos activos asignados previamente a una farmacia y puede consultar el catálogo.

El proyecto aplica estructuras, métodos, constructores, encapsulación, composición, interfaces, polimorfismo y manejo de errores.

## 2. Objetivos

- Modelar las entidades del sistema mediante `struct`.
- Implementar constructores y métodos para administrar la información.
- Utilizar `maps` y `slices` según las necesidades de almacenamiento.
- Aplicar encapsulación y validaciones.
- Implementar interfaces y polimorfismo.
- Organizar el código en módulos independientes y reutilizables.

## 3. Tecnologías utilizadas

| Tecnología | Uso |
|---|---|
| Go 1.27.3 | Lenguaje de programación |
| Visual Studio Code | Entorno de desarrollo |
| Git | Control de versiones |
| GitHub | Repositorio del proyecto |

## 4. Estructura del proyecto

```text
auditoria-farmacia/
│
├── go.mod
├── main.go
├── README.md
│
├── usuarios/
│   ├── usuarios.go
│   └── usua_menu.go
│
├── farmacias/
│   ├── farmacias.go
│   └── farm_menu.go
│
├── catalogo/
│   ├── catalogo.go
│   └── catal_menu.go
│
├── asignaciones/
│   ├── asignaciones.go
│   └── asig_menu.go
│
├── auditoria/
│   ├── auditoria.go
│   └── audi_menu.go
│
├── resultados/
│   ├── resultados.go
│   └── resu_menu.go
│
└── reportes/
    ├── reportes.go
    └── repor_menu.go
```

Cada paquete tiene una responsabilidad específica. Los archivos principales contienen la lógica y las operaciones de cada módulo, mientras que los archivos de menú gestionan la interacción con el usuario.

`main.go` funciona como punto de entrada y coordina la autenticación y navegación general del sistema.

## 5. Descripción de los módulos

| Módulo | Funcionalidad |
|---|---|
| **Usuarios** | Administra las cuentas, autentica y diferencia los perfiles de administrador y auditor. |
| **Farmacias** | Registra, consulta, modifica, desactiva y reactiva establecimientos. |
| **Catálogo** | Administra los productos, sus categorías, precios y estados. |
| **Asignaciones** | Relaciona productos con farmacias y permite asignarlos o retirarlos. |
| **Auditoría** | Obtiene los productos evaluables y registra las respuestas del auditor. |
| **Resultados** | Almacena las auditorías, sus fechas y los detalles de cada evaluación. |
| **Reportes** | Calcula estadísticas generales sobre las auditorías realizadas. |

## 6. Decisiones de diseño y conceptos de POO

### Estructuras y métodos

Se utilizaron `struct` para representar las entidades principales: `Usuario`, `Farmacia`, `Producto`, `Auditoria` y `DetalleResultado`, entre otras.

Cada estructura cuenta con métodos y constructores que permiten crear, consultar o modificar sus datos mediante operaciones controladas.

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

Por ejemplo, `SetNombre()` y `SetPassword()` utilizan receptores puntero porque necesitan modificar la instancia original.

### Composición, interfaces y polimorfismo

En el módulo de usuarios se implementó la interfaz `Perfil`, que define los métodos `Rol()` y `Permisos()`.

Las estructuras `Administrador` y `Auditor` incorporan `Usuario` mediante embedding y proporcionan implementaciones diferentes del método `Permisos()`.

Esto permite trabajar con ambos perfiles mediante una interfaz común, aplicando composición y polimorfismo.

### Manejo de errores

Las operaciones que pueden fallar devuelven valores de tipo `error`. Se realizan validaciones para evitar datos vacíos, registros inexistentes, asignaciones duplicadas y operaciones no permitidas.

Los errores son comprobados por las funciones que llaman a estas operaciones, permitiendo informar el problema y evitar continuar con procesos inválidos.

## 7. Instalación y ejecución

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

## 8. Datos de prueba y funcionalidades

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

## 9. Alcance y conclusiones

El proyecto implementa una aplicación funcional de consola que integra la gestión de farmacias, productos, usuarios y auditorías.

Los datos se almacenan temporalmente en memoria mediante mapas y slices, por lo que no se conservan al cerrar el programa. La incorporación de una base de datos, almacenamiento seguro de contraseñas, evidencias fotográficas y una interfaz web o móvil quedan como posibles mejoras futuras.

El desarrollo permitió aplicar los fundamentos de programación orientada a objetos en Go, organizar el código por responsabilidades y construir una base que puede ampliarse para incorporar nuevas funcionalidades.