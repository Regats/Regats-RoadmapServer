# 🚀 Автоматический CI/CD Деплой

Ваш проект теперь настроен для **автоматического деплоя** при каждом коммите!

## 📖 Документация

| Документ | Описание | Время чтения |
|----------|----------|--------------|
| **[CICD-QUICKSTART.md](./CICD-QUICKSTART.md)** | ⚡ Быстрая настройка за 20 минут | 5 мин |
| **[CICD.md](./CICD.md)** | 📚 Полная документация и troubleshooting | 15 мин |

## 🎯 Что было создано

### CI/CD Workflows

✅ **`.github/workflows/deploy.yml`** - Автоматический деплой на production
- Запускается при push в main/master
- Собирает Docker образы
- Отправляет в GitHub Container Registry
- Деплоит на сервер через SSH
- Проверяет health всех сервисов

✅ **`.github/workflows/ci.yml`** - Проверка кода и тесты
- Запускается при pull request
- Линтинг кода (golangci-lint)
- Запуск тестов
- Сканирование безопасности (Trivy)
- Проверка сборки образов

### Deployment Scripts

✅ **`deploy.sh`** - Скрипт деплоя на сервере
- Автоматический бэкап БД
- Graceful shutdown сервисов
- Pull новых образов
- Запуск и проверка health
- Очистка старых образов
- Rollback при ошибках

### Configuration Files

✅ **`docker-compose.prod.yml`** - Production конфигурация
- Использует образы из registry
- Health checks для всех сервисов
- Restart policies
- Volume persistence
- Network isolation

✅ **`.env.production.example`** - Шаблон переменных окружения
- Настройки БД
- JWT секрет
- SMTP для email
- Registry настройки

✅ **`.gitignore`** - Исключения для Git
- Защита секретов
- Исключение бэкапов
- Временные файлы

## ⚡ Quick Start

### 1. Настройка (первый раз)

```bash
# Следуйте инструкциям в CICD-QUICKSTART.md
# Это займет ~20 минут
```

### 2. Использование (каждый день)

```bash
# Внесите изменения в код
git add .
git commit -m "Add awesome feature"
git push origin main

# 🎉 Готово! Деплой запустится автоматически
```

### 3. Мониторинг

- Смотрите деплой в реальном времени: **GitHub → Actions**
- Логи на сервере: `docker compose logs -f`
- Health check: `curl http://your-server:8081/health`

## 🔄 Процесс CI/CD

```
Developer                GitHub Actions                    Server
─────────────────────────────────────────────────────────────────

git push main    ──▶    1. Run tests
                        2. Lint code
                        3. Security scan
                        4. Build images        ──▶
                        5. Push to registry
                        6. SSH to server       ──▶    7. Pull images
                                                      8. Stop services
                                                      9. Start services
                                                     10. Health check
                                                     11. Cleanup

                       12. Notify success      ◀──
```

## 🎨 Features

- ✅ **Автоматический деплой** - push и забудь
- ✅ **Automatic backups** - БД бэкапится перед каждым деплоем
- ✅ **Health checks** - проверка работоспособности после деплоя
- ✅ **Rollback support** - легкий откат к предыдущей версии
- ✅ **Zero-downtime** - graceful shutdown и restart
- ✅ **Security scanning** - автоматическая проверка уязвимостей
- ✅ **Code quality** - автоматический линтинг
- ✅ **Docker caching** - быстрая сборка образов
- ✅ **Environment isolation** - production/staging разделены

## 📊 GitHub Actions Workflows

### Deploy Workflow (deploy.yml)

**Триггеры:**
- Push в `main` или `master`
- Ручной запуск (workflow_dispatch)

**Шаги:**
1. Checkout code
2. Setup Docker Buildx
3. Login to GitHub Container Registry
4. Build & Push images (5 microservices)
5. SSH deploy to server
6. Verify deployment
7. Notify results

### CI Workflow (ci.yml)

**Триггеры:**
- Pull requests
- Push в ветки `develop`, `feature/**`

