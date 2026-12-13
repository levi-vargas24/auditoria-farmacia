package catalogo

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// MenuCatalogo controla la gestion de productos.
func MenuCatalogo(lector *bufio.Scanner, repositorio *RepositorioCatalogo) {

	for {
		fmt.Println("\n========== CATALOGO DE PRODUCTOS ==========")
		fmt.Println("1. Registrar producto")
		fmt.Println("2. Consultar todos los productos")
		fmt.Println("3. Buscar producto por codigo")
		fmt.Println("4. Modificar producto")
		fmt.Println("5. Desactivar producto")
		fmt.Println("6. Reactivar producto")
		fmt.Println("0. Volver al menu principal")
		fmt.Println("-------------------------------------------")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

		if err != nil {
			fmt.Println("Debe ingresar una opcion numerica.")
			continue
		}

		switch opcion {
		case 1:
			registrarProductoMenu(lector, repositorio)

		case 2:
			mostrarProductos(repositorio)

		case 3:
			buscarProductoMenu(lector, repositorio)

		case 4:
			modificarProductoMenu(lector, repositorio)

		case 5:
			cambiarEstadoProducto(lector, repositorio, false)

		case 6:
			cambiarEstadoProducto(lector, repositorio, true)

		case 0:
			fmt.Println("Regresando al menu principal...")
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

// registrarProductoMenu solicita los datos y registra un producto.
func registrarProductoMenu(lector *bufio.Scanner, repositorio *RepositorioCatalogo) {

	fmt.Println("\n========== REGISTRAR PRODUCTO ==========")

	fmt.Print("Codigo: ")
	if !lector.Scan() {
		return
	}
	codigo := strings.TrimSpace(lector.Text())

	fmt.Print("Nombre: ")
	if !lector.Scan() {
		return
	}
	nombre := strings.TrimSpace(lector.Text())

	fmt.Print("Categoria: ")
	if !lector.Scan() {
		return
	}
	categoria := strings.TrimSpace(lector.Text())

	fmt.Print("Precio: ")
	if !lector.Scan() {
		return
	}

	precio, err := strconv.ParseFloat(strings.TrimSpace(lector.Text()), 64)

	if err != nil {
		fmt.Println("El precio debe ser un numero valido.")
		return
	}

	producto, err := repositorio.Registrar(codigo, nombre, categoria, precio)

	if err != nil {
		fmt.Println("Error al registrar el producto:", err)
		return
	}

	fmt.Println("\nProducto registrado correctamente.")
	fmt.Println("ID asignado:", producto.ID())
	fmt.Println("Codigo:", producto.Codigo())
}

// mostrarProductos presenta todos los productos registrados.
func mostrarProductos(repositorio *RepositorioCatalogo) {

	fmt.Println("\n========== PRODUCTOS REGISTRADOS ==========")

	lista := repositorio.Listar()

	if len(lista) == 0 {
		fmt.Println("No existen productos registrados.")
		return
	}

	for _, producto := range lista {

		estado := "Activo"

		if !producto.Activo() {
			estado = "Inactivo"
		}

		fmt.Println("-------------------------------------------")
		fmt.Println("ID:", producto.ID())
		fmt.Println("Codigo:", producto.Codigo())
		fmt.Println("Nombre:", producto.Nombre())
		fmt.Println("Categoria:", producto.Categoria())
		fmt.Printf("Precio: $%.2f\n", producto.Precio())
		fmt.Println("Estado:", estado)
	}

	fmt.Println("-------------------------------------------")
}

// buscarProductoMenu consulta un producto mediante su codigo.
func buscarProductoMenu(lector *bufio.Scanner, repositorio *RepositorioCatalogo) {

	fmt.Println("\n========== BUSCAR PRODUCTO ==========")

	fmt.Print("Ingrese el codigo del producto: ")
	if !lector.Scan() {
		return
	}

	codigo := strings.TrimSpace(lector.Text())

	producto, err := repositorio.Obtener(codigo)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	mostrarDetalleProducto(producto)
}

// mostrarDetalleProducto presenta la informacion de un producto.
func mostrarDetalleProducto(producto *Producto) {

	estado := "Activo"

	if !producto.Activo() {
		estado = "Inactivo"
	}

	fmt.Println("\n========== DETALLE DEL PRODUCTO ==========")
	fmt.Println("ID:", producto.ID())
	fmt.Println("Codigo:", producto.Codigo())
	fmt.Println("Nombre:", producto.Nombre())
	fmt.Println("Categoria:", producto.Categoria())
	fmt.Printf("Precio: $%.2f\n", producto.Precio())
	fmt.Println("Estado:", estado)
	fmt.Println("==========================================")
}

// modificarProductoMenu permite actualizar los datos de un producto.
func modificarProductoMenu(lector *bufio.Scanner, repositorio *RepositorioCatalogo) {

	fmt.Println("\n========== MODIFICAR PRODUCTO ==========")

	producto, correcto := solicitarProducto(lector, repositorio)
	if !correcto {
		return
	}

	mostrarDetalleProducto(producto)

	fmt.Println("\nDeje un campo vacio si desea conservar su valor actual.")

	fmt.Print("Nuevo nombre: ")
	if !lector.Scan() {
		return
	}
	nombre := strings.TrimSpace(lector.Text())

	fmt.Print("Nueva categoria: ")
	if !lector.Scan() {
		return
	}
	categoria := strings.TrimSpace(lector.Text())

	fmt.Print("Nuevo precio: ")
	if !lector.Scan() {
		return
	}
	precioTexto := strings.TrimSpace(lector.Text())

	if nombre == "" && categoria == "" && precioTexto == "" {
		fmt.Println("No se realizaron cambios.")
		return
	}

	// Validamos el nuevo precio antes de modificar los datos.
	var nuevoPrecio float64

	if precioTexto != "" {
		var err error
		nuevoPrecio, err = strconv.ParseFloat(precioTexto, 64)

		if err != nil || nuevoPrecio <= 0 {
			fmt.Println("El precio debe ser un numero mayor que cero.")
			return
		}
	}

	if nombre != "" {
		if err := producto.SetNombre(nombre); err != nil {
			fmt.Println("Error al modificar el nombre:", err)
			return
		}
	}

	if categoria != "" {
		if err := producto.SetCategoria(categoria); err != nil {
			fmt.Println("Error al modificar la categoria:", err)
			return
		}
	}

	if precioTexto != "" {
		if err := producto.SetPrecio(nuevoPrecio); err != nil {
			fmt.Println("Error al modificar el precio:", err)
			return
		}
	}

	fmt.Println("Producto actualizado correctamente.")
}

// cambiarEstadoProducto permite desactivar o reactivar un producto.
func cambiarEstadoProducto(
	lector *bufio.Scanner,
	repositorio *RepositorioCatalogo,
	reactivar bool,
) {

	producto, correcto := solicitarProducto(lector, repositorio)
	if !correcto {
		return
	}

	if reactivar {
		if producto.Activo() {
			fmt.Println("El producto ya se encuentra activo.")
			return
		}

		producto.Reactivar()
		fmt.Println("Producto reactivado correctamente.")

	} else {
		if !producto.Activo() {
			fmt.Println("El producto ya se encuentra desactivado.")
			return
		}

		producto.Desactivar()
		fmt.Println("Producto desactivado correctamente.")
	}
}

// solicitarProducto busca un producto mediante su codigo.
func solicitarProducto(
	lector *bufio.Scanner,
	repositorio *RepositorioCatalogo,
) (*Producto, bool) {

	fmt.Print("Ingrese el codigo del producto: ")

	if !lector.Scan() {
		return nil, false
	}

	codigo := strings.TrimSpace(lector.Text())

	producto, err := repositorio.Obtener(codigo)

	if err != nil {
		fmt.Println("Error:", err)
		return nil, false
	}

	return producto, true
}

// MenuConsultaCatalogo permite al auditor consultar productos
// sin acceder a las operaciones de administracion.
func MenuConsultaCatalogo(lector *bufio.Scanner, repositorio *RepositorioCatalogo) {

	for {
		fmt.Println("\n========== CONSULTA DE CATALOGO ==========")
		fmt.Println("1. Consultar todos los productos")
		fmt.Println("2. Buscar producto por codigo")
		fmt.Println("0. Volver al menu anterior")
		fmt.Println("------------------------------------------")
		fmt.Print("Seleccione una opcion: ")

		if !lector.Scan() {
			return
		}

		opcion, err := strconv.Atoi(strings.TrimSpace(lector.Text()))

		if err != nil {
			fmt.Println("Debe ingresar una opcion numerica.")
			continue
		}

		switch opcion {
		case 1:
			mostrarProductos(repositorio)

		case 2:
			buscarProductoMenu(lector, repositorio)

		case 0:
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
