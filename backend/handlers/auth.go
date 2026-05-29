package handlers

import (
	"encoding/json"
	"io"
	"livestream/auth"
	"livestream/database"
	"livestream/models"
	"livestream/utils"
	"net/http"
)

func SignupHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Error al leer el cuerpo de la petición")
		return
	}

	var req models.SignupRequest
	if err := json.Unmarshal(body, &req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if req.Nombre == "" || req.Email == "" || req.Password == "" {
		utils.SendError(w, http.StatusBadRequest, "Todos los campos son requeridos")
		return
	}

	exists, err := database.EmailExists(req.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error al verificar el email")
		return
	}
	if exists {
		utils.SendError(w, http.StatusConflict, "El email ya está registrado")
		return
	}

	if err := database.CreateUser(req.Nombre, req.Email, req.Password); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error al crear usuario")
		return
	}

	user, err := database.GetUserByEmail(req.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error al obtener el usuario")
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error al generar el token")
		return
	}

	utils.SendSuccess(w, http.StatusCreated, models.AuthResponse{
		Success: true,
		Token:   token,
		Message: "Usuario creado exitosamente",
	})
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Error al leer el cuerpo de la petición")
		return
	}

	var req models.LoginRequest
	if err := json.Unmarshal(body, &req); err != nil {
		utils.SendError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	if req.Email == "" || req.Password == "" {
		utils.SendError(w, http.StatusBadRequest, "Email y contraseña requeridos")
		return
	}

	user, err := database.GetUserByEmail(req.Email)
	if err != nil {
		utils.SendError(w, http.StatusUnauthorized, "Email o contraseña incorrectos")
		return
	}

	if !database.VerifyPassword(user.Password, req.Password) {
		utils.SendError(w, http.StatusUnauthorized, "Email o contraseña incorrectos")
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Email)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error al generar el token")
		return
	}

	utils.SendSuccess(w, http.StatusOK, models.AuthResponse{
		Success: true,
		Token:   token,
		Message: "Login exitoso",
	})
}
