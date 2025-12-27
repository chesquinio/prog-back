package http

import (
	"github.com/go-chi/chi/v5"
)

// Handler es el struct que contiene los casos de uso
// y maneja las peticiones HTTP
type Handler struct {
	// Aquí se inyectan los usecases
	// ejemplo: userUseCase usecase.UserUseCase
}

// NewHandler crea una nueva instancia del handler
func NewHandler() *Handler {
	return &Handler{
		// Inyectar usecases aquí
	}
}

// Routes configura las rutas del handler
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()

	// Ejemplo de ruta:
	// r.Post("/users", h.CreateUser)
	// r.Get("/users/{id}", h.GetUser)

	return r
}

// Ejemplo de handler method:
// func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
//     // 1. Parse request
//     // 2. Call usecase
//     // 3. Return response
// }
