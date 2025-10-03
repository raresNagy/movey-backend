package main

import (
	"net/http"
	"rly
	"
)



func main() {
	mux := http.NewServeMux();
	mux.HandleFunc("./new-user", handleNewUser);

	http.ListenAndServe(":8080", mux)
}

func handleNewUser(
	w http.ResponseWriter,
	r *http.Request,
)  {
	new_user repository.User
}
