# http_24

 Version: 0.9.1

 Author  :

 date    : 2026/09/07

 update :

***

Golang http Server , MySQL example

* MySQL 8.4.0

***
### Related - client

https://github.com/kuc-arc-f/cpp_15ex/tree/main/express_cl_5

***
* setup

Table: schema.sql
***
```
go mod init todo-api
go mod tidy
go build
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