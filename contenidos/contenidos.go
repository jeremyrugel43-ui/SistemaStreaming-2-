package contenidos

import (
	"errors"
	"fmt"
	"strings"
)

// Estructura Contenido con atributos privados (encapsulación)
type Contenido struct {
	id        int
	nombre    string
	tipo      string
	categoria string
	duracion  string
}

// Slice privado para almacenar contenidos
var listaContenidos []Contenido

// Constructor de contenido
func NuevoContenido(id int, nombre, tipo, categoria, duracion string) (Contenido, error) {

	contenido := Contenido{}

	if err := contenido.SetID(id); err != nil {
		return Contenido{}, err
	}

	if err := contenido.SetNombre(nombre); err != nil {
		return Contenido{}, err
	}

	if err := contenido.SetTipo(tipo); err != nil {
		return Contenido{}, err
	}

	if err := contenido.SetCategoria(categoria); err != nil {
		return Contenido{}, err
	}

	if err := contenido.SetDuracion(duracion); err != nil {
		return Contenido{}, err
	}

	return contenido, nil
}

// GETTERS

func (c Contenido) GetID() int {
	return c.id
}

func (c Contenido) GetNombre() string {
	return c.nombre
}

func (c Contenido) GetTipo() string {
	return c.tipo
}

func (c Contenido) GetCategoria() string {
	return c.categoria
}

func (c Contenido) GetDuracion() string {
	return c.duracion
}

// SETTERS

func (c *Contenido) SetID(id int) error {
	if id <= 0 {
		return errors.New("el ID debe ser mayor que cero")
	}

	c.id = id
	return nil
}

func (c *Contenido) SetNombre(nombre string) error {
	nombre = strings.TrimSpace(nombre)

	if nombre == "" {
		return errors.New("el nombre no puede estar vacío")
	}

	c.nombre = nombre
	return nil
}

func (c *Contenido) SetTipo(tipo string) error {
	tipo = strings.TrimSpace(tipo)

	if tipo == "" {
		return errors.New("el tipo no puede estar vacío")
	}

	c.tipo = tipo
	return nil
}

func (c *Contenido) SetCategoria(categoria string) error {
	categoria = strings.TrimSpace(categoria)

	if categoria == "" {
		return errors.New("la categoría no puede estar vacía")
	}

	c.categoria = categoria
	return nil
}

func (c *Contenido) SetDuracion(duracion string) error {
	duracion = strings.TrimSpace(duracion)

	if duracion == "" {
		return errors.New("la duración no puede estar vacía")
	}

	c.duracion = duracion
	return nil
}

// Registrar contenido
func RegistrarContenido(id int, nombre, tipo, categoria, duracion string) error {

	for _, contenido := range listaContenidos {
		if contenido.id == id {
			return errors.New("ya existe un contenido con ese ID")
		}
	}

	nuevo, err := NuevoContenido(id, nombre, tipo, categoria, duracion)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	listaContenidos = append(listaContenidos, nuevo)

	fmt.Println("Contenido registrado correctamente.")
	return nil
}

// Mostrar contenidos
func MostrarContenidos() {

	fmt.Println("====== CATALOGO STREAMING ======")

	if len(listaContenidos) == 0 {
		fmt.Println("No existen contenidos registrados.")
		return
	}

	for _, contenido := range listaContenidos {

		fmt.Println("ID:", contenido.GetID())
		fmt.Println("Nombre:", contenido.GetNombre())
		fmt.Println("Tipo:", contenido.GetTipo())
		fmt.Println("Categoria:", contenido.GetCategoria())
		fmt.Println("Duracion:", contenido.GetDuracion())
		fmt.Println("---------------------------")
	}
}

// Buscar contenido
func ObtenerContenido(id int) (Contenido, error) {

	for _, contenido := range listaContenidos {
		if contenido.id == id {
			return contenido, nil
		}
	}

	return Contenido{}, errors.New("contenido no encontrado")
}

func BuscarContenido(id int) {

	contenido, err := ObtenerContenido(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Contenido encontrado:")
	fmt.Println("Nombre:", contenido.GetNombre())
	fmt.Println("Tipo:", contenido.GetTipo())
	fmt.Println("Categoria:", contenido.GetCategoria())
	fmt.Println("Duracion:", contenido.GetDuracion())
}

// Eliminar contenido
func EliminarContenido(id int) error {

	for i, contenido := range listaContenidos {

		if contenido.id == id {

			listaContenidos = append(
				listaContenidos[:i],
				listaContenidos[i+1:]...,
			)

			fmt.Println("Contenido eliminado correctamente.")
			return nil
		}
	}

	err := errors.New("contenido no encontrado")
	fmt.Println("Error:", err)

	return err
}
