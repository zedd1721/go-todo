package main

import (
	"log"
	"net/http"
	"todo-api/internal/routes"
)

func main(){
	mux:=http.NewServeMux()
	routes.RegisterRoutes(mux)
	log.Println("Server is running on 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}