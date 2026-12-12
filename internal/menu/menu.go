// Package menu contiene el menú interactivo de la biblioteca.
// Es la única parte del programa que habla con el usuario: muestra el menú, lee lo
// que escribe y muestra los resultados. La lógica está en los paquetes catalogo y lectura.
package menu

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"mi-biblioteca-personal/internal/catalogo"
	"mi-biblioteca-personal/internal/lectura"
)

// Iniciar muestra el menú y repite hasta que el usuario elige "Salir".
func Iniciar() {
	// La biblioteca es una sola y vive durante todo el programa.
	// Ya no hay tres listas sueltas: un solo valor guarda todos los libros.
	biblioteca := catalogo.NewBiblioteca()
	// bufio.Scanner lee lo que el usuario escribe en el teclado (os.Stdin).
	scanner := bufio.NewScanner(os.Stdin)

	// for sin condición es un bucle infinito: el menú se repite hasta elegir la opción 8.
	for {
		mostrarMenu()
		opcionTexto, ok := leerTexto(scanner)
		// Si ya no hay más entrada (por ejemplo, se cerró el teclado), se termina el
		// programa. Sin esta revisión el bucle se repetiría para siempre.
		if !ok {
			return
		}
		// Convierte la opción a número entero. Si escribió letras, avisa y vuelve al menú.
		opcion, err := strconv.Atoi(opcionTexto)
		if err != nil {
			fmt.Println("Debe ingresar un número.")
			continue
		}

		// switch elige qué hacer según la opción. Cada opción tiene su propia función
		// para que Iniciar quede corto y cada función haga una sola cosa.
		switch opcion {
		case 1:
			registrar(scanner, biblioteca)
		case 2:
			mostrarResultados(biblioteca.Listar())
		case 3:
			buscar(scanner, biblioteca)
		case 4:
			cambiarEstado(scanner, biblioteca)
		case 5:
			consultarPorEstado(scanner, biblioteca)
		case 6:
			contarPorEstado(scanner, biblioteca)
		case 7:
			eliminar(scanner, biblioteca)
		case 8:
			fmt.Println("Gracias por utilizar Mi Biblioteca Personal.")
			return
		default:
			fmt.Println("Opción no válida. Intente nuevamente.")
		}
	}
}

// mostrarMenu imprime las opciones.
func mostrarMenu() {
	fmt.Println("\n--- MI BIBLIOTECA PERSONAL ---")
	fmt.Println("1. Registrar libro")
	fmt.Println("2. Mostrar libros")
	fmt.Println("3. Buscar libro")
	fmt.Println("4. Cambiar estado de lectura")
	fmt.Println("5. Consultar libros por estado")
	fmt.Println("6. Contar libros por estado")
	fmt.Println("7. Eliminar libro")
	fmt.Println("8. Salir")
	fmt.Print("Seleccione una opción: ")
}

// registrar pide los datos y agrega un Libro o un Audiolibro.
func registrar(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	fmt.Println("Tipo: 1. Libro   2. Audiolibro")
	tipo := pedir(scanner, "Seleccione el tipo: ")
	titulo := pedir(scanner, "Título: ")
	autor := pedir(scanner, "Autor: ")

	// El libro y el audiolibro piden un dato distinto: páginas o minutos.
	var contenido catalogo.Contenido
	var err error
	switch tipo {
	case "1":
		contenido, err = crearLibro(scanner, titulo, autor)
	case "2":
		contenido, err = crearAudiolibro(scanner, titulo, autor)
	default:
		fmt.Println("Tipo no válido.")
		return
	}
	if err != nil {
		mostrarError(err)
		return
	}

	// Agregar recibe un Contenido: no le importa si es Libro o Audiolibro.
	if err := b.Agregar(contenido); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Libro registrado correctamente.")
}

// crearLibro pide las páginas y usa el constructor NewLibro.
// Devuelve un Contenido (la interfaz) para que registrar trate igual a los dos tipos.
func crearLibro(scanner *bufio.Scanner, titulo, autor string) (catalogo.Contenido, error) {
	paginas, err := pedirNumero(scanner, "Número de páginas: ")
	if err != nil {
		return nil, err
	}
	libro, err := catalogo.NewLibro(titulo, autor, paginas)
	if err != nil {
		// Se devuelve nil explícito: si se devolviera "libro" (un *Libro nil), la interfaz
		// no sería nil y registrar creería que sí hay un libro.
		return nil, err
	}
	return libro, nil
}

