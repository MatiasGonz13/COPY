package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"
)

/* User Queries */

/*************************************************************
función getUsers()
descripción: Obtiene todos los usuarios desde la API mediante una petición GET a /users.
input: vacío
output: string con la respuesta JSON de los usuarios, error si ocurre
**************************************************************/

func getUsers() (string, error) {
	resp, err := http.Get("http://10.10.30.248:8080/users")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función getUsersById()
descripción: Obtiene un usuario específico según su ID mediante una petición GET a /users/:id.
input: id (string) -> ID del usuario
output: string con la respuesta JSON del usuario, error si ocurre
**************************************************************/

func getUsersById(id string) (string, error) {
	u := "http://10.10.30.248:8080/users/" + id
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función createUser()
descripción: Crea un nuevo usuario en la API mediante POST a /users.
input: firstName, lastName, email, password (string), usm_pesos (int)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func createUser(firstName, lastName, email, password string, usm_pesos int) (string, error) {
	user := map[string]interface{}{
		"first_name": firstName,
		"last_name":  lastName,
		"email":      email,
		"password":   password,
		"usm_pesos":  usm_pesos,
	}
	jsonData, _ := json.Marshal(user)

	resp, err := http.Post("http://10.10.30.248:8080/users", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error haciendo POST /users: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*************************************************************
función updateUser()
descripción: Actualiza un usuario existente en la API mediante PATCH a /users/:id.
input: id (string), updates (map con los campos a modificar)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func updateUser(id string, updates map[string]interface{}) (string, error) {
	u := "http://10.10.30.248:8080/users/" + id

	jsonData, _ := json.Marshal(updates)

	req, err := http.NewRequest(http.MethodPatch, u, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creando request PATCH: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error haciendo PATCH /users/:id: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/* Book Queries */

/*************************************************************
función getBooks()
descripción: Obtiene todos los libros desde la API mediante GET a /books.
input: vacío
output: string con la respuesta JSON de los libros, error si ocurre
**************************************************************/

func getBooks() (string, error) {
	resp, err := http.Get("http://10.10.30.248:8080/books")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función getBookById()
descripción: Obtiene un libro específico según su ID mediante GET a /books/:id.
input: id (string) -> ID del libro
output: string con la respuesta JSON del libro, error si ocurre
**************************************************************/

func getBookById(id string) (string, error) {
	u := "http://10.10.30.248:8080/books/" + id
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función createBook()
descripción: Crea un nuevo libro en la API mediante POST a /books.
input: bookName, bookCategory, transactionType, status (string), price, popularityScore, inventory (int)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func createBook(bookName, bookCategory, transactionType string, price int, status string, popularityScore int, inventory int) (string, error) {
	book := map[string]interface{}{
		"book_name":          bookName,
		"book_category":      bookCategory,
		"transaction_type":   transactionType, //"venta" o "arriendo"
		"price":              price,
		"status":             status, //"disponible" o "agotado"
		"popularity_score":   popularityScore,
		"available_quantity": inventory,
	}
	jsonData, _ := json.Marshal(book)

	resp, err := http.Post("http://10.10.30.248:8080/books", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error haciendo POST /books: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*************************************************************
función updateBook()
descripción: Actualiza un libro existente en la API mediante PATCH a /books/:id.
input: id (string), updates (map con los campos a modificar)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func updateBook(id string, updates map[string]interface{}) (string, error) {
	u := "http://10.10.30.248:8080/books/" + id

	jsonData, _ := json.Marshal(updates)

	req, err := http.NewRequest(http.MethodPatch, u, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creando request PATCH: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error haciendo PATCH /books/:id: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/* Loan Queries */

/*************************************************************
función getLoans()
descripción: Obtiene todos los préstamos desde la API mediante GET a /loans.
input: vacío
output: string con la respuesta JSON de los préstamos, error si ocurre
**************************************************************/

func getLoans() (string, error) {
	resp, err := http.Get("http://10.10.30.248:8080/loans")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función getLoansById()
descripción: Obtiene un préstamo específico según su ID mediante GET a /loans/:id.
input: id (string) -> ID del préstamo
output: string con la respuesta JSON del préstamo, error si ocurre
**************************************************************/

func getLoansById(id string) (string, error) {
	u := "http://10.10.30.248:8080/loans/" + id
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función createLoan()
descripción: Crea un nuevo préstamo en la API mediante POST a /loans.
input: userID, bookID (uint), startDate, returnDate (time.Time)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func createLoan(userID, bookID uint, startDate, returnDate time.Time) (string, error) {
	loan := map[string]interface{}{
		"user_id":     userID,
		"book_id":     bookID,
		"start_date":  startDate,
		"return_date": returnDate,
	}
	jsonData, _ := json.Marshal(loan)

	resp, err := http.Post("http://10.10.30.248:8080/loans", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error haciendo POST /loans: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*************************************************************
función updateLoan()
descripción: Actualiza un préstamo existente en la API mediante PATCH a /loans/:id.
input: id (string), updates (map con los campos a modificar)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func updateLoan(id string, updates map[string]interface{}) (string, error) {
	u := "http://10.10.30.248:8080/loans/" + id

	jsonData, _ := json.Marshal(updates)

	req, err := http.NewRequest(http.MethodPatch, u, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creando request PATCH /loans: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error haciendo PATCH /loans/:id: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*Sales Queries*/

/*************************************************************
función getSales()
descripción: Obtiene todas las ventas desde la API mediante GET a /sales.
input: vacío
output: string con la respuesta JSON de las ventas, error si ocurre
**************************************************************/

func getSales() (string, error) {
	resp, err := http.Get("http://10.10.30.248:8080/sales")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función getSalesById()
descripción: Obtiene una venta específica según su ID mediante GET a /sales/:id.
input: id (string) -> ID de la venta
output: string con la respuesta JSON de la venta, error si ocurre
**************************************************************/

func getSalesById(id string) (string, error) {
	u := "http://10.10.30.248:8080/sales/" + id
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}

/*************************************************************
función createSale()
descripción: Crea una nueva venta en la API mediante POST a /sales.
input: userID, bookID (uint)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func createSale(userID, bookID uint) (string, error) {
	sale := map[string]interface{}{
		"user_id": userID,
		"book_id": bookID,
		// SaleDate se asigna en el servidor con time.Now()
	}
	jsonData, _ := json.Marshal(sale)

	resp, err := http.Post("http://10.10.30.248:8080/sales", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error haciendo POST /sales: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*************************************************************
función updateSale()
descripción: Actualiza una venta existente en la API mediante PATCH a /sales/:id.
input: id (string), updates (map con los campos a modificar)
output: string con la respuesta JSON del servidor, error si ocurre
**************************************************************/

func updateSale(id string, updates map[string]interface{}) (string, error) {
	url := "http://10.10.30.248:8080/sales/" + id

	jsonData, _ := json.Marshal(updates)

	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creando request PATCH /sales: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error haciendo PATCH /sales/:id: %v", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), err
}

/*Transactions Queries*/

/*************************************************************
función getTransactions()
descripción: Obtiene todas las transacciones desde la API mediante GET a /transactions.
input: vacío
output: string con la respuesta JSON de las transacciones, error si ocurre
**************************************************************/

func getTransactions() (string, error) {
	resp, err := http.Get("http://10.10.30.248:8080/transactions")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return string(body), err
}
