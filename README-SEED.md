# 🚀 Быстрый старт: Заполнение БД тестовыми данными

## Шаг 1: Запустите сервисы

```bash
docker compose up -d
```

Подождите 10-15 секунд, пока базы данных будут готовы.

## Шаг 2: Запустите seed скрипты

### Linux/macOS:

```bash
chmod +x seed-docker.sh
./seed-docker.sh
```

### Windows:

```batch
seed-docker.bat
```

## Шаг 3: Готово! 🎉

Теперь у вас есть:
- ✅ 17 пользователей (2 админа, 5 преподавателей, 10 студентов)
- ✅ 30 предметов
- ✅ 14 специализаций
- ✅ 10 студентов в группах
- ✅ 5 преподавателей
- ✅ 4 учебных плана
- ✅ 10 уведомлений
- ✅ События и email логи

## 🔑 Тестовые учетные данные:

| Роль | Email | Пароль |
|------|-------|--------|
| Админ | admin@tpu.ru | admin123 |
| Преподаватель | ivanov.tutor@tpu.ru | tutor123 |
| Студент | student1@tpu.ru | student123 |

## 📖 Полная документация

Смотрите [SEEDING.md](./SEEDING.md) для подробной информации.

## ❓ Проблемы?

### Ошибка "network roadmap-network"
```bash
docker network create roadmap-network
```

### Ошибка "cannot connect to database"
```bash
docker compose restart
# Подождите 10 секунд
./seed-docker.sh
```

### Очистка и перезапуск
```bash
docker compose down -v
docker compose up -d
# Подождите 10 секунд
./seed-docker.sh
```