// crearAudiolibro pide los minutos y usa el constructor NewAudiolibro.
func crearAudiolibro(scanner *bufio.Scanner, titulo, autor string) (catalogo.Contenido, error) {
	minutos, err := pedirNumero(scanner, "Duración en minutos: ")
	if err != nil {
		return nil, err
	}
	audiolibro, err := catalogo.NewAudiolibro(titulo, autor, minutos)
	if err != nil {
		return nil, err
	}
	return audiolibro, nil
}

// buscar muestra los datos de un libro por su título.
func buscar(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	titulo := pedir(scanner, "Título que desea buscar: ")
	contenido, err := b.Buscar(titulo)
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Libro encontrado:", contenido.Titulo())
	fmt.Println("Autor:", contenido.Autor())
	fmt.Println("Estado:", contenido.Estado())
	fmt.Println("Tipo:", contenido.Tipo())
}

// cambiarEstado busca el libro y le cambia el estado de lectura.
func cambiarEstado(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	titulo := pedir(scanner, "Título del libro: ")
	// Paso 1: buscar el libro. Si no existe, no tiene sentido pedir el estado.
	contenido, err := b.Buscar(titulo)
	if err != nil {
		mostrarError(err)
		return
	}
	// Paso 2: convertir el texto escrito en un Estado válido.
	texto := pedir(scanner, "Nuevo estado (Pendiente, Leyendo, Terminado): ")
	estado, err := lectura.ParseEstado(texto)
	if err != nil {
		mostrarError(err)
		return
	}
	// Paso 3: cambiar el estado. SetEstado modifica el libro original, no una copia,
	// porque la biblioteca guarda punteros.
	if err := contenido.SetEstado(estado); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Estado actualizado correctamente.")
}

// consultarPorEstado muestra los libros que están en un estado.
func consultarPorEstado(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	texto := pedir(scanner, "Estado que desea consultar: ")
	estado, err := lectura.ParseEstado(texto)
	if err != nil {
		mostrarError(err)
		return
	}
	libros, err := b.PorEstado(estado)
	if err != nil {
		mostrarError(err)
		return
	}
	mostrarResultados(libros)
}

// contarPorEstado muestra cuántos libros hay en un estado y un resumen de los tres.
func contarPorEstado(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	texto := pedir(scanner, "Estado que desea contar: ")
	estado, err := lectura.ParseEstado(texto)
	if err != nil {
		mostrarError(err)
		return
	}
	cantidad, err := b.ContarPorEstado(estado)
	if err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Cantidad de libros:", cantidad)

	// Resumen devuelve un map: se recorre lectura.Todos() (un slice) para que los
	// estados salgan siempre en el mismo orden, porque un map no garantiza el orden.
	fmt.Println("Resumen general:")
	resumen := b.Resumen()
	for _, e := range lectura.Todos() {
		fmt.Printf("  %s: %d\n", e, resumen[e])
	}
}

// eliminar quita un libro por su título.
func eliminar(scanner *bufio.Scanner, b *catalogo.Biblioteca) {
	titulo := pedir(scanner, "Título del libro que desea eliminar: ")
	if err := b.Eliminar(titulo); err != nil {
		mostrarError(err)
		return
	}
	fmt.Println("Libro eliminado correctamente.")
}

// mostrarError imprime el error. Usa errors.Is para reconocer el error "no encontrado"
// y mostrar el mismo mensaje de la entrega 1; los demás se imprimen tal cual.
func mostrarError(err error) {
	if errors.Is(err, catalogo.ErrNoEncontrado) {
		fmt.Println("No se encontró el libro.")
		return
	}
	fmt.Println(err)
}

// leerTexto lee una línea del teclado y le quita los espacios sobrantes.
// El segundo valor es false cuando ya no hay más entrada para leer.
func leerTexto(scanner *bufio.Scanner) (string, bool) {
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// pedir muestra una pregunta y devuelve lo que el usuario escribió.
func pedir(scanner *bufio.Scanner, mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := leerTexto(scanner)
	return texto
}

// pedirNumero pregunta un número entero. Devuelve error si escribió otra cosa.
func pedirNumero(scanner *bufio.Scanner, mensaje string) (int, error) {
	texto := pedir(scanner, mensaje)
	numero, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("%w: debe ingresar un número entero", catalogo.ErrDatosInvalidos)
	}
	return numero, nil
}

// mostrarResultados imprime una lista de textos, o un mensaje si está vacía.
func mostrarResultados(resultados []string) {
	if len(resultados) == 0 {
		fmt.Println("No hay libros para mostrar.")
		return
	}
	for _, resultado := range resultados {
		fmt.Println(resultado)
	}
}
