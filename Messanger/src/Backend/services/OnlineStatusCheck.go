package services

import (
	"time"
	model "Messanger/src/Backend/models"
)

// Проверка онлайна пользователя
func IsOnline(u model.User) bool {
    if u.LastSeen.IsZero() {
        return false
    }
    
    return time.Since(u.LastSeen) < 5*time.Minute
}