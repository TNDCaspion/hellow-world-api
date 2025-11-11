```md
# Hello World API (Go)


Simple Go HTTP service for the take-home assignment.


## Project layout


- `cmd/server/server.go` - application entrypoint
- `internal/service/service.go` - business logic
- `internal/handler/handler.go` - HTTP handler
- `internal/handler/handler_test.go` - unit tests


## Run


1. Ensure you have Go installed (1.18+ recommended).
2. From project root run:


```bash
# Run the server
go run main.go
```


The server listens on `:8080`.


## Examples


```
GET http://localhost:8080/hello-world?name=Alice
200 OK
{ "message": "Hello Alice" }


GET http://localhost:8080/hello-world?name=Zane
400 Bad Request
{ "error": "Invalid Input" }
```


## Tests


Run tests with:


```bash
go test ./... -v
```


## Assumptions


- Only the first rune of the `name` parameter is considered.
- Non-letter first characters are treated as invalid input.
- The service uses the standard library only.