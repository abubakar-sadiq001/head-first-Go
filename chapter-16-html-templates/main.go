package main

import (
	"fmt"
	"log"
	"os"
	"text/template"
)

// ------------------------------------------
// HTML TEMPLATES
// ------------------------------------------

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func executeTemplate(text string, data interface{}) {
	tmpl, err := template.New("test").Parse(text)
	check(err)
	tmpl.Execute(os.Stdout, data)
}

type Part struct {
	Name  string
	Count int
}

type Subscriber struct {
	Name   string
	Rate   float64
	Active bool
}

func main() {
	// templateText := "Template start\nAction: {{.}}\n Template end\n"
	// tmpl, err := template.New("test").Parse(templateText)
	// check(err)
	// err = tmpl.Execute(os.Stdout, "ABC")
	// check(err)
	// err = tmpl.Execute(os.Stdout, 42)
	// check(err)
	// err = tmpl.Execute(os.Stdout, true)
	// check(err)

	fmt.Println("--- Repeating parts of a template with “if” actions ---")
	// executeTemplate("Start {{if .}} Dot is true!{{end}} finish\n", true)
	// executeTemplate("Start {{if .}} Dot is true!{{end}} finish\n", false)

	fmt.Println("--- Repeating parts of a template with “range” actions ---")
	// templateText := "Before loop: {{.}}\n{{range .}}In loop: {{.}}\n{{end}}\nAfter loop: {{.}}\n"
	// executeTemplate(templateText, []string{"do", "re", "mi"})
	// templateText = "Prices:\n{{range .}} {{.}}\n{{end}}\n"
	// executeTemplate(templateText, [3]float64{87.7, 97.5, 78.7})

	fmt.Println("--- Inserting struct fields into a template with actions ---")
	templateText := "Name: {{.Name}}\nCount: {{.Count}}\n"
	executeTemplate(templateText, Part{Name: "John", Count: 5})
	executeTemplate(templateText, Part{Name: "Alice", Count: 2})

	templateText = "Name: {{.Name}}\n{{if .Active}}Rate: ${{.Rate}}\n{{end}}"
	subscriber := Subscriber{Name: "Aman Singh", Rate: 4.99, Active: true}
	executeTemplate(templateText, subscriber)
	subscriber = Subscriber{Name: "Joy Carr", Rate: 5.99, Active: false}
	executeTemplate(templateText, subscriber)
}
