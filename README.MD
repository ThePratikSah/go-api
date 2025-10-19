# 🧩 Go REST API — Gin + SQLite

A lightweight, modular REST API built with **Go**, **Gin**, and **SQLite**, following scalable project architecture and clean route registration patterns.

---

## 🚀 Features

- 🧱 Modular and scalable project structure  
- ⚡ Lightweight — no heavy frameworks  
- 🗄️ SQLite as embedded database  
- 🧩 Route grouping and centralized route registration  
- ✅ JSON-based APIs with structured responses  
- 🔌 Easy to extend — just add new entities  

---

### 🧠 Overview
| Folder | Description |
|---------|--------------|
| `database/` | Database connection and initialization |
| `routes/` | All API routes and central route registration |
| `handlers/` | Business logic and request handlers |
| `models/` | Data models and structs |
| `utils/` | Helper utilities (like response formatting) |

---

## ⚙️ Setup Instructions

### 1️⃣ Clone the Repository
```bash
git clone https://github.com/ThePratikSah/go-api.git
cd go-api
```

### 2️⃣ Install Dependencies

Make sure you have Go installed (≥1.24).

Then:
```bash
go mod tidy
```

### 3️⃣ Run the Server
```bash
go run .
```

Server starts on:
```bash
http://localhost:8080
```

## 🧩 API Endpoints

### 👤 User Routes

| Method | Endpoint | Description |
|--------|-----------|-------------|
| `GET` | `/api/v1/users` | Fetch all users |
| `POST` | `/api/v1/users` | Create a new user |

---

### 🔹 Example: Create a New User

**Request**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

**Response**
```bash
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com"
}
```

### 🔹 Example: Fetch All Users

**Request**
```bash
curl http://localhost:8080/api/v1/users
```

**Response**
```bash
[
  {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com"
  }
]
```
---

## 🧠 Adding a New Module (e.g. Products)
1.	Create new files:
	-	`models/product.go`
	-	`handlers/productHandler.go`
	-	`routes/product.go`
2.	Register it in `routes/routes.go`:
```bash
RegisterProductRoutes(rg, db)
```
3.	Done ✅
  - You now have /api/v1/products endpoints ready.

---

## 💡 Future Improvements
	-	Add middleware (logging, auth, rate limiting)
	-	Add .env config file for environment variables
	-	Add unit tests
	-	Switch from SQLite to Postgres/MySQL for production