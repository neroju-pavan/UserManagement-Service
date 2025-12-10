package handler

import (
	"encoding/json"
	"log"
	"net/http"

	requests "gateway/models/user"
	"gateway/service"
	utils "gateway/utils/helpers"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req requests.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.userService.CreateUser(r.Context(), req)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, map[string]string{"message": "user created"})
}

func (h *UserHandler) GetUserById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "Id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing Id")
		return
	}

	user, err := h.userService.GetUserById(r.Context(), id)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}

func (h *UserHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	email := chi.URLParam(r, "email")
	if email == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing email")
		return
	}

	user, err := h.userService.GetUserByEmail(r.Context(), email)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}

func (h *UserHandler) CheckUsernameHandler(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	log.Println("hi")
	if username == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing username")
		return
	}

	exists, err := h.userService.CheckUsername(r.Context(), username)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]bool{"exists": exists})
}

func (h *UserHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	if username == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing username")
		return
	}

	user, err := h.userService.GetUserByUsername(r.Context(), username)
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, user)
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, next, err := h.userService.GetAllUsers(r.Context())
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]any{
		"users":       users,
		"next_cursor": next,
	})
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "Id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing Id")
		return
	}

	var req requests.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.userService.UpdateUser(r.Context(), id, req)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "user updated"})
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "Id")
	if id == "" {
		utils.RespondError(w, http.StatusBadRequest, "missing Id")
		return
	}

	err := h.userService.DeleteUser(r.Context(), id)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusOK, map[string]string{"message": "user deleted"})
}

// func (h *UserHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
// 	id := chi.URLParam(r, "Id")
// 	if id == "" {
// 		utils.RespondError(w, http.StatusBadRequest, "missing Id")
// 		return
// 	}

// 	var req requests.PatchUserRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		utils.RespondError(w, http.StatusBadRequest, "invalid request body")
// 		return
// 	}

// 	if err := req.Validate(); err != nil {
// 		utils.RespondError(w, http.StatusBadRequest, err.Error())
// 		return
// 	}

// 	user, err := h.userService.PatchUser(r.Context(), id, req)
// 	if err != nil {
// 		utils.RespondError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	utils.RespondJSON(w, http.StatusOK, user)
// }
