package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "hello")
}

func main() {

	// create
	server := http.Server{
		Addr:    ":12345",
		Handler: nil,
	}
	http.HandleFunc("/hello", hello)

	// signal
	sigGot := make(chan os.Signal)
	signal.Notify(sigGot, syscall.SIGINT, syscall.SIGTERM)
	log.Println("Listening to signal...")

	// shutdown
	log.Println("Shutting down server...")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("Error while shutting down Server: %v", err.Error())
	} else {
		log.Println("Shutting down server... Done")
	}

	// listen
	go func() {
		log.Println("Waiting for 1 second...")
		time.Sleep(1 * time.Second)
		log.Println("Starting server...")
		if err := server.ListenAndServe(); err != nil {
			if err != http.ErrServerClosed {
				log.Fatalf("HTTP server ListenAndServe with unknown error: %v", err)
			}
			log.Printf("HTTP server ListenAndServe error with ErrServerClosed: %v", err)
		}
	}()

	// wait for signal
	<-sigGot
	log.Println("Bye!")
}
