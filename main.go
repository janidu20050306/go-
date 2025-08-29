package main

import (
    "fmt"
	"log"
	"net/http"
)

func formHandler(W http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		return
	}
	fmt.Fprintf(W, "post request successful")
	name := r.FormValue("name")
	address := r.FormValue("address")
	fmt.Fprintf(W, "name=%s\n", name)
	fmt.Fprintf(W, "address=%s\n", address)
}



func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path !="/hello "{
		http.Error(w,"error not found",http.StatusNotFound)
	return
	}
	if r.Method !="get"{
		http.Error(w,"method is not suport",http.StatusNotFound)
		return
	}
	fmt.Fprintf(w,"hello!")
}

func main(){
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))
	log.Fatal(http.ListenAndServe(":8080", nil))
	http.HandleFunc("/hello", helloHandler)

	fmt.Println("Server started at :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
