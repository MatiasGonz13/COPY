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

type Transaction struct {
	ID			uint 		`json:"id"`
	BookID      uint 		`json:"book_id"`
	UserID      uint        `json:"user_id"`
	BookName    string 		`json:"book_name"`
	Tipo        string		`json:"transaction_type"`
	Fecha       time.Time	`json:"transaction_date"`
	Valor       uint		`json:"transaction_value"`
}

/*************************************************************
función accountMenu()
descripción: Menú interactivo de cuenta personal de un usuario.
             Permite consultar saldo, abonar usm pesos y ver 
             historial de compras/arriendos.
input: user_id (int) → ID del usuario logueado
flujo:
1. Muestra el menú de opciones.
2. Opción 1: consultar saldo actual.
3. Opción 2: abonar saldo en usm pesos.
4. Opción 3: mostrar historial de compras y arriendos
             (filtrando transacciones por UserID).
5. Opción 4: salir y volver al menú principal.
output: impresión en consola con los resultados de cada acción
**************************************************************/

func accountMenu(user_id int) {

	fmt.Println("===================================")
	fmt.Println("             Mi Cuenta             ")
	fmt.Println("===================================")

	userStr, _ := getUsersById(strconv.Itoa(user_id))
	var activeUser User
	if err := json.Unmarshal([]byte(userStr), &activeUser); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	for {
		fmt.Println("1. Consultar saldo")
		fmt.Println("2. Abonar usm pesos")
		fmt.Println("3. Ver historial de compras y arriendos")
		fmt.Println("4. Salir")
		fmt.Print("Seleccione una opción: ")
		reader := bufio.NewReader(os.Stdin)

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error al leer la entrada:", err)
			continue
		}
		input = strings.TrimSpace(input)

		if input == "1" {
			fmt.Println("")
			fmt.Printf("Su saldo actual es de %d usm pesos\n", activeUser.UsmPesos)

		} else if input == "2" {
			fmt.Print("Ingrese la cantidad de usm pesos a abonar: ")
			str, _ := reader.ReadString('\n')
			str = strings.TrimSpace(str)

			amount, err := strconv.Atoi(str)
			if err != nil || amount <= 0 {
				fmt.Println("Monto inválido, intente nuevamente.")
				continue
			}

			newBalance := activeUser.UsmPesos + amount
			_, err = updateUser(fmt.Sprint(strconv.Itoa(user_id)), map[string]interface{}{"usm_pesos": newBalance})
			if err != nil {
				fmt.Println("Error actualizando saldo:", err)
				continue
			}

			activeUser.UsmPesos = newBalance
			fmt.Println("Nuevo saldo:", newBalance)
		} else if input == "3" {
			data, err := getTransactions()


    		if err != nil {
        		fmt.Println("Error obteniendo transacciones:", err)
        		continue
    		}

    		var transactions []Transaction
    		if err := json.Unmarshal([]byte(data), &transactions); err != nil {
        		fmt.Println("Error parseando transacciones:", err)
        		continue
    		}

    		userTransactions := []Transaction{}
    		for _, t := range transactions {
        		if t.UserID == uint(user_id) {
            		userTransactions = append(userTransactions, t)
				}
    		}

    		if len(userTransactions) == 0 {
        		fmt.Println("\nNo tiene compras ni arriendos registrados.")
    		} else {

				fmt.Println("------------------------------------------------------------------------------------------------------------------------")
				fmt.Printf("| %-14s | %-8s | %-15s | %-8s | %-40s | %-5s |\n", "ID transaccion", "ID libro", "Nombre", "Tipo", "Fecha transaccion", "Valor")
				fmt.Println("------------------------------------------------------------------------------------------------------------------------")
				for _, t := range userTransactions {
					fmt.Printf("| %-14d | %-8d | %-15s | %-8s | %-40s | %-5d |\n",
						t.ID, t.BookID, t.BookName,t.Tipo, t.Fecha, t.Valor)
				}
				fmt.Println("------------------------------------------------------------------------------------------------------------------------")
    		}
			
		} else if input == "4" {
			fmt.Println("Volviendo al menú principal...")
			return

		} else {
			fmt.Println("Opción inválida, intente nuevamente.")
		}

		fmt.Println()
	}
}
