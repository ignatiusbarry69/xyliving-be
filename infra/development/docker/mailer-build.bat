set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64
go build -o build/mailer-service ./services/mailer-service/cmd/main.go
