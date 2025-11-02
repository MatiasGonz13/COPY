# Tarea 1 - Sistemas Distribuidos 2025-2

---

## Integrantes 👥

- Matías González - 202173117-2
- Mauricio Ramos - 202273041-2
- Abner Vidal - 202273032-3

---

## Requisitos previos e Instrucciones de uso ⚙️

La tarea está implementada en **Go 1.25.1** utilizando el framework **Gin** para la API y **SQLite** como base de datos.  
Se recomienda trabajar en un entorno **Linux Ubuntu 22.04 LTS** (puede ser en máquina virtual o WSL2 si tienes un sistema operativo Windows).

### 1. Instalar Go 1.25.1
La versión de Go que utilizamos es la **1.25.1** y debe instalarse manualmente.

Ejecutar los siguientes comandos en Ubuntu:

```bash
wget https://go.dev/dl/go1.25.1.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.25.1.linux-amd64.tar.gz
```

Agregar Go al **PATH** (si no está ya configurado):

```bash
echo "export PATH=\$PATH:/usr/local/go/bin" >> ~/.bashrc
source ~/.bashrc
```

Verificar la instalación:

```bash
go version
```

La salida debería ser:

```
go version go1.25.1 linux/amd64
```

---

### 2. Instalar Git
Será necesario para clonar el repositorio:

```bash
sudo apt update
sudo apt install -y git
git --version
```

---

### 3. Instalar SQLite
La base de datos será persistida en un archivo local `biblioteca.db`.

```bash
sudo apt install -y sqlite3
sqlite3 --version
```

---

### 4. Instalar dependencias de Go
El proyecto utiliza **Gin** y **GORM** con driver SQLite.  
Una vez clonado el repositorio, ejecutar:

```bash
go mod tidy
```

Esto descargará automáticamente las dependencias definidas en `go.mod`.

