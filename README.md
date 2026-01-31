<div align="center">

# �️ Go-Teltonika

**High-Performance Teltonika AVL Data Collector**

[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/postgresql-15+-316192?style=flat-square&logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/docker-ready-2496ED?style=flat-square&logo=docker)](https://www.docker.com/)

*A robust, scalable TCP server written in Go for capturing, parsing (Codec 8/8E), and storing real-time GPS and AVL data from Teltonika devices (FMC150, FMB series, etc).*

</div>

---

## 🚀 Overview

**Go-Teltonika** is a dedicated solution for managing Teltonika telematics data. It acts as a central TCP server that listens for incoming data from Teltonika devices, decodes it using the AVL protocols (Codec 8/8E), and securely stores it in a PostgreSQL database using JSONB for flexible I/O element storage.

Designed for performance and reliability, it supports both standard and extended data formats, making it ideal for tracking large fleets.

## ✨ Key Features

- **📡 TCP Server**: Native TCP listener for direct communication with Teltonika devices.
- **🧩 Codec 8 & 8 Extended Support**: Full support for standard and extended AVL protocols.
- **🛡️ Secure Storage**: Persists GPS coordinates and AVL I/O data to **PostgreSQL**.
- **� JSONB I/O Elements**: Stores complex I/O elements (AVL IDs) in a flexible JSONB format for easy querying.
- **🏥 Health Check**: HTTP endpoint for monitoring server status.
- **🐳 Docker Ready**: Optimized `Dockerfile` and `docker-compose.yml` for instant deployment.

## 🛠️ Tech Stack

- **Language**: [Go (Golang)](https://go.dev/)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **Protocol Parser**: Custom Teltonika Codec Implementation
- **Driver**: [pgx/v5](https://github.com/jackc/pgx)
- **Containerization**: [Docker](https://www.docker.com/)

## 🏗️ Project Structure

```bash
go-teltonika/
├── 📂 cmd/
│   └── 📂 server/       # Application entry point (main.go)
├── 📂 internal/
│   ├── 📂 config/       # Configuration management
│   ├── 📂 models/       # Teltonika record models
│   ├── 📂 teltonika/    # TCP Server & Codec 8/8E logic
│   └── 📂 utils/        # Database & Schema utilities
├── 📂 pkg/
│   └── 📂 postgres/     # Low-level DB pool setup
├── 📄 .env.example      # Environment template
├── 📄 Dockerfile
├── 📄 docker-compose.yml
└── 📄 go.mod
```

---

## 🏁 Getting Started

### Prerequisites

- **Go** (version 1.21 or higher)
- **PostgreSQL** (version 15 or higher)
- **Docker & Docker Compose** (optional)

### 📥 Installation

1.  **Clone the repository**
    ```bash
    git clone https://github.com/yourusername/go-teltonika.git
    cd go-teltonika
    ```

2.  **Configure Environment**
    Copy the example environment file and adjust the settings:
    ```bash
    cp .env.example .env
    ```
    *Update `.env` with your database credentials and `TELTONIKA_PORT` (default: 5027).*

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
*The TCP server will start on port 5027, and the health check API on port 8080.*

#### Option B: Using Docker 🐳
Note: `Dockerfile` and `docker-compose.yml` are provided but ignored by default `.gitignore` if you are using them as templates.

```bash
docker-compose up -d --build
```

---

## 📡 Teltonika Configuration

To start receiving data, configure your Teltonika devices (FMC150, etc.) with the following settings via Teltonika Configurator:

- **Protocol**: TCP
- **IP/Domain**: Your server IP
- **Port**: `5027` (or your configured `TELTONIKA_PORT`)
- **Data Protocol**: Codec 8 or Codec 8 Extended

---

## 📊 Database Schema

The server automatically creates the `teltonika_logs` table:

- `imei`: Device identifier
- `timestamp`: Record generation time
- `longitude / latitude`: Coordinates
- `io_data`: JSONB object containing all AVL IDs (e.g., `{"1": 1, "240": 0}`)

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

Distributed under the MIT License.

---

<div align="center">
  <sub>Built with ❤️ for Telematics Engineering</sub>
</div>
