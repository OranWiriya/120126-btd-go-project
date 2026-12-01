package main

import "net/http"

type Bakery struct {
	BakeryID   int     `json:"bakeryId"`
	BakeryName string  `json:"bakeryName"`
	Price      float64 `json:"price"`
	BestBefore string  `json:"BestBefore"`
}

var bakeryList []Bakery

func enableCorsMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow_Origin", "*")
		w.Header().Add("Access-Control-Allow_Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Add("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Authorization, X-Requested-With")
		handler.ServeHTTP(w, r)

	})
}

func main() {
	http.ListenAndServe("5050", nil)
}
