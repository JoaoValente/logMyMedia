# LogMyMedia

A comprehensive media tracking application built with Angular frontend and Go microservices backend, using MongoDB and RabbitMQ for message queuing, all containerized with Docker.

## Architecture

This application follows a microservices architecture with the following components:

### Backend Services
- **Gateway Service** (`port 3000`): API Gateway that receives requests from frontend and publishes to appropriate services
- **Book Service** (`port 3001`): Handles all book-related operations
- **Series Service** (`port 3002`): Manages TV series and movies
- **Course Service** (`port 3003`): Handles online course tracking
- **Search Service** (`port 3004`): Provides unified search across all media types
- **RabbitMQ Setup**: Initializes message queues for inter-service communication

### Infrastructure
- **MongoDB**: Database for storing all media data
- **RabbitMQ**: Message broker for asynchronous communication between services
- **Angular Frontend**: User interface served on port 4200

## Features

- 📚 **Books Tracking**: Track books with details from Goodreads API
- 🎬 **Series/Movies Tracking**: Track series and episodes with IMDb integration
- 🎓 **Courses Tracking**: Track online courses from Udemy, Coursera, and other platforms
- 🔍 **Universal Search**: Search across all media types
- ⭐ **Rating System**: Rate and review your media
- 📊 **Progress Tracking**: Track reading/watching/learning progress
- 🏷️ **Status Management**: Organize media by status (reading, completed, want-to-read, etc.)

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Git

### Installation

1. Clone the repository
2. Copy environment variables: `cp .env.example .env`
3. Update the `.env` file with your API keys
4. Start all services: `docker-compose up --build`
5. Access the application at http://localhost:4200

## Service Communication

The application uses RabbitMQ for asynchronous communication between microservices.