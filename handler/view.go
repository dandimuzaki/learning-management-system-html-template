package handler

// import (
// 	"net/http"
// 	"session-17/model"
// 	"strconv"
// 	"strings"
// 	"time"
// )

// type Display struct {
// 	model.User
// 	Year int
// }

// func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) (*model.User, error) {
// 	// get cookie
// 	c, err := r.Cookie("session")
// 	if err != nil {
// 		http.Redirect(w, r, "/page401", http.StatusSeeOther)
// 		return nil, err
// 	}

// 	// get user id
// 	idStr := strings.TrimPrefix(c.Value, "lumos-")
// 	userID, err := strconv.Atoi(idStr)
// 	if err != nil {
// 		http.Error(w, "Invalid user ID", http.StatusBadRequest)
// 		return nil, err
// 	}

// 	// get user
// 	user, err := h.UserHandler.UserService.GetUserByID(userID)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return nil, err
// 	}

// 	return &user, nil
// }

// func (h *Handler) HomeView(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")

// 	user, _ := h.GetUserByID(w,r)

// 	view := Display{
// 		User: *user,
// 		Year: time.Now().Year(),
// 	}

// 	if err := h.Templates.ExecuteTemplate(w, "home", view); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 	}
// }

// func (h *Handler) AssignmentView(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")

// 	user, _ := h.GetUserByID(w,r)

// 	view := Display{
// 		User: *user,
// 		Year: time.Now().Year(),
// 	}

// 	if err := h.Templates.ExecuteTemplate(w, "assignment", view); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 	}
// }

// func (h *Handler) SubmitView(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 	user, _ := h.GetUserByID(w,r)

// 	view := Display{
// 		User: *user,
// 		Year: time.Now().Year(),
// 	}

// 	if err := h.Templates.ExecuteTemplate(w, "submission_form", view); err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 	}
// }