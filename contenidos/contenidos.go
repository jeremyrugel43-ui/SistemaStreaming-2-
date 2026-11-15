package contenidos

import "fmt"

// Estructura de los contenidos
type Contenido struct {
	ID        int
	Nombre    string
	Tipo      string
	Categoria string
	Duracion  string
}

// Slice para almacenar contenidos
var ListaContenidos []Contenido

// Registrar contenido
func RegistrarContenido(id int, nombre string, tipo string, categoria string, duracion string) {

	nuevo := Contenido{
		ID:        id,
		Nombre:    nombre,
		Tipo:      tipo,
		Categoria: categoria,
		Duracion:  duracion,
	}

	ListaContenidos = append(ListaContenidos, nuevo)

	fmt.Println("Contenido registrado correctamente.")
}

// Mostrar contenidos
func MostrarContenidos() {

	fmt.Println("====== CATALOGO STREAMING ======")

	for _, contenido := range ListaContenidos {

		fmt.Println("ID:", contenido.ID)
		fmt.Println("Nombre:", contenido.Nombre)
		fmt.Println("Tipo:", contenido.Tipo)
		fmt.Println("Categoria:", contenido.Categoria)
		fmt.Println("Duracion:", contenido.Duracion)
		fmt.Println("---------------------------")
	}
}

// Buscar contenido
func BuscarContenido(id int) {

	for _, contenido := range ListaContenidos {

		if contenido.ID == id {

			fmt.Println("Contenido encontrado:")
			fmt.Println("Nombre:", contenido.Nombre)
			fmt.Println("Tipo:", contenido.Tipo)
			fmt.Println("Categoria:", contenido.Categoria)
			return
		}
	}

	fmt.Println("Contenido no encontrado.")
}

// Eliminar contenido
func EliminarContenido(id int) {

	for i, contenido := range ListaContenidos {

		if contenido.ID == id {

			ListaContenidos = append(
				ListaContenidos[:i],
				ListaContenidos[i+1:]...,
			)

			fmt.Println("Contenido eliminado.")
			return
		}
	}

	fmt.Println("Contenido no encontrado.")
}
