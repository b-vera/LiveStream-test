package main

import (
	"fmt"
	"livestream/database"
	"livestream/handlers"
	"livestream/middleware"
	"net/http"
	"os"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./users.db"
	}

	if err := database.InitDB(dbPath); err != nil {
		fmt.Println("Error inicializando BD:", err)
		return
	}
	defer database.Close()

	handlers.InitStream()

	http.HandleFunc("/", middleware.Cors(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok"}`)
	}))
	http.HandleFunc("/api/signup", middleware.Cors(handlers.SignupHandler))
	http.HandleFunc("/api/login", middleware.Cors(handlers.LoginHandler))
	http.HandleFunc("/stream.m3u8", middleware.Cors(middleware.ProtectStream(handlers.StreamHandler)))
	http.HandleFunc("/segment", middleware.Cors(middleware.ProtectStream(handlers.SegmentHandler)))

	fmt.Println("Servidor escuchando en :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
