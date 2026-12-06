package suscripciones

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Estructura Suscripcion con atributos privados
type Suscripcion struct {
	idUsuario int
	plan      string
	precio    float64
	estado    string
}

// Map privado para almacenar los precios
var planes = map[string]float64{
	"Basico":   4.99,
	"Estandar": 7.99,
	"Premium":  10.99,
}

// Slice privado para almacenar suscripciones
var listaSuscripciones []Suscripcion

// GETTERS

func (s Suscripcion) GetIDUsuario() int {
	return s.idUsuario
}

func (s Suscripcion) GetPlan() string {
	return s.plan
}

func (s Suscripcion) GetPrecio() float64 {
	return s.precio
}

func (s Suscripcion) GetEstado() string {
	return s.estado
}

// SETTERS

func (s *Suscripcion) SetIDUsuario(id int) error {
	if id <= 0 {
		return errors.New("el ID del usuario debe ser mayor que cero")
	}

	s.idUsuario = id
	return nil
}

func (s *Suscripcion) SetPlan(plan string) error {
	plan = strings.TrimSpace(plan)

	precio, existe := planes[plan]

	if !existe {
		return errors.New("el plan seleccionado no existe")
	}

	s.plan = plan
	s.precio = precio
	return nil
}

func (s *Suscripcion) SetEstado(estado string) error {
	estado = strings.TrimSpace(estado)

	if estado != "Activa" && estado != "Cancelada" {
		return errors.New("el estado debe ser Activa o Cancelada")
	}

	s.estado = estado
	return nil
}

// Constructor de suscripciones
func NuevaSuscripcion(id int, plan string) (Suscripcion, error) {

	nueva := Suscripcion{}

	if err := nueva.SetIDUsuario(id); err != nil {
		return Suscripcion{}, err
	}

	if err := nueva.SetPlan(plan); err != nil {
		return Suscripcion{}, err
	}

	if err := nueva.SetEstado("Activa"); err != nil {
		return Suscripcion{}, err
	}

	return nueva, nil
}

// Mostrar planes
func MostrarPlanes() {

	fmt.Println("====== PLANES DISPONIBLES ======")

	nombres := make([]string, 0, len(planes))

	for nombre := range planes {
		nombres = append(nombres, nombre)
	}

	sort.Strings(nombres)

	for _, nombre := range nombres {
		fmt.Printf("%s - $%.2f\n", nombre, planes[nombre])
	}
}

// Registrar suscripcion
func RegistrarSuscripcion(id int, plan string) error {

	for _, s := range listaSuscripciones {
		if s.idUsuario == id && s.estado == "Activa" {
			err := errors.New("el usuario ya tiene una suscripcion activa")
			fmt.Println("Error:", err)
			return err
		}
	}

	nueva, err := NuevaSuscripcion(id, plan)

	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	listaSuscripciones = append(listaSuscripciones, nueva)

	fmt.Println("Suscripcion registrada correctamente.")
	return nil
}

// Mostrar suscripciones
func MostrarSuscripciones() {

	fmt.Println("====== SUSCRIPCIONES ======")

	if len(listaSuscripciones) == 0 {
		fmt.Println("No existen suscripciones registradas.")
		return
	}

	for _, s := range listaSuscripciones {

		fmt.Println("Usuario:", s.GetIDUsuario())
		fmt.Println("Plan:", s.GetPlan())
		fmt.Printf("Precio: $%.2f\n", s.GetPrecio())
		fmt.Println("Estado:", s.GetEstado())
		fmt.Println("--------------------")
	}
}