**Шаги:**
1. **Lint** - golangci-lint для всех сервисов
2. **Test** - запуск тестов с PostgreSQL и Redis
3. **Build** - проверка сборки Docker образов
4. **Security** - Trivy vulnerability scanning

## 🛠️ Настройка GitHub Secrets

Обязательные:
- `SERVER_HOST` - IP или домен сервера
- `SERVER_USER` - SSH пользователь
- `SSH_PRIVATE_KEY` - SSH приватный ключ
- `DEPLOY_PATH` - путь к проекту на сервере

Опциональные:
- `SERVER_PORT` - SSH порт (по умолчанию 22)
- `SLACK_WEBHOOK` - для уведомлений в Slack
- `TELEGRAM_BOT_TOKEN` - для Telegram уведомлений

## 🔒 Безопасность

### Защита секретов
- ✅ `.env` файлы в `.gitignore`
- ✅ GitHub Secrets для sensitive данных
- ✅ SSH ключи для безопасного деплоя
- ✅ Пароли генерируются случайно

### Автоматические проверки
- ✅ Trivy для сканирования образов
- ✅ Dependency scanning
- ✅ Code quality checks

## 📈 Мониторинг и логи

### GitHub Actions
```
https://github.com/YOUR_USERNAME/YOUR_REPO/actions
```

### Сервер
```bash
# Статус сервисов
docker compose ps

# Логи всех сервисов
docker compose logs -f

# Логи конкретного сервиса
docker compose logs -f auth-service

# Health check
curl http://localhost:8081/health
```

## 🆘 Проблемы?

### Деплой не запускается
1. Проверьте Settings → Actions → Allow all actions
2. Проверьте наличие всех Secrets

### SSH ошибка
```bash
# Проверьте SSH подключение
ssh -i ~/.ssh/github_deploy your-user@your-server
```

### Образы не загружаются
```bash
# На сервере
docker login ghcr.io
docker pull ghcr.io/YOUR_USERNAME/roadmap-auth:latest
```

### Health check failed
```bash
# Проверьте логи
docker compose logs auth-service
```

**Полное руководство по troubleshooting:** [CICD.md](./CICD.md#устранение-проблем)

## 🔄 Откат изменений

### Quick rollback
```bash
# На сервере
cd /opt/roadmap
git revert HEAD
./deploy.sh
```

### Восстановление из бэкапа
```bash
cd /opt/roadmap/backups
ls -lh  # Найдите нужный бэкап
# Следуйте инструкциям в CICD.md
```

## 📚 Дополнительные ресурсы

- [SEEDING.md](./SEEDING.md) - Заполнение БД тестовыми данными
- [README-SEED.md](./README-SEED.md) - Quick start для seed
- [Документация проекта](./Documentation/)

## ✅ Checklist после настройки

После первой настройки, проверьте:

- [ ] Деплой проходит успешно в GitHub Actions
- [ ] Все сервисы запущены на сервере (`docker compose ps`)
- [ ] Health checks проходят (`curl http://server:8081/health`)
- [ ] Бэкапы создаются (`ls /opt/roadmap/backups`)
- [ ] Логи доступны (`docker compose logs`)
- [ ] `.env` файл настроен с реальными паролями
- [ ] SSH ключ работает
- [ ] GitHub Container Registry доступен

## 🎉 Готово!

Теперь вы можете:

1. **Разрабатывать локально**
   ```bash
   git checkout -b feature/awesome-feature
   # Пишите код
   git commit -m "Add awesome feature"
   git push origin feature/awesome-feature
   ```

2. **Создать Pull Request**
   - Автоматически запустятся тесты и проверки

3. **Merge в main**
   ```bash
   # После approve PR
   git checkout main
   git merge feature/awesome-feature
   git push origin main
   ```

4. **Автоматический деплой!**
   - Смотрите в GitHub Actions
   - Проверьте на сервере

---

**Время настройки:** 20 минут (один раз)
**Время деплоя:** 5-10 минут (автоматически)
**Радость:** Бесценно! 🎊
