package main

import (
	"example.com/goal/backend/db"
	"example.com/goal/backend/routes"
)

func main() {
	conn := db.Connect()
	db.RunMigrations()
	router.Initialize(conn)
}
