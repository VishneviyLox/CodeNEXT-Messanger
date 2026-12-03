package models

import "time"

//Модель сообщения
type Message struct {
    ID          int       `json:"id"`
    FromUserID  int       `json:"from_user_id"`
    ToUserID    int       `json:"to_user_id"`
    Text        string    `json:"message"`
    CreatedAt   time.Time `json:"date"`
    IsRead      bool      `json:"readed"`
}

// Модель для создания сообщения
type CreateMessage struct {
    FromUserID int    `json:"from_user_id"`
    ToUserID   int    `json:"to_user_id"`
    Text       string `json:"message"`
}