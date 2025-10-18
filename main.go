package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

type Counter struct {
	count int
}

var counter = Counter{count: 10}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	component := home(counter.count)
	component.Render(context.Background(), w)
}

func increaseCount(w http.ResponseWriter, r *http.Request) {
	counter.count += 1
	fmt.Fprint(w, counter.count)
}

func decreaseCount(w http.ResponseWriter, r *http.Request) {
	counter.count -= 1
	fmt.Fprint(w, counter.count)
}

func resetCount(w http.ResponseWriter, r *http.Request) {
	counter.count = 0
	fmt.Fprint(w, counter.count)
}

const port = ":3000"

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/counter/increase", increaseCount)
	http.HandleFunc("/api/counter/decrease", decreaseCount)
	http.HandleFunc("/api/counter/reset", resetCount)

	fmt.Printf("Running server on port %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
