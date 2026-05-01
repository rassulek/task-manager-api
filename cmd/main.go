package main

import (
	"taskmanager/config"
	"taskmanager/routes"
)

func main() {
	config.ConnectDB()

	r := routes.SetupRouter()
	r.Run(":8080")
}
