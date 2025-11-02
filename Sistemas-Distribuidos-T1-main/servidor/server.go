package main

import (
	"net/http"
	"sort"
	"strings"
	"time"
	"github.com/gin-gonic/gin"
)

// DB is the global gorm DB instance (initialized in InitDB).

// =============================
// Handlers Users
// =============================

/*************************************************************
función createUser()
descripción: Crea un nuevo usuario en la base de datos.
input: JSON con campos -> first_name, last_name, email, password, usm_pesos
output: JSON con mensaje de éxito y datos del usuario creado o error si falla
**************************************************************/

func createUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if user.FirstName == "" || user.LastName == "" || user.Email == "" || user.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos los campos son requeridos"})
		return
	}

	if err := DB.Create(&user).Error; err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está registrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear el usuario"})
		return
	}

	responseUser := map[string]interface{}{
		"id":         user.ID,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"email":      user.Email,
		"usm_pesos":  user.UsmPesos,
	}

	c.JSON(http.StatusOK, gin.H{"message": "Usuario creado con éxito", "user": responseUser})
}

/*************************************************************
función updateUser()
descripción: Actualiza los datos de un usuario existente identificado por su ID.
input: id (URL param), JSON con los campos a modificar
output: JSON con datos actualizados del usuario o error si falla
**************************************************************/

func updateUser(c *gin.Context) {
	id := c.Param("id")
	var user User
	if err := DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	var updateData User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updateData.FirstName != "" {
		user.FirstName = updateData.FirstName
	}
	if updateData.LastName != "" {
		user.LastName = updateData.LastName
	}
	if updateData.Email != "" {
		user.Email = updateData.Email
	}
	if updateData.Password != "" {
		user.Password = updateData.Password
	}
	if updateData.UsmPesos != 0 {
		user.UsmPesos = updateData.UsmPesos
	}
	if err := DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar usuario"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

/*************************************************************
función getUsers()
descripción: Lista todos los usuarios registrados en la base de datos.
input: vacío
output: JSON con array de usuarios o error si falla
**************************************************************/

func getUsers(c *gin.Context) {
	var users []User
	if err := DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener usuarios"})
		return
	}
	c.JSON(http.StatusOK, users)
}

/*************************************************************
función getUserByID()
descripción: Obtiene los datos de un usuario específico a partir de su ID.
input: id (URL param)
output: JSON con información del usuario o error si no existe
**************************************************************/

func getUserByID(c *gin.Context) {
	id := c.Param("id")
	var user User
	if err := DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// =============================
// Handlers Books
// =============================

/*************************************************************
función getBooks()
descripción: Lista todos los libros registrados en la base de datos.
input: vacío
output: JSON con array de libros
**************************************************************/

func getBooks(c *gin.Context) {
	var books []Book
	if err := DB.Find(&books).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener libros"})
		return
	}
	c.JSON(http.StatusOK, books)
}

/*************************************************************
función getBookByID()
descripción: Obtiene los datos de un libro específico a partir de su ID.
input: id (URL param)
output: JSON con información del libro o error si no existe
**************************************************************/

func getBookByID(c *gin.Context) {
	id := c.Param("id")
	var book Book
	if err := DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Libro no encontrado"})
		return
	}
	c.JSON(http.StatusOK, book)
}

/*************************************************************
función updateBook()
descripción: Actualiza los datos de un libro identificado por su ID.
input: id (URL param), JSON con los campos a modificar
output: JSON con mensaje de éxito y libro actualizado o error si falla
**************************************************************/

func updateBook(c *gin.Context) {
	id := c.Param("id")
	var book Book
	if err := DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Libro no encontrado"})
		return
	}

	var updateData Book
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updateData.BookName != "" {
		book.BookName = updateData.BookName
	}
	if updateData.BookCategory != "" {
		book.BookCategory = updateData.BookCategory
	}
	if updateData.TransactionType != "" {
		book.TransactionType = updateData.TransactionType
	}
	if updateData.Price != 0 {
		book.Price = updateData.Price
	}
	if updateData.Status != "" {
		book.Status = updateData.Status
	}
	if updateData.PopularityScore != 0 {
		book.PopularityScore = updateData.PopularityScore
	}
	book.AvailableQuantity = updateData.AvailableQuantity

	if err := DB.Save(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar libro"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Libro actualizado", "book": book})
}

