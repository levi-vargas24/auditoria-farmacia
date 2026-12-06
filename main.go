package main

import (
	"bufio"   //nos permite recibir información desde el teclado
	"fmt"     //mostrar mensajes y resuktados en pantalla
	"os"      //nos permite leer la informacion ingresada
	"strconv" //conversor de datos para interpretar las opciones del menú como numeros
	"strings" //manipulacion de textos que nos permite que se escriba accidentalmente espacios al inicio y final

	// y provoquen problemas
	"auditoria-farmacia/asignaciones"
	"auditoria-farmacia/auditoria"
	"auditoria-farmacia/catalogo"
	"auditoria-farmacia/farmacias"
	"auditoria-farmacia/reportes"
	"auditoria-farmacia/resultados"
	"auditoria-farmacia/usuarios"
)

// Funcion principal del sistema.
// Primero solicita las credenciales y despues dirige al usuario segun su rol.

func main() {

	cargarDatosPrueba()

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
			iniciarSesion(lector)

		case 0:
			fmt.Println("\nGracias por utilizar el sistema.")
			fmt.Println("Cerrando programa...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func iniciarSesion(lector *bufio.Scanner) {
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

	usuario, err := usuarios.Autenticar(username, password)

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
		menuAdministrador(lector)

	case "Auditor":
		menuAuditor(lector, usuario.Nombre())

	default:
		fmt.Println("El usuario no tiene un rol valido.")
	}

}

// mostrarPermisos recibe cualquier estructura que implemente
// la interfaz Perfil.
// Esto permite utilizar el polimorfismo en nuestro sistema.
func mostrarPermisos(perfil usuarios.Perfil) {

	fmt.Println("\n========== PERMISOS DEL USUARIO ==========")

	for _, permiso := range perfil.Permisos() {
		fmt.Println("-", permiso)
	}

	fmt.Println("==========================================")
}

// Lee una opcion de la consola y la convierte a numero entero.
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
func menuAdministrador(lector *bufio.Scanner) {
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
			usuarios.MenuUsuarios(lector)
		case 2:
			farmacias.MenuFarmacias(lector)
		case 3:
			catalogo.MenuCatalogo(lector)
		case 4:
			asignaciones.MenuAsignaciones(lector)
		case 5:
			resultados.MenuHistorial(lector)
		case 6:
			reportes.MenuReportes(lector)
		case 0:
			fmt.Println("Cerrando sesion...")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// Menu del auditor.
func menuAuditor(lector *bufio.Scanner, nombreAuditor string) {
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
			auditoria.MenuAuditoria(lector, nombreAuditor)
		case 2:
			catalogo.MenuConsultaCatalogo(lector)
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
func cargarDatosPrueba() {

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
		{"Farmacia Salud", "Av. 10 de Agosto y Colón", "Quito"},
		{"Farmacia Vida", "Av. Maldonado y Ajaví", "Quito"},
		{"Farmacia Bienestar", "Av. República y Diego de Almagro", "Quito"},
		{"Farmacia Popular", "Av. Mariscal Sucre y La Magdalena", "Quito"},
	}

	for _, farmacia := range farmaciasPrueba {
		_, err := farmacias.RegistrarFarmacia(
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
		_, err := catalogo.RegistrarProducto(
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

	productoInactivo1, err := catalogo.ObtenerProducto("MED004")
	if err == nil {
		productoInactivo1.Desactivar()
	}

	productoInactivo2, err := catalogo.ObtenerProducto("MED005")
	if err == nil {
		productoInactivo2.Desactivar()
	}

	fmt.Println("Datos de prueba cargados correctamente.")
}
