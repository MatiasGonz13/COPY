package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"errors"
	"encoding/json"
	"strconv"
)

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	UsmPesos  int    `json:"usm_pesos"`
}

/*************************************************************
func menu()
descripción: Muestra el menú principal de la aplicación
             y permite al usuario navegar entre las opciones
             disponibles de la biblioteca.
input: 
- user_id: ID del usuario logueado.
flujo:
1. Muestra opciones en consola:
   - Ver catálogo
   - Carro de compras
   - Mis préstamos
   - Mi cuenta
   - Populares
   - Salir
2. Lee la opción ingresada por el usuario.
3. Dependiendo de la opción seleccionada, llama a la función correspondiente:
   - viewCatalog()
   - cartUI(user_id)
   - viewLoans(user_id)
   - accountMenu(user_id)
   - viewPopulars()
4. Maneja errores de entrada y opciones inválidas.
5. Permite repetir el menú hasta que el usuario seleccione "Salir".
output: ejecución de la opción seleccionada e interacción continua hasta salir.
**************************************************************/

func menu(user_id int) {
	for {
		fmt.Println("===================================")
		fmt.Println("          Biblioteca UZM           ")
		fmt.Println("===================================")
		fmt.Println("1. Ver catálogo")
		fmt.Println("2. Carro de compras")
		fmt.Println("3. Mis préstamos")
		fmt.Println("4. Mi cuenta")
		fmt.Println("5. Populares")
		fmt.Println("6. Salir")
		fmt.Print("Seleccione una opción: ")

		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Error al leer la entrada:", err)
			continue
		}

		input = strings.TrimSpace(input)

		if input == "1" {
			fmt.Println("Opción seleccionada: Ver catálogo")
			viewCatalog()
		} else if input == "2" {
			fmt.Println("Opción seleccionada: Carro de compras")
			cartUI(user_id)
		} else if input == "3" {
			fmt.Println("Opción seleccionada: Mis préstamos")
			viewLoans(user_id)
		} else if input == "4" {
			fmt.Println("Opción seleccionada: Mi Cuenta")
			accountMenu(user_id)
		} else if input == "5" {
			fmt.Println("Opción seleccionada: Populares")
			viewPopulars()
		} else if input == "6" {
			fmt.Println("Opción seleccionada: Salir")
			return
		} else {
			fmt.Println("Opción inválida, intente nuevamente")
		}
	}
}

/*************************************************************
func emailExists()
descripción: Verifica si un correo electrónico ya existe
             dentro de un arreglo JSON de usuarios.
input: 
- jsonArr: cadena JSON con la lista de usuarios.
- email: correo electrónico a verificar.
output:
- bool: true si el email existe, false si no.
- error: error si ocurre algún problema durante la operación.
**************************************************************/

func emailExists(jsonArr string, email string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false, errors.New("empty email")
	}
	var users []User
	if err := json.Unmarshal([]byte(jsonArr), &users); err != nil {
		return false, err
	}
	for _, u := range users {
		if strings.ToLower(strings.TrimSpace(u.Email)) == email {
			return true, nil
		}
	}
	return false, nil
}

/*************************************************************
func getUserIDByEmail()
descripción: Obtiene el ID de un usuario a partir de su email.
input: 
- jsonArr: cadena JSON con la lista de usuarios.
- email: correo electrónico del usuario.
output: ID del usuario encontrado o -1 si no existe.
**************************************************************/

func getUserIDByEmail(jsonArr, email string) int {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return -1
	}
	var users []User
	if err := json.Unmarshal([]byte(jsonArr), &users); err != nil {
		return -1
	}
	for _, u := range users {
		if strings.ToLower(strings.TrimSpace(u.Email)) == email {
			return u.ID
		}
	}
	return -1
}

/*************************************************************
func PasswordFromJSON()
descripción: Extrae la contraseña de un usuario desde un
             JSON simplificado que contiene solo la contraseña.
input: 
- js: cadena JSON con la contraseña del usuario.
output: contraseña del usuario o cadena vacía en caso de error.
**************************************************************/

