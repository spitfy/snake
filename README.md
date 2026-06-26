для билда под Windows из линукса 

`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags=ebitengine_gofmt -ldflags="-H windowsgui" -o snake.exe main.go`

Если собираете прямо на Windows:

`bashgo build -ldflags="-H windowsgui" -o snake.exe main.go`