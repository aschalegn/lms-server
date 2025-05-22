package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"teching_platform/api/db"
	internals "teching_platform/internal"
	"teching_platform/models"
)

func AuthUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("x-api-key")
		tokens := strings.Split(token, " ")
		if len(tokens) < 2 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tokenStr := tokens[1]
		role := r.URL.Query().Get("role")
		email, err := internals.ParseJwt(tokenStr)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		student := models.Student{}
		instructor := models.Instructor{}
		var user interface{}
		switch role {
		case "student":
			err = db.DB.Model(student).Where("email=?", email).First(&student).Error
			if err != nil {
				fmt.Println(err)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			user = student
		case "instructor":
			err = db.DB.Model(instructor).Where("email=?", email).First(&instructor).Error
			if err != nil {
				fmt.Println(err)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			user = instructor
		}
		ctx := context.WithValue(r.Context(), "currentUser", user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
