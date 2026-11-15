package usuarios

import "fmt"

// Estructura de los usuarios
type Usuario struct {
	ID     int
	Nombre string
	Correo string
	Plan   string
}

// Slice para almacenar los usuarios
var ListaUsuarios []Usuario

// Funcion para registrar usuarios
func RegistrarUsuario(id int, nombre string, correo string, plan string) {

	nuevoUsuario := Usuario{
		ID:     id,
		Nombre: nombre,
		Correo: correo,
		Plan:   plan,
	}

	ListaUsuarios = append(ListaUsuarios, nuevoUsuario)

	fmt.Println("Usuario registrado correctamente.")
}

// Funcion para mostrar usuarios
func MostrarUsuarios() {

	fmt.Println("====== LISTA DE USUARIOS ======")

	for _, usuario := range ListaUsuarios {

		fmt.Println("ID:", usuario.ID)
		fmt.Println("Nombre:", usuario.Nombre)
		fmt.Println("Correo:", usuario.Correo)
		fmt.Println("Plan:", usuario.Plan)
		fmt.Println("-------------------------")
	}
}

// Funcion para buscar usuarios
func BuscarUsuario(id int) {

	for _, usuario := range ListaUsuarios {

		if usuario.ID == id {
			fmt.Println("Usuario encontrado:")
			fmt.Println("Nombre:", usuario.Nombre)
			fmt.Println("Correo:", usuario.Correo)
			fmt.Println("Plan:", usuario.Plan)
			return
		}
	}

	fmt.Println("Usuario no encontrado.")
}

// Funcion para eliminar usuarios
func EliminarUsuario(id int) {

	for i, usuario := range ListaUsuarios {

		if usuario.ID == id {

			ListaUsuarios = append(
				ListaUsuarios[:i],
				ListaUsuarios[i+1:]...,
			)

			fmt.Println("Usuario eliminado correctamente.")
			return
		}
	}

	fmt.Println("Usuario no encontrado.")
}
