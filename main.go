package main

import (
	"fmt"
	"streaming/categorias"
	"streaming/contenidos"
	"streaming/reproduccion"
	"streaming/suscripciones"
	"streaming/usuarios"
)

// MENU DE USUARIOS
func menuUsuarios(gestor usuarios.GestorUsuarios) {

	var opcion int

	// Utilizamos la interfaz GestorUsuarios

	for {

		fmt.Println("\n===== GESTION DE USUARIOS =====")
		fmt.Println("1. Registrar usuario")
		fmt.Println("2. Mostrar usuarios")
		fmt.Println("3. Buscar usuario")
		fmt.Println("4. Eliminar usuario")
		fmt.Println("5. Regresar")

		fmt.Print("Seleccione una opcion: ")
		fmt.Scan(&opcion)

		switch opcion {

		case 1:

			var id int
			var nombre, correo, plan string

			fmt.Print("ID: ")
			fmt.Scan(&id)

			fmt.Print("Nombre: ")
			fmt.Scan(&nombre)

			fmt.Print("Correo: ")
			fmt.Scan(&correo)

			fmt.Print("Plan: ")
			fmt.Scan(&plan)

			// Creamos un nuevo usuario validando sus datos
			nuevo, err := usuarios.NuevoUsuario(id, nombre, correo, plan)

			if err != nil {
				fmt.Println("Error:", err)
				break
			}

			// Registramos el usuario
			err = gestor.Registrar(nuevo)

			if err != nil {
				fmt.Println("Error:", err)
			}

		case 2:

			lista := gestor.Listar()

			if len(lista) == 0 {
				fmt.Println("No hay usuarios registrados.")
				break
			}

			fmt.Println("\n===== LISTA DE USUARIOS =====")

			for _, u := range lista {
				fmt.Println("-------------------------")
				fmt.Println("ID:", u.GetID())
				fmt.Println("Nombre:", u.GetNombre())
				fmt.Println("Correo:", u.GetCorreo())
				fmt.Println("Plan:", u.GetPlan())
			}

		case 3:

			var id int

			fmt.Print("Ingrese ID: ")
			fmt.Scan(&id)

			usuario, err := gestor.Buscar(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("\nUsuario encontrado:")
				fmt.Println("ID:", usuario.GetID())
				fmt.Println("Nombre:", usuario.GetNombre())
				fmt.Println("Correo:", usuario.GetCorreo())
				fmt.Println("Plan:", usuario.GetPlan())
			}

		case 4:

			var id int

			fmt.Print("Ingrese ID: ")
			fmt.Scan(&id)

			err := gestor.Eliminar(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Usuario eliminado correctamente.")
			}

		case 5:
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}

// MENU DE CONTENIDOS
func menuContenidos() {

	var opcion int

	for {

		fmt.Println("\n===== GESTION DE CONTENIDOS =====")
		fmt.Println("1. Registrar contenido")
		fmt.Println("2. Mostrar catalogo")
		fmt.Println("3. Buscar contenido")
		fmt.Println("4. Eliminar contenido")
		fmt.Println("5. Regresar")

		fmt.Scan(&opcion)

		switch opcion {

		case 1:

			var id int
			var nombre, tipo, categoria, duracion string

			fmt.Print("ID: ")
			fmt.Scan(&id)

			fmt.Print("Nombre: ")
			fmt.Scan(&nombre)

			fmt.Print("Tipo (Pelicula/Serie): ")
			fmt.Scan(&tipo)

			fmt.Print("Categoria: ")
			fmt.Scan(&categoria)

			fmt.Print("Duracion: ")
			fmt.Scan(&duracion)

			contenidos.RegistrarContenido(id, nombre, tipo, categoria, duracion)

		case 2:
			contenidos.MostrarContenidos()

		case 3:

			var id int
			fmt.Print("ID: ")
			fmt.Scan(&id)

			contenidos.BuscarContenido(id)

		case 4:

			var id int
			fmt.Print("ID: ")
			fmt.Scan(&id)

			contenidos.EliminarContenido(id)

		case 5:
			return
		}
	}
}

// MENU DE CATEGORIAS
func menuCategorias() {

	var nombre string

	categorias.MostrarCategorias()

	fmt.Print("Escriba una categoria para buscar: ")
	fmt.Scan(&nombre)

	categorias.BuscarCategoria(nombre)
}

// MENU DE SUSCRIPCIONES
func menuSuscripciones() {

	var opcion int

	for {

		fmt.Println("\n===== GESTION DE SUSCRIPCIONES =====")
		fmt.Println("1. Mostrar planes")
		fmt.Println("2. Registrar suscripcion")
		fmt.Println("3. Mostrar suscripciones")
		fmt.Println("4. Regresar")

		fmt.Scan(&opcion)

		switch opcion {

		case 1:
			suscripciones.MostrarPlanes()

		case 2:

			var id int
			var plan string

			fmt.Print("ID del usuario: ")
			fmt.Scan(&id)

			fmt.Print("Plan (Basico, Estandar o Premium): ")
			fmt.Scan(&plan)

			suscripciones.RegistrarSuscripcion(id, plan)

		case 3:
			suscripciones.MostrarSuscripciones()

		case 4:
			return
		}
	}
}

// MENU DE REPRODUCCION
func menuReproduccion() {

	var opcion int

	for {

		fmt.Println("\n===== HISTORIAL DE REPRODUCCION =====")
		fmt.Println("1. Registrar reproduccion")
		fmt.Println("2. Mostrar historial")
		fmt.Println("3. Regresar")

		fmt.Scan(&opcion)

		switch opcion {

		case 1:

			var id int
			var contenido, fecha string

			fmt.Print("ID del usuario: ")
			fmt.Scan(&id)

			fmt.Print("Nombre del contenido: ")
			fmt.Scan(&contenido)

			fmt.Print("Fecha (DD/MM/AAAA): ")
			fmt.Scan(&fecha)

			reproduccion.RegistrarReproduccion(id, contenido, fecha)

		case 2:
			reproduccion.MostrarHistorial()

		case 3:
			return
		}
	}
}

// FUNCION PRINCIPAL
func main() {

	var opcion int

	// Creamos el gestor de usuarios una sola vez
	gestorUsuarios := usuarios.NuevoGestor()
	// Probamos la primera implementacion
	fmt.Println("\n--- GESTOR DE MEMORIA ---")
	usuarios.ProbarPolimorfismo(usuarios.NuevoGestor())

	// Probamos la segunda implementacion
	fmt.Println("\n--- GESTOR TEMPORAL ---")
	usuarios.ProbarPolimorfismo(usuarios.NuevoGestorTemporal())

	for {

		fmt.Println("\n====================================")
		fmt.Println("      SISTEMA DE GESTION STREAMING")
		fmt.Println("====================================")

		fmt.Println("1. Gestion de usuarios")
		fmt.Println("2. Gestion de contenidos")
		fmt.Println("3. Gestion de categorias")
		fmt.Println("4. Gestion de suscripciones")
		fmt.Println("5. Historial de reproduccion")
		fmt.Println("6. Salir")

		fmt.Print("Seleccione una opcion: ")
		fmt.Scan(&opcion)

		switch opcion {

		case 1:
			menuUsuarios(gestorUsuarios)

		case 2:
			menuContenidos()

		case 3:
			menuCategorias()

		case 4:
			menuSuscripciones()

		case 5:
			menuReproduccion()

		case 6:
			fmt.Println("Gracias por utilizar el sistema.")
			return

		default:
			fmt.Println("Opcion incorrecta.")
		}
	}
}