func PasswordFromJSON(js string) string {
	var s struct{ Password string `json:"password"` }
	if json.Unmarshal([]byte(js), &s) != nil {
		return ""
	}
	return s.Password
}

/*************************************************************
func main()
descripción: Punto de entrada de la aplicación. Permite al
             usuario registrarse, iniciar sesión o terminar la
             ejecución del programa.
input: vacío
flujo:
1. Muestra un menú inicial:
   - Registrarse
   - Iniciar sesión
   - Terminar ejecución
2. Lee la opción ingresada por el usuario.
3. Si elige "Registrarse":
   - Solicita nombre, apellido, email y contraseña.
   - Verifica que el email no exista usando emailExists().
   - Crea el usuario mediante createUser().
4. Si elige "Iniciar sesión":
   - Solicita email y verifica existencia usando getUserIDByEmail().
   - Solicita contraseña y verifica coincidencia con PasswordFromJSON().
   - Si es correcto, llama a menu(user_id).
5. Si elige "Terminar ejecución":
   - Muestra mensaje de despedida y finaliza el programa.
6. Maneja entradas inválidas y errores de lectura.
output: interacción con el usuario y ejecución de las funciones correspondientes según opción.
**************************************************************/

func main() {
	for {
		fmt.Println("===================================")
		fmt.Println("          Biblioteca UZM           ")
		fmt.Println("===================================")
		fmt.Println("1. Registrarse")
		fmt.Println("2. Iniciar Sesión")
		fmt.Println("3. Terminar Ejecución")
		fmt.Print("Seleccione una opción: ")

		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Error al leer la entrada:", err)
			continue
		}

		input = strings.TrimSpace(input)

		if input == "1" {
			fmt.Println("Opción seleccionada: Registrarse")

			fmt.Print("Ingrese su nombre: ")
			firstName, _ := reader.ReadString('\n')
			firstName = strings.TrimSpace(firstName)

			fmt.Print("Ingrese su apellido: ")
			lastName, _ := reader.ReadString('\n')
			lastName = strings.TrimSpace(lastName)
			email := ""
			for {
				fmt.Print("Ingrese su email: ")
				email_input, _ := reader.ReadString('\n')
				email_input = strings.TrimSpace(email_input)

				userList, _ := getUsers()
				res,_ := emailExists(userList,email_input)
				if !res{
					email = email_input
					break
				}
				fmt.Println("Ya existe un usuario con este correo, por favor elija otro.")
			}
			
			fmt.Print("Ingrese su contrasena: ")
			password, _ := reader.ReadString('\n')
			password = strings.TrimSpace(password)

			msg,_ := createUser(firstName, lastName, email, password,0)
			fmt.Println(msg)
			fmt.Println("Usuario creado con éxito")

		} else if input == "2" {
			fmt.Println("Opción seleccionada: Iniciar Sesión")
			user_id := -1
			for {
				fmt.Println("Ingrese correo: ")
				email_input, _ := reader.ReadString('\n')
				email_input = strings.TrimSpace(email_input)
				userList,_ := getUsers()
				user_input := getUserIDByEmail(userList,email_input)

				if user_input == -1{
					fmt.Println("No existe usuario con este correo")
					continue
				}
				
				user_id = user_input
				break
			}
			for {
				fmt.Println("Ingrese su contrasena: ")
				password_input, _ := reader.ReadString('\n')
				password_input = strings.TrimSpace(password_input)

				userInfo,_ := getUsersById(strconv.Itoa(user_id))
				userPassword := PasswordFromJSON(userInfo)

				if userPassword != password_input {
					fmt.Println("Contraseña incorrecta, intente de nuevo.")
					continue
				}
				break
			}
			fmt.Println("Sesion iniciada correctamente")
			menu(user_id)
		} else if input == "3" {
			fmt.Println("Opción seleccionada: Terminar Ejecución")
			fmt.Println("Muchas gracias por visitarnos")
			os.Exit(0)

		} else {
			fmt.Println("Opción inválida, intente nuevamente")
		}
	}
}