Dependencias principales:
- [Gin](https://github.com/gin-gonic/gin) → framework web para construir la API.
- [GORM](https://gorm.io/) → ORM para la conexión con SQLite.
- [GORM SQLite Driver](https://gorm.io/docs/connecting_to_the_database.html#SQLite) → driver para persistencia en SQLite.

---

## Ejecución ▶️

Para la correcta ejecución del proyecto se utilizan **dos máquinas virtuales (MV)**:  
- **MV10 (Servidor)** → Ejecuta la API REST con la base de datos SQLite.  
- **MV11 (Cliente)** → Ejecuta la aplicación de línea de comandos que consume la API.  

---

### 1. Conexión a las máquinas virtuales

1. Abrir una terminal en **Ubuntu/Linux**.  
2. Conectarse primero a la cuenta informática (reemplazar `<usuarioInformatica>` por su usuario):  

   ```bash
   ssh <usuarioInformatica>@ssh2.inf.utfsm.cl
   ```

   Ingresar la contraseña cuando sea solicitada.  

3. Conectarse a la máquina virtual del servidor (**MV10**):  

   ```bash
   ssh ubuntu@10.10.30.248
   ```

   Contraseña:  
   ```
   1GW01PL0pCvK0spp
   ```

4. En otra terminal, conectarse a la máquina virtual del cliente (**MV11**):  

   ```bash
   ssh ubuntu@10.10.30.249
   ```

   Contraseña:  
   ```
   n5Ha1yiitebjy6vq
   ```

---

### 2. Ejecución del Servidor (MV10)

Una vez conectado en **MV10**, ingresar al directorio del servidor y ejecutar:

```bash
cd servidor
go run .
```

La API quedará corriendo en el puerto configurado (por defecto `:8080`).  

---

### 3. Ejecución del Cliente (MV11)

En la terminal conectada a **MV11**, ingresar al directorio del cliente y ejecutar:

```bash
cd cliente
go run .
```

El cliente se conectará automáticamente al servidor en MV10 utilizando la dirección IP indicada.  

---

### 4. Flujo de ejecución esperado

1. **Iniciar servidor** en MV10.  
2. **Iniciar cliente** en MV11.  
3. Ejecutar el programa y acceder a las opciones mediante el Cliente

---

### 5. Direcciones de conexión

- **Servidor (MV10):**
  - IP: `10.10.30.248`  
  - Usuario: `ubuntu`  
  - Contraseña: `1GW01PL0pCvK0spp`  

- **Cliente (MV11):**
  - IP: `10.10.30.249`  
  - Usuario: `ubuntu`  
  - Contraseña: `n5Ha1yiitebjy6vq`  

---

⚠️ **Nota:** El servidor debe iniciarse antes que el cliente, de lo contrario el cliente no podrá conectarse correctamente.

## Consideraciones ❗

- Para la realización de esta tarea se usó Visual Studio Code y se trabajó en un mismo PC utilizando la extensión LiveShare, todos los integrantes participaron en la creación del código, así también como la instalación de los recursos necesarios para la ejecución de la tarea.
- El sistema está diseñado para correr en **dos máquinas virtuales (MV1 y MV2)**:
  - **MV1: MV10** → Servidor con la API y la base de datos SQLite.
  - **MV2: MV11** → Cliente de línea de comandos que se conecta a la API.

- Hemos eliminado la entidad "Inventario", puesto que consideramos que sería un malgasto de recursos y una mala práctica, debido a que el único atributo relevante sería "available_quantity", el cual puede ser fácilmente agregado a la entidad "Libros", ya que esto nos brinda mucha más comprensión del código, menos llamadas a la BD inecesarias y poder recolectar toda la información necesaria de cada libro con solo una query. Esto agregado a que no se nos brindó ningún tipo de ENDPOINT que interactúe con esta entidad.

---
## Documentación de la API 📝

La API RESTful desarrollada tiene los siguientes recursos principales:

- Usuarios (`/users`)
- Libros (`/books`)
- Préstamos (`/loans`)
- Ventas (`/sales`)
- Transacciones (`/transactions`)

Cada endpoint sigue el estándar HTTP y retorna datos en formato JSON.

---

### Usuarios

**Endpoint:** `/users`  
**Método HTTP:** `POST`  

**Body request:**
```json
{
    "first_name": "Pedrius",
    "last_name": "Godoyius",
    "email": "pgod.ius@usm.cl",
    "password": "ttts4hur_123",
    "usm_pesos": 100000
}
```

**Response (200 OK):**
```json
{
    "message": "Usuario creado con éxito",
    "user": {
        "id": 1,
        "first_name": "Pedrius",
        "last_name": "Godoyius",
        "email": "pgod.ius@usm.cl",
        "usm_pesos": 100000
    }
}
```

**Endpoint:** `/users`  
**Método HTTP:** `GET`  

**Body request:**
```json
[]
```

**Response (200 OK):**
```json
[
    {
        "id": 8,
        "first_name": "Abner",
        "last_name": "González",
        "email": "abner.gonzalez@usm.cl",
        "password": "L1RILi-432",
        "usm_pesos": 180
    },
    {
        "id": 1,
        "first_name": "Pedrius",
        "last_name": "Godoyius",
        "email": "pgod.ius@usm.cl",
        "password": "ttts4hur_123",
        "usm_pesos": 100000
    }
]
```

**Endpoint:** `/users/:id`  
**Método HTTP:** `GET`  

**Body request:**
```json
{}
```

**Response (200 OK):**
```json
{
    "id": 40,
    "first_name": "Álvaro",
    "last_name": "Silva",
    "email": "alvaro.silva@usm.cl",
    "password": "lv_s1lv4",
    "usm_pesos": 9000
}
```

**Endpoint:** `/users/:id`  
**Método HTTP:** `PATCH`  

**Body request:**
```json
{
    "first_name": "Juan Carlos",
    "usm_pesos": 200
}
```

**Response (200 OK):**
```json
{
    "id": 1,
    "first_name": "Juan Carlos",
    "last_name": "Godoyius",
    "email": "pgod.ius@usm.cl",
    "password": "ttts4hur_123",
    "usm_pesos": 200
}
```

---

### Libros

**Endpoint:** `/books`  
**Método HTTP:** `POST`  

**Body request:**
```json
{
    "book_name": "C++ for dummies",
    "book_category": "computación",
    "transaction_type": "venta",
    "price": 10000,
    "status": "disponible",
    "popularity_score": 200,
    "available_quantity": 5
}
```

**Response (200 OK):**
```json
{
    "message": "Libro creado con éxito",
    "book": {
        "id": 4,
        "book_name": "C++ for dummies",
        "book_category": "computación",
        "transaction_type": "venta",
        "price": 10000,
        "status": "disponible",
        "popularity_score": 200,
        "available_quantity": 5
    }
}
```

**Endpoint:** `/books`  
**Método HTTP:** `GET`  

**Body request:**
```json
[]
```

**Response (200 OK):**
```json
[
    {
        "id": 4,
        "book_name": "C++ for dummies",
        "book_category": "computación",
        "transaction_type": "venta",
        "price": 10000,
        "status": "disponible",
        "popularity_score": 200,
        "available_quantity": 5
    },
    {
        "id": 6,
        "book_name": "Cálculo I",
        "book_category": "educación",
        "transaction_type": "arriendo",
        "price": 3500,
        "status": "agotado",
        "popularity_score": 88,
        "available_quantity": 0
    }
]
```

**Endpoint:** `/books/:id`  
**Método HTTP:** `GET`  

**Body request:**
```json
{}
```

**Response (200 OK):**
```json
{
    "id": 7,
    "book_name": "Introducción a la Física",
    "book_category": "ciencias",
    "transaction_type": "venta",
    "price": 18000,
    "status": "disponible",
    "popularity_score": 77,
    "available_quantity": 9
}
```

**Endpoint:** `/books/:id`  
**Método HTTP:** `PATCH`  

**Body request:**
```json
{
    "price": 20000,
    "available_quantity": 2
}
```

**Response (200 OK):**
```json
{
    "message": "Libro actualizado",
    "book": {
        "id": 4,
        "book_name": "C++ for dummies",
        "book_category": "computación",
        "transaction_type": "venta",
        "price": 20000,
        "status": "disponible",
        "popularity_score": 200,
        "available_quantity": 2
    }
}
```
---

### Préstamos

**Endpoint:** `/loans`  
**Método HTTP:** `POST`

**Body request:**
```json
{
    "user_id": 16,
    "book_id": 3,
    "start_date": "2025-08-02T17:19:22Z",
    "return_date": "2025-09-26T14:23:38Z"
}
```

**Response (200 OK):**
```json
{
    "message": "Préstamo creado con éxito",
    "loan": {
        "id": 9,
        "user_id": 16,
        "book_id": 3,
        "start_date": "2025-08-02T17:19:22Z",
        "return_date": "2025-09-26T14:23:38Z",
        "status": "pendiente"
    }
}
```

**Endpoint:** `/loans`  
**Método HTTP:** `GET`

**Body request:**
```json
[]
```

**Response (200 OK):**
```json
[
    {
        "id": 1,
        "user_id": 1,
        "book_id": 2,
        "start_date": "2024-11-08T15:00:47Z",
        "return_date": "2025-01-15T09:29:19Z",
        "status": "finalizado"
    },
    {
        "id": 9,
        "user_id": 16,
        "book_id": 3,
        "start_date": "2025-08-02T17:19:22Z",
        "return_date": "2025-09-26T14:23:38Z",
        "status": "pendiente"
    }
]
```

**Endpoint:** `/loans/:id`  
**Método HTTP:** `GET`

**Body request:**
```json
{}
```

**Response (200 OK):**
```json
{
    "id": 1,
    "user_id": 1,
    "book_id": 2,
    "start_date": "2024-11-08T15:00:47Z",
    "return_date": "2025-01-15T09:29:19Z",
    "status": "finalizado"
}
```

**Endpoint:** `/loans/:id`  
**Método HTTP:** `PATCH`

**Body request:**
```json
{
    "status": "finalizado",
    "return_date": "2025-09-28T00:00:00Z"
}
```
**Response (200 OK):**
```json
{
    "message": "Préstamo actualizado",
    "loan": {
        "id": 9,
        "user_id": 16,
        "book_id": 3,
        "start_date": "2025-08-02T17:19:22Z",
        "return_date": "2025-09-28T00:00:00Z",
        "status": "finalizado"
    }
}
```

---

### Ventas

**Endpoint:** `/sales`  
**Método HTTP:** `POST`

**Body request:**
```json
{
    "user_id": 1,
    "book_id": 5
}
```
**Response (200 OK):**
```json
{
    "message": "Venta creada con éxito",
    "sale": {
        "id": 1,
        "user_id": 1,
        "book_id": 5,
        "sale_date": "2025-01-10T10:36:24Z"
    }
}
```

**Endpoint:** `/sales`  
**Método HTTP:** `GET`

**Body request:**
```json
[]
```
**Response (200 OK):**
```json
[
    {
        "id": 1,
        "user_id": 1,
        "book_id": 5,
        "sale_date": "2025-01-10T10:36:24Z"
    },
    {
        "id": 2,
        "user_id": 3,
        "book_id": 4,
        "sale_date": "2025-02-27T12:44:12Z"
    }
]
```

**Endpoint:** `/sales/:id`  
**Método HTTP:** `GET`

**Body request:**
```json
{}
```
**Response (200 OK):**
```json
{
    "id": 1,
    "user_id": 1,
    "book_id": 5,
    "sale_date": "2025-01-10T10:36:24Z"
}
```

**Endpoint:** `/sales/:id`  
**Método HTTP:** `PATCH`

**Body request:**
```json
{
    "sale_date": "2025-09-26T10:00:00Z"
}
```
**Response (200 OK):**
```json
{
    "message": "Venta actualizada",
    "sale": {
        "id": 1,
        "user_id": 1,
        "book_id": 5,
        "sale_date": "2025-09-26T10:00:00Z"
    }
}
```

---

### Transacciones

**Endpoint:** `/transactions`  
**Método HTTP:** `GET`

**Body request:**
```json
[]
```
**Response (200 OK):**
```json
[
    {
        "id": 1,
        "book_id": 2,
        "user_id": 1,
        "book_name": "Convergente",
        "transaction_type": "arriendo",
        "transaction_date": "2024-11-08 15:00:47",
        "transaction_value": 16500
    },
    {
        "id": 17,
        "book_id": 5,
        "user_id": 1,
        "book_name": "El Quijote",
        "transaction_type": "compra",
        "transaction_date": "2025-09-25 16:30:41",
        "transaction_value": 12000
    }
]
```


