package usuarios

import "fmt"

// Segunda implementación de la interfaz GestorUsuarios
type GestorTemporal struct {
	lista []Usuario
}

// Constructor
func NuevoGestorTemporal() *GestorTemporal {
	return &GestorTemporal{
		lista: []Usuario{},
	}
}

// Registrar usuario
func (g *GestorTemporal) Registrar(usuario *Usuario) error {

	if usuario == nil {
		return fmt.Errorf("el usuario no puede ser nulo")
	}

	for _, u := range g.lista {
		if u.GetID() == usuario.GetID() {
			return ErrUsuarioExiste
		}
	}

	g.lista = append(g.lista, *usuario)

	return nil
}

// Listar usuarios
func (g *GestorTemporal) Listar() []Usuario {
	return g.lista
}

// Buscar usuario
func (g *GestorTemporal) Buscar(id int) (*Usuario, error) {

	for i := range g.lista {
		if g.lista[i].GetID() == id {
			return &g.lista[i], nil
		}
	}

	return nil, ErrUsuarioNoExiste
}

// Eliminar usuario
func (g *GestorTemporal) Eliminar(id int) error {

	for i, u := range g.lista {
		if u.GetID() == id {

			g.lista = append(
				g.lista[:i],
				g.lista[i+1:]...,
			)

			return nil
		}
	}

	return ErrUsuarioNoExiste
}

// Comprobación de implementación de la interfaz
var _ GestorUsuarios = (*GestorTemporal)(nil)
