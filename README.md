# 🎬 Greenlight

**Greenlight** is a lightweight JSON API for retrieving and managing information about movies.  
It’s built for speed, clarity, and maintainability — ideal as a learning or production-ready example of building modern APIs.

---

## 🚀 Features

- 🎞️ Retrieve detailed information about movies  
- 🧾 Create, update, and delete movie records  
- ⚙️ RESTful JSON-based API design  
- 🧩 Pagination, filtering, and sorting support  
- 🔒 Secure authentication and request validation  
- 🧠 Well-structured, idiomatic Go (or Zig) project layout  


## 📡 API Endpoints

| Method | Endpoint          | Description            |
| ------ | ----------------- | ---------------------- |
| GET    | `/v1/movies`      | List all movies        |
| POST   | `/v1/movies`      | Create a new movie     |
| GET    | `/v1/movies/{id}` | Retrieve a movie by ID |
| PATCH  | `/v1/movies/{id}` | Update movie details   |
| DELETE | `/v1/movies/{id}` | Delete a movie         |

All responses are JSON-encoded.

---

## 🧩 Example Response

```json
{
  "id": 1,
  "title": "Inception",
  "year": 2010,
  "runtime": "148 mins",
  "genres": ["Action", "Sci-Fi"],
  "version": 1
}
```

## 🧰 Tech Stack

* **Language:** Go 
* **Database:** PostgreSQL
* **Routing:** `httprouter`
* **Logging:** Custom structured JSON logger
* **Migrations:** `migrate` tool
