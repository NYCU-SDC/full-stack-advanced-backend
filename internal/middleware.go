package internal

import (
	"fmt"
	"net/http"
	"slices"
)

func ExampleMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 在處理請求前執行邏輯 (如 Log)
		fmt.Println("Before request")

		// 2. 調用下一個 Handler
		next.ServeHTTP(w, r)

		// 3. 在處理請求後執行邏輯 (如 Response 處理)
		fmt.Println("After request")
	}
}

func CORSMiddleware(next http.HandlerFunc, allowOrigin []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}

		if slices.Contains(allowOrigin, "*") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else if slices.Contains(allowOrigin, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			http.Error(w, "CORS not allowed", http.StatusForbidden)
			return
		}

		// handle preflight
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func RecoveryMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("Recovered from panic:", err)
				ResponseWithError(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	}
}