/*************************************************************
función createBook()
descripción: Crea un nuevo libro en la base de datos.
input: JSON con book_name, book_category, transaction_type, price, status, popularity_score, available_quantity
output: JSON con mensaje de éxito y datos del libro creado o error si falla
**************************************************************/

func createBook(c *gin.Context) {
	var book Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se pudo crear libro"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Libro creado con éxito", "book": book})
}

// =============================
// Handlers Loans
// =============================

/*************************************************************
función getLoans()
descripción: Lista todos los préstamos registrados en la base de datos.
input: vacío
output: JSON con array de préstamos o error en otro caso
**************************************************************/

func getLoans(c *gin.Context) {
	var loans []Loan
	if err := DB.Find(&loans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los préstamos"})
		return
	}
	c.JSON(http.StatusOK, loans)
}

/*************************************************************
función getLoanByID()
descripción: Obtiene la información de un préstamo a partir de su ID.
input: id (URL param)
output: JSON con datos del préstamo o error si no existe
**************************************************************/

func getLoanByID(c *gin.Context) {
	id := c.Param("id")
	var loan Loan
	if err := DB.First(&loan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Préstamo no encontrado"})
		return
	}
	c.JSON(http.StatusOK, loan)
}

/*************************************************************
función createLoan()
descripción: Crea un nuevo préstamo en la base de datos.
input: JSON con user_id, book_id, start_date, return_date
output: JSON con mensaje de éxito y préstamo creado o error si falla
**************************************************************/

func createLoan(c *gin.Context) {
	var loan Loan

	if err := c.ShouldBindJSON(&loan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if loan.UserID == 0 || loan.BookID == 0 || loan.StartDate.IsZero() || loan.ReturnDate.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Todos los campos son requeridos"})
		return
	}

	loan.Status = "Pendiente"

	if err := DB.Create(&loan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear el préstamo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Préstamo creado con éxito", "loan": loan})
}

/*************************************************************
función updateLoan()
descripción: Actualiza los datos de un préstamo existente identificado por su ID.
input: id (URL param), JSON con los campos a modificar
output: JSON con mensaje de éxito y préstamo actualizado o error si falla
**************************************************************/

func updateLoan(c *gin.Context) {
	id := c.Param("id")
	var loan Loan
	if err := DB.First(&loan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Préstamo no encontrado"})
		return
	}

	var updateData Loan
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updateData.UserID != 0 {
		loan.UserID = updateData.UserID
	}
	if updateData.BookID != 0 {
		loan.BookID = updateData.BookID
	}
	if !updateData.StartDate.IsZero() {
		loan.StartDate = updateData.StartDate
	}
	if !updateData.ReturnDate.IsZero() {
		loan.ReturnDate = updateData.ReturnDate
	}
	if updateData.Status != "" {
		loan.Status = updateData.Status
	}

	if err := DB.Save(&loan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el préstamo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Préstamo actualizado", "loan": loan})
}

// =============================
// Handlers Sales
// =============================

/*************************************************************
función getSales()
descripción: Lista todas las ventas registradas en la base de datos.
input: vacío
output: JSON con array de ventas o error si falla
**************************************************************/

func getSales(c *gin.Context) {
	var sales []Sale
	if err := DB.Find(&sales).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las ventas"})
		return
	}
	c.JSON(http.StatusOK, sales)
}

/*************************************************************
función getSaleByID()
descripción: Obtiene los datos de una venta específica según su ID.
input: id (URL param)
output: JSON con datos de la venta o error si no existe
**************************************************************/

func getSaleByID(c *gin.Context) {
	id := c.Param("id")
	var sale Sale
	if err := DB.First(&sale, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Venta no encontrada"})
		return
	}
	c.JSON(http.StatusOK, sale)
}

/*************************************************************
función createSales()
descripción: Crea una nueva venta en la base de datos.
input: JSON con user_id, book_id
output: JSON con mensaje de éxito y datos de la venta creada o error si falla
**************************************************************/

func createSales(c *gin.Context) {
	var sale Sale
	if err := c.ShouldBindJSON(&sale); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if sale.UserID == 0 || sale.BookID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UserID y BookID son requeridos"})
		return
	}

	sale.SaleDate = time.Now()

	if err := DB.Create(&sale).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear la venta"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Venta creada con éxito", "sale": sale})
}

