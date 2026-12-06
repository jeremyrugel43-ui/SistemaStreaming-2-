package reproduccion

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Estructura Reproduccion con atributos privados
type Reproduccion struct {
	idUsuario int
	contenido string
	fecha     string
}

// Slice privado para almacenar el historial
var historial []Reproduccion

// GETTERS

func (r Reproduccion) GetIDUsuario() int {
	return r.idUsuario
}

func (r Reproduccion) GetContenido() string {
	return r.contenido
}

func (r Reproduccion) GetFecha() string {
	return r.fecha
}

// SETTERS

func (r *Reproduccion) SetIDUsuario(id int) error {
	if id <= 0 {
		return errors.New("el ID del usuario debe ser mayor que cero")
	}

	r.idUsuario = id
	return nil
}

func (r *Reproduccion) SetContenido(contenido string) error {
	contenido = strings.TrimSpace(contenido)

	if contenido == "" {
		return errors.New("el contenido no puede estar vacio")
	}

	r.contenido = contenido
	return nil
}

func (r *Reproduccion) SetFecha(fecha string) error {
	fecha = strings.TrimSpace(fecha)

	if fecha == "" {
		return errors.New("la fecha no puede estar vacia")
	}

	_, err := time.Parse("02/01/2006", fecha)

	if err != nil {
		return errors.New("la fecha debe tener el formato DD/MM/AAAA")
	}

	r.fecha = fecha
	return nil
}

// Constructor de reproduccion
func NuevaReproduccion(id int, contenido string, fecha string) (Reproduccion, error) {

	nueva := Reproduccion{}

	if err := nueva.SetIDUsuario(id); err != nil {
		return Reproduccion{}, err
	}

	if err := nueva.SetContenido(contenido); err != nil {
		return Reproduccion{}, err
	}

	if err := nueva.SetFecha(fecha); err != nil {
		return Reproduccion{}, err
	}

	return nueva, nil
}

// Registrar reproduccion
func RegistrarReproduccion(id int, contenido string, fecha string) error {

	nueva, err := NuevaReproduccion(id, contenido, fecha)

	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	historial = append(historial, nueva)

	fmt.Println("Reproduccion registrada correctamente.")
	return nil
}

// Mostrar historial
func MostrarHistorial() {

	fmt.Println("====== HISTORIAL DE REPRODUCCION ======")

	if len(historial) == 0 {
		fmt.Println("No existen reproducciones registradas.")
		return
	}

	for _, registro := range historial {

		fmt.Println("ID Usuario:", registro.GetIDUsuario())
		fmt.Println("Contenido:", registro.GetContenido())
		fmt.Println("Fecha:", registro.GetFecha())
		fmt.Println("-------------------------")
	}
}
