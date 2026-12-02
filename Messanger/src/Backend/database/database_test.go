package database

import (
	"errors"
	"testing"
	"time"

	model "Messanger/src/Backend/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func setupMock(t *testing.T) sqlmock.Sqlmock {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}

	previous := DB
	DB = mockDB
	t.Cleanup(func() {
		DB = previous
		_ = mockDB.Close()
	})

	return mock
}

func TestInsertUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("INSERT INTO users").
			WithArgs("neo", "hash", "a.png", "Neo", "Anderson", "1990-01-01").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))

		id, err := InsertUser(model.User{
			NickName:     "neo",
			PasswordHash: "hash",
			Avatar:       "a.png",
			FirstName:    "Neo",
			SurName:      "Anderson",
			BirthDate:    "1990-01-01",
		})
		if err != nil {
			t.Fatalf("InsertUser() error = %v", err)
		}
		if id != 11 {
			t.Fatalf("InsertUser() id = %d, want 11", id)
		}
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("INSERT INTO users").WillReturnError(errors.New("db down"))

		if _, err := InsertUser(model.User{}); err == nil {
			t.Fatal("InsertUser() = nil error, want error")
		}
	})
}

func TestGetAllUsers(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, nickname, password_hash").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "nickname", "password_hash", "avatar_url", "firstname", "surname", "birthdate", "register_at",
			}).
				AddRow(1, "neo", "hash", "a.png", "Neo", "Anderson", "1990-01-01", "2024-01-01").
				AddRow(2, "trinity", "hash2", "t.png", "Trinity", "Moss", "1999-02-03", "2024-02-02"))

		users, err := GetAllUsers()
		if err != nil {
			t.Fatalf("GetAllUsers() error = %v", err)
		}
		if len(users) != 2 {
			t.Fatalf("GetAllUsers() len = %d, want 2", len(users))
		}
		if users[1].NickName != "trinity" {
			t.Fatalf("GetAllUsers()[1].NickName = %q, want trinity", users[1].NickName)
		}
	})

	t.Run("query error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, nickname, password_hash").WillReturnError(errors.New("db down"))

		if _, err := GetAllUsers(); err == nil {
			t.Fatal("GetAllUsers() = nil error, want error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, nickname, password_hash").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

		if _, err := GetAllUsers(); err == nil {
			t.Fatal("GetAllUsers() = nil error, want scan error")
		}
	})
}

func TestGetChatListDB(t *testing.T) {
	columns := []string{
		"partner_id", "nickname", "firstname", "surname", "avatar", "last_message", "time", "unread_count",
	}

	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("lm.partner_id").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows(columns).
				AddRow(2, "trinity", "Trinity", "Moss", "p.png", "Привет", time.Now(), 2))

		chats, err := GetChatList(1)
		if err != nil {
			t.Fatalf("GetChatList() error = %v", err)
		}
		if len(chats) != 1 {
			t.Fatalf("GetChatList() len = %d, want 1", len(chats))
		}
		if chats[0].UnreadCount != 2 {
			t.Fatalf("UnreadCount = %d, want 2", chats[0].UnreadCount)
		}
	})

	t.Run("query error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("lm.partner_id").WillReturnError(errors.New("db down"))

		if _, err := GetChatList(1); err == nil {
			t.Fatal("GetChatList() = nil error, want error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("lm.partner_id").
			WillReturnRows(sqlmock.NewRows(columns).
				AddRow("not-an-int", "trinity", "Trinity", "Moss", "p.png", "Привет", time.Now(), 0))

		if _, err := GetChatList(1); err == nil {
			t.Fatal("GetChatList() = nil error, want scan error")
		}
	})
}

func TestSendMessageDB(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectExec("INSERT INTO messages").
			WithArgs(1, 2, "привет").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := SendMessage(1, 2, "привет"); err != nil {
			t.Fatalf("SendMessage() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectExec("INSERT INTO messages").WillReturnError(errors.New("db down"))

		if err := SendMessage(1, 2, "привет"); err == nil {
			t.Fatal("SendMessage() = nil error, want error")
		}
	})
}

func TestGetMessagesDB(t *testing.T) {
	columns := []string{"id", "from_user_id", "to_user_id", "text", "created_at", "is_read"}

	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, from_user_id").
			WithArgs(1, 2).
			WillReturnRows(sqlmock.NewRows(columns).
				AddRow(1, 2, 1, "Привет", time.Now(), false))

		messages, err := GetMessages(1, 2)
		if err != nil {
			t.Fatalf("GetMessages() error = %v", err)
		}
		if len(messages) != 1 || messages[0].Text != "Привет" {
			t.Fatalf("GetMessages() = %+v", messages)
		}
	})

	t.Run("query error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, from_user_id").WillReturnError(errors.New("db down"))

		if _, err := GetMessages(1, 2); err == nil {
			t.Fatal("GetMessages() = nil error, want error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectQuery("SELECT id, from_user_id").
			WillReturnRows(sqlmock.NewRows(columns).
				AddRow("not-an-int", 2, 1, "Привет", time.Now(), false))

		if _, err := GetMessages(1, 2); err == nil {
			t.Fatal("GetMessages() = nil error, want scan error")
		}
	})
}

func TestUpdateLastSeen(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectExec("UPDATE users SET last_seen").
			WithArgs(7).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := UpdateLastSeen(7); err != nil {
			t.Fatalf("UpdateLastSeen() error = %v", err)
		}
	})

	t.Run("database error", func(t *testing.T) {
		mock := setupMock(t)
		mock.ExpectExec("UPDATE users SET last_seen").WillReturnError(errors.New("db down"))

		if err := UpdateLastSeen(7); err == nil {
			t.Fatal("UpdateLastSeen() = nil error, want error")
		}
	})
}
