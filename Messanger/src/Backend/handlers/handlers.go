package handlers

import (
	"database/sql"
	db "Messanger/src/Backend/database"
	model "Messanger/src/Backend/models"
	service "Messanger/src/Backend/services"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

//Функция проверки состояния
func HealthCheck(c *gin.Context){
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time": time.Now().Format(time.RFC3339),
	})
}

// Проверка токена и получение ID текущего пользователя
func authUserID(c *gin.Context) (int, bool) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Токен не предоставлен"})
		return 0, false
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := service.ValidateToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Невалидный токен"})
		return 0, false
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Невалидный токен"})
		return 0, false
	}

	return int(userID), true
}

// Формирование ответа с данными профиля
func userProfileResponse(user model.User) gin.H {
	return gin.H{
		"id":         user.ID,
		"nickname":   user.NickName,
		"first_name": user.FirstName,
		"sur_name":   user.SurName,
		"avatar":     user.Avatar,
		"birthDate":  user.BirthDate,
		"status":     user.Status,
		"last_seen":  user.LastSeen,
		"is_online":  service.IsOnline(user),
	}
}

// Получение списка всех пользователей
func GetUsers(c *gin.Context) {
	users, err := db.GetAllUsers()
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, users)
}

// Регистрация нового пользователя
func Register(c *gin.Context) {
	var input model.Register

	if err := c.ShouldBindJSON(&input); err != nil {
		service.ConsoleError(err)
		c.JSON(400, gin.H{"error": "неверный формат данных"})
		return
	}

	if strings.TrimSpace(input.NickName) == "" {
		c.JSON(400, gin.H{"error": "Поле для никнейма пустое"})
		return
	}

	if input.BirthDate == "" {
		c.JSON(400, gin.H{"error": "Укажите дату рождения"})
		return
	}

	birthTime, parseErr := time.Parse("2006-01-02", input.BirthDate)
	if parseErr != nil {
		c.JSON(400, gin.H{"error": "Неверный формат даты"})
		return
	}

	year := birthTime.Year()
	if year < 1930 || year > 2012 {
		c.JSON(400, gin.H{"error": "Некорректная дата рождения"})
		return
	}

	var exists bool
	err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE nickname = $1)", input.NickName).Scan(&exists)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(500, gin.H{"error": "ошибка базы данных"})
		return
	}
	if exists {
		c.JSON(409, gin.H{"error": "никнейм уже занят"})
		return
	}

	hash, err := service.HashPassword(input.Password)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(500, gin.H{"error": "не удалось захешировать пароль"})
		return
	}

	newID, err := db.InsertUser(model.User{
		NickName:     input.NickName,
		PasswordHash: string(hash),
		Avatar:       input.Avatar,
		FirstName:    input.FirstName,
		SurName:      input.SurName,
		BirthDate:    input.BirthDate,
	})

	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось сохранить пользователя"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "пользователь создан", "id": newID})
}

// Функция авторизации пользователя
func LogIn(c *gin.Context) {
	var input model.Register

	if err := c.ShouldBindJSON(&input); err != nil {
		service.ConsoleError(err)
		c.JSON(400, gin.H{"error": "неверный формат данных"})
		return
	}

	var userID int
	var passwordHash string

	err := db.DB.QueryRow("SELECT id, password_hash FROM users WHERE nickname = $1", input.NickName).Scan(&userID, &passwordHash)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
		return
	}

	err = service.CheckPassword(input.Password, passwordHash)
	if err != nil {
		c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
		return
	}

	token, err := service.GenerateToken(userID, input.NickName)
	if err != nil {
		c.JSON(500, gin.H{"error": "ошибка генерации токена"})
		return
	}

	c.JSON(200, gin.H{
		"token": token,
		"user": gin.H{
			"id":       userID,
			"nickname": input.NickName,
		},
	})
}

// Функция получения профиля
func GetProfile(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	db.UpdateLastSeen(userID)

	var user model.User
	err := db.DB.QueryRow(
		"SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users WHERE id = $1",
		userID,
	).Scan(&user.ID, &user.NickName, &user.FirstName, &user.SurName, &user.Avatar, &user.BirthDate, &user.Status, &user.LastSeen)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка базы данных"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userProfileResponse(user)})
}

// Функция обновления данных о юзере
func UpdateProfile(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	var input model.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат данных"})
		return
	}

	_, err := db.DB.Exec(
		"UPDATE users SET nickname = $1, firstname = $2, surname = $3, avatar_url = $4, birthdate = $5, status = $6 WHERE id = $7",
		input.NickName, input.FirstName, input.SurName, input.Avatar, input.BirthDate, input.Status, userID,
	)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка обновления"})
		return
	}

	var updatedUser model.User
	err = db.DB.QueryRow(
		"SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users WHERE id = $1",
		userID,
	).Scan(&updatedUser.ID, &updatedUser.NickName, &updatedUser.FirstName, &updatedUser.SurName, &updatedUser.Avatar, &updatedUser.BirthDate, &updatedUser.Status, &updatedUser.LastSeen)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка получения обновленных данных"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": updatedUser})
}

