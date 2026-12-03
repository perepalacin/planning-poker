package main

import (
	"context"
	"fmt"
	"net/http"
	"uuid"

	"github.com/perepalacin/internal/data"
)

type contextKey string

const userContextKey contextKey = "authenticatedUser"

func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				err := fmt.Errorf("%s", err)
				app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, err.Error(), err)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (app *application) getCurrentUser(r *http.Request) (data.User, bool) {
	cookie, err := r.Cookie("user_id")
	if err != nil {
		return data.User{}, false
	}

	userId, err := uuid.Parse(cookie.Value)
	if err != nil {
		return data.User{}, false
	}

	user, ok := app.usersDatabase.FindById(userId.String())
	if !ok {
		return data.User{}, false
	}

	return user, true
}

func (app *application) requireAuthenticatedUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := app.getCurrentUser(r)

		if !ok {
			http.SetCookie(w, &http.Cookie{
				Name:     "user_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})

			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (app *application) requiresUnauthenticatedUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := app.getCurrentUser(r)
		if ok {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("HX-Redirect", "/rooms")
			w.WriteHeader(http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
