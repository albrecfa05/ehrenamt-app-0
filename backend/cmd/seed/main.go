package main

import (
	"context"
	"fmt"
	"os"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/devseed"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	ctx := context.Background()
	if err := database.Migrate(url); err != nil {
		return err
	}
	pool, err := database.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := devseed.Run(ctx, pool); err != nil {
		return err
	}
	fmt.Println("Demo data created. Accounts (username / password):")
	for _, a := range devseed.Accounts {
		fmt.Printf("  %-10s %-18s %s\n", a.Username, a.Password, a.Role)
	}
	return nil
}
