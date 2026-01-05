package main

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	sql, err := gorm.Open(sqlite.Open("test.sql"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
}
