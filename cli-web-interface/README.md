# CLI Tools Web Interface 🚀

A beautiful web-based terminal interface that provides access to all your CLI tools through a single, easy-to-use web application.

## ✨ Features

- **Terminal Emulator**: Full-featured terminal interface in your browser
- **All CLI Tools**: Access to all 9 CLI tools from one interface
- **Real-time Execution**: Commands execute in real-time with live output
- **Command History**: Keep track of your command history
- **Tool Selection**: Click on tools to see usage and examples
- **Responsive Design**: Works on desktop and mobile devices

## 🛠️ Available Tools

1. **Budget Tracker** - Track expenses and income
2. **Codebase Analyzer** - Analyze code statistics
3. **Git Commit Analyzer** - Git repository analysis
4. **Go Reminder** - Schedule reminders with notifications
5. **Stock Scraper** - Fetch stock market data
6. **LeetCode Helper** - Generate problem solutions
7. **Quiz App** - Interactive quiz application
8. **Website Status Checker** - Check website availability
9. **Mail Checker** - Check email domain configuration

## 🚀 Quick Start

### Option 1: Direct Run (Recommended)

1. **Start the web interface:**
   ```bash
   cd cli-web-interface
   go run main.go
   ```

2. **Open your browser:**
   ```
   http://localhost:8080
   ```

3. **Start using the tools!**
   - Click on a tool in the sidebar to select it
   - Type commands in the terminal
   - Use `help` to see available commands

### Option 2: Docker

1. **Build and run with Docker:**
   ```bash
   cd cli-web-interface
   docker-compose up --build
   ```

2. **Access the interface:**
   ```
   http://localhost:8080
   ```

### Option 3: Build from Source

1. **Build all CLI tools:**
   ```bash
   cd cli-web-interface
   ./build.sh
   ```

2. **Run the interface:**
   ```bash
   ./cli-web-interface
   ```

## 📖 Usage

### Basic Commands

- `help` - Show help information
- `clear` - Clear the terminal
- `tools` - List all available tools

### Tool-Specific Commands

Once you select a tool from the sidebar, you can run its specific commands:

**Budget Tracker:**
```bash
budget-tracker add --amount 100 --type expense --category food
budget-tracker list
budget-tracker summary
```

**Codebase Analyzer:**
```bash
codebase-analyzer ./src
```

**Git Commit Analyzer:**
```bash
git-commit-analyzer .
```

**Stock Scraper:**
```bash
go-stock-scraper AAPL MSFT GOOGL
```

**Website Status Checker:**
```bash
website-status-checker --domain google.com --port 80
```

## 🎯 How It Works

1. **Web Interface**: Beautiful terminal emulator in your browser
2. **Backend API**: Go server that executes CLI tools
3. **Real-time Communication**: WebSocket for live command execution
4. **Tool Integration**: All CLI tools are accessible through the web interface

## 🔧 Development

### Project Structure

```
cli-web-interface/
├── main.go              # Backend server
├── static/
│   └── index.html       # Frontend interface
├── go.mod               # Go dependencies
├── Dockerfile           # Docker configuration
├── docker-compose.yml   # Docker Compose setup
├── build.sh            # Build script
└── README.md           # This file
```

### Adding New Tools

1. Add tool information to the `tools` map in `main.go`
2. Ensure the tool is built and available in the parent directory
3. Update the tool path in the execution logic

### Customization

- **Styling**: Modify `static/index.html` CSS
- **Tools**: Update the `tools` map in `main.go`
- **Port**: Change the port in `main.go` (default: 8080)

## 🐳 Docker Deployment

### Production Deployment

1. **Build the image:**
   ```bash
   docker build -t cli-web-interface .
   ```

2. **Run the container:**
   ```bash
   docker run -p 8080:8080 cli-web-interface
   ```

### Docker Compose

```bash
docker-compose up -d
```

## 🔒 Security Notes

- The interface runs commands on the host system
- Only use in trusted environments
- Consider adding authentication for production use
- Validate and sanitize all user inputs

## 🐛 Troubleshooting

### Common Issues

1. **"Error loading tools"**: Make sure the backend server is running on port 8080
2. **Tool not found**: Ensure all CLI tools are built and available
3. **Permission errors**: Check file permissions for CLI tools
4. **Port conflicts**: Change the port in `main.go` if 8080 is in use

### Debug Mode

Run with verbose logging:
```bash
go run main.go -v
```

## 📝 License

This project is open source and available under the MIT License.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## 🎉 Enjoy!

You now have a beautiful web interface for all your CLI tools! No more need to remember complex commands or switch between different terminals. Everything is accessible through one clean, modern interface.

---

**Happy coding! 🚀**

