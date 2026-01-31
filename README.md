<div align="center">

# 👆 Go-Finger

**High-Performance Biometric Attendance Collector**

[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Gin Framework](https://img.shields.io/badge/gin-v1.9+-00ADD8?style=flat-square&logo=go)](https://github.com/gin-gonic/gin)
[![PostgreSQL](https://img.shields.io/badge/postgresql-15+-316192?style=flat-square&logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/docker-ready-2496ED?style=flat-square&logo=docker)](https://www.docker.com/)

*A robust, scalable server written in Go for capturing, parsing, and storing real-time attendance data from fingerprint and biometric devices (Solutions, ZKTeco, etc).*

</div>

---

## 🚀 Overview

**Go-Finger** is a modern solution for managing biometric attendance data. It acts as a central server that listens for incoming data pushes from biometric devices, intelligently parses the raw logs, and securely stores them in a highly available PostgreSQL database.

Designed for performance and reliability, Go-Finger ensures that no attendance record is ever lost, providing raw file backups and detailed logging mechanisms.

## ✨ Key Features

- **⚡ High Performance**: Built with **Go** and **Gin** for ultra-fast request processing.
- **🔄 Real-Time Sync**: Instantly captures and processes data pushed by devices.
- **🛡️ Reliable Storage**: Persists data to **PostgreSQL** for integrity and queries.
- **📂 Raw Data Backup**: Automatically saves raw request bodies to local files for auditing and debugging.
- **🧠 Smart Parsing**: Intelligent algorithms to handle various device data formats.
- **🐳 Docker Ready**: dedicated `Dockerfile` and `docker-compose` setup for instant deployment.

## 🛠️ Tech Stack

- **Language**: [Go (Golang)](https://go.dev/)
- **Web Framework**: [Gin](https://gin-gonic.com/)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **Driver**: [pgx](https://github.com/jackc/pgx)
- **Containerization**: [Docker](https://www.docker.com/)

## 🏗️ Project Structure

```bash
go-finger/
├── 📂 cmd/
│   └── 📂 server/       # Application entry point
├── 📂 internal/
│   ├── 📂 config/       # Configuration management
│   ├── 📂 handlers/     # HTTP Request handlers
│   ├── 📂 models/       # Data structures & DB models
│   └── 📂 utils/        # Helper functions (Parser, DB, File I/O)
├── 📂 data/             # Stored raw files (ignored by git)
├── 📄 .env              # Environment variables
├── 📄 docker-compose.yml
└── 📄 go.mod
```

---

## 🏁 Getting Started

### Prerequisites

- **Go** (version 1.21 or higher)
- **PostgreSQL** (running locally or via Docker)
- **Docker & Docker Compose** (optional, for containerized run)

### 📥 Installation

1.  **Clone the repository**
    ```bash
    git clone https://github.com/yourusername/go-finger.git
    cd go-finger
    ```

2.  **Configure Environment**
    Copy the example environment file and adjust the settings:
    ```bash
    cp .env.example .env
    ```
    *Update `.env` with your database credentials and server preferences.*

3.  **Install Dependencies**
    ```bash
    go mod download
    ```

### 🏃‍♂️ Running the Application

#### Option A: Local Development
Run the server directly using Go:

```bash
go run cmd/server/main.go
```
*The server will start on the port specified in your `.env` (default: 8080).*

#### Option B: Using Docker 🐳
Build and run the container using Docker Compose:

```bash
docker-compose up -d --build
```

---

## 📡 API Usage

**Go-Finger** primarily listens for HTTP requests from devices.

### Device Data Push
The server exposes endpoints (typically `/iclock/cdata` or similar, depending on configuration) to receive data.
- **Method**: `POST` / `GET`
- **Query Params**: `SN` (Device Serial Number)
- **Body**: Text-based log data from the device.

*The server will automatically parse the content, save a raw copy to the `data/` directory, and insert valid records into the database.*

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1.  Fork the project
2.  Create your feature branch (`git checkout -b feature/AmazingFeature`)
3.  Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4.  Push to the branch (`git push origin feature/AmazingFeature`)
5.  Open a Pull Request

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

---

<div align="center">
  <sub>Built with ❤️ by <a href="https://github.com/asfah21">Azva</a></sub>
</div>
