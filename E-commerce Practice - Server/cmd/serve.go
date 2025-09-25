package cmd

import (
	"e-commerce-practice/middleware"
	"fmt"
	"net/http"
)

func Serve() {

	manager := middleware.NewManager()

	mux := http.NewServeMux() // router

	wrappedMux := manager.WrapMux(mux)

	manager.Use(middleware.Cors, middleware.PreFlight, middleware.Logger)

	initRoutes(mux, manager)

	err := http.ListenAndServe(":8080", wrappedMux)
	if err != nil {
		fmt.Println("Error starting the server:", err)
	}
}
