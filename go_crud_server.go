package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isdn     string    `json:"isdn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

var movies []Movie

func main() {
	r := mux.NewRouter()

	movies = append(movies,
		Movie{ID: "1", Isdn: "23", Title: "One", Director: &Director{
			FirstName: "John",
			LastName:  "Doe",
		}},
		Movie{ID: "2", Isdn: "213", Title: "Two", Director: &Director{
			FirstName: "Crazy",
			LastName:  "Mike",
		}},
	)

	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Start client_requests on port: 8080")
	log.Fatal(http.ListenAndServe(":8080", r))

}

func updateMovie(writer http.ResponseWriter, request *http.Request) {
	writer.
		Header().
		Set("Content-Type", "application/json")
	params := mux.Vars(request)
	for i, item := range movies {
		if item.ID == params["id"] {
			movies = append(movies[:i], movies[i+1:]...)
			var movie Movie
			_ = json.NewDecoder(request.Body).Decode(&movie)
			movie.ID = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(writer).Encode(movie)
		}
	}
}

func createMovie(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	var movie Movie
	_ = json.NewDecoder(request.Body).Decode(&movie)
	movie.ID = strconv.Itoa(rand.Intn(10000000000000000))
	movies = append(movies, movie)
	json.NewEncoder(writer).Encode(movie)
}

func getMovie(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	params := mux.Vars(request)
	for _, item := range movies {
		if item.ID == params["id"] {
			err := json.NewEncoder(writer).Encode(movies)
			if err != nil {
				return
			}
			return
		}
	}
}

func deleteMovie(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	params := mux.Vars(request)
	for i, item := range movies {

		if item.ID == params["id"] {
			movies = append(movies[:i], movies[i+1:]...)
			break
		}

	}
	json.NewEncoder(writer).Encode(movies)
}

func getMovies(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(writer).Encode(movies)
	if err != nil {
		return
	}

}
