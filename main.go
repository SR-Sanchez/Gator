package main

import (
	"fmt"

	"github.com/SR-Sanchez/Gator/internal/config"
)

type state struct {
    config *config.Config
}

func main() {
    cfg, err := config.Read()
    if err != nil {
        fmt.Println(err)
    }
    cfg.SetUser("Sergio")
    fmt.Print(cfg)
}