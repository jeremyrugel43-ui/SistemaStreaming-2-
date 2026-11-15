package categorias

import "fmt"

// Array de categorias disponibles
var ListaCategorias = [6]string{
	"Accion",
	"Comedia",
	"Drama",
	"Terror",
	"Ciencia Ficcion",
	"Romance",
}

// Mostrar categorias
func MostrarCategorias() {

	fmt.Println("====== CATEGORIAS DISPONIBLES ======")

	for i, categoria := range ListaCategorias {

		fmt.Println(i+1, "-", categoria)
	}
}

// Buscar categoria
func BuscarCategoria(nombre string) {

	for _, categoria := range ListaCategorias {

		if categoria == nombre {

			fmt.Println("Categoria encontrada:", categoria)
			return
		}
	}

	fmt.Println("Categoria no encontrada.")
}
