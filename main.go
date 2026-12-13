package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"auditoria-farmacia/api"
	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/auditoria"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/reportes"
	"auditoria-farmacia/resultados"
	"auditoria-farmacia/usuarios"
)

// Funcion principal del sistema.
// Crea los repositorios compartidos y dirige al usuario segun su rol.
func main() {

	// Creamos una unica instancia de cada repositorio.
	repositorioUsuarios := usuarios.NuevoRepositorioUsuarios()
	repositorioFarmacias := farmacias.NuevoRepositorioFarmacias()
	repositorioCatalogo := catalogo.NuevoRepositorioCatalogo()
	repositorioResultados := resultados.NuevoRepositorioResultados()

	// El repositorio de asignaciones necesita acceder a farmacias y catalogo.
	repositorioAsignaciones := asignaciones.NuevoRepositorioAsignaciones(
		repositorioFarmacias,
		repositorioCatalogo,
	)

	// Cargamos los datos iniciales para las pruebas.
	// Cargamos los datos iniciales para las pruebas.
	cargarDatosPrueba(repositorioFarmacias, repositorioCatalogo)

	// Creamos el servidor web utilizando los mismos repositorios.
	servidor := api.NuevoServidor(
		repositorioUsuarios,
		repositorioFarmacias,
		repositorioCatalogo,
		repositorioAsignaciones,
		repositorioResultados,
	)

	// Iniciamos el servidor HTTP en una goroutine.
	// Esto permite utilizar la API y la consola simultaneamente.
	go func() {
		fmt.Println("\nServidor web iniciado en http://localhost:8080")

		if err := servidor.Iniciar(":8080"); err != nil {
			log.Println("Error al iniciar el servidor web:", err)
		}
	}()

	lector := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n========================================")
		fmt.Println("       SISTEMA DE AUDITORIAS")
		fmt.Println("             FARMACEUTICAS")
		fmt.Println("========================================")
		fmt.Println("             INICIO DE SESION")
		fmt.Println("----------------------------------------")
		fmt.Println("1. Iniciar sesion")
		fmt.Println("0. Salir del sistema")
		fmt.Println("----------------------------------------")
		fmt.Print("Seleccione una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			iniciarSesion(
				lector,
				repositorioUsuarios,
				repositorioFarmacias,
				repositorioCatalogo,
				repositorioAsignaciones,
				repositorioResultados,
			)

		case 0:
			fmt.Println("\nGracias por utilizar el sistema.")
			fmt.Println("Cerrando programa...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// iniciarSesion valida las credenciales y dirige al usuario segun su rol.
func iniciarSesion(
	lector *bufio.Scanner,
	repositorioUsuarios *usuarios.RepositorioUsuarios,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) {

	fmt.Println("\n========== INICIO DE SESION ==========")

	fmt.Print("Usuario: ")
	if !lector.Scan() {
		return
	}
	username := strings.TrimSpace(lector.Text())

	fmt.Print("Contrasena: ")
	if !lector.Scan() {
		return
	}
	password := lector.Text()

	// Autenticamos mediante el repositorio de usuarios.
	usuario, err := repositorioUsuarios.Autenticar(username, password)

	if err != nil {
		fmt.Println("\nError de inicio de sesion:", err)
		return
	}

	fmt.Println("\nAcceso autorizado.")
	fmt.Println("Bienvenido:", usuario.Nombre())

	// Creamos el perfil correspondiente al rol del usuario.
	perfil, err := usuarios.NuevoPerfil(usuario)

	if err != nil {
		fmt.Println("Error al crear el perfil:", err)
		return
	}

	// Mostramos los permisos utilizando la interfaz Perfil.
	mostrarPermisos(perfil)

	// Dirigimos al usuario segun su rol.
	switch perfil.Rol() {
	case "Administrador":
		menuAdministrador(
			lector,
			repositorioUsuarios,
			repositorioFarmacias,
			repositorioCatalogo,
			repositorioAsignaciones,
			repositorioResultados,
		)

	case "Auditor":
		menuAuditor(
			lector,
			usuario.Nombre(),
			repositorioFarmacias,
			repositorioCatalogo,
			repositorioAsignaciones,
			repositorioResultados,
		)

	default:
		fmt.Println("El usuario no tiene un rol valido.")
	}
}

// mostrarPermisos utiliza la interfaz Perfil para mostrar los permisos.
func mostrarPermisos(perfil usuarios.Perfil) {

	fmt.Println("\n========== PERMISOS DEL USUARIO ==========")

	for _, permiso := range perfil.Permisos() {
		fmt.Println("-", permiso)
	}

	fmt.Println("==========================================")
}

// leerOpcion lee una opcion de la consola y la convierte a entero.
func leerOpcion(lector *bufio.Scanner) int {

	if !lector.Scan() {
		return 0
	}

	opcion, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

	if err != nil {
		return -1
	}

	return opcion
}

// Menu del administrador.
func menuAdministrador(
	lector *bufio.Scanner,
	repositorioUsuarios *usuarios.RepositorioUsuarios,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) {

	for {
		fmt.Println("\n========== MENU ADMINISTRADOR ==========")
		fmt.Println("1. Gestion de usuarios")
		fmt.Println("2. Gestion de farmacias")
		fmt.Println("3. Gestion del catalogo de productos")
		fmt.Println("4. Asignacion de productos")
		fmt.Println("5. Historial de auditorias")
		fmt.Println("6. Reportes")
		fmt.Println("0. Cerrar sesion")
		fmt.Println("----------------------------------------")
		fmt.Print("Ingrese una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			usuarios.MenuUsuarios(lector, repositorioUsuarios)

		case 2:
			farmacias.MenuFarmacias(lector, repositorioFarmacias)

		case 3:
			catalogo.MenuCatalogo(lector, repositorioCatalogo)

		case 4:
			asignaciones.MenuAsignaciones(
				lector,
				repositorioAsignaciones,
				repositorioFarmacias,
				repositorioCatalogo,
			)

		case 5:
			resultados.MenuHistorial(lector, repositorioResultados)

		case 6:
			reportes.MenuReportes(lector, repositorioResultados)

		case 0:
			fmt.Println("Cerrando sesion...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// Menu del auditor.
func menuAuditor(
	lector *bufio.Scanner,
	nombreAuditor string,
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
	repositorioAsignaciones *asignaciones.RepositorioAsignaciones,
	repositorioResultados *resultados.RepositorioResultados,
) {

	for {
		fmt.Println("\n========== MENU AUDITOR ==========")
		fmt.Println("1. Realizar auditoria")
		fmt.Println("2. Consultar catalogo de productos")
		fmt.Println("0. Cerrar sesion")
		fmt.Println("----------------------------------")
		fmt.Print("Ingrese una opcion: ")

		opcion := leerOpcion(lector)

		switch opcion {
		case 1:
			auditoria.MenuAuditoria(
				lector,
				nombreAuditor,
				repositorioFarmacias,
				repositorioCatalogo,
				repositorioAsignaciones,
				repositorioResultados,
			)

		case 2:
			catalogo.MenuConsultaCatalogo(lector, repositorioCatalogo)

		case 0:
			fmt.Println("Cerrando sesion...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// cargarDatosPrueba registra farmacias y productos
// para facilitar las pruebas del sistema.
func cargarDatosPrueba(
	repositorioFarmacias *farmacias.RepositorioFarmacias,
	repositorioCatalogo *catalogo.RepositorioCatalogo,
) {

	fmt.Println("Cargando datos de prueba...")

	// ==============================
	// REGISTRO DE FARMACIAS
	// ==============================

	farmaciasPrueba := []struct {
		nombre    string
		direccion string
		ciudad    string
	}{
		{"Farmacia Central", "Av. Amazonas y Naciones Unidas", "Quito"},
		{"Farmacia Salud", "Av. 10 de Agosto y Colon", "Quito"},
		{"Farmacia Vida", "Av. Maldonado y Ajavi", "Quito"},
		{"Farmacia Bienestar", "Av. Republica y Diego de Almagro", "Quito"},
		{"Farmacia Popular", "Av. Mariscal Sucre y La Magdalena", "Quito"},
	}

	for _, farmacia := range farmaciasPrueba {

		_, err := repositorioFarmacias.Registrar(
			farmacia.nombre,
			farmacia.direccion,
			farmacia.ciudad,
		)

		if err != nil {
			fmt.Println("Error al registrar farmacia:", err)
		}
	}

	// ==============================
	// REGISTRO DE PRODUCTOS
	// ==============================

	productosPrueba := []struct {
		codigo    string
		nombre    string
		categoria string
		precio    float64
	}{
		{"MED001", "Paracetamol 500mg", "Analgesicos", 2.50},
		{"MED002", "Ibuprofeno 400mg", "Antiinflamatorios", 4.25},
		{"MED003", "Loratadina 10mg", "Antialergicos", 3.75},
		{"MED004", "Omeprazol 20mg", "Gastrointestinales", 5.50},
		{"MED005", "Vitamina C 1g", "Vitaminas", 6.00},
	}

	for _, producto := range productosPrueba {

		_, err := repositorioCatalogo.Registrar(
			producto.codigo,
			producto.nombre,
			producto.categoria,
			producto.precio,
		)

		if err != nil {
			fmt.Println("Error al registrar producto:", err)
		}
	}

	// ==============================
	// DESACTIVAR PRODUCTOS DE PRUEBA
	// ==============================

	productoInactivo1, err := repositorioCatalogo.Obtener("MED004")

	if err == nil {
		productoInactivo1.Desactivar()
	}

	productoInactivo2, err := repositorioCatalogo.Obtener("MED005")

	if err == nil {
		productoInactivo2.Desactivar()
	}

	fmt.Println("Datos de prueba cargados correctamente.")
}
