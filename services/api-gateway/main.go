package main

import (
	"log"
	"net/http"

	"xyliving-be/shared/env"
)

var (
	httpAddr = env.GetString("HTTP_ADDR", ":8081")
)

func main() {
	log.Println("Starting API Gateway")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hiloo :)\n"))
	}))

	mux.HandleFunc("POST /login",enableCORS(handleLogin))


	server := &http.Server{
		Addr: httpAddr,
		Handler: mux,
	}

	if err:= server.ListenAndServe(); err != nil {
		log.Printf("Http server error %v",err)
	}


}
