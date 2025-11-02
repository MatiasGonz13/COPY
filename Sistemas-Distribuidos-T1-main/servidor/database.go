package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// --- MODELOS ---

type User struct {
	ID        uint    `json:"id" gorm:"primaryKey"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email" gorm:"unique"`
	Password  string `json:"password"`
	UsmPesos  int    `json:"usm_pesos"`
}

type Book struct {
	ID                uint   `json:"id" gorm:"primaryKey"`
	BookName          string `json:"book_name"`
	BookCategory      string `json:"book_category"`
	TransactionType   string `json:"transaction_type"` //Valores posibles: 'venta' o 'arriendo'
	Price             uint   `json:"price"`
	Status            string `json:"status"` //Valores posibles: 'disponible' o 'agotado'
	PopularityScore   int    `json:"popularity_score"`
	AvailableQuantity int    `json:"available_quantity"`
}

type Loan struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id"`
	BookID     uint      `json:"book_id"`
	StartDate  time.Time `json:"start_date"`
	ReturnDate time.Time `json:"return_date"`
	Status     string    `json:"status"` //Valores posibles: 'pendiente' o 'finalizado'
}

type Sale struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	UserID   uint      `json:"user_id"`
	BookID   uint      `json:"book_id"`
	SaleDate time.Time `json:"sale_date"`
}

type Transaction struct {
	ID			uint 		`json:"id"`
	BookID      uint 		`json:"book_id"`
	UserID      uint        `json:"user_id"`
	BookName    string 		`json:"book_name"`
	Tipo        string		`json:"transaction_type"`
	Fecha       time.Time	`json:"transaction_date"`
	Valor       uint		`json:"transaction_value"`
}

var DB *gorm.DB

/*************************************************************
func InitDB()
descripción: Inicializa la base de datos SQLite y realiza
             la migración automática de los modelos definidos.
input: vacío
output: establece la variable global DB para ser utilizada en toda la aplicación.
**************************************************************/

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("DATABASE.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := DB.AutoMigrate(&User{}, &Book{}, &Loan{}, &Sale{}); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}
}

/*************************************************************
func DBMiddleware()
descripción: Crea un middleware para Gin que inyecta la
             instancia de la base de datos en el contexto de
             cada request HTTP.
input: 
- db: puntero a la base de datos GORM.
output: función middleware que permite acceder a DB desde los handlers Gin.
**************************************************************/

func DBMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}