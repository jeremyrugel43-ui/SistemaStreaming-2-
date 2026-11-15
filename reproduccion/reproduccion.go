package reproduccion

import "fmt"

// Estructura del historial
type Reproduccion struct {
	IDUsuario int
	Contenido string
	Fecha     string
}

// Slice para almacenar el historial
var Historial []Reproduccion

// Registrar reproduccion
func RegistrarReproduccion(id int, contenido string, fecha string) {

	nuevo := Reproduccion{
		IDUsuario: id,
		Contenido: contenido,
		Fecha:     fecha,
	}

	Historial = append(Historial, nuevo)

	fmt.Println("Reproduccion registrada correctamente.")
}

// Mostrar historial
func MostrarHistorial() {

	fmt.Println("====== HISTORIAL DE REPRODUCCION ======")

	for _, registro := range Historial {

		fmt.Println("ID Usuario:", registro.IDUsuario)
		fmt.Println("Contenido:", registro.Contenido)
		fmt.Println("Fecha:", registro.Fecha)
		fmt.Println("-------------------------")
	}
}
