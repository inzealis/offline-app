# Offline-First PWA Application

Приложение с оффлайн-режимом, очередью команд и синхронизацией при появлении сети.

## Структура

- `backend/` - Go API (Gin + PostgreSQL)
- `sender-client/` - Vue 3 PWA для отправки команд (оффлайн-очередь)
- `monitor-client/` - Vue 3 для мониторинга команд в БД
- `docker-compose.yml` - PostgreSQL контейнер

## Требования

1. **Docker Desktop** - https://www.docker.com/products/docker-desktop/
2. **Go 1.20+** - https://go.dev/dl/
3. **Node.js LTS** - https://nodejs.org/

## Установка и запуск

### 1. База данных (PostgreSQL)

```bash
cd offline-app
docker compose up -d
```

База будет доступна на `localhost:5432`
- User: `user`
- Password: `password`
- Database: `appdb`

### 2. Backend (Go)

```bash
cd backend
go mod tidy
go run main.go
```

API запустится на порту `8080`.

**Важно:** Для доступа с мобильных устройств измените в коде IP адрес с `localhost` на ваш локальный IP (например, `192.168.0.4`) или используйте `0.0.0.0`:

```go
// В main.go замените строку подключения к БД если нужно
// И убедитесь что сервер слушает все интерфейсы
r.Run(":8080") // уже настроено
```

### 3. Клиент-отправщик (Sender PWA)

```bash
cd sender-client
npm install
npm run dev -- --host
```

Откройте на мобильном: `http://192.168.0.4:3001`

**Для установки как PWA:**
- В Chrome/Safari нажмите "Поделиться" → "На экран 'Домой'"
- Приложение будет работать оффлайн

### 4. Клиент-монитор (Monitor)

```bash
cd monitor-client
npm install
npm run dev -- --host
```

Откройте: `http://192.168.0.4:3002`

## Как тестировать

1. **Онлайн режим:**
   - Откройте Sender на телефоне
   - Отправьте команду → она сразу попадает в БД
   - Проверьте в Monitor → команда появилась

2. **Оффлайн режим:**
   - Отключите Wi-Fi на телефоне
   - Отправьте несколько команд → они сохраняются в IndexedDB
   - Статус покажет "🔴 Offline"

3. **Синхронизация:**
   - Включите Wi-Fi обратно
   - Статус сменится на "🟢 Online"
   - Все команды из очереди автоматически отправятся на сервер
   - Проверьте в Monitor → все команды появились

## Настройка IP адреса

Если ваш IP отличается от `192.168.0.4`, замените его в файлах:

- `sender-client/src/App.vue` → `const API_URL = 'http://ВАШ_IP:8080/api/commands'`
- `monitor-client/src/App.vue` → `const API_URL = 'http://ВАШ_IP:8080/api/commands'`

## Архитектура

```
┌─────────────────┐     ┌──────────────┐     ┌─────────────┐
│ Sender Client   │────▶│   Backend    │────▶│ PostgreSQL  │
│ (Vue 3 + PWA)   │     │   (Go + Gin) │     │   (Docker)  │
│                 │     │              │     │             │
│ - IndexedDB     │     │ - REST API   │     │ - commands  │
│ - Queue logic   │     │ - CORS       │     │   table     │
│ - Auto-sync     │     │              │     │             │
└─────────────────┘     └──────────────┘     └─────────────┘
         ▲
         │
┌─────────────────┐
│ Monitor Client  │
│ (Vue 3)         │
│                 │
│ - Polling 5sec  │
│ - Dashboard     │
└─────────────────┘
```

## Технологии

- **Backend:** Go, Gin, GORM (native SQL), lib/pq
- **Frontend:** Vue 3, Vite, Axios, IndexedDB
- **PWA:** vite-plugin-pwa, Workbox
- **DB:** PostgreSQL 15
- **Container:** Docker Compose
