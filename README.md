# Phase 2: User Management API in Go

This is a simple thread-safe RESTful API built with Go's standard `net/http` package. It demonstrates how to create, read, and delete users while managing concurrency using `sync.RWMutex`.

## Features

- **Standard Library Only:** Uses Go's built-in `net/http` package with the new routing features (Go 1.22+).
- **In-Memory Store:** Uses a map (`map[int]User`) to cache users.
- **Concurrency Safe:** Implements `sync.RWMutex` to prevent race conditions when reading and writing data concurrently.
- **RESTful Endpoints:** Supports handling standard HTTP methods (GET, POST, DELETE).

## Endpoints

| Method   | Endpoint          | Description                                  |
| :------- | :---------------- | :------------------------------------------- |
| `GET`    | `/`               | Root endpoint. Returns a welcome message.    |
| `POST`   | `/users`          | Create a new user.                           |
| `GET`    | `/users/{id}`     | Retrieve a specific user by their numerical ID. |
| `DELETE` | `/users/{id}`     | Delete a specific user by their numerical ID.   |

## Getting Started

### Prerequisites

- Go (1.22 or higher recommended for the updated routing syntax)

### Running the Application

1. Clone the repository and navigate to the project directory:
   ```bash
   cd phase2
   ```

2. Run the application:
   ```bash
   go run main.go
   ```

The server will start running on port `8080`.

## Example Usage

You can test the endpoints using a tool like Postman or `curl`.

### 1. Create a User

```bash
curl --location "http://localhost:8080/users" \
--header "Content-Type: application/json" \
--data "{\"name\":\"John Doe\"}"
```

### 2. Get a User
Assuming the user you created has an ID of `1`:

```bash
curl --location "http://localhost:8080/users/1"
```

### 3. Delete a User
```bash
curl --location --request DELETE "http://localhost:8080/users/1"
```

## How Concurrency is Managed

To prevent race conditions, the project utilizes `sync.RWMutex`:
- **Writing (`Lock` / `Unlock`)**: Used when creating or deleting a user to ensure exclusive access. This prevents other routines from reading or writing while the map is being updated.
- **Reading (`RLock` / `RUnlock`)**: Used when fetching a user. Multiple routines can read concurrently as long as there is no ongoing write operation.
