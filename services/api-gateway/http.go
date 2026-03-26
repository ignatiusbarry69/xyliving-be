package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func handleLogin(w http.ResponseWriter, r *http.Request){
	var reqBody loginRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil{
		http.Error(w,"Failed parse JSON data", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	if (reqBody.Username == "" || reqBody.Password == "") {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}

//	authService, err := grpc_clients.NewAuthServiceClient()
//	if err!= nil {
//		log.Fatal(err)
//	}
//
//	defer authService.Close()


	log.Println("POST LOGIN CALLED")
}
