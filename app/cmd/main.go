package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/faizauthar12/Dalfin_LiveCoding/app/config"
	"github.com/faizauthar12/Dalfin_LiveCoding/app/routes"
)

func init() {
	config.InitConfig()
}

func main() {

	cfg := config.Get()

	signalExit := make(chan os.Signal, 1)
	signal.Notify(signalExit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// HTTP server
	fiberApp := routes.NewHTTPRoute()
	httpAddr := fmt.Sprintf(":%d", cfg.App.Port)
	go func() {
		fmt.Println("http server listening on " + httpAddr)
		if err := fiberApp.Listen(httpAddr); err != nil {
			fmt.Println("http server error: " + err.Error())
		}
	}()

	<-signalExit

	fmt.Println("shutdown signal received")
}
