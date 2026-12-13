package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Estructura de usuario con atributos privados.
type Usuario struct {
	nombre    string
	correo    string
	clave     string
	plan      string
	historial []string
	favoritos []string
}

// Permite consultar el nombre del usuario.
func (u Usuario) ObtenerNombre() string {
	return u.nombre
}

// Permite consultar el plan del usuario.
func (u Usuario) ObtenerPlan() string {
	return u.plan
}

// Estructura para almacenar películas y series.
type Contenido struct {
	nombre    string
	tipo      string
	categoria string
}

// Estructuras para guardar los datos en formato JSON.
type UsuarioJSON struct {
	Nombre    string   `json:"nombre"`
	Correo    string   `json:"correo"`
	Clave     string   `json:"clave"`
	Plan      string   `json:"plan"`
	Historial []string `json:"historial"`
	Favoritos []string `json:"favoritos"`
}

type ContenidoJSON struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Categoria string `json:"categoria"`
}

type DatosGuardados struct {
	Usuarios []UsuarioJSON   `json:"usuarios"`
	Catalogo []ContenidoJSON `json:"catalogo"`
}

// Interfaz para reproducir contenido.
type Reproducible interface {
	Reproducir() string
}

// Implementación de la interfaz.
func (c Contenido) Reproducir() string {
	return "Reproduciendo: " + c.nombre
}

// Variables principales del sistema.
var usuarios []Usuario
var catalogo []Contenido
var datosMutex sync.RWMutex
var guardadoMutex sync.Mutex

var lector = bufio.NewReader(os.Stdin)

// Guarda los usuarios y el catálogo en un archivo JSON.
func guardarDatos() error {
	guardadoMutex.Lock()
	defer guardadoMutex.Unlock()

	datosMutex.RLock()

	datos := DatosGuardados{}

	for _, u := range usuarios {
		datos.Usuarios = append(datos.Usuarios, UsuarioJSON{
			Nombre:    u.nombre,
			Correo:    u.correo,
			Clave:     u.clave,
			Plan:      u.plan,
			Historial: append([]string(nil), u.historial...),
			Favoritos: append([]string(nil), u.favoritos...),
		})
	}

	for _, c := range catalogo {
		datos.Catalogo = append(datos.Catalogo, ContenidoJSON{
			Nombre:    c.nombre,
			Tipo:      c.tipo,
			Categoria: c.categoria,
		})
	}

	datosMutex.RUnlock()

	archivo, err := os.Create("datos.json")
	if err != nil {
		return err
	}
	defer archivo.Close()

	return json.NewEncoder(archivo).Encode(datos)
}

// Carga los usuarios y el catálogo desde el archivo JSON.
func cargarDatos() error {
	archivo, err := os.Open("datos.json")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer archivo.Close()

	var datos DatosGuardados

	err = json.NewDecoder(archivo).Decode(&datos)
	if err != nil {
		return err
	}

	usuarios = nil
	catalogo = nil

	for _, u := range datos.Usuarios {
		usuarios = append(usuarios, Usuario{
			nombre:    u.Nombre,
			correo:    u.Correo,
			clave:     u.Clave,
			plan:      u.Plan,
			historial: u.Historial,
			favoritos: u.Favoritos,
		})
	}

	for _, c := range datos.Catalogo {
		catalogo = append(catalogo, Contenido{
			nombre:    c.Nombre,
			tipo:      c.Tipo,
			categoria: c.Categoria,
		})
	}

	return nil
}

// Lee información ingresada por el usuario.
func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

// Registra un nuevo usuario.
func registrarUsuario() {
	fmt.Println("\n--- REGISTRO DE USUARIO ---")

	nombre := leerTexto("Nombre: ")
	correo := leerTexto("Correo: ")
	clave := leerTexto("Contraseña: ")

	err := validarUsuario(nombre, correo, clave)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	datosMutex.Lock()

	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) {
			datosMutex.Unlock()
			fmt.Println("Error: este correo ya está registrado.")
			return
		}
	}

	nuevoUsuario := Usuario{
		nombre: nombre,
		correo: correo,
		clave:  clave,
	}

	usuarios = append(usuarios, nuevoUsuario)

	datosMutex.Unlock()

	if err := guardarDatos(); err != nil {
		fmt.Println("Error al guardar los datos:", err)
		return
	}

	fmt.Println("¡Usuario registrado correctamente!")
}

