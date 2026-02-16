package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// ------------------------------------------
// GOROUTINES & CHANNELS
// ------------------------------------------

func a() {
	for i := 0; i < 50; i++ {
		fmt.Print("a")
	}
}

func b() {
	for i := 0; i < 50; i++ {
		fmt.Print("b")
	}
}

type Page struct {
	URL  string
	Size int
}

func responseSize(url string, channel chan Page) {
	fmt.Println("Getting", url)
	response, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	// return len(body)
	channel <- Page{URL: url, Size: len(body)}

}

func greeting(myChannel chan string) {
	myChannel <- "hi"
}

func abc(channel chan string) {
	channel <- "a"
	channel <- "b"
	channel <- "c"
}

func def(channel chan string) {
	channel <- "d"
	channel <- "e"
	channel <- "f"
}

func reportNap(name string, delay int) {
	for i := 0; i < delay; i++ {
		fmt.Println(name, "sleeping")
		time.Sleep(1 * time.Second)
	}
	fmt.Println(name, "wakes up!")
}

func send(ch chan string) {
	reportNap("sending goroutine", 2)
	fmt.Println("*** sending value 1 ***")
	ch <- "a"
	fmt.Println("*** sending value 2 ***")
	ch <- "b"
}

func main() {
	// go responseSize("https://golang.org/")
	// go responseSize("https://react.dev")
	// go responseSize("https://devdocs.io/")
	// time.Sleep(5 * time.Second)
	pages := make(chan Page)
	urls := []string{"https://golang.org", "https://fast.com", "https://devdocs.io"}

	for _, url := range urls {
		go responseSize(url, pages)
	}

	for i := 0; i < len(urls); i++ {
		page := <-pages
		fmt.Printf("%s: %d\n", page.URL, page.Size)
	}

	// go a()
	// go b()
	// time.Sleep(time.Second) // Pause the main goroutine for 1 second
	// fmt.Println("End main()")

	fmt.Println("--- channels ---")
	// var myChannel chan float64
	// myChannel = make(chan float64)

	// myChannel := make(chan string)
	// myChannel <- "hi"
	// go greeting(myChannel)
	// fmt.Println(<-myChannel)

	// channel1 := make(chan string)
	// channel2 := make(chan string)
	// go abc(channel1)
	// go def(channel2)
	// fmt.Println(<-channel1)
	// fmt.Println(<-channel2)
	// fmt.Println(<-channel1)
	// fmt.Println(<-channel2)
	// fmt.Println(<-channel1)
	// fmt.Println(<-channel2)
	fmt.Println()

	fmt.Println("--- sending & receiving goroutines ---")
	// ch := make(chan string)
	// go send(ch)
	// reportNap("receiving goroutine", 5)
	// fmt.Println(<-ch)
	// fmt.Println(<-ch)

}
