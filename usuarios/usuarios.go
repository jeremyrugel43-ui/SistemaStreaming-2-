package usuarios

import (
	"errors"
	"fmt"
	"strings"
)

// Errores del módulo
var (
	ErrIDInvalido      = errors.New("el ID debe ser mayor que cero")
	ErrNombreInvalido  = errors.New("el nombre no puede estar vacío")
	ErrCorreoInvalido  = errors.New("el correo no es válido")
	ErrUsuarioExiste   = errors.New("el usuario ya existe")
	ErrUsuarioNoExiste = errors.New("el usuario no existe")
)

// Estructura Usuario con atributos encapsulados
type Usuario struct {
	id     int
	nombre string
	correo string
	plan   string
}

// Constructor de usuarios
func NuevoUsuario(id int, nombre, correo, plan string) (*Usuario, error) {

	if id <= 0 {
		return nil, ErrIDInvalido
	}

	if strings.TrimSpace(nombre) == "" {
		return nil, ErrNombreInvalido
	}

	if !strings.Contains(correo, "@") {
		return nil, ErrCorreoInvalido
	}

	return &Usuario{
		id:     id,
		nombre: nombre,
		correo: correo,
		plan:   plan,
	}, nil
}

// Getters: permiten consultar los atributos privados
func (u *Usuario) GetID() int {
	return u.id
}

func (u *Usuario) GetNombre() string {
	return u.nombre
}

func (u *Usuario) GetCorreo() string {
	return u.correo
}

func (u *Usuario) GetPlan() string {
	return u.plan
}

// Setters: permiten modificar los atributos de forma controlada
func (u *Usuario) SetNombre(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return ErrNombreInvalido
	}

	u.nombre = nombre
	return nil
}

func (u *Usuario) SetCorreo(correo string) error {
	if !strings.Contains(correo, "@") {
		return ErrCorreoInvalido
	}

	u.correo = correo
	return nil
}

func (u *Usuario) SetPlan(plan string) error {
	if strings.TrimSpace(plan) == "" {
		return errors.New("el plan no puede estar vacío")
	}

	u.plan = plan
	return nil
}

// Interfaz para gestionar usuarios
type GestorUsuarios interface {
	Registrar(usuario *Usuario) error
	Listar() []Usuario
	Buscar(id int) (*Usuario, error)
	Eliminar(id int) error
}

// Implementación del gestor de usuarios
type GestorMemoria struct {
	usuarios map[int]*Usuario
	orden    []int
}

// Constructor del gestor
func NuevoGestor() *GestorMemoria {
	return &GestorMemoria{
		usuarios: make(map[int]*Usuario),
		orden:    []int{},
	}
}

// Registrar usuarios
func (g *GestorMemoria) Registrar(usuario *Usuario) error {
	if usuario == nil {
		return errors.New("el usuario no puede ser nulo")
	}

	id := usuario.GetID()

	if _, existe := g.usuarios[id]; existe {
		return ErrUsuarioExiste
	}

	g.usuarios[id] = usuario
	g.orden = append(g.orden, id)

	fmt.Println("Usuario registrado correctamente.")
	return nil
}

// Listar usuarios
func (g *GestorMemoria) Listar() []Usuario {
	lista := []Usuario{}

	for _, id := range g.orden {
		if usuario, existe := g.usuarios[id]; existe {
			lista = append(lista, *usuario)
		}
	}

	return lista
}

// Buscar usuarios por ID
func (g *GestorMemoria) Buscar(id int) (*Usuario, error) {
	usuario, existe := g.usuarios[id]

	if !existe {
		return nil, ErrUsuarioNoExiste
	}

	return usuario, nil
}

// Eliminar usuarios
func (g *GestorMemoria) Eliminar(id int) error {
	if _, existe := g.usuarios[id]; !existe {
		return ErrUsuarioNoExiste
	}

	delete(g.usuarios, id)

	// Se actualiza el slice para retirar el ID eliminado.
	for i, valor := range g.orden {
		if valor == id {
			g.orden = append(g.orden[:i], g.orden[i+1:]...)
			break
		}
	}

	return nil
}
