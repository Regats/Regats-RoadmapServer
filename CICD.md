# 🚀 CI/CD Setup Guide

Этот документ описывает настройку автоматического деплоя вашего проекта на сервер при каждом коммите в main/master ветку.

## 📋 Содержание

- [Обзор процесса](#обзор-процесса)
- [Предварительные требования](#предварительные-требования)
- [Настройка GitHub](#настройка-github)
- [Настройка сервера](#настройка-сервера)
- [Первый деплой](#первый-деплой)
- [Использование](#использование)
- [Откат изменений](#откат-изменений)
- [Устранение проблем](#устранение-проблем)

## 🔄 Обзор процесса

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  git push    │────▶│ GitHub       │────▶│  Build &     │────▶│   Deploy to  │
│  to main     │     │  Actions     │     │  Push Images │     │    Server    │
└──────────────┘     └──────────────┘     └──────────────┘     └──────────────┘
```

### Что происходит автоматически:

1. **При push в main/master:**
   - Запускается GitHub Actions workflow
   - Собираются Docker образы для всех микросервисов
   - Образы отправляются в GitHub Container Registry
   - Подключение к серверу по SSH
   - Загрузка новых образов на сервер
   - Graceful перезапуск сервисов
   - Проверка здоровья сервисов
   - Создание бэкапа БД (автоматически)

2. **При pull request:**
   - Запускаются тесты
   - Линтинг кода
   - Сканирование безопасности
   - Сборка образов (без деплоя)

## 📦 Предварительные требования

### На вашей локальной машине:

- Git установлен и настроен
- Доступ к GitHub репозиторию
- SSH ключ для доступа к серверу

### На сервере:

- ✅ Ubuntu 20.04+ / Debian 11+ / CentOS 8+
- ✅ Docker 20.10+
- ✅ Docker Compose v2+
- ✅ Минимум 2GB RAM (рекомендуется 4GB+)
- ✅ Минимум 20GB свободного места

## 🔧 Настройка GitHub

### Шаг 1: Включите GitHub Container Registry

1. Перейдите в настройки вашего репозитория
2. Settings → Actions → General
3. Найдите раздел "Workflow permissions"
4. Выберите "Read and write permissions"
5. Сохраните изменения

### Шаг 2: Добавьте Secrets

Перейдите в **Settings → Secrets and variables → Actions → New repository secret**

Добавьте следующие секреты:

#### Обязательные секреты:

| Секрет | Описание | Пример |
|--------|----------|--------|
| `SERVER_HOST` | IP адрес или домен сервера | `123.45.67.89` или `server.example.com` |
| `SERVER_USER` | Пользователь для SSH | `root` или `deploy` |
| `SSH_PRIVATE_KEY` | Приватный SSH ключ | `-----BEGIN OPENSSH PRIVATE KEY-----...` |
| `SERVER_PORT` | SSH порт (опционально, по умолчанию 22) | `22` |
| `DEPLOY_PATH` | Путь к проекту на сервере | `/opt/roadmap` |

#### Опциональные секреты (для уведомлений):

| Секрет | Описание |
|--------|----------|
| `SLACK_WEBHOOK` | Webhook URL для Slack уведомлений |
| `TELEGRAM_BOT_TOKEN` | Token Telegram бота |
| `TELEGRAM_CHAT_ID` | Chat ID для Telegram |

### Шаг 3: Создание SSH ключа (если еще нет)

**На вашей локальной машине:**

```bash
# Создайте новый SSH ключ
ssh-keygen -t ed25519 -C "github-actions-deploy" -f ~/.ssh/github_actions

# Скопируйте ПРИВАТНЫЙ ключ (для GitHub Secret)
cat ~/.ssh/github_actions

# Скопируйте ПУБЛИЧНЫЙ ключ (для сервера)
cat ~/.ssh/github_actions.pub
```

**Сохраните приватный ключ в GitHub Secret `SSH_PRIVATE_KEY`**

## 🖥️ Настройка сервера

### Шаг 1: Подключитесь к серверу

```bash
ssh your-user@your-server-ip
```

### Шаг 2: Установите Docker и Docker Compose

```bash
# Обновите систему
sudo apt update && sudo apt upgrade -y

# Установите Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Добавьте пользователя в группу docker (если не root)
sudo usermod -aG docker $USER

# Установите Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Проверьте установку
docker --version
docker-compose --version
```

### Шаг 3: Создайте директорию для проекта

```bash
# Создайте директорию
sudo mkdir -p /opt/roadmap
sudo chown -R $USER:$USER /opt/roadmap
cd /opt/roadmap
```

### Шаг 4: Добавьте SSH ключ на сервер

```bash
# Создайте директорию для SSH ключей (если еще нет)
mkdir -p ~/.ssh
chmod 700 ~/.ssh

# Добавьте публичный ключ
echo "YOUR_PUBLIC_KEY_HERE" >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys
```

Замените `YOUR_PUBLIC_KEY_HERE` на содержимое файла `~/.ssh/github_actions.pub`

### Шаг 5: Клонируйте репозиторий

```bash
cd /opt/roadmap

# Клонируйте репозиторий
git clone https://github.com/YOUR_USERNAME/YOUR_REPO.git .

# Или настройте Git для pull
git init
git remote add origin https://github.com/YOUR_USERNAME/YOUR_REPO.git
git fetch
git checkout main  # или master
```

### Шаг 6: Настройте окружение

```bash
# Скопируйте пример env файла
cp .env.production.example .env

# Отредактируйте .env файл
nano .env
```

**Обязательно измените:**
- Все пароли баз данных
- JWT_SECRET (сгенерируйте: `openssl rand -base64 64`)
- RabbitMQ пароль
- IMAGE_PREFIX (ваш GitHub username)
- SMTP настройки (если нужны email уведомления)

### Шаг 7: Создайте docker-compose.yml

```bash
# Создайте символическую ссылку или копию production конфига
ln -s docker-compose.prod.yml docker-compose.yml

# Или скопируйте
cp docker-compose.prod.yml docker-compose.yml
```

### Шаг 8: Сделайте deploy.sh исполняемым

```bash
chmod +x deploy.sh
```

### Шаг 9: Логин в GitHub Container Registry

```bash
# Создайте Personal Access Token на GitHub:
# Settings → Developer settings → Personal access tokens → Tokens (classic)
# Права: write:packages, read:packages, delete:packages

# Логин
echo YOUR_GITHUB_TOKEN | docker login ghcr.io -u YOUR_GITHUB_USERNAME --password-stdin
```

## 🎯 Первый деплой

### Вариант 1: Ручной первый деплой

```bash
# На сервере
cd /opt/roadmap

# Убедитесь, что .env настроен
cat .env

# Запустите сервисы
docker compose up -d

# Проверьте статус
docker compose ps

# Проверьте логи
docker compose logs -f

# Заполните базу данных тестовыми данными (опционально)
chmod +x seed-docker.sh
./seed-docker.sh
```

### Вариант 2: Первый деплой через GitHub Actions

```bash
# На вашей локальной машине
git add .
git commit -m "Initial commit"
git push origin main

# GitHub Actions автоматически:
# 1. Соберет образы
# 2. Загрузит их в registry
# 3. Задеплоит на сервер
```

Следите за процессом в GitHub: **Actions tab → Deploy to Production**

## 🔄 Использование

После настройки, деплой происходит автоматически:

```bash
# На вашей локальной машине
# 1. Внесите изменения в код
git add .
git commit -m "Add new feature"

# 2. Push в main/master
git push origin main

# 3. Деплой запустится автоматически!
```

### Мониторинг деплоя

1. Перейдите в GitHub → **Actions**
2. Выберите последний workflow run
3. Смотрите логи в реальном времени

### Ручной деплой (если нужно)

```bash
# На сервере
cd /opt/roadmap
git pull
./deploy.sh
```

### Ручной trigger деплоя из GitHub

1. Перейдите в **Actions**
2. Выберите "Deploy to Production"
3. Нажмите "Run workflow"
4. Выберите ветку и запустите

## ⏮️ Откат изменений

### Вариант 1: Откат к предыдущему коммиту

```bash
# На вашей локальной машине
git log  # Найдите hash предыдущего коммита
git revert COMMIT_HASH
git push origin main
# Автоматический деплой запустится
```

### Вариант 2: Откат к предыдущему Docker образу

```bash
# На сервере
cd /opt/roadmap

# Список доступных образов
docker images | grep roadmap

# Обновите docker-compose.yml, укажите нужный тег
nano docker-compose.yml
# Измените TAG=latest на TAG=<нужный-тег>

# Перезапустите
docker compose down
docker compose up -d
```

### Вариант 3: Восстановление из бэкапа БД

```bash
# На сервере
cd /opt/roadmap/backups

# Посмотрите доступные бэкапы
ls -lh

# Восстановите нужный бэкап
tar -xzf db_backup_20231220_143000.tar.gz

# Восстановите каждую БД
docker compose exec -T postgres-auth psql -U postgres < auth_20231220_143000.sql
docker compose exec -T postgres-academic psql -U postgres < academic_20231220_143000.sql
# И так далее для всех сервисов
```

## 🐛 Устранение проблем

### Проблема: "Permission denied (publickey)"

**Решение:**
```bash
# Проверьте, что SSH ключ добавлен на сервер
cat ~/.ssh/authorized_keys

# Проверьте права
chmod 700 ~/.ssh
chmod 600 ~/.ssh/authorized_keys

# Проверьте SSH подключение
ssh -v your-user@your-server
```

### Проблема: "Docker image not found"

**Решение:**
```bash
# На сервере, проверьте логин в registry
docker login ghcr.io

# Проверьте, что образы доступны
docker pull ghcr.io/YOUR_USERNAME/roadmap-auth:latest

# Проверьте переменные окружения
cat .env | grep IMAGE_PREFIX
```

### Проблема: "Service unhealthy"

**Решение:**
```bash
# Проверьте логи сервиса
docker compose logs service-name

# Проверьте, что БД запущены
docker compose ps | grep postgres

# Проверьте переменные окружения
docker compose exec service-name env | grep DB_
```

### Проблема: "Deployment timed out"

**Решение:**
```bash
# Увеличьте timeout в .github/workflows/deploy.yml
# Добавьте после команды docker compose up -d:
sleep 30  # Подождите дольше перед health check
```

### Проблема: "Out of disk space"

**Решение:**
```bash
# Очистите старые образы и volumes
docker system prune -a --volumes -f

# Проверьте место
df -h

# Удалите старые бэкапы
cd /opt/roadmap/backups
rm -f db_backup_*.tar.gz  # Удалите все или выборочно
```

## 📊 Мониторинг

### Проверка статуса сервисов

```bash
# На сервере
docker compose ps
docker compose top
docker stats
```

### Просмотр логов

```bash
# Все сервисы
docker compose logs -f

# Конкретный сервис
docker compose logs -f auth-service

# Последние 100 строк
docker compose logs --tail=100 auth-service
```

### Health check

```bash
# Проверьте все сервисы
for port in 8081 8082 8083 8084 8085; do
  curl -s http://localhost:$port/health && echo " - Port $port OK" || echo " - Port $port FAIL"
done
```

## 🔒 Безопасность

### Рекомендации:

1. **Никогда не коммитьте .env файл**
   ```bash
   # Добавьте в .gitignore
   echo ".env" >> .gitignore
   echo ".env.production" >> .gitignore
   ```

2. **Используйте сильные пароли**
   ```bash
   # Генерация паролей
   openssl rand -base64 32
   ```

3. **Регулярно обновляйте зависимости**
   ```bash
   # Обновите образы
   docker compose pull
   docker compose up -d
   ```

4. **Настройте firewall**
   ```bash
   # Разрешите только нужные порты
   sudo ufw allow 22/tcp   # SSH
   sudo ufw allow 80/tcp   # HTTP
   sudo ufw allow 443/tcp  # HTTPS
   sudo ufw enable
   ```

5. **Настройте SSL/TLS**
   - Используйте Let's Encrypt
   - Настройте Traefik для автоматического получения сертификатов

## 📝 Дополнительные ресурсы

- [Docker Documentation](https://docs.docker.com/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Traefik Documentation](https://doc.traefik.io/traefik/)

## 🎉 Готово!

Теперь при каждом `git push` в main/master ветку ваш проект будет автоматически деплоиться на сервер!

---

**Создано:** 2025-12-20
**Версия:** 1.0
