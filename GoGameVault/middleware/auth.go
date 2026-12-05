package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore(
	[]byte("gamevault-secret-key-change-this-later"),
)

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := Store.Get(r, "gamevault-session")
		if err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		userID := session.Values["user_id"]

		if userID == nil {
			http.Error(w, "Необходимо войти в аккаунт", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := Store.Get(r, "gamevault-session")
		if err != nil {
			http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
			return
		}

		role := session.Values["role"]

		if role != "admin" {
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
