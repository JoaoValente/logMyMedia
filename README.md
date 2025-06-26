# LogMyMedia

LogMyMedia is a comprehensive media tracking application that lets you organize, search, and review your books, series, movies, and online courses. The system is built with an Angular frontend and a Go-based microservices backend, using MongoDB for storage and RabbitMQ for asynchronous communication. All components are containerized with Docker for easy deployment.

---

## 🚀 Features

- 📚 **Books Tracking**: Track books with details from Goodreads API.
- 🎬 **Series/Movies Tracking**: Track series and episodes with IMDb integration.
- 🎓 **Courses Tracking**: Track online courses from Udemy, Coursera, and other platforms.
- 🔍 **Universal Search**: Search across all media types.
- ⭐ **Rating System**: Rate and review your media with a star-based system.
- 📊 **Progress Tracking**: Track your reading, watching, and learning progress.
- 🏷️ **Status Management**: Organize media by status (reading, completed, want-to-read, etc.).

---

## 🏗️ Architecture Overview

LogMyMedia follows a microservices architecture, with each service responsible for a specific domain. Communication between services is handled asynchronously via RabbitMQ.

### Backend Services

- **Gateway Service** (`port 3000`):  
  Receives all frontend requests and routes them to the appropriate backend service via RabbitMQ.
- **Book Service** (`port 3001`):  
  Handles all book-related operations.
- **Series Service** (`port 3002`):  
  Manages TV series and movies.
- **Course Service** (`port 3003`):  
  Handles online course tracking.
- **Search Service** (`port 3004`):  
  Provides unified search across all media types.
- **RabbitMQ Setup**:  
  Initializes message queues for inter-service communication.

### Infrastructure

- **MongoDB**:  
  Stores all media data.
- **RabbitMQ**:  
  Message broker for asynchronous communication between services.
- **Angular Frontend**:  
  User interface served on port 4200.

---

## 📦 Project Structure

```
logMyMedia/
│
├── frontend/                # Angular application
├── backend/
│   ├── gateway-service/
│   │   └── api/
│   │       ├── cmd/
│   │       └── routes/
│   ├── book-service/
│   │   └── api/
│   │       ├── cmd/
│   │       └── models/
│   ├── series-service/
│   │   └── api/
│   │       ├── cmd/
│   │       └── models/
│   ├── course-service/
│   │   └── api/
│   │       ├── cmd/
│   │       └── models/
│   ├── search-service/
│   │   └── api/
│   │       ├── cmd/
│   │       └── models/
│   ├── rabbitmq/            # RabbitMQ setup utility
│   └── shared/clients/      # Shared MongoDB and RabbitMQ clients
│
├── init-mongo.js            # MongoDB initialization script
├── docker-compose.yml
└── README.md
```

---

## 🔄 Service Communication

All frontend requests go through the **Gateway Service**. The gateway publishes messages to RabbitMQ queues, which are then consumed by the appropriate backend service (Book, Series, Course, or Search). Each service processes the request, interacts with MongoDB, and can respond via RabbitMQ.

---

## 🐳 Running with Docker

1. **Clone the repository:**
   ```bash
   git clone https://github.com/yourusername/logMyMedia.git
   cd logMyMedia
   ```

2. **Start all services:**
   ```bash
   docker-compose up --build
   ```

3. **Access the application:**
   - **Frontend:** [http://localhost:4200](http://localhost:4200)
   - **API Gateway:** [http://localhost:3000](http://localhost:3000)
   - **RabbitMQ Management:** [http://localhost:15672](http://localhost:15672) (default user/pass: guest/guest)
   - **MongoDB:** localhost:27017

---

## ⚙️ Environment Variables

> **Note:**  
> The file `.env` is **not** provided in the repository.  
> Please create your own `.env` file based on the required environment variables for each service.

---

## 📝 API Overview

- `POST /api/books` — Add a new book
- `GET /api/books` — List all books
- `POST /api/series` — Add a new series/movie
- `GET /api/series` — List all series/movies
- `POST /api/courses` — Add a new course
- `GET /api/courses` — List all courses
- `GET /api/search?q=...` — Search across all media

All API requests should be sent to the Gateway Service.

---

## 🧩 Technologies Used

- **Frontend:** Angular, Tailwind CSS, Bootstrap
- **Backend:** Go (Golang), Gorilla Mux, MongoDB Go Driver, RabbitMQ Go Client
- **Database:** MongoDB
- **Message Broker:** RabbitMQ
- **Containerization:** Docker, Docker Compose

---

## 🤝 Contributing

Contributions are welcome! Please open issues or submit pull requests for improvements and bug fixes.

---

## 📄 License

This project is licensed under the MIT License.