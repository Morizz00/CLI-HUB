FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy static files
COPY --from=builder /app/static ./static

# Copy all CLI tools (assuming they're built)
COPY --from=builder /app/../budget-tracker/budget-tracker ./budget-tracker
COPY --from=builder /app/../codebase-analyzer/codebase-analyzer ./codebase-analyzer
COPY --from=builder /app/../git-commit-analyzer/git-commit-analyzer ./git-commit-analyzer
COPY --from=builder /app/../go-reminder/go-reminder ./go-reminder
COPY --from=builder /app/../go-stock-scraper/go-stock-scraper ./go-stock-scraper
COPY --from=builder /app/../leet-helper/leet-helper ./leet-helper
COPY --from=builder /app/../Quiz-App/quiz-app ./quiz-app
COPY --from=builder /app/../website-status-checker/website-status-checker ./website-status-checker
COPY --from=builder /app/../mailchecker/mailchecker ./mailchecker

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]

