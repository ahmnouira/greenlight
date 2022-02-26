package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// declare a string containing the application version number
const version = "1.0.0"

// define a config struct to hold all the configuration settings for our application.

type config struct {
	port int    //port that we want the server to listen on
	env  string // the name of the current operating environment for the application(development, staging, prodcution, etc)
}

// define an application struct to hold dependebices fir our HTTP handlers, helpers, and middleware
type application struct {
	config config      // a copy of the config struct
	logger *log.Logger // a logger
}

func main() {
	// declare an instance of the config struct
	var cfg config

	// read the value of the port and env command-line into the config struct
	// we default to using the port number 400 and the environment "development"
	flag.IntVar(&cfg.port, "port", 4000, "API sever port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.Parse()

	// initialize a new logger which writes messages to the standard out stream, prefixed with the current data and time

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// Declare an instance of the application struct, containing, the config struct and the logger

	app := &application{
		config: cfg,
		logger: logger,
	}
	// Use the httprouter instance returned by app.routes() as the server handler.
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	logger.Printf("starting %s server on %s", cfg.env, srv.Addr)
	err := srv.ListenAndServe()
	logger.Fatal(err)

}
