package main

import (
	"encoding/json"
	"fmt"
	"sort"
)

/*************************************************************
func getPopularBooks()
descripción: Obtiene una lista de los libros más populares
             basándose en el puntaje de popularidad.
input: vacío
output: slice de Book con los libros más populares (máximo 5 libros).
**************************************************************/

func getPopularBooks() []Book {
	booksStr, err := getBooks()
	if err != nil {
		fmt.Println("getBooks error:", err)
		return nil
	}
	var all []Book
	if err := json.Unmarshal([]byte(booksStr), &all); err != nil {
		fmt.Println("unmarshal error:", err)
		return nil
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].PopularityScore > all[j].PopularityScore
	})
	if len(all) > 5 {
		return all[:5]
	}
	return all
}

/*************************************************************
func viewPopulars()
descripción: Muestra en consola una tabla con los libros
             más populares según su puntaje de popularidad.
input: vacío
flujo:
1. Llama a getPopularBooks() para obtener los libros populares.
2. Si no hay libros, muestra un mensaje indicando que no hay
   populares para mostrar.
3. Si hay libros, imprime una tabla con:
   - ID del libro
   - Nombre (trunca si supera 30 caracteres)
   - Categoría
   - Puntaje de popularidad
4. Limita la visualización a un máximo de 5 libros.
output: impresión en consola de la tabla de libros populares.
**************************************************************/

func viewPopulars() {
	books := getPopularBooks()

	if len(books) == 0 {
		fmt.Println("-----------------------------------------------------------------------------")
		fmt.Println("                 No hay libros populares para mostrar.")
		fmt.Println("-----------------------------------------------------------------------------")
		return
	}

	fmt.Println("-----------------------------------------------------------------------------")
	fmt.Printf("| %-8s | %-30s | %-15s | %-10s |\n", "ID libro", "Nombre", "Categoría", "Popularidad")
	fmt.Println("-----------------------------------------------------------------------------")
	for i, b := range books {
		if i >= 5 {
			break
		}
		name := b.BookName
		if len(name) > 30 {
			name = name[:27] + "..."
		}
		fmt.Printf("| %-8d | %-30s | %-15s | %-10d |\n", b.ID, name, b.BookCategory, b.PopularityScore)
	}
	fmt.Println("-----------------------------------------------------------------------------")
}
