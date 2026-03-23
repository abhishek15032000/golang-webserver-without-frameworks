package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

// go to postman, go to the code button on top right side, write curl in drop down menu,get that, convert it into one liners to run on cmd/powershell here.
// curl --location "http://localhost:8080/users" --header "Content-Type: application/json" --data "{\"name\":\"John Doe\"}"

type User struct {
	Name string `json:"name"`
}

var userCache = make(map[int]User)

var cacheMutex sync.RWMutex

// so what we are trying to do is when writing no one should be able to read data
// so we are blocking reading by locking using mutex,
// and when we unlock mutex then only reading can happen.

// and when we are reading no one should be able to write data
// so we are blocking writing by locking using mutex,
// and when we unlock mutex then only writing can happen.

func main() {
	// mux acts a multiplexer jo kya karta h, jo incoming requests h usko jo appropriate handler function h uske taraf redirect kar deta h.
	// similar to what http.handlerfunc does.

	// creates new request multiplexer
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)
	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", mux)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	// responewriter is responsible for constructing a response for the client.
	// like headers, status code, body etc.

	// request contains the request body and other information about the request
	// send by the client to this server. --- like url, params, headers, body etc.
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, "You are at the root path")

	// here Fprintf internally uses io.writer interface, which http.Responsewriter implements it
	// so they are able to use it.

}

func createUser(w http.ResponseWriter, r *http.Request) {
	var user User
	// so here what we are doing is that the json we receive we are
	// fetching it from r.body or body of the request, and then
	// assign the values related to this struct to the User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if user.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}
	cacheMutex.Lock()
	// blocks both reading access when writing.
	// and when reading it blocks writing access.
	userCache[len(userCache)+1] = user
	cacheMutex.Unlock()
	// return 204 meaning no content is returned
	w.WriteHeader(http.StatusNoContent)
}

// there can be a race condition where you are writing it and currently someone
// is reading it. so we need to make it thread safe.

// we can use sync.Mutex to make it thread safe.

func getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, err.Error(), http.StatusBadRequest)
	}
	cacheMutex.RLock()
	user, ok := userCache[id]
	cacheMutex.RUnlock()
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	j, err := json.Marshal(user)
	if err != nil {
		http.Error(w, "user not found", http.StatusInternalServerError)
		return
	}
	// byte slice.
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(j))
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	val, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fmt.Fprintf(w, err.Error(), http.StatusBadRequest)
		return
	}
	cacheMutex.Lock()
	if _, ok := userCache[val]; !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	delete(userCache, val)
	cacheMutex.Unlock()
	w.WriteHeader(http.StatusNoContent)
}
