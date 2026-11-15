package suscripciones

import "fmt"

// Estructura de suscripciones
type Suscripcion struct {
	IDUsuario int
	Plan      string
	Precio    float64
	Estado    string
}

// Map para almacenar los precios
var Planes = map[string]float64{
	"Basico":   4.99,
	"Estandar": 7.99,
	"Premium":  10.99,
}

// Slice para almacenar suscripciones
var ListaSuscripciones []Suscripcion

// Mostrar planes
func MostrarPlanes() {

	fmt.Println("====== PLANES DISPONIBLES ======")

	for nombre, precio := range Planes {

		fmt.Println(nombre, "- $", precio)
	}
}

// Registrar suscripcion
func RegistrarSuscripcion(id int, plan string) {

	precio, existe := Planes[plan]

	if !existe {
		fmt.Println("El plan seleccionado no existe.")
		return
	}

	nueva := Suscripcion{
		IDUsuario: id,
		Plan:      plan,
		Precio:    precio,
		Estado:    "Activa",
	}

	ListaSuscripciones = append(ListaSuscripciones, nueva)

	fmt.Println("Suscripcion registrada correctamente.")
}

// Mostrar suscripciones
func MostrarSuscripciones() {

	fmt.Println("====== SUSCRIPCIONES ======")

	for _, s := range ListaSuscripciones {

		fmt.Println("Usuario:", s.IDUsuario)
		fmt.Println("Plan:", s.Plan)
		fmt.Println("Precio: $", s.Precio)
		fmt.Println("Estado:", s.Estado)
		fmt.Println("--------------------")
	}
}
