# Build all targets
default: linux windows

# Build for Linux amd64
linux:
    GOOS=linux GOARCH=amd64 go build -o vTalk main.go

# Build for Windows amd64
windows:
    GOOS=windows GOARCH=amd64 go build -o vTalk.exe main.go
