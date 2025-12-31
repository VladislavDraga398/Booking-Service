package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/VladislavDraga398/booking-service/internal/config"

	myhttp "github.com/VladislavDraga398/booking-service/internal/http"

	"github.com/VladislavDraga398/booking-service/internal/postgres"

	st "github.com/VladislavDraga398/booking-service/internal/storage/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := postgres.Open(cfg.DBDSN)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer db.Close()

	userRepo := st.NewUserRepository(db)
	resourceRepo := st.NewResourceRepository(db)
	bookingRepo := st.NewBookingRepository(db)

	r := chi.NewRouter()
	myhttp.RegisterRoutes(r, userRepo, resourceRepo, bookingRepo)

	log.Printf("listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
