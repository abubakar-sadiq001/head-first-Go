package main

import (
	"fmt"
	handlers "head-first-go/chapter-16-html-templates/handlers"
	"html/template"
	"net/http"
	"os"
)

// Guestbook is a struct used in rendering view.html.
type GuestBook struct {
	SignatureCount int      // This will hold the total number of signatures
	Signatures     []string // This will hold the signatures themselves.
}

// viewHandler reads guestbook signatures and displays them together
func veiwHandler(writer http.ResponseWriter, request *http.Request) {
	signatures := handlers.GetStrings("signatures.txt")                             // returns the signatures from the parsed file
	html, err := template.ParseFiles("veiw.html")                                   // Create a template based on the contents of view.html.
	guestbook := GuestBook{SignatureCount: len(signatures), Signatures: signatures} // assign values to GuestBook feilds
	html.Execute(writer, guestbook)                                                 // Insert the Guestbook struct data into the template and write the result out to the ResponseWriter.
	handlers.Check(err)                                                             // check for err
}

// newHandler displays a form to enter signature
func newHandler(writer http.ResponseWriter, request *http.Request) {
	html, err := template.ParseFiles("new.html")
	handlers.Check(err)
	html.Execute(writer, nil)
}

func createHandler(writer http.ResponseWriter, request *http.Request) {
	signature := request.FormValue("signature")        // get the value of signature form feild
	options := os.O_WRONLY | os.O_APPEND | os.O_CREATE // open file for writing. if it exist, append it. if not, create it
	file, err := os.OpenFile("signatures.txt", options, os.FileMode(0600))
	_, err = fmt.Fprintln(file, signature) // add the form feild contents to the file
	err = file.Close()                     // close the file
	handlers.Check(err)
	http.Redirect(writer, request, "/guestbook", http.StatusFound)
}

func main() {
	fmt.Println("🚀 Server listening on localhost:8080")
	http.HandleFunc("/guestbook", veiwHandler)
	http.HandleFunc("/guestbook/new", newHandler)
	http.HandleFunc("/guestbook/create", createHandler)
	http.ListenAndServe("localhost:8080", nil)

}
