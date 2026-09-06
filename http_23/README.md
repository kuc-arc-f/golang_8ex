# http_23

 Version: 0.9.1

 Author  :

 date    : 2026/09/06

 update :

***

Golang http Server , postgreSQL example

***
### related - client

https://github.com/kuc-arc-f/cpp_15ex/tree/main/express_cl_5

***
* setup

```
go mod init todo-api
go mod tidy
go build
```
***
.env

```
DB_HOST=localhost
DB_PORT=5432
DB_USER=root
DB_PASSWORD=admin
DB_NAME=mydb
SERVER_PORT=8080
```
***
* Test-code

* add
```
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "TEST-001"}'

```

* list
```
curl http://localhost:8080/todos
```

* delete
```
curl -X DELETE http://localhost:8080/todos/1
```

***