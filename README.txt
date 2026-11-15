# Sistema de Gestión de Auditorías de Farmacias

## 1. Descripción del proyecto

El **Sistema de Gestión de Auditorías de Farmacias** es una aplicación desarrollada en Go que tiene como objetivo organizar y facilitar el proceso de auditoría de productos en diferentes establecimientos farmacéuticos.

El sistema contempla dos tipos de usuarios: administradores y auditores. Cada uno dispone de un menú con funcionalidades diferentes, de acuerdo con sus responsabilidades dentro del proceso de auditoría.

El proyecto se desarrolla utilizando programación modular mediante paquetes de Go, con el propósito de mantener el código organizado, reutilizable y fácil de ampliar.

## 2. Objetivo general

Desarrollar un sistema de gestión de auditorías farmacéuticas que permita administrar usuarios, farmacias, productos y asignaciones, además de registrar los resultados de las auditorías y generar reportes para facilitar el seguimiento y control.

## 3. Tecnologías utilizadas

- **Lenguaje:** Go (Golang).
- **Entorno de desarrollo:** Visual Studio Code.
- **Interfaz:** Consola.
- **Organización:** Paquetes y módulos de Go.
- **Almacenamiento actual:** Datos de prueba definidos en el código y estructuras en memoria.

## 4. Estructura del proyecto

El proyecto está organizado en los siguientes paquetes:

```text
auditoria-farmacia/
│
├── go.mod
├── main.go
│
├── usuarios/
│   └── usuarios.go
│
├── farmacias/
│   └── farmacias.go
│
├── catalogo/
│   └── catalogo.go
│
├── asignaciones/
│   └── asignaciones.go
│
├── auditoria/
│   └── auditoria.go
│
├── resultados/
│   └── resultados.go
│
└── reportes/
    └── reportes.go
```

### Descripción de los paquetes

| Paquete | Responsabilidad |
|---|---|
| `main` | Punto de entrada del programa. Presenta el menú inicial y dirige al usuario según su rol. |
| `usuarios` | Gestiona los usuarios y valida las credenciales de acceso. |
| `farmacias` | Permitirá registrar y consultar las farmacias. |
| `catalogo` | Permitirá administrar y consultar el catálogo general de productos. |
| `asignaciones` | Permitirá asignar previamente productos a cada farmacia. |
| `auditoria` | Permitirá realizar las auditorías y registrar el estado de los productos. |
| `resultados` | Permitirá almacenar y consultar el historial de auditorías. |
| `reportes` | Permitirá generar resúmenes y estadísticas de los resultados. |

## 5. Roles del sistema

El sistema contempla dos roles principales:

### Administrador

Es el responsable de la configuración y gestión general del sistema.

Sus opciones son:

1. Gestión de usuarios.
2. Gestión de farmacias.
3. Gestión del catálogo de productos.
4. Asignación de productos.
5. Historial de auditorías.
6. Reportes.

### Auditor

Es el responsable de realizar las auditorías en las farmacias asignadas.

Sus opciones son:

1. Realizar auditoría.
2. Consultar catálogo de productos.
   
El auditor no tendrá permisos para modificar el catálogo general ni las asignaciones realizadas por el administrador.

## 6. Funcionamiento del sistema

El flujo general de funcionamiento es el siguiente:

1. El programa inicia y presenta la pantalla de acceso.
2. El usuario selecciona la opción de iniciar sesión.
3. Ingresa su nombre de usuario y contraseña.
4. El paquete `usuarios` verifica las credenciales.
5. Si los datos son correctos, el sistema identifica el rol del usuario.
6. Dependiendo del rol, se presenta el menú de administrador o auditor.
7. El usuario puede acceder a las opciones disponibles para su perfil.
8. Al cerrar sesión, el sistema regresa a la pantalla inicial.
9. Desde la pantalla inicial también es posible finalizar el programa.

### Proceso de auditoría previsto

El proceso de auditoría contempla las siguientes actividades:

- El administrador registra las farmacias.
- Se mantiene un catálogo general de productos.
- El administrador asigna los productos que deben revisarse en cada farmacia.
- El auditor selecciona la farmacia correspondiente.
- El auditor revisa los productos asignados.
- Cada producto se califica como **Encontrado** o **No encontrado**.
- Los resultados se conservarán para su consulta posterior.

