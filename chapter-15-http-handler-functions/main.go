package main

import (
	"fmt"
	"log"
	"net/http"
)

// ------------------------------------------
// HTTP HANDLER FUNCTIONS
// ------------------------------------------

// func viewHandler(writer http.ResponseWriter, request *http.Request) {
// 	message := []byte("Hello, world!")
// 	_, err := writer.Write(message)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// }

func write(writer http.ResponseWriter, message string) {
	writer.Write([]byte(message))

}

func englishHandler(writer http.ResponseWriter, request *http.Request) {
	write(writer, "Hello, web!")
}

func frenchHandler(writer http.ResponseWriter, request *http.Request) {
	write(writer, "Salut, web!")
}

func hindiHandler(writer http.ResponseWriter, request *http.Request) {
	write(writer, "Namaste, web!")
}

func main() {

	fmt.Println("🚀 Server running on localhost:8080")
	// http.HandleFunc("/hello", viewHandler)
	http.HandleFunc("/hello", englishHandler)
	http.HandleFunc("/salut", frenchHandler)
	http.HandleFunc("/namaste", hindiHandler)
	err := http.ListenAndServe("localhost:8080", nil)
	log.Fatal(err)

}
