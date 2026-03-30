# MemoraDB

**A fast file-backed key-value database with CLI interface and web management**

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.24.5+-blue.svg)
![Status](https://img.shields.io/badge/status-Work%20in%20Progress-orange.svg)

## 🚀 Overview

MemoraDB is a CLI-based, file-backed, reversible key-value cache database written in Go. It provides a simple yet powerful interface for managing key-value data stores with support for multiple export formats, user authentication, and both command-line and web-based management interfaces.

## ✨ Features

### Core Database Features
- **File-backed Storage**: Persistent data storage with automatic file management
- **Key-Value Operations**: GET, SET, UPDATE, DELETE operations with validation
- **Multiple Data Stores**: Create and manage multiple independent data stores
- **Data Validation**: Built-in validation for keys (1-100 chars) and values (1-1000 chars)
- **Concurrent Safe**: Thread-safe operations with mutex protection

### Advanced Features
- **User Authentication**: Secure login system with password management
- **Export Capabilities**: Export data to multiple formats (CSV, JSON, YAML, Markdown, HTML, SQLite)
- **Script Mode**: Lua scripting support for automated operations
- **Web Interface**: Built-in web server for browser-based management
- **CLI Shell**: Interactive command-line interface with auto-completion
- **Cross-platform**: Works on Windows, macOS, and Linux

## 🏗️ Architecture

```
MemoraDB/
├── cmd/                    # CLI commands (Cobra-based)
│   ├── root.go            # Main command and entry point
│   ├── serve.go           # Web server command
│   ├── register.go        # User registration
│   └── ...
├── engine/                # Core database engine
│   ├── auth/             # Authentication and authorization
│   ├── commands/         # Command processing
│   ├── services/         # Business logic services
│   ├── store/            # Data store management
│   ├── table/            # Table operations
│   └── utils/            # Utility functions
├── web/                  # Web interface
│   ├── api/              # REST API endpoints
│   ├── client/           # Frontend application
│   └── server.go         # Web server implementation
├── shell/                # CLI shell implementation
└── tests/                # Test suites
```

## 🚦 Installation

### Prerequisites
- Go 1.24.5 or higher
- Mage (for build automation) - optional but recommended

### From Source
```bash
# Clone the repository
git clone https://github.com/mmycin/memoradb.git
cd memoradb

# Build the application
go build -o bin/memora main.go

# Or use Mage for build automation
mage build
```

### Using Mage (Recommended)
```bash
# Install Mage
go install github.com/magefile/mage@latest

# Build and run
mage default

# Or just build
mage build

# Run tests
mage test

# Clean build artifacts
mage clean
```

## 🎯 Quick Start

### 1. First Time Setup
```bash
# Start the CLI interface
./bin/memora

# Register a new user (first time only)
# Follow the prompts to create username and password
```

### 2. Basic Operations
```bash
# Create a new data store
CREATE STORE mydata

# Switch to the data store
USE mydata

# Set a key-value pair
SET name = "John Doe"

# Get a value
GET name

# Update a value
UPDATE name = "Jane Smith"

# Delete a key
DELETE name

# List all stores
SHOW STORES
```

### 3. Export Data
```bash
# Export to JSON
EXPORT JSON

# Export to CSV
EXPORT CSV

# Export to SQLite
EXPORT SQLITE
```

### 4. Web Interface
```bash
# Start the web server (default port 9876)
./bin/memora serve

# Or specify a custom port
./bin/memora serve --port 8080

# Access the web interface at http://localhost:9876
```

## 📚 Command Reference

### CLI Commands

#### Database Operations
- `PING` - Check if the DB engine is running
- `GET key` - Retrieve value by key
- `SET key = value` - Insert or update a key-value pair
- `UPDATE key = value` - Update an existing key's value
- `DELETE key` - Delete a key-value pair

#### Store Management
- `CREATE STORE store_name` - Create a new data store
- `DROP store_name` - Delete a data store
- `RENAME STORE old_name new_name` - Rename a data store
- `USE store_name` - Switch to a data store
- `UNUSE store_name` - Unselect current data store
- `SHOW STORES` - Show all available data stores
- `CURRENT STORE` - Show the current data store
- `LIST ALL` - List all available stores

#### User Management
- `SHOW USER` - Show the current authenticated user
- `CHANGE PASSWORD` - Change the current user password
- `CHANGE USERNAME` - Change the current username

#### Export Operations
- `EXPORT CSV` - Export all data to a CSV file
- `EXPORT JSON` - Export all data to a JSON file
- `EXPORT MARKDOWN` - Export all data to a Markdown file
- `EXPORT YAML` - Export all data to a YAML file
- `EXPORT HTML` - Export all data to an HTML table
- `EXPORT SQLITE` - Export all data to a SQLite database

#### Shell Operations
- `MODE DEFAULT` - Set the default Shell Mode
- `MODE SCRIPT` - Set the shell to run Lua scripts
- `.HELP` - Show help message
- `CLS` - Clear the screen
- `QUIT` - Exit the MemoraDB shell

### Lua Script Mode

When in script mode, you can use Lua functions for all operations:

```lua
-- Basic operations
ping()
get("key")
set("key", "value")
update("key", "new_value")
delete("key")

-- Store management
create_store("store_name")
use("store_name")
drop("store_name")
show_stores()

-- User management
show_user()
change_password()
change_username()

-- Export functions
export_json()
export_csv()
export_sqlite()
```

## 🌐 Web Interface

The web interface provides a user-friendly way to manage your MemoraDB instance:

- **Dashboard**: Overview of your data stores and statistics
- **Store Management**: Create, delete, and switch between stores
- **Data Operations**: Add, edit, and delete key-value pairs
- **Export Tools**: Download data in various formats
- **User Settings**: Manage authentication settings

### API Endpoints

The web server exposes REST API endpoints for programmatic access:

- `GET /api/stores` - List all stores
- `GET /api/stores/{name}` - Get store details
- `POST /api/stores/{name}/data` - Add key-value pair
- `GET /api/stores/{name}/data/{key}` - Get value by key
- `PUT /api/stores/{name}/data/{key}` - Update key-value pair
- `DELETE /api/stores/{name}/data/{key}` - Delete key-value pair
- `GET /api/export/{store}/{format}` - Export store data

## 🔧 Configuration

### Environment Variables
- `MEMORADB_PORT` - Default web server port (default: 9876)
- `MEMORADB_DATA_DIR` - Data storage directory (default: ./data)
- `MEMORADB_LOG_LEVEL` - Logging level (default: info)

### Data Storage
Data is stored in JSON files within the configured data directory:
```
data/
├── users.json          # User authentication data
├── stores/             # Data store files
│   ├── default.json
│   ├── mydata.json
│   └── ...
└── exports/            # Exported files
    ├── data.csv
    ├── data.json
    └── ...
```

## 🧪 Development

### Project Structure
- **cmd/**: CLI command definitions using Cobra
- **engine/**: Core database logic and business rules
- **web/**: Web server and API implementation
- **shell/**: Interactive CLI shell
- **tests/**: Unit and integration tests

### Building
```bash
# Standard Go build
go build -o bin/memora main.go

# Using Mage (recommended)
mage build

# Development build with debug info
go build -gcflags="all=-N -l" -o bin/memora main.go
```

### Testing
```bash
# Run all tests
go test ./tests -v

# Using Mage
mage test

# Run specific test
go test ./tests/store_test.go -v
```

### Code Quality
```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Check for vulnerabilities
go mod tidy && go mod verify
```

## 🚧 Current Status & Roadmap

### ✅ Implemented
- [x] Basic key-value operations (GET, SET, UPDATE, DELETE)
- [x] Multi-store support
- [x] User authentication system
- [x] CLI shell with command processing
- [x] Data validation and error handling
- [x] Export to multiple formats (CSV, JSON, YAML, Markdown, HTML, SQLite)
- [x] Lua scripting mode
- [x] Web server with REST API
- [x] Cross-platform support

### 🚧 In Progress
- [ ] Web frontend interface (React-based)
- [ ] Advanced query capabilities
- [ ] Data backup and restore
- [ ] Performance optimizations
- [ ] Comprehensive test coverage

### 📋 Planned Features
- [ ] Data replication and clustering
- [ ] Advanced indexing
- [ ] TTL (Time-To-Live) support
- [ ] Transaction support
- [ ] GraphQL API
- [ ] Docker containerization
- [ ] Kubernetes deployment manifests
- [ ] Monitoring and metrics
- [ ] Data encryption at rest
- [ ] Role-based access control (RBAC)
- [ ] Data migration tools
- [ ] Plugin system

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guidelines](CONTRIBUTING.md) for details.

### Development Workflow
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Code Style
- Follow Go standard formatting (`go fmt`)
- Use meaningful variable and function names
- Add comments for public functions and complex logic
- Write tests for new features

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Cobra](https://github.com/spf13/cobra) - Powerful CLI applications
- [Chi](https://github.com/go-chi/chi) - Lightweight, idiomatic router
- [Gopher-Lua](https://github.com/yuin/gopher-lua) - Lua interpreter in Go
- [SQLite3](https://github.com/mattn/go-sqlite3) - SQLite driver for Go

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/mmycin/memoradb/issues)
- **Discussions**: [GitHub Discussions](https://github.com/mmycin/memoradb/discussions)
- **Email**: mycin.mit@gmail.com

---

**⚠️ Important Notice**: MemoraDB is currently under active development and should be considered **work in progress**. While the core functionality is implemented, some features may be incomplete or subject to change. Please use with caution in production environments.

**Last Updated**: March 2025
