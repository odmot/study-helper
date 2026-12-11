package main

import (
	"fmt"
	"net/http"
	"github.com/odmot/study-helper/internal/api"
)

func main() {
	studyHelper := api.NewStudyHelper()

	r := http.NewServeMux()
	h := api.HandlerFromMux(studyHelper, r)
	s := &http.Server{
		Handler: h,
		Addr: "0.0.0.0:8080",
	}

	fmt.Println("API server starting")
	s.ListenAndServe()
}
