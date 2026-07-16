
go mod tidy
go mod download
go run main.go

go clean -cache

go run main.go


➜  gollang-kuber curl -X GET http://localhost:8080/contas
[{"id":1,"titular":"João Silva","saldo":1500,"created_at":"2026-07-16T15:16:18.55106-03:00","limite":0,"tarifa":0},{"id":2,"titular":"Maria Souza","saldo":2500,"created_at":"2026-07-16T15:14:34.518434-03:00","limite":500,"tarifa":15.9},{"id":3,"titular":"Maria Souza","saldo":2500,"created_at":"2026-07-16T15:14:44.16911-03:00","limite":500,"tarifa":15.9},{"id":4,"titular":"Edson Souza","saldo":2500,"created_at":"2026-07-16T15:30:09.989575-03:00","limite":1000,"tarifa":12.5}]
➜  gollang-kuber


## data e hora 16/07 _ 15:33