// Valida los datos ingresados para registrar un usuario.
func validarUsuario(nombre, correo, clave string) error {
	if nombre == "" || correo == "" || clave == "" {
		return errors.New("todos los campos son obligatorios")
	}

	return nil
}

// Permite iniciar sesión.
func iniciarSesion() {
	fmt.Println("\n--- INICIAR SESIÓN ---")

	correo := leerTexto("Correo: ")
	clave := leerTexto("Contraseña: ")

	datosMutex.RLock()
	defer datosMutex.RUnlock()

	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) && u.clave == clave {
			fmt.Printf("\n¡Bienvenido/a, %s!\n", u.ObtenerNombre())
			fmt.Println("Plan actual:", u.ObtenerPlan())
			return
		}
	}

	fmt.Println("Error: correo o contraseña incorrectos.")
}

// Carga contenido inicial en el catálogo.
func cargarCatalogo() {
	catalogo = []Contenido{
		{"Interestelar", "Película", "Ciencia ficción"},
		{"Titanic", "Película", "Romance"},
		{"Breaking Bad", "Serie", "Drama"},
		{"Stranger Things", "Serie", "Ciencia ficción"},
		{"Nuestro Planeta", "Documental", "Naturaleza"},
	}
}

// Muestra todos los contenidos.
func mostrarCatalogo() {
	fmt.Println("\n--- CATÁLOGO DE STREAMING ---")

	datosMutex.RLock()
	defer datosMutex.RUnlock()

	for i, c := range catalogo {
		fmt.Printf("%d. %s | %s | %s\n",
			i+1, c.nombre, c.tipo, c.categoria)
	}
}

// Permite reproducir un contenido seleccionado.
func reproducirContenido() {
	fmt.Println("\n--- REPRODUCIR CONTENIDO ---")

	mostrarCatalogo()

	nombre := leerTexto("\nIngrese el nombre del contenido que desea reproducir: ")

	datosMutex.RLock()
	defer datosMutex.RUnlock()

	for _, c := range catalogo {
		if strings.EqualFold(c.nombre, nombre) {
			var contenido Reproducible = c
			fmt.Println(contenido.Reproducir())
			return
		}
	}

	fmt.Println("Error: contenido no encontrado.")
}

// Permite al administrador agregar contenido al catálogo.
func agregarContenido() {
	fmt.Println("\n--- AGREGAR CONTENIDO ---")

	nombre := leerTexto("Nombre del contenido: ")
	tipo := leerTexto("Tipo (Película, Serie o Documental): ")
	categoria := leerTexto("Categoría: ")

	if nombre == "" || tipo == "" || categoria == "" {
		fmt.Println("Error: todos los campos son obligatorios.")
		return
	}

	nuevoContenido := Contenido{
		nombre:    nombre,
		tipo:      tipo,
		categoria: categoria,
	}

	datosMutex.Lock()
	catalogo = append(catalogo, nuevoContenido)
	datosMutex.Unlock()

	if err := guardarDatos(); err != nil {
		fmt.Println("Error al guardar los datos:", err)
		return
	}

	fmt.Println("¡Contenido agregado correctamente!")
}

// Busca contenido por nombre o categoría.
func buscarContenido() {
	fmt.Println("\n--- BUSCAR CONTENIDO ---")

	busqueda := leerTexto("Ingrese nombre o categoría: ")

	if busqueda == "" {
		fmt.Println("Error: debe ingresar un término de búsqueda.")
		return
	}

	encontrado := false

	datosMutex.RLock()
	defer datosMutex.RUnlock()

	for _, c := range catalogo {
		if strings.Contains(strings.ToLower(c.nombre), strings.ToLower(busqueda)) ||
			strings.Contains(strings.ToLower(c.categoria), strings.ToLower(busqueda)) {

			fmt.Printf("%s | %s | %s\n", c.nombre, c.tipo, c.categoria)
			encontrado = true
		}
	}

	if !encontrado {
		fmt.Println("No se encontraron resultados.")
	}
}

