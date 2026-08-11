# Leet-Helper

A web-based application that generates LeetCode problem solutions in multiple programming languages using AI. Built with Go backend and a modern web interface.

## 🚀 Features

- **AI-Powered Solutions**: Generate LeetCode problem solutions using OpenRouter AI (Claude 3 Haiku)
- **Multi-Language Support**: Supports 19+ programming languages including Go, Python, JavaScript, Java, C++, Rust, and more
- **Web Interface**: Clean, modern web UI with dark theme
- **Problem History**: Track and manage your solved problems
- **RESTful API**: Full-featured API for programmatic access
- **One-Click Copy**: Easily copy generated code to clipboard
- **Real-time Generation**: Fast solution generation with loading indicators

## 📋 Supported Languages

- Go
- Python
- JavaScript
- Java
- C++
- Rust
- Ruby
- Swift
- Kotlin
- PHP
- TypeScript
- Scala
- Haskell
- OCaml
- Erlang
- Elixir
- Clojure
- Groovy
- Dart

## 🛠️ Technology Stack

- **Backend**: Go 1.23.2
- **Frontend**: HTML5, CSS3, Vanilla JavaScript
- **AI Integration**: OpenRouter API (Claude 3 Haiku)
- **Server**: Go `net/http` package
- **Environment Management**: `godotenv`

## 📦 Installation

### Prerequisites

- Go 1.23.2 or higher
- OpenRouter API key ([Get one here](https://openrouter.ai/))

### Setup Steps

1. **Clone the repository**
   ```bash
   git clone https://github.com/Morizz00/leet-helper.git
   cd leet-helper
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Create environment file**
   Create a `.env` file in the root directory:
   ```env
   OPENROUTER_API_KEY=your_api_key_here
   ```

4. **Run the application**
   ```bash
   go run cmd/main.go
   ```

5. **Access the web interface**
   Open your browser and navigate to `http://localhost:8080`

## 🔧 Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `OPENROUTER_API_KEY` | Your OpenRouter API key for AI solution generation | Yes |

### Server Configuration

The server runs on port `8080` by default. To change the port, modify the `http.ListenAndServe` call in `cmd/main.go`.

## 📖 Usage

### Web Interface

1. Open `http://localhost:8080` in your browser
2. Enter a LeetCode problem name (e.g., "Two Sum", "Valid Parentheses")
3. Select your preferred programming language
4. Click "Generate Solution"
5. Copy the generated code using the "Copy Code" button

### API Endpoints

#### POST `/solve`
Generate a solution for a LeetCode problem.

**Request Body:**
```json
{
  "problem": "Two Sum",
  "language": "go"
}
```

**Response:**
```json
{
  "success": true,
  "code": "// Generated solution code...",
  "language": "go"
}
```

**Error Response:**
```json
{
  "success": false,
  "error": "Error generating solution: ..."
}
```

#### GET `/problems`
Retrieve all solved problems.

**Response:**
```json
[
  {
    "id": 1,
    "name": "Two Sum",
    "language": "go",
    "code": "// Solution code...",
    "created_at": "2024-01-01T12:00:00Z"
  }
]
```

#### GET `/languages`
Get list of supported programming languages.

**Response:**
```json
[
  "go",
  "python",
  "javascript",
  ...
]
```

#### GET `/health`
Health check endpoint.

**Response:**
```json
{
  "status": "healthy",
  "time": "2024-01-01T12:00:00Z"
}
```

### Example API Usage

**Using cURL:**
```bash
# Generate a solution
curl -X POST http://localhost:8080/solve \
  -H "Content-Type: application/json" \
  -d '{"problem": "Two Sum", "language": "python"}'

# Get all problems
curl http://localhost:8080/problems

# Get supported languages
curl http://localhost:8080/languages

# Health check
curl http://localhost:8080/health
```

**Using JavaScript:**
```javascript
// Generate solution
const response = await fetch('http://localhost:8080/solve', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    problem: 'Two Sum',
    language: 'javascript'
  })
});
const data = await response.json();
console.log(data.code);
```

## 📁 Project Structure

```
leet-helper/
├── cmd/
│   └── main.go              # Application entry point and HTTP server
├── problem/
│   └── problem.go           # Problem file creation utilities
├── scraper/
│   └── agent.go             # OpenRouter AI integration
├── static/
│   ├── index.html           # Web interface HTML
│   ├── style.css            # Web interface styles
│   └── app.js               # Frontend JavaScript logic
├── go.mod                   # Go module dependencies
├── go.sum                   # Go module checksums
├── features.md              # Feature roadmap and planning
└── README.md                # This file
```

## 🔍 Code Structure

### Backend (`cmd/main.go`)
- HTTP server setup and routing
- CORS middleware
- Request handlers for all endpoints
- Problem storage (in-memory)

### Scraper (`scraper/agent.go`)
- OpenRouter API client
- Solution generation logic
- Error handling and response parsing

### Problem (`problem/problem.go`)
- File creation utilities
- Safe filename generation
- Directory management

### Frontend (`static/`)
- Modern, responsive UI
- AJAX API calls
- Problem history management
- Local storage integration

## 🚦 Development

### Running in Development Mode

```bash
# Run with auto-reload (requires air or similar tool)
air

# Or run directly
go run cmd/main.go
```

### Building for Production

```bash
# Build binary
go build -o leet-helper cmd/main.go

# Run binary
./leet-helper
```

### Testing

```bash
# Run tests (if available)
go test ./...

# Run with coverage
go test -cover ./...
```

## 🔒 Security Considerations

- **API Key Protection**: Never commit your `.env` file to version control
- **Input Validation**: Problem names are sanitized before processing
- **CORS**: Currently allows all origins (`*`) - restrict in production
- **Rate Limiting**: Consider implementing rate limiting for production use

## 🐛 Troubleshooting

### Common Issues

**Issue**: "API key not found"
- **Solution**: Ensure `.env` file exists with `OPENROUTER_API_KEY` set

**Issue**: "Error loading .env file"
- **Solution**: Check that `.env` file is in the project root directory

**Issue**: "Failed to connect to server"
- **Solution**: Ensure the server is running on port 8080 and not blocked by firewall

**Issue**: "API returned status 401"
- **Solution**: Verify your OpenRouter API key is valid and has sufficient credits

## 🗺️ Roadmap

See [features.md](features.md) for detailed feature roadmap and planned enhancements.

### Upcoming Features
- Database persistence for problems
- User authentication
- Code execution and testing
- Syntax highlighting
- Export functionality
- Mobile app support

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📝 License

This project is open source and available under the MIT License.

## 🙏 Acknowledgments

- [OpenRouter](https://openrouter.ai/) for AI API access
- [Claude 3 Haiku](https://www.anthropic.com/claude) for solution generation
- LeetCode for problem inspiration

## 📧 Support

For issues, questions, or contributions, please open an issue on the GitHub repository.

---

**Made with ❤️ for the coding community**

