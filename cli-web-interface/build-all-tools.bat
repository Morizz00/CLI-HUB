@echo off
echo Building all CLI tools...
echo.

cd ..
echo Building budget-tracker...
cd budget-tracker
go build -o budget-tracker.exe .
cd ..

echo Building codebase-analyzer...
cd codebase-analyzer
go build -o codebase-analyzer.exe .
cd ..

echo Building go-stock-scraper...
cd go-stock-scraper
go build -o go-stock-scraper.exe .
cd ..

echo Building leet-helper...
cd leet-helper
go build -o leet-helper.exe .
cd ..

echo Building Quiz-App...
cd Quiz-App
go build -o quiz-app.exe .
cd ..

echo Building website-status-checker...
cd website-status-checker
go build -o website-status-checker.exe .
cd ..

echo Building mailchecker...
cd mailchecker
go build -o mailchecker.exe .
cd ..

cd cli-web-interface
echo.
echo All tools built successfully!
echo Now you can run: go run main.go
pause

