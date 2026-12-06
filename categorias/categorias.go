package categorias

import (
	"errors"
	"fmt"
	"strings"
)

// Estructura Categoria con atributos privados
type Categoria struct {
	id     int
	nombre string
}

// Array privado de categorias disponibles
var listaCategorias = [6]Categoria{
	{id: 1, nombre: "Accion"},
	{id: 2, nombre: "Comedia"},
	{id: 3, nombre: "Drama"},
	{id: 4, nombre: "Terror"},
	{id: 5, nombre: "Ciencia Ficcion"},
	{id: 6, nombre: "Romance"},
}

// GETTERS

func (c Categoria) GetID() int {
	return c.id
}

func (c Categoria) GetNombre() string {
	return c.nombre
}

// SETTERS

func (c *Categoria) SetID(id int) error {
	if id <= 0 {
		return errors.New("el ID debe ser mayor que cero")
	}

	c.id = id
	return nil
}

func (c *Categoria) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre de la categoria no puede estar vacio")
	}

	c.nombre = nombre
	return nil
}

// Mostrar categorias
func MostrarCategorias() {

	fmt.Println("====== CATEGORIAS DISPONIBLES ======")

	for _, categoria := range listaCategorias {

		fmt.Println(
			categoria.GetID(),
			"-",
			categoria.GetNombre(),
		)
	}
}

// Buscar categoria
func ObtenerCategoria(nombre string) (Categoria, error) {

	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return Categoria{}, errors.New("debes ingresar un nombre de categoria")
	}

	for _, categoria := range listaCategorias {

		if strings.EqualFold(categoria.GetNombre(), nombre) {
			return categoria, nil
		}
	}

	return Categoria{}, errors.New("categoria no encontrada")
}

func BuscarCategoria(nombre string) {

	categoria, err := ObtenerCategoria(nombre)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Categoria encontrada:", categoria.GetNombre())
}
