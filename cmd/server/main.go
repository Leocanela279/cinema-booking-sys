package main

import (
	"log"

	"github.com/Leocanela279/cinema-booking-sys/internal/database"
	"github.com/Leocanela279/cinema-booking-sys/internal/handlers"
	"github.com/Leocanela279/cinema-booking-sys/internal/services"
	"github.com/Leocanela279/cinema-booking-sys/internal/stores"
	"github.com/gin-gonic/gin"
)

func main() {

	//gin-gonic
	router := gin.Default()

	db, err := database.Connect()

	if err != nil {
		log.Fatalf("database connection error %v: ", err)
	}

	defer db.Close()

	err = database.Migrate(db)

	if err != nil {
		log.Fatal(err)
	}

	// net/http
	//mux := http.NewServeMux()

	/*mux.HandleFunc("POST /movies", movieHandler.CreateMovie)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	http.ListenAndServe(":3000", mux)*/

	movieStore := stores.NewMovieStore(db)
	movieService := services.NewMovieService(movieStore)
	movieHandler := handlers.NewMovieHandler(movieService)

	router.POST("/movies", movieHandler.CreateMovie)
	router.GET("/movies", movieHandler.GetAllMovies)
	router.GET("/movies/:id", movieHandler.GetByID)

	router.Run(":3000")
}
