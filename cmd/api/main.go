package main

import (
	"context"
	"fmt"
	"gogram/internal/config"
	"gogram/internal/platform/postgres"
	"log"
)
func init() {
	config.LoadEnv()
}

func main() {

	pgxpool, err := postgres.Connect(context.Background())
	if err != nil {
		log.Println("Postgres connection failed:", err)
		return
	}

	defer pgxpool.Close()

	fmt.Println("Postgres connected successfully")

}