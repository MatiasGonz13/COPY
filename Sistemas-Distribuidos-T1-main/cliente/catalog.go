package main

import (
	"fmt"
	"encoding/json"
)

type Book struct {
    ID              	int       `json:"id"`
    BookName        	string    `json:"book_name"`
    BookCategory    	string    `json:"book_category"`
    TransactionType 	string    `json:"transaction_type"`
    Price           	int       `json:"price"`
    Status          	string    `json:"status"`
    PopularityScore 	int       `json:"popularity_score"`
    AvailableQuantity	int		  `json:"available_quantity"`
}

/*************************************************************
función viewCatalog()
descripción: Muestra en consola el catálogo de libros 
             disponibles en la base de datos.
input: vacío
flujo:
1. Obtiene la lista de libros mediante getBooks().
2. Filtra únicamente aquellos con stock disponible.
3. Si no hay libros disponibles, muestra un mensaje de aviso.
4. Si hay disponibilidad, imprime una tabla con:
   - ID del libro
   - Nombre
   - Categoría
   - Modalidad (venta/arriendo)
   - Valor en usm pesos
output: impresión en consola del catálogo filtrado y formateado
**************************************************************/

func viewCatalog() {
	booksStr, err := getBooks()
	if err != nil {
		fmt.Println("getBooks error:", err)
		return
	}
	var allBooks []Book
	if err := json.Unmarshal([]byte(booksStr), &allBooks); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	available := make([]Book, 0)
	for _, b := range allBooks {
		if b.AvailableQuantity > 0 {
			available = append(available, b)
		}
	}
	if len(available) == 0 {
		fmt.Println("-----------------------------------------------------------------")
		fmt.Println("No hay libros disponibles en el catálogo actualmente.")
		fmt.Println("-----------------------------------------------------------------")
		return
	}
	fmt.Println("-----------------------------------------------------------------")
	fmt.Printf("| %-8s | %-30s | %-10s | %-8s | %-5s |\n", "ID libro", "Nombre", "Categoria", "Modalidad", "Valor")
	fmt.Println("-----------------------------------------------------------------")
	for _, b := range available {
		name := b.BookName
		if len(name) > 30 {
			name = name[:27] + "..."
		}
		fmt.Printf("| %-8d | %-30s | %-10s | %-8s | %-5d |\n", b.ID, name, b.BookCategory, b.TransactionType, b.Price)
	}
	fmt.Println("-----------------------------------------------------------------")
}