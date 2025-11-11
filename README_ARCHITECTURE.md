## Структура папок

```
server/
├── cmd/
│   └── server/
│       └── main.go          # Точка входа приложения
├── internal/
│   ├── domain/              # Доменный слой (бизнес-логика)
│   │   ├── models/          # Модели данных
│   │   └── repositories/     # Интерфейсы репозиториев
│   ├── usecases/            # Use cases (бизнес-логика)
│   │   ├── auth_usecase.go
│   │   ├── book_usecase.go
│   │   └── library_usecase.go
│   ├── handlers/            # HTTP handlers (бывшие controllers)
│   │   ├── auth_handler.go
│   │   ├── book_handler.go
│   │   ├── library_handler.go
│   │   └── upload_handler.go
│   └── infrastructure/      # Инфраструктурный слой
│       ├── database/        # Database инициализация
│       └── repositories/    # Реализации репозиториев
├── pkg/                     # Публичные пакеты
│   ├── jwt/                 # JWT утилиты
│   └── middleware/          # HTTP middleware
├── config/                  # Конфигурация
└── go.mod
```

## Слои архитектуры

### Domain Layer (`internal/domain/`)
- **Модели**: структуры данных (User, Book, LibraryItem)
- **Реpository интерфейсы**: абстракции для работы с данными

### Use Cases Layer (`internal/usecases/`)
- Содержит бизнес-логику приложения
- Не зависит от HTTP или database
- Использует интерфейсы репозиториев из domain

### Handlers Layer (`internal/handlers/`)
- HTTP handlers для Gin
- Преобразуют HTTP запросы в use case inputs
- Преобразуют use case outputs в HTTP ответы

### Infrastructure Layer (`internal/infrastructure/`)
- Реализации репозиториев (GORM)
- Database инициализация
- Внешние зависимости

## Запуск

```bash
cd server
go run cmd/server/main.go
```