## 7. Diferencia entre historial y reportes

El sistema contempla dos funcionalidades para consultar los resultados:

**Historial de auditorías:** permitirá consultar cada auditoría individualmente, incluyendo información como la farmacia, fecha, auditor y resultados obtenidos.

**Reportes:** permitirá visualizar estadísticas generales, como el total de productos revisados, productos encontrados, productos no encontrados y porcentajes de cumplimiento.

## 8. Credenciales de prueba

Actualmente, el sistema cuenta con dos usuarios de prueba definidos en el paquete `usuarios`.

| Rol | Usuario | Contraseña |
|---|---|---|
| Administrador | `admin` | `admin123` |
| Auditor | `auditor` | `auditor123` |

Estas credenciales son únicamente para pruebas académicas. Actualmente se encuentran definidas en el código y no corresponden a un sistema de autenticación de producción.

## 9. Instalación y ejecución

Para ejecutar el proyecto es necesario tener Go instalado y contar con un editor de código, como Visual Studio Code.

### Paso 1. Abrir el proyecto

Abrir la carpeta `auditoria-farmacia` en Visual Studio Code.

### Paso 2. Verificar la instalación de Go

En la terminal ejecutar:

```bash
go version
```

### Paso 3. Ejecutar el programa

Ubicarse en la carpeta principal del proyecto, donde se encuentra el archivo `go.mod`, y ejecutar:

```bash
go run .
```

El sistema mostrará la pantalla inicial y permitirá iniciar sesión o salir del programa.

## 10. Conceptos de Go aplicados

Durante el desarrollo se utilizan diferentes conceptos fundamentales del lenguaje:

- **Paquetes (`package`):** permiten organizar el código en módulos independientes.
- **Importaciones (`import`):** permiten utilizar funcionalidades de otros paquetes.
- **Estructuras (`struct`):** permiten agrupar información relacionada, como los datos de los usuarios.
- **Mapas (`map`):** permiten almacenar y consultar información mediante claves.
- **Slices:** permitirán gestionar colecciones dinámicas de productos y resultados.
- **Funciones:** permiten dividir las operaciones del sistema en tareas específicas.
- **Condicionales (`if`):** permiten validar credenciales y controlar situaciones.
- **Estructuras `switch`:** permiten seleccionar las acciones correspondientes a cada opción del menú.
- **Valores de retorno:** permiten devolver información y resultados entre funciones y paquetes.

También se aplica la exportación de funciones mediante nombres que comienzan con mayúscula, como `Autenticar()` y `MostrarMensaje()`, para que puedan utilizarse desde otros paquetes.

## 11. Estado actual del proyecto

El desarrollo se encuentra en una etapa inicial de implementación.

### Funcionalidades implementadas

- Estructura modular del proyecto.
- Menú inicial del sistema.
- Inicio de sesión mediante credenciales de prueba.
- Validación básica de usuarios y contraseñas.
- Identificación de roles.
- Menús diferenciados para administrador y auditor.
- Llamadas entre paquetes mediante funciones exportadas.
- Cierre de sesión y salida del programa.

### Funcionalidades pendientes

- Registro, consulta, modificación y eliminación de usuarios.
- Registro y administración de farmacias.
- Administración del catálogo de productos.
- Asignación de productos por farmacia.
- Ejecución completa de auditorías.
- Registro y almacenamiento de resultados.
- Consulta del historial de auditorías.
- Generación de reportes y estadísticas.
- Implementación de almacenamiento persistente.

## 12. Conclusión

El proyecto busca aplicar los fundamentos de programación en Go mediante el desarrollo de un sistema modular basado en un escenario real de auditoría farmacéutica.

La separación de responsabilidades en diferentes paquetes permite organizar el desarrollo por funcionalidades y facilita la incorporación progresiva de nuevas características.

De esta manera, el sistema podrá evolucionar desde una aplicación básica de consola hasta una herramienta de gestión de auditorías con almacenamiento de información, seguimiento de resultados y generación de reportes.