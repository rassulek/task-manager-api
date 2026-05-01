up:
	migrate -path migrations -database "postgres://postgres:1234@localhost:5432/taskmanager?sslmode=disable" up

down:
	migrate -path migrations -database "postgres://postgres:1234@localhost:5432/taskmanager?sslmode=disable" down