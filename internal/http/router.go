package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/VladislavDraga398/booking-service/internal/domain/booking"
	"github.com/VladislavDraga398/booking-service/internal/domain/resource"
	"github.com/VladislavDraga398/booking-service/internal/domain/user"
	"github.com/VladislavDraga398/booking-service/internal/http/handlers"
	"github.com/VladislavDraga398/booking-service/internal/http/middleware"
)

func RegisterRoutes(r chi.Router, users user.Repository, resources resource.Repository, bookings booking.Repository) {
	// простой healthcheck для мониторинга/проверок
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	uh := handlers.NewUserHandler(users)
	rh := handlers.NewResourceHandler(resources)
	bh := handlers.NewBookingHandler(bookings, resources)

	r.Route("/api/v1", func(api chi.Router) {
		// Создание пользователя делаем без авторизации, чтобы получить UUID и дальше использовать X-User-ID.
		api.Post("/users", uh.Create)

		// Всё остальное защищаем заголовком X-User-ID.
		api.Group(func(priv chi.Router) {
			// Оставляем имя middleware как в твоём проекте (WithUserid).
			priv.Use(middleware.WithUserid)

			// Resources
			priv.Get("/resources", rh.List)
			priv.Post("/resources", rh.Create)
			priv.Get("/resources/{id}", rh.Get)
			priv.Get("/resources/{id}/slots", bh.SuggestSlots)

			// Bookings
			priv.Post("/bookings", bh.Create)
			priv.Get("/bookings", bh.List)
			priv.Get("/bookings/{id}", bh.Get)
			priv.Get("/resources/{id}/bookings", bh.ListByResource) // список броней ресурса
			priv.Patch("/bookings/{id}/cancel", bh.Cancel)          // отмена брони
		})
	})
}
