# CodeNEXT-Messanger
Учебный веб-мессенджер, разработанный в рамках курсовой работы. Приложение состоит из клиентской части на React и HTTP-сервера на Go, который хранит пользователей и сообщения в PostgreSQL. (Пока что нейро варик, доработаю попозже, как будет время)

[Прототип в Figma](https://www.figma.com/design/oDbw6RwNHG9dOQo05XzFj1/CodeNEXT-Messanger?node-id=0-1&m=dev&t=jtbYBrbokGaOoQVi-1)

## Возможности

* Регистрация и вход с использованием JWT.
* Просмотр и редактирование профиля, просмотр профилей других пользователей.
* Поиск пользователей и начало личной переписки.
* Список чатов, история сообщений, отправка сообщений и отметка о прочтении.
* Отображение статуса пользователя и времени последнего посещения.

## Технологии и структура

* **Frontend:** React, TypeScript, Vite, React Router.
* **Backend:** Go, Gin, PostgreSQL, JWT и bcrypt.
* **Тестирование:** Vitest, React Testing Library, стандартный пакет Go `testing`, `go-sqlmock`.

```text
Messanger/
├── src/Frontend/          # страницы, компоненты, типы и API-клиент
├── src/Backend/
│   ├── database/          # подключение к БД и SQL-запросы
│   ├── handlers/          # обработчики HTTP-запросов
│   ├── migrations/        # создание таблиц PostgreSQL
│   ├── models/            # модели данных
│   └── services/          # JWT, пароли и другие сервисы
├── .env.example           # пример настройки адреса API
└── package.json           # команды frontend
```

Точка входа приложения Vite — `src/Frontend/main.tsx`, она указана в `Messanger/index.html`.

## Локальный запуск

Потребуются Node.js и npm (версия Node.js, совместимая с Vite 8), Go 1.26.5 или новее и PostgreSQL с утилитой `psql`. Команды ниже рассчитаны на PowerShell и выполняются из корня репозитория, если не указано иное.

### 1. База данных

Потребуются PostgreSQL 10+ и утилита `psql`. Миграции лежат в `Messanger/src/Backend/migrations/` и применяются вручную — автоматического мигратора в проекте нет. Все файлы идемпотентны: повторный запуск не ломает схему.

```powershell
# Пароль пользователя postgres; при необходимости замените хост и порт
$env:PGPASSWORD = 'пароль_пользователя_postgres'
$psql = 'E:\PostgreSQL\bin\psql.exe'   # или psql, если он есть в PATH

# Создать БД (имя должно совпадать с dbname в database/db.go)
& $psql -U postgres -h 127.0.0.1 -d postgres -c 'CREATE DATABASE "CodeNEXTMessanger";'

# Применить миграции по порядку
cd Messanger/src/Backend/migrations
& $psql -U postgres -h 127.0.0.1 -d CodeNEXTMessanger -v ON_ERROR_STOP=1 -f .\001_create_users.sql
& $psql -U postgres -h 127.0.0.1 -d CodeNEXTMessanger -v ON_ERROR_STOP=1 -f .\002_create_messages.sql
& $psql -U postgres -h 127.0.0.1 -d CodeNEXTMessanger -v ON_ERROR_STOP=1 -f .\003_fix_users_register_at.sql
```

Проверить результат можно командами `\dt`, `\d users` и `\d messages`. Подробное описание миграций, повторного запуска и исправления старых баз — в `Messanger/src/Backend/migrations/README.md`.

**Важно:** строка подключения задана в `Messanger/src/Backend/database/db.go` (пользователь `postgres`, база `CodeNEXTMessanger`, SSL отключён). Пароль в этой строке должен совпадать с `$env:PGPASSWORD`, иначе backend запустится, но не сможет подключиться к БД. Для другого окружения измените строку подключения; не используйте захардкоженные учётные данные в рабочей среде.

### 2. Сервер

В отдельном терминале задайте непустой секрет JWT и запустите сервер:

```powershell
cd Messanger/src/Backend
$env:JWT_SECRET = 'замените-на-длинный-случайный-секрет'
go mod download
go run .
```

Сервер слушает порт `8080`. Секрет нужно задать **до запуска процесса**: в текущей реализации он считывается при инициализации пакета, раньше вызова `godotenv.Load()`, поэтому одного файла `.env` для него недостаточно. При смене секрета ранее выданные токены перестанут проходить проверку.

### 3. Клиент

В другом терминале из корня репозитория:

```powershell
cd Messanger
npm install
Copy-Item .env.example .env
npm run dev
```

Откройте адрес, выведенный Vite, обычно `http://localhost:5173`. По умолчанию клиент обращается к `http://localhost:8080`; адрес можно изменить через `VITE_API_URL` в `Messanger/.env`. Сервер разрешает CORS для `http://localhost:5173`, поэтому при другом адресе клиента потребуется изменить его конфигурацию в `src/Backend/main.go`.

Дополнительные команды в каталоге `Messanger`: `npm run build` — проверка TypeScript и сборка, `npm run preview` — просмотр сборки, `npm run lint` — проверка ESLint.

## HTTP API

Базовый адрес локального сервера — `http://localhost:8080/api`. Основные маршруты:

| Метод | Путь | Назначение |
| --- | --- | --- |
| POST | `/register`, `/login` | Регистрация и вход |
| GET, PUT | `/profile/me` | Получение и изменение своего профиля |
| GET | `/users`, `/users/random`, `/users/:id/profile` | Поиск, подбор пользователей и просмотр профиля |
| GET | `/chats`, `/chats/start` | Список чатов и начало переписки |
| GET, POST | `/messages` | История и отправка сообщений |
| POST | `/messages/read` | Отметка сообщений прочитанными |
| GET | `/allUsers` | Получение пользователей |

Для защищённых запросов клиент передаёт JWT в заголовке `Authorization`.


# Тестирование проекта CodeNEXT-Messanger

Проект покрыт unit-тестами с двух сторон:

* **Frontend** — Vitest + React Testing Library (jsdom);
* **Backend** — стандартный `testing` + `go-sqlmock` (PostgreSQL не нужен).

Тесты не требуют запущенных сервера и базы данных: HTTP и SQL замоканы.

## Frontend

```bash
cd Messanger
npm install          # один раз
npm test             # однократный прогон
npm run test:watch   # режим наблюдения
npm run test:coverage # прогон + HTML-отчёт в coverage/index.html
```

Что покрыто:

* `src/Frontend/services/authService.test.ts` — все запросы к API, обработка ошибок, сохранение токена;
* `src/Frontend/services/utils.test.ts` — форматирование «был(а) в сети»;
* `src/Frontend/components/MessageBubble.test.tsx` — отображение своих/чужих сообщений;
* `src/Frontend/components/ProfileModal.test.tsx` — просмотр, редактирование, сохранение, Escape, копирование ника;
* `src/Frontend/components/ChatWindow.test.tsx` — загрузка переписки, отправка, разделители дат, профиль собеседника;
* `src/Frontend/components/AuthPage.test.tsx` — регистрация, вход, ошибки, переходы;
* `src/Frontend/components/ProfilePage.test.tsx` — список чатов, поиск, меню, выход, непрочитанные;
* `src/Frontend/App.test.tsx` — маршрутизация основного приложения.

Актуальная точка входа — `src/Frontend/main.tsx`. Устаревшие дубликаты `src/App.tsx`, `src/App.test.tsx` и `src/main.tsx`, ссылавшиеся на удалённые компоненты, удалены, поэтому общий прогон тестов и сборка проходят без ошибок.

После прогона открыть `coverage/index.html` в браузере.

## Backend

```bash
cd Messanger/src/Backend
go test ./...                       # все пакеты
go test -v ./services ./handlers ./database
go test -coverprofile coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

Что покрыто:

* `services/services_test.go` — bcrypt, JWT (генерация, проверка, истёкший токен, чужая подпись, alg=none), онлайн-статус;
* `handlers/handlers_test.go` — все HTTP-эндпоинты, коды ответов, валидация, ошибки БД;
* `database/database_test.go` — SQL-функции через `go-sqlmock`.

HTML-отчёт: `coverage.html`.

Актуальные количество тестов и показатели покрытия определяются при запуске соответствующих команд и могут меняться вместе с кодом.
