package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"bufio"
	"os"
	"strconv"
	"math"
)

type Loan struct {
	ID         uint      `json:"id"`
	UserID     uint      `json:"user_id"`
	BookID     uint      `json:"book_id"`
	StartDate  time.Time `json:"start_date"`
	ReturnDate time.Time `json:"return_date"`
	Status     string    `json:"status"`
}

/*************************************************************
func daysRemaining()
descripción: Calcula la cantidad de días restantes hasta la
             fecha de devolución de un préstamo.
input:
- endDate: fecha de finalización del préstamo
output: número de días restantes (int). Si ya pasó la fecha, puede ser negativo.
**************************************************************/

func daysRemaining(endDate time.Time) int {
	today := time.Now()
	diff := endDate.Sub(today)
	return int(diff.Hours() / 24)
}

/*************************************************************
func viewLoans()
descripción: Muestra al usuario sus préstamos actuales en
             una tabla y permite devolver libros.
input:
- userID: ID del usuario que solicita ver sus préstamos
output: interacción con el usuario, actualización de préstamos y libros según devoluciones.
**************************************************************/

func viewLoans(userID int) {
	reader := bufio.NewReader(os.Stdin)
	for{
		jsonStr, err := getLoans()
		if err != nil {
			fmt.Println("Error al obtener préstamos:", err)
			return
		}
		var loans []Loan
		if err := json.Unmarshal([]byte(jsonStr), &loans); err != nil {
			fmt.Println("Error al parsear préstamos:", err)
			return
		}
		userLoans := []Loan{}
		for _, l := range loans {
			if int(l.UserID) == userID {
				userLoans = append(userLoans, l)
			}
		}
		if len(userLoans) == 0 {
			fmt.Println("No tienes préstamos registrados.")
			return
		}

		booksJson, _ := getBooks()
		var books []Book
		_ = json.Unmarshal([]byte(booksJson), &books)

		fmt.Println("---------------------------------------------------------------------------------------------------")
		fmt.Printf("| %-10s | %-20s | %-12s | %-12s | %-14s | %-12s |\n",
			"ID préstamo", "Nombre libro", "Fecha inicio", "Fecha fin", "Días restantes", "Estado")
		fmt.Println("---------------------------------------------------------------------------------------------------")

		for _, l := range userLoans {
			bookName := "Desconocido"
			for _, b := range books {
				if b.ID == int(l.BookID) {
					bookName = b.BookName
					break
				}
			}

			days := daysRemaining(l.ReturnDate)
			if days < 0 {
				days = 0
			}

			fmt.Printf("| %-10d | %-20s | %-12s | %-12s | %-14d | %-12s |\n",
				l.ID,
				bookName,
				l.StartDate.Format("02/01/2006"),
				l.ReturnDate.Format("02/01/2006"),
				days,
				strings.Title(strings.ToLower(l.Status)),
			)
		}

		fmt.Println("---------------------------------------------------------------------------------------------------")

		fmt.Println("1. Devolver libro")
		fmt.Println("2. Salir al menu principal")

		fmt.Print("Seleccione una opcion: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "1"{

			fmt.Print("Ingrese el ID del prestamo a devolver: ")
			loanId, _ := reader.ReadString('\n')
			loanId = strings.TrimSpace(loanId)

			for _,l := range userLoans {
				if loanId == strconv.Itoa(int(l.ID)) {
					if l.Status == "finalizado" {
						fmt.Println("Este préstamo ya fué devuelto.")
						break
					}
					fmt.Print("Ingrese fecha en la que devuelves el libro (AAAA-MM-DD): ")
					date, _ := reader.ReadString('\n')
					date = strings.TrimSpace(date)
					ReturnDate, _ := time.Parse("2006-01-02", date)

					if ReturnDate.Year()<=l.ReturnDate.Year() && ReturnDate.Month()<=l.ReturnDate.Month() && ReturnDate.Day()<=l.ReturnDate.Day(){
						fmt.Println("Libro devuelto exitosamente.")
					} else {
						userStr,_ := getUsersById(strconv.Itoa(userID))
						var userInfo User
						_ = json.Unmarshal([]byte(userStr), &userInfo)
						/*
						today := time.Now()
						diff := endDate.Sub(today)
						return int(diff.Hours() / 24)*/
						
						diferencia := ReturnDate.Sub(l.ReturnDate)
						fmt.Println(int(diferencia.Hours()))
						dias := int(math.Ceil(diferencia.Hours() / 24.0))
						if userInfo.UsmPesos < dias * 2 {
							fmt.Println("No tienes el saldo suficiente para pagar la multa, abona saldo para poder pagra la multa y devolver el libro.")
							continue
						}
						updateUser(strconv.Itoa(userID), map[string]interface{}{"usm_pesos": userInfo.UsmPesos - (dias * 2)})
						fmt.Printf("El libro fue devuelto con %d días de atraso, lo cual equivale a 2*%d usm pesos de multa que son descontados de su cuenta.\n", dias, dias)

					}
					
					updateLoan(strconv.Itoa(int(l.ID)), map[string]interface{}{"status": "finalizado"})
						
					bookStr,_ := getBookById(strconv.Itoa(int(l.BookID)))
					var bookInfo Book
					_ = json.Unmarshal([]byte(bookStr), &bookInfo)
					if bookInfo.AvailableQuantity == 0 {
						updateBook(strconv.Itoa(int(l.BookID)),map[string]interface{}{"available_quantity": bookInfo.AvailableQuantity+1, "status":"disponible"})
					} else {
						updateBook(strconv.Itoa(int(l.BookID)),map[string]interface{}{"available_quantity": bookInfo.AvailableQuantity+1})
					}

				}
				
			}

		} else if input == "2" {
			fmt.Println("Volviendo al menú principal...")
			return

		} else {
			fmt.Println("Opción inválida, intente nuevamente.")
		}
	}
}