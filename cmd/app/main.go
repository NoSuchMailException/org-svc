package main

import (
	"example/org-svc/internal/db"
	"example/org-svc/internal/logger"
)

func main() {
	logger.Init()
	db.Connect()
}
