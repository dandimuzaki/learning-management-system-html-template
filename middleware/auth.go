package middleware

import (
	"net/http"
	"session-17/handler"
	"strconv"
	"strings"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil {
			http.Redirect(w, r, "/page401", http.StatusSeeOther)
			return
		}

		if c.Value == "" {
			http.Redirect(w, r, "/page401", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func PermissionMiddleware(requiredRole string, handler handler.UserHandler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// get cookie
			c, err := r.Cookie("session")
			if err != nil {
				http.Redirect(w, r, "/page401", http.StatusSeeOther)
				return
			}

			// get user id
			idStr := strings.TrimPrefix(c.Value, "lumos-")
			userID, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid user ID", http.StatusBadRequest)
				return
			}

			// get user
			user, err := handler.UserService.GetUserByID(userID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// check user role
			if user.Role != requiredRole {
				http.Redirect(w, r, "/page403", http.StatusSeeOther)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}