// Menú principal del sistema.
func gestionarSuscripcion() {
	fmt.Println("\n--- GESTIÓN DE SUSCRIPCIONES ---")

	correo := leerTexto("Ingrese el correo del usuario: ")

	datosMutex.RLock()
	encontrado := false
	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) {
			encontrado = true
			break
		}
	}
	datosMutex.RUnlock()

	if !encontrado {
		fmt.Println("Error: usuario no encontrado.")
		return
	}

	fmt.Println("\nPlanes disponibles:")
	fmt.Println("1. Básico - $4.99")
	fmt.Println("2. Estándar - $7.99")
	fmt.Println("3. Premium - $10.99")

	opcion := leerTexto("Seleccione un plan: ")

	var nuevoPlan string

	switch opcion {
	case "1":
		nuevoPlan = "Básico"
	case "2":
		nuevoPlan = "Estándar"
	case "3":
		nuevoPlan = "Premium"
	default:
		fmt.Println("Error: plan no válido.")
		return
	}

	datosMutex.Lock()
	for i := range usuarios {
		if strings.EqualFold(usuarios[i].correo, correo) {
			usuarios[i].plan = nuevoPlan
			datosMutex.Unlock()

			if err := guardarDatos(); err != nil {
				fmt.Println("Error al guardar los datos:", err)
				return
			}

			fmt.Println("¡Suscripción asignada correctamente!")
			fmt.Println("Plan activo:", nuevoPlan)
			return
		}
	}
	datosMutex.Unlock()

	fmt.Println("Error: usuario no encontrado.")
}

// Permite eliminar contenido del catálogo.
func eliminarContenido() {
	fmt.Println("\n--- ELIMINAR CONTENIDO ---")

	mostrarCatalogo()

	nombre := leerTexto("\nIngrese el nombre del contenido que desea eliminar: ")

	datosMutex.Lock()

	for i, c := range catalogo {
		if strings.EqualFold(c.nombre, nombre) {
			catalogo = append(catalogo[:i], catalogo[i+1:]...)
			datosMutex.Unlock()

			if err := guardarDatos(); err != nil {
				fmt.Println("Error al guardar los datos:", err)
				return
			}

			fmt.Println("¡Contenido eliminado correctamente!")
			return
		}
	}

	datosMutex.Unlock()
	fmt.Println("Error: no se encontró ese contenido.")
}

// Permite editar la información de un contenido.
func editarContenido() {
	fmt.Println("\n--- EDITAR CONTENIDO ---")

	mostrarCatalogo()

	nombre := leerTexto("\nIngrese el nombre del contenido que desea editar: ")

	nuevoNombre := leerTexto("Nuevo nombre: ")
	nuevoTipo := leerTexto("Nuevo tipo: ")
	nuevaCategoria := leerTexto("Nueva categoría: ")

	if nuevoNombre == "" || nuevoTipo == "" || nuevaCategoria == "" {
		fmt.Println("Error: todos los campos son obligatorios.")
		return
	}

	datosMutex.Lock()

	for i := range catalogo {
		if strings.EqualFold(catalogo[i].nombre, nombre) {
			catalogo[i].nombre = nuevoNombre
			catalogo[i].tipo = nuevoTipo
			catalogo[i].categoria = nuevaCategoria

			datosMutex.Unlock()

			if err := guardarDatos(); err != nil {
				fmt.Println("Error al guardar los datos:", err)
				return
			}

			fmt.Println("¡Contenido actualizado correctamente!")
			return
		}
	}

	datosMutex.Unlock()
	fmt.Println("Error: contenido no encontrado.")
}
func main() {
	err := cargarDatos()
	if err != nil {
		fmt.Println("Error al cargar los datos:", err)
	}

	if len(catalogo) == 0 {
		cargarCatalogo()
	}

	go iniciarServidorWeb()
	for {
		fmt.Println("\n================================")
		fmt.Println("       STREAMING PLATFORM")
		fmt.Println("================================")
		fmt.Println("1. Iniciar sesión")
		fmt.Println("2. Registrarse")
		fmt.Println("3. Ver catálogo")
		fmt.Println("4. Buscar contenido")
		fmt.Println("5. Gestionar suscripción")
		fmt.Println("6. Agregar contenido")
		fmt.Println("7. Eliminar contenido")
		fmt.Println("8. Editar contenido")
		fmt.Println("9. Reproducir contenido")
		fmt.Println("10. Salir")

		opcion := leerTexto("Seleccione una opción: ")

		switch opcion {
		case "1":
			iniciarSesion()
		case "2":
			registrarUsuario()
		case "3":
			mostrarCatalogo()
		case "4":
			buscarContenido()
		case "5":
			gestionarSuscripcion()
		case "6":
			agregarContenido()
		case "7":
			eliminarContenido()
		case "8":
			editarContenido()
		case "9":
			reproducirContenido()
		case "10":
			fmt.Println("Gracias por utilizar Streaming Platform.")
			return
		default:
			fmt.Println("Error: opción no válida. Intente nuevamente.")
		}
	}
}
