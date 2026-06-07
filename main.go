package main

import (
	"fmt"
	"blog-aggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		panic(err)
	}

	err = config.SetUser(cfg, "Sharmei")
	if err != nil {
		panic(err)
	}

	cfg, err = config.Read()
	if err != nil {
		panic(err)
	}

	fmt.Println("DB URL:", cfg.DbUrl)
	fmt.Println("Current User Name:", cfg.CurrentUserName)

} 