package main

import (
	"example.com/goal/api/db"
	"example.com/goal/api/routes"
)

func main() {
	conn := db.Connect()
	db.RunMigrations()
	router.Initialize(conn)
}
