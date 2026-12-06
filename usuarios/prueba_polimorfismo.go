package usuarios

import "fmt"

// Funcion que recibe cualquier implementacion
// de la interfaz GestorUsuarios
func ProbarPolimorfismo(gestor GestorUsuarios) {

	fmt.Println("\n===== PRUEBA DE POLIMORFISMO =====")

	// Crear usuario
	nuevo, err := NuevoUsuario(
		100,
		"Usuario de prueba",
		"prueba@gmail.com",
		"Premium",
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Registrar usuario
	err = gestor.Registrar(nuevo)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Usuario registrado correctamente.")

	// Mostrar usuarios
	fmt.Println("\nUsuarios registrados:")

	for _, u := range gestor.Listar() {
		fmt.Println("ID:", u.GetID())
		fmt.Println("Nombre:", u.GetNombre())
	}

	// Buscar usuario
	encontrado, err := gestor.Buscar(100)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("\nUsuario encontrado:", encontrado.GetNombre())
	}

	// Eliminar usuario
	err = gestor.Eliminar(100)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Usuario eliminado correctamente.")
	}
}