//Получение сообщений
func GetMessages(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	partnerIDStr := c.Query("partner_id")
	if partnerIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "не указан partner_id"})
		return
	}

	partnerID, err := strconv.Atoi(partnerIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат partner_id"})
		return
	}

	messages, err := db.GetMessages(userID, partnerID)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка загрузки сообщений"})
		return
	}
	if messages == nil {
		messages = []model.Message{}
	}

	var partner model.User
	err = db.DB.QueryRow(
		"SELECT id, nickname, firstname, surname, avatar_url, last_seen FROM users WHERE id = $1",
		partnerID,
	).Scan(&partner.ID, &partner.NickName, &partner.FirstName, &partner.SurName, &partner.Avatar, &partner.LastSeen)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusOK, gin.H{"messages": messages})
			return
		}
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка загрузки пользователя"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
		"partner": gin.H{
			"id":         partner.ID,
			"nickname":   partner.NickName,
			"first_name": partner.FirstName,
			"sur_name":   partner.SurName,
			"avatar":     partner.Avatar,
			"is_online":  service.IsOnline(partner),
			"last_seen":  partner.LastSeen,
		},
	})
}

// Отправка сообщений
func SendMessage(c *gin.Context) {
	fromUserID, ok := authUserID(c)
	if !ok {
		return
	}

	var input struct {
		ToUserID int    `json:"to_user_id"`
		Text     string `json:"message"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат данных"})
		return
	}

	if input.ToUserID == 0 || strings.TrimSpace(input.Text) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "укажите получателя и текст"})
		return
	}

	if err := db.SendMessage(fromUserID, input.ToUserID, input.Text); err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка отправки"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Получение списка чатов
func HandleGetChatList(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	chats, err := db.GetChatList(userID)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка получения списка чатов"})
		return
	}

	c.JSON(http.StatusOK, chats)
}

// Поиск пользователя
func SearchUsers(c *gin.Context) {
	search := c.Query("search")
	if search == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "укажите поисковый запрос"})
		return
	}

	rows, err := db.DB.Query(
		"SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE nickname ILIKE $1 LIMIT 20",
		"%"+search+"%",
	)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка поиска"})
		return
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.NickName, &u.FirstName, &u.SurName, &u.Avatar)
		if err != nil {
			continue
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}

// Создание нового чата с пользователями
func GetOrCreateChat(c *gin.Context) {
	currentUserID, ok := authUserID(c)
	if !ok {
		return
	}

	partnerID, err := strconv.Atoi(c.Query("partner_id"))
	if err != nil || partnerID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID собеседника"})
		return
	}

	var chatExists bool
	err = db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM messages
			WHERE (from_user_id = $1 AND to_user_id = $2)
			   OR (from_user_id = $2 AND to_user_id = $1)
			LIMIT 1
		)
	`, currentUserID, partnerID).Scan(&chatExists)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка проверки чата"})
		return
	}

	var partner model.User
	err = db.DB.QueryRow(
		"SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE id = $1",
		partnerID,
	).Scan(&partner.ID, &partner.NickName, &partner.FirstName, &partner.SurName, &partner.Avatar)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"partner_id":  partner.ID,
		"nickname":    partner.NickName,
		"first_name":  partner.FirstName,
		"sur_name":    partner.SurName,
		"avatar":      partner.Avatar,
		"is_new_chat": !chatExists,
	})
}

// Пометка сообщений прочитанными
func MarkMessagesAsRead(c *gin.Context) {
	userID, ok := authUserID(c)
	if !ok {
		return
	}

	partnerID, err := strconv.Atoi(c.Query("partner_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный partner_id"})
		return
	}

	_, err = db.DB.Exec(
		"UPDATE messages SET is_read = TRUE WHERE from_user_id = $1 AND to_user_id = $2 AND is_read = FALSE",
		partnerID, userID,
	)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка обновления"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Получение профиля другого пользователя по ID
func GetUserProfile(c *gin.Context) {
	// Проверяем токен (чтобы убедиться, что запрос авторизован)
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(401, gin.H{"error": "Вы потеряли где-то токен. Ищите..."})
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	_, err := service.ValidateToken(tokenString)
	if err != nil {
		c.JSON(401, gin.H{"error": "невалидный токен брат"})
		return
	}

	// Получаем ID пользователя из URL
	userIDStr := c.Param("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "неверный формат ID"})
		return
	}

	// Загружаем данные пользователя из БД
	var user model.User
	err = db.DB.QueryRow(
		"SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users WHERE id = $1",
		userID,
	).Scan(&user.ID, &user.NickName, &user.FirstName, &user.SurName, &user.Avatar, &user.BirthDate, &user.Status, &user.LastSeen)

	if err != nil {
		service.ConsoleError(err)
		c.JSON(404, gin.H{"error": "пользователь не найден"})
		return
	}

	isOnline := service.IsOnline(user)

	c.JSON(200, gin.H{
		"user": gin.H{
			"id":         user.ID,
			"nickname":   user.NickName,
			"first_name": user.FirstName,
			"sur_name":   user.SurName,
			"avatar":     user.Avatar,
			"birthDate":  user.BirthDate,
			"status":     user.Status,
			"last_seen":  user.LastSeen,
			"is_online":  isOnline,
		},
	})
}

//Получение рандомного юзера (чтобы было проще найти новых пользователей)
func GetRandomUsers(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Тюти токена брат"})
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := service.ValidateToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "невалидный токен брат"})
		return
	}

	currentUserID := int(claims["user_id"].(float64))

	// Запрашиваем 5 случайных пользователей, исключая текущего
	rows, err := db.DB.Query(
		"SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE id != $1 ORDER BY RANDOM() LIMIT 5",
		currentUserID,
	)
	if err != nil {
		service.ConsoleError(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка базы данных"})
		return
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.NickName, &u.FirstName, &u.SurName, &u.Avatar)
		if err != nil {
			continue
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, users)
}