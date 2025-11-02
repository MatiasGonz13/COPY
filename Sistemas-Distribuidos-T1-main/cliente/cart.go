package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

/*************************************************************
función cartUI()
descripción: Interfaz de carrito de compras para el usuario.
             Permite seleccionar libros por ID, validar stock,
             calcular el costo total y confirmar la compra o 
             arriendo. Si el usuario no tiene saldo suficiente,
             ofrece optimización del carrito.
input: userID (int) → ID del usuario activo
flujo:
1. Cargar lista de libros disponibles y su stock.
2. Permitir al usuario ingresar IDs de libros a agregar al carrito.
3. Verificar stock y disponibilidad de cada libro.
4. Calcular total y mostrar resumen del carrito en formato tabla.
5. Confirmar compra/arriendo:
   - Caso 1: éxito → registrar venta/arriendo, actualizar stock y saldo.
   - Caso 2: fallo por saldo insuficiente → rechazar pedido.
   - Caso 3: optimización → generar carrito reducido que el usuario sí pueda pagar.
output: impresión en consola con el estado del carrito, 
        confirmación de compra/arriendo o mensaje de error.
**************************************************************/

func cartUI(userID int) {
	reader := bufio.NewReader(os.Stdin)
	var cart []int

	bookStr,_ := getBooks()

	var books []Book
	if err := json.Unmarshal([]byte(bookStr), &books); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}

	counts := make(map[string]int)
	for _, b := range books {
		q := b.AvailableQuantity
		key := strconv.Itoa(b.ID)
		counts[key] += q
	}
	selected := make(map[string]int)
	for {
		fmt.Println("")
		fmt.Print("Ingrese el ID del libro a agregar al carro (Enter para finalizar): ")
		input, _ := reader.ReadString('\n')
		fmt.Println("")
		if input == "\n" {
			break
		}
		input = strings.TrimSpace(input)
		id, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("ID inválido, intente nuevamente.")
			continue
		}
		_, exists := counts[input]
		if !exists{
			fmt.Println("El ID no existe.")
			continue
		}
		if selected[input] >= counts[input]{
			fmt.Println("No hay suficiente stock del libro.")
			continue
		}
		selected[input] += 1
		cart = append(cart, id)
	}

	if len(cart) == 0 {
		fmt.Println("Carrito vacío, regresando al menú principal.")
		return
	}

	userJson, _ := getUsersById(strconv.Itoa(userID))
	var user User
	_ = json.Unmarshal([]byte(userJson), &user)

	selectedBooks := []Book{}
	total := 0
	countBooks := 0
	for _, id := range cart {
		for _, b := range books {
			if b.ID == id {
				selectedBooks = append(selectedBooks, b)
				total += b.Price
				countBooks++
			}
		}
	}

	if len(selectedBooks) == 0 {
		fmt.Println("No se encontraron libros válidos en el carrito.")
		return
	}

	fmt.Printf("Su carro es de %d libro(s) para un total de %d usm pesos\n", countBooks, total)

	fmt.Println("-----------------------------------------------------------------------------------")
	fmt.Printf("| %-30s | %-10s | %-8s | %-15s |\n", "Nombre", "Modalidad", "Valor", "Fecha devolución")
	fmt.Println("-----------------------------------------------------------------------------------")
	estStart := time.Now()
	estReturn := estStart.AddDate(0, 1, 0)
	for _, b := range selectedBooks {
		returnDate := "-"
		if strings.ToLower(b.TransactionType) == "arriendo" {
			returnDate = estReturn.Format("02/01/2006")
		}
		fmt.Printf("| %-30s | %-10s | %-8d | %-15s |\n",
			b.BookName, b.TransactionType, b.Price, returnDate)
	}
	fmt.Println("-----------------------------------------------------------------------------------")

	fmt.Println("\nConfirmar pedido : ** Enter **")
	_, _ = reader.ReadString('\n')

	// Caso 1: éxito
	if total <= user.UsmPesos {
		for _, b := range selectedBooks {
			if strings.ToLower(b.TransactionType) == "venta" {
				_, err := createSale(uint(user.ID), uint(b.ID))
				if err != nil {
					fmt.Println("Ha ocurrido un error en el servidor.")
					continue
				}
			} else {
				start := time.Now()
				end := start.AddDate(0, 1, 0)
				_, err := createLoan(uint(user.ID), uint(b.ID), start, end)
				if err != nil {
					fmt.Println("Ha ocurrido un error en el servidor.")
					continue
				}
			}
			bookStr,_ := getBookById(strconv.Itoa(b.ID))
			var bookInfo Book
			_ = json.Unmarshal([]byte(bookStr), &bookInfo)
			cnt_book := bookInfo.AvailableQuantity-1
			if cnt_book == 0{
				updateBook(strconv.Itoa(b.ID),map[string]interface{}{"available_quantity": cnt_book, "status":"agotado"})
			} else {
				updateBook(strconv.Itoa(b.ID),map[string]interface{}{"available_quantity": cnt_book})
			}
		}
		newBalance := user.UsmPesos - total
		updateUser(strconv.Itoa(user.ID), map[string]interface{}{"usm_pesos": newBalance})

		fmt.Println("Pedido realizado con éxito")
		return
	} else {
		// Caso 2: Fallido
		for _, b := range selectedBooks {
			if user.UsmPesos <= b.Price {
				fmt.Printf("No tienes los fondos suficientes para realizar el pedido completo, tienes %d usm pesos solamente.\n", user.UsmPesos)
				fmt.Println("")
				return
			}
		}

		// Caso 3: Optimización
		fmt.Printf("No tienes los fondos suficientes para realizar el pedido completo, tienes %d usm pesos solamente.\n", user.UsmPesos)
		fmt.Println("Pero podemos optimizar tu carrito para que no te vayas con las manos vacías.")
		fmt.Println("1. Optimizar carrito")
		fmt.Println("2. Salir al menú principal")
		fmt.Print("Seleccione una opción: ")

		optInput, _ := reader.ReadString('\n')
		optInput = strings.TrimSpace(optInput)

		if optInput != "1" {
			fmt.Println("Volviendo al menú principal...")
			return
		}

		optimized := []Book{}
		cost := 0
		for _, b := range selectedBooks {
			if cost+b.Price <= user.UsmPesos {
				optimized = append(optimized, b)
				cost += b.Price
			}
		}

		fmt.Println("\n---- Carrito optimizado ----")
		fmt.Println("-----------------------------------------------------------------------------------")
		fmt.Printf("| %-30s | %-10s | %-8s | %-15s |\n", "Nombre", "Modalidad", "Valor", "Fecha devolución")
		fmt.Println("-----------------------------------------------------------------------------------")
		estReturnOpt := time.Now().AddDate(0, 1, 0)
		for _, b := range optimized {
			returnDate := "-"
			if strings.ToLower(b.TransactionType) == "arriendo" {
				returnDate = estReturnOpt.Format("02/01/2006")
			}
			fmt.Printf("| %-30s | %-10s | %-8d | %-15s |\n",
				b.BookName, b.TransactionType, b.Price, returnDate)
		}
		fmt.Println("-----------------------------------------------------------------------------------")

		fmt.Println("\nConfirmar pedido : ** Enter **")
		_, _ = reader.ReadString('\n')

		for _, b := range optimized {
			if strings.ToLower(b.TransactionType) == "venta" {
				_, err := createSale(uint(user.ID), uint(b.ID))
				if err != nil {
					fmt.Println("Ha ocurrido un error en el servidor.")
					continue
				}
				fmt.Println("Venta hecha correctamente.")
			} else {
				start := time.Now()
				end := start.AddDate(0, 1, 0)
				_, err := createLoan(uint(user.ID), uint(b.ID), start, end)
				if err != nil {
					fmt.Println("Ha ocurrido un error en el servidor.")
					continue
				}
				fmt.Println("Prestamo hecho correctamente.")
			}
			bookStr,_ := getBookById(strconv.Itoa(b.ID))
			var bookInfo Book
			_ = json.Unmarshal([]byte(bookStr), &bookInfo)
			cnt_book := bookInfo.AvailableQuantity-1
			if cnt_book == 0{
				updateBook(strconv.Itoa(b.ID),map[string]interface{}{"available_quantity": cnt_book, "status":"agotado"})
			} else {
				updateBook(strconv.Itoa(b.ID),map[string]interface{}{"available_quantity": cnt_book})
			}
		}
		newBalance := user.UsmPesos - cost
		if _, err := updateUser(strconv.Itoa(user.ID), map[string]interface{}{"usm_pesos": newBalance}); err != nil {
			fmt.Println("Advertencia: no se actualizó saldo en servidor:", err)
		}
		fmt.Println("Pedido realizado con éxito")
		return
	}
}