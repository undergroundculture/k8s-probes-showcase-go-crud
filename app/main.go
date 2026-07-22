package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	log.Println("doing initialization")
	time.Sleep(time.Second * 15)
	log.Println("initialization done")

	http.HandleFunc("/startup", func(w http.ResponseWriter, r *http.Request) {
		log.Println("startup route called")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/liveness", func(w http.ResponseWriter, r *http.Request) {
		log.Println("liveness route called")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/readiness", func(w http.ResponseWriter, r *http.Request) {
		log.Println("readiness route called")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	http.ListenAndServe(":8080", nil)
}

func ok(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
}

func fail(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprint(w, "error")
}
