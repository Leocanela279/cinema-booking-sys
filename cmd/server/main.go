package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Leocanela279/cinema-booking-sys/internal/database"
	"github.com/Leocanela279/cinema-booking-sys/internal/handlers"
	"github.com/Leocanela279/cinema-booking-sys/internal/services"
	"github.com/Leocanela279/cinema-booking-sys/internal/stores"
)

func main() {

	db, err := database.Connect()

	if err != nil {
		log.Fatalf("database connection error %v: ", err)
	}

	defer db.Close()

	err = database.Migrate(db)

	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	movieStore := stores.NewMovieStore(db)
	movieService := services.NewMovieService(movieStore)
	movieHandler := handlers.NewMovieHandler(movieService)

	mux.HandleFunc("POST /movies", movieHandler.CreateMovie)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})

	fmt.Println("server running on port 3000")
	http.ListenAndServe(":3000", mux)

}
