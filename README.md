# Go Todo API

A RESTful API for managing todo items built with Go, Gin framework, and MongoDB.

## 🚀 Features

- ✅ Create, Read, Update, and Delete todo items
- ✅ Mark todos as complete
- ✅ MongoDB for data persistence
- ✅ Environment variables configuration
- ✅ RESTful API design
- ✅ Clean project structure

## 🛠️ Technologies

- **Go** (1.24.1)
- **Gin** - HTTP web framework
- **MongoDB** - NoSQL database
- **godotenv** - Environment variables management

## 📁 Project Structure

```
todo/
├── main.go              # Application entry point
├── db/
│   └── database.go      # MongoDB connection logic
├── models/
│   └── todo.go          # Todo data model
├── handlers/
│   └── todo.go          # Request handlers (business logic)
├── routes/
│   └── routes.go        # API routes definition
├── .env                 # Environment variables (not in git)
├── .env.example         # Environment variables template
└── go.mod               # Go modules file
```

## 🔧 Installation

1. **Clone the repository**
```bash
git clone https://github.com/AFelipeTrujillo/go-todo.git
cd go-todo
```

2. **Install dependencies**
```bash
go mod download
```

3. **Set up environment variables**

Create a `.env` file in the root directory:
```env
MONGODB_URI=your_mongodb_connection_string_here
```

You can use the `.env.example` file as a template.

4. **Run the application**
```bash
go run main.go
```

The server will start on `http://localhost:9999`

## 📡 API Endpoints

### Health Check
```
GET /ping
```
Returns a simple pong response to verify the server is running.

### Todo Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/todo` | Get all todos |
| GET | `/api/v1/todo/:id` | Get a specific todo by ID |
| POST | `/api/v1/todo` | Create a new todo |
| PUT | `/api/v1/todo/:id` | Update a todo |
| PUT | `/api/v1/todo/:id/complete` | Mark a todo as complete |
| DELETE | `/api/v1/todo/:id` | Delete a todo |

## 📝 API Usage Examples

### Create a Todo
```bash
curl -X POST http://localhost:9999/api/v1/todo \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Complete the Go tutorial",
    "completed": false
  }'
```

### Get All Todos
```bash
curl http://localhost:9999/api/v1/todo
```

### Get a Specific Todo
```bash
curl http://localhost:9999/api/v1/todo/{id}
```

### Update a Todo
```bash
curl -X PUT http://localhost:9999/api/v1/todo/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go - Updated",
    "description": "Complete advanced Go concepts",
    "completed": false
  }'
```

### Mark Todo as Complete
```bash
curl -X PUT http://localhost:9999/api/v1/todo/{id}/complete
```

### Delete a Todo
```bash
curl -X DELETE http://localhost:9999/api/v1/todo/{id}
```

## 📦 Todo Model

```json
{
  "id": "string (MongoDB ObjectID)",
  "title": "string (required)",
  "description": "string",
  "completed": "boolean",
  "created_at": "timestamp",
  "updated_at": "timestamp"
}
```

## 🔐 Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| MONGODB_URI | MongoDB connection string | Yes |

## 🚦 Getting Started

1. Make sure MongoDB is running and accessible
2. Configure your `.env` file with the correct MongoDB URI
3. Run `go run main.go`
4. Test the API using curl, Postman, or any HTTP client

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is open source and available under the MIT License.

## 👤 Author

**Felipe Trujillo**
- GitHub: [@AFelipeTrujillo](https://github.com/AFelipeTrujillo)

## 🙏 Acknowledgments

- Built with [Gin Web Framework](https://github.com/gin-gonic/gin)
- Database: [MongoDB](https://www.mongodb.com/)
- Environment config: [godotenv](https://github.com/joho/godotenv)