/*************************************************************
función updateSale()
descripción: Actualiza los datos de una venta existente.
input: id (URL param), JSON con los campos a modificar
output: JSON con mensaje de éxito y venta actualizada o error si falla
**************************************************************/

func updateSale(c *gin.Context) {
	id := c.Param("id")
	var sale Sale
	if err := DB.First(&sale, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Venta no encontrada"})
		return
	}

	var updateData Sale
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updateData.UserID != 0 {
		sale.UserID = updateData.UserID
	}
	if updateData.BookID != 0 {
		sale.BookID = updateData.BookID
	}
	if !updateData.SaleDate.IsZero() {
		sale.SaleDate = updateData.SaleDate
	}

	if err := DB.Save(&sale).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar la venta"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Venta actualizada", "sale": sale})
}

// =============================
// Handlers Transactions
// =============================

/*************************************************************
función getTransactions()
descripción: Obtiene todas las transacciones (préstamos y ventas), fusionadas en un solo historial para un usuario.
input: vacío
output: JSON con array de transacciones ordenadas por fecha o error si falla
**************************************************************/
func getTransactions(c *gin.Context) {
	var loans []Loan
	var sales []Sale

	if err := DB.Find(&loans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener préstamos"})
		return
	}
	if err := DB.Find(&sales).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener ventas"})
		return
	}

	bookIDs := []uint{}
	for _, l := range loans {
		bookIDs = append(bookIDs, l.BookID)
	}
	for _, s := range sales {
		bookIDs = append(bookIDs, s.BookID)
	}

	var books []Book
	bookMap := make(map[uint]Book)
	if len(bookIDs) > 0 {
		DB.Where("id IN ?", bookIDs).Find(&books)
		for _, b := range books {
			bookMap[uint(b.ID)] = b
		}
	}

	var table []Transaction
	for _, s := range sales {
		book := bookMap[s.BookID]
		table = append(table, Transaction{
			ID: 		uint(s.ID),
			BookID:     uint(s.BookID),
			UserID:     uint(s.UserID),
			BookName:   book.BookName,
			Tipo:       "compra",
			Fecha:      s.SaleDate,
			Valor:      book.Price,
		})
	}
	for _, l := range loans {
		book := bookMap[l.BookID]
		table = append(table, Transaction{
			ID: 		uint(l.ID),
			BookID:     uint(l.BookID),
			UserID:     uint(l.UserID),
			BookName:   book.BookName,
			Tipo:       "arriendo",
			Fecha:      l.StartDate,
			Valor:      book.Price,
		})
	}

	sort.Slice(table, func(i, j int) bool {
		return table[i].Fecha.Before(table[j].Fecha)
	})

	for i,_ := range table {
		table[i].ID = uint(i+1)
	}
	c.JSON(http.StatusOK, table)
}

/*************************************************************
función main()
descripción: Inicializa la base de datos, configura el servidor
             Gin y define las rutas de la API (usuarios, libros,
             préstamos, ventas y transacciones).
input: vacío
output: servidor HTTP escuchando en el puerto 8080
**************************************************************/

func main() {
	InitDB()

	server := gin.Default()
	server.Use(DBMiddleware(DB))

	// Endpoints Users
	server.POST("/users", createUser)
	server.GET("/users", getUsers)
	server.GET("/users/:id", getUserByID)
	server.PATCH("/users/:id", updateUser)

	// Endpoints Books
	server.POST("/books", createBook)
	server.GET("/books", getBooks)
	server.GET("/books/:id", getBookByID)
	server.PATCH("/books/:id", updateBook)

	// Endpoint Loans
	server.POST("/loans", createLoan)
	server.GET("/loans", getLoans)
	server.GET("/loans/:id", getLoanByID)
	server.PATCH("/loans/:id", updateLoan)

	// Endpoint Sales
	server.GET("/sales", getSales)
	server.GET("/sales/:id", getSaleByID)
	server.POST("/sales", createSales)
	server.PATCH("/sales/:id", updateSale)

	// Endpoint transactions
	server.GET("/transactions", getTransactions)

	server.Run(":8080")
}