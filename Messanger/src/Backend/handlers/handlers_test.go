package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	db "Messanger/src/Backend/database"
	service "Messanger/src/Backend/services"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/api/allUsers", GetUsers)
	r.GET("/api/profile/me", GetProfile)
	r.GET("/api/chats", HandleGetChatList)
	r.GET("/api/messages", GetMessages)
	r.GET("/api/users", SearchUsers)
	r.GET("/api/users/:id/profile", GetUserProfile)
	r.GET("/api/chats/start", GetOrCreateChat)
	r.GET("/api/users/random", GetRandomUsers)

	r.POST("/api/register", Register)
	r.POST("/api/login", LogIn)
	r.POST("/api/messages", SendMessage)
	r.POST("/api/messages/read", MarkMessagesAsRead)

	r.PUT("/api/profile/me", UpdateProfile)

	return r
}

func setupMock(t *testing.T) sqlmock.Sqlmock {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}

	previous := db.DB
	db.DB = mockDB
	t.Cleanup(func() {
		db.DB = previous
		_ = mockDB.Close()
	})

	return mock
}

func tokenFor(t *testing.T, id int) string {
	t.Helper()

	token, err := service.GenerateToken(id, "tester")
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	return token
}

func requestJSON(r *gin.Engine, method, path string, body any, token string) *httptest.ResponseRecorder {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			panic(err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", w.Code, want, w.Body.String())
	}
}

func assertBodyContains(t *testing.T, w *httptest.ResponseRecorder, needle string) {
	t.Helper()
	if !bytes.Contains(w.Body.Bytes(), []byte(needle)) {
		t.Fatalf("body does not contain %q; body = %s", needle, w.Body.String())
	}
}

func TestRegisterValidation(t *testing.T) {
	router := newTestRouter()

	tests := []struct {
		name string
		body any
		want string
	}{
		{
			name: "malformed json",
			body: nil,
			want: "неверный формат данных",
		},
		{
			name: "empty nickname",
			body: map[string]any{"nickName": "   ", "birthDate": "1990-01-01", "password": "x"},
			want: "Поле для никнейма пустое",
		},
		{
			name: "empty birth date",
			body: map[string]any{"nickName": "neo", "password": "x"},
			want: "Укажите дату рождения",
		},
		{
			name: "invalid birth date",
			body: map[string]any{"nickName": "neo", "birthDate": "01.01.1990", "password": "x"},
			want: "Неверный формат даты",
		},
		{
			name: "too young",
			body: map[string]any{"nickName": "neo", "birthDate": "2020-01-01", "password": "x"},
			want: "Некорректная дата рождения",
		},
		{
			name: "too old",
			body: map[string]any{"nickName": "neo", "birthDate": "1900-01-01", "password": "x"},
			want: "Некорректная дата рождения",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var w *httptest.ResponseRecorder
			if tc.body == nil {
				req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader([]byte("{")))
				req.Header.Set("Content-Type", "application/json")
				w = httptest.NewRecorder()
				router.ServeHTTP(w, req)
			} else {
				w = requestJSON(router, http.MethodPost, "/api/register", tc.body, "")
			}

			assertStatus(t, w, http.StatusBadRequest)
			assertBodyContains(t, w, tc.want)
		})
	}
}

func TestRegisterSuccess(t *testing.T) {
	mock := setupMock(t)
	router := newTestRouter()

	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("neo").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("INSERT INTO users").
		WithArgs("neo", sqlmock.AnyArg(), "avatar.png", "Neo", "Anderson", "1990-01-01").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	w := requestJSON(router, http.MethodPost, "/api/register", map[string]any{
		"nickName":  "neo",
		"password":  "secret",
		"avatar":    "avatar.png",
		"firstName": "Neo",
		"surName":   "Anderson",
		"birthDate": "1990-01-01",
	}, "")

	assertStatus(t, w, http.StatusCreated)
	assertBodyContains(t, w, `"id":7`)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRegisterDuplicateNickname(t *testing.T) {
	mock := setupMock(t)
	router := newTestRouter()

	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("neo").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	w := requestJSON(router, http.MethodPost, "/api/register", map[string]any{
		"nickName":  "neo",
		"password":  "secret",
		"birthDate": "1990-01-01",
	}, "")

	assertStatus(t, w, http.StatusConflict)
	assertBodyContains(t, w, "никнейм уже занят")
}

func TestRegisterDatabaseErrors(t *testing.T) {
	t.Run("exists query fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("SELECT EXISTS").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodPost, "/api/register", map[string]any{
			"nickName": "neo", "password": "x", "birthDate": "1990-01-01",
		}, "")

		assertStatus(t, w, http.StatusInternalServerError)
	})

	t.Run("insert fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("SELECT EXISTS").
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
		mock.ExpectQuery("INSERT INTO users").WillReturnError(errors.New("insert failed"))

		w := requestJSON(router, http.MethodPost, "/api/register", map[string]any{
			"nickName": "neo", "password": "x", "birthDate": "1990-01-01",
		}, "")

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestLogInSuccess(t *testing.T) {
	mock := setupMock(t)
	router := newTestRouter()

	hash, err := service.HashPassword("secret")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	mock.ExpectQuery("SELECT id, password_hash FROM users").
		WithArgs("neo").
		WillReturnRows(sqlmock.NewRows([]string{"id", "password_hash"}).AddRow(5, string(hash)))

	w := requestJSON(router, http.MethodPost, "/api/login", map[string]any{
		"nickName": "neo",
		"password": "secret",
	}, "")

	assertStatus(t, w, http.StatusOK)
	assertBodyContains(t, w, "token")
	assertBodyContains(t, w, `"nickname":"neo"`)
}

func TestLogInFailures(t *testing.T) {
	t.Run("user not found", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("SELECT id, password_hash FROM users").
			WithArgs("ghost").
			WillReturnError(errors.New("no rows"))

		w := requestJSON(router, http.MethodPost, "/api/login", map[string]any{
			"nickName": "ghost", "password": "x",
		}, "")

		assertStatus(t, w, http.StatusUnauthorized)
		assertBodyContains(t, w, "Неверный логин или пароль")
	})

	t.Run("wrong password", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		hash, _ := service.HashPassword("secret")
		mock.ExpectQuery("SELECT id, password_hash FROM users").
			WithArgs("neo").
			WillReturnRows(sqlmock.NewRows([]string{"id", "password_hash"}).AddRow(5, string(hash)))

		w := requestJSON(router, http.MethodPost, "/api/login", map[string]any{
			"nickName": "neo", "password": "wrong",
		}, "")

		assertStatus(t, w, http.StatusUnauthorized)
		assertBodyContains(t, w, "Неверный логин или пароль")
	})

	t.Run("malformed json", func(t *testing.T) {
		router := newTestRouter()
		req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader([]byte("{")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assertStatus(t, w, http.StatusBadRequest)
	})
}

func TestProtectedEndpointsRequireToken(t *testing.T) {
	router := newTestRouter()
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/profile/me"},
		{http.MethodPut, "/api/profile/me"},
		{http.MethodGet, "/api/chats"},
		{http.MethodGet, "/api/messages?partner_id=2"},
		{http.MethodPost, "/api/messages"},
		{http.MethodPost, "/api/messages/read?partner_id=2"},
		{http.MethodGet, "/api/chats/start?partner_id=2"},
		{http.MethodGet, "/api/users/random"},
		{http.MethodGet, "/api/users/2/profile"},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := requestJSON(router, tc.method, tc.path, nil, "")
			assertStatus(t, w, http.StatusUnauthorized)
		})
	}
}

func TestProtectedEndpointsRejectInvalidToken(t *testing.T) {
	router := newTestRouter()

	w := requestJSON(router, http.MethodGet, "/api/profile/me", nil, "invalid.token.value")
	assertStatus(t, w, http.StatusUnauthorized)
	assertBodyContains(t, w, "Невалидный токен")
}

func TestGetUsers(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("SELECT id, nickname, password_hash, avatar_url, firstname, surname, birthdate, register_at FROM users").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "nickname", "password_hash", "avatar_url", "firstname", "surname", "birthdate", "register_at",
			}).AddRow(1, "neo", "hash", "a.png", "Neo", "Anderson", "1990-01-01", "2024-01-01"))

		w := requestJSON(router, http.MethodGet, "/api/allUsers", nil, "")

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"nickName":"neo"`)
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("SELECT id, nickname, password_hash").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/allUsers", nil, "")

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestGetProfile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)

		mock.ExpectExec("UPDATE users SET last_seen").
			WithArgs(1).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "nickname", "firstname", "surname", "avatar_url", "birthdate", "status", "last_seen",
			}).AddRow(1, "neo", "Neo", "Anderson", "a.png", "1990-01-01", "free", time.Now().Add(-time.Minute)))

		w := requestJSON(router, http.MethodGet, "/api/profile/me", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"is_online":true`)
		assertBodyContains(t, w, `"nickname":"neo"`)
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)

		mock.ExpectExec("UPDATE users SET last_seen").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT id, nickname, firstname").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/profile/me", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestUpdateProfile(t *testing.T) {
	validBody := map[string]any{
		"nickName":  "neo",
		"firstName": "Neo",
		"surName":   "Anderson",
		"avatar":    "a.png",
		"birthDate": "1990-01-01",
		"status":    "free",
	}

	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)

		mock.ExpectExec("UPDATE users SET nickname").
			WithArgs("neo", "Neo", "Anderson", "a.png", "1990-01-01", "free", 1).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "nickname", "firstname", "surname", "avatar_url", "birthdate", "status", "last_seen",
			}).AddRow(1, "neo", "Neo", "Anderson", "a.png", "1990-01-01", "free", time.Now()))

		w := requestJSON(router, http.MethodPut, "/api/profile/me", validBody, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"status":"free"`)
	})

	t.Run("update fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("UPDATE users SET nickname").WillReturnError(errors.New("update failed"))

		w := requestJSON(router, http.MethodPut, "/api/profile/me", validBody, token)

		assertStatus(t, w, http.StatusInternalServerError)
		assertBodyContains(t, w, "ошибка обновления")
	})

	t.Run("select after update fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("UPDATE users SET nickname").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery("SELECT id, nickname, firstname").WillReturnError(errors.New("select failed"))

		w := requestJSON(router, http.MethodPut, "/api/profile/me", validBody, token)

		assertStatus(t, w, http.StatusInternalServerError)
	})

	t.Run("malformed body", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)
		req := httptest.NewRequest(http.MethodPut, "/api/profile/me", bytes.NewReader([]byte("{")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assertStatus(t, w, http.StatusBadRequest)
	})
}

func TestGetMessages(t *testing.T) {
	messageRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "from_user_id", "to_user_id", "text", "created_at", "is_read"}).
			AddRow(1, 2, 1, "Привет", time.Now(), false)
	}
	partnerRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "nickname", "firstname", "surname", "avatar_url", "last_seen"}).
			AddRow(2, "trinity", "Trinity", "Moss", "p.png", time.Now())
	}

	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)

		mock.ExpectQuery("SELECT id, from_user_id, to_user_id, text, created_at, is_read").
			WithArgs(1, 2).
			WillReturnRows(messageRows())
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url, last_seen FROM users").
			WithArgs(2).
			WillReturnRows(partnerRows())

		w := requestJSON(router, http.MethodGet, "/api/messages?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, "Привет")
		assertBodyContains(t, w, `"nickname":"trinity"`)
	})

	t.Run("partner not found returns messages only", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)

		mock.ExpectQuery("SELECT id, from_user_id, to_user_id, text, created_at, is_read").
			WithArgs(1, 2).
			WillReturnRows(messageRows())
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url, last_seen FROM users").
			WithArgs(2).
			WillReturnError(sql.ErrNoRows)

		w := requestJSON(router, http.MethodGet, "/api/messages?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, "Привет")
	})

	t.Run("messages query fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT id, from_user_id, to_user_id, text, created_at, is_read").
			WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/messages?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
		assertBodyContains(t, w, "ошибка загрузки сообщений")
	})

	t.Run("missing partner id", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodGet, "/api/messages", nil, token)

		assertStatus(t, w, http.StatusBadRequest)
		assertBodyContains(t, w, "не указан partner_id")
	})

	t.Run("invalid partner id", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodGet, "/api/messages?partner_id=abc", nil, token)

		assertStatus(t, w, http.StatusBadRequest)
		assertBodyContains(t, w, "неверный формат partner_id")
	})
}

func TestSendMessage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("INSERT INTO messages").
			WithArgs(1, 2, "привет").
			WillReturnResult(sqlmock.NewResult(1, 1))

		w := requestJSON(router, http.MethodPost, "/api/messages", map[string]any{
			"to_user_id": 2,
			"message":    "привет",
		}, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"status":"ok"`)
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("INSERT INTO messages").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodPost, "/api/messages", map[string]any{
			"to_user_id": 2,
			"message":    "привет",
		}, token)

		assertStatus(t, w, http.StatusInternalServerError)
		assertBodyContains(t, w, "ошибка отправки")
	})

	t.Run("missing recipient or text", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodPost, "/api/messages", map[string]any{
			"to_user_id": 0,
			"message":    "",
		}, token)

		assertStatus(t, w, http.StatusBadRequest)
		assertBodyContains(t, w, "укажите получателя и текст")
	})

	t.Run("malformed body", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)
		req := httptest.NewRequest(http.MethodPost, "/api/messages", bytes.NewReader([]byte("{")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assertStatus(t, w, http.StatusBadRequest)
	})
}

func TestGetChatList(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("lm.partner_id").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{
				"partner_id", "nickname", "firstname", "surname", "avatar", "last_message", "time", "unread_count",
			}).AddRow(2, "trinity", "Trinity", "Moss", "p.png", "Привет", time.Now(), 3))

		w := requestJSON(router, http.MethodGet, "/api/chats", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"unread":3`)
		assertBodyContains(t, w, "Привет")
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("lm.partner_id").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/chats", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
		assertBodyContains(t, w, "ошибка получения списка чатов")
	})
}

func TestSearchUsers(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("nickname ILIKE").
			WithArgs("%neo%").
			WillReturnRows(sqlmock.NewRows([]string{"id", "nickname", "firstname", "surname", "avatar_url"}).
				AddRow(1, "neo", "Neo", "Anderson", "a.png"))

		w := requestJSON(router, http.MethodGet, "/api/users?search=neo", nil, "")

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"nickName":"neo"`)
	})

	t.Run("empty query", func(t *testing.T) {
		router := newTestRouter()

		w := requestJSON(router, http.MethodGet, "/api/users", nil, "")

		assertStatus(t, w, http.StatusBadRequest)
		assertBodyContains(t, w, "укажите поисковый запрос")
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		mock.ExpectQuery("nickname ILIKE").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/users?search=neo", nil, "")

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestGetOrCreateChat(t *testing.T) {
	partnerRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "nickname", "firstname", "surname", "avatar_url"}).
			AddRow(2, "trinity", "Trinity", "Moss", "p.png")
	}

	t.Run("new chat", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(1, 2).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE id").
			WithArgs(2).
			WillReturnRows(partnerRows())

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"is_new_chat":true`)
		assertBodyContains(t, w, `"nickname":"trinity"`)
	})

	t.Run("existing chat", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(1, 2).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE id").
			WithArgs(2).
			WillReturnRows(partnerRows())

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"is_new_chat":false`)
	})

	t.Run("partner not found", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT EXISTS").
			WithArgs(1, 2).
			WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url FROM users WHERE id").
			WithArgs(2).
			WillReturnError(errors.New("no rows"))

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusNotFound)
		assertBodyContains(t, w, "Пользователь не найден")
	})

	t.Run("invalid partner id", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=abc", nil, token)

		assertStatus(t, w, http.StatusBadRequest)
	})

	t.Run("chat with self", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=1", nil, token)

		assertStatus(t, w, http.StatusBadRequest)
		assertBodyContains(t, w, "Некорректный ID собеседника")
	})

	t.Run("exists query fails", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT EXISTS").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/chats/start?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestMarkMessagesAsRead(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("UPDATE messages SET is_read").
			WithArgs(2, 1).
			WillReturnResult(sqlmock.NewResult(0, 4))

		w := requestJSON(router, http.MethodPost, "/api/messages/read?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"status":"ok"`)
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectExec("UPDATE messages SET is_read").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodPost, "/api/messages/read?partner_id=2", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
	})
}

func TestGetUserProfile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT id, nickname, firstname, surname, avatar_url, birthdate, status, last_seen FROM users").
			WithArgs(2).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "nickname", "firstname", "surname", "avatar_url", "birthdate", "status", "last_seen",
			}).AddRow(2, "trinity", "Trinity", "Moss", "p.png", "1999-02-03", "free", time.Now()))

		w := requestJSON(router, http.MethodGet, "/api/users/2/profile", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"nickname":"trinity"`)
	})

	t.Run("invalid id", func(t *testing.T) {
		router := newTestRouter()
		token := tokenFor(t, 1)

		w := requestJSON(router, http.MethodGet, "/api/users/abc/profile", nil, token)

		assertStatus(t, w, http.StatusBadRequest)
	})

	t.Run("not found", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("SELECT id, nickname, firstname").WillReturnError(errors.New("no rows"))

		w := requestJSON(router, http.MethodGet, "/api/users/99/profile", nil, token)

		assertStatus(t, w, http.StatusNotFound)
	})
}

func TestGetRandomUsers(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("ORDER BY RANDOM").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "nickname", "firstname", "surname", "avatar_url"}).
				AddRow(2, "trinity", "Trinity", "Moss", "p.png"))

		w := requestJSON(router, http.MethodGet, "/api/users/random", nil, token)

		assertStatus(t, w, http.StatusOK)
		assertBodyContains(t, w, `"nickName":"trinity"`)
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		router := newTestRouter()
		token := tokenFor(t, 1)
		mock.ExpectQuery("ORDER BY RANDOM").WillReturnError(errors.New("db down"))

		w := requestJSON(router, http.MethodGet, "/api/users/random", nil, token)

		assertStatus(t, w, http.StatusInternalServerError)
	})
}
