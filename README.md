Student API

Run Server
```bash
go run main.go
```

Test Endpoints

Create Student
```bash
curl -X POST http://localhost:8080/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John","roll":"101","marks":[85,90,78,92,88]}'
```

Get All Students
```bash
curl http://localhost:8080/students
```

Get One Student
```bash
curl http://localhost:8080/students/1
```

Update Student
```bash
curl -X PUT http://localhost:8080/students/1 \
  -H "Content-Type: application/json" \
  -d '{"marks":[95,92,88,90,93]}'
```

Delete Student
```bash
curl -X DELETE http://localhost:8080/students/1
```