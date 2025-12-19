# ⚡ CI/CD Quick Start Checklist

Краткий чек-лист для быстрой настройки автоматического деплоя.

## ✅ Шаг 1: Подготовка SSH ключа (5 мин)

```bash
# На вашей машине
ssh-keygen -t ed25519 -C "github-deploy" -f ~/.ssh/github_deploy
cat ~/.ssh/github_deploy      # Скопируйте для GitHub
cat ~/.ssh/github_deploy.pub  # Скопируйте для сервера
```

## ✅ Шаг 2: Настройка GitHub Secrets (3 мин)

Перейдите: **Settings → Secrets → Actions → New secret**

Добавьте:
- ☑️ `SERVER_HOST` = IP вашего сервера
- ☑️ `SERVER_USER` = пользователь (root или deploy)
- ☑️ `SSH_PRIVATE_KEY` = содержимое `~/.ssh/github_deploy`
- ☑️ `DEPLOY_PATH` = `/opt/roadmap`

## ✅ Шаг 3: Настройка сервера (10 мин)

```bash
# Подключитесь к серверу
ssh your-user@your-server

# Установите Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# Создайте директорию
sudo mkdir -p /opt/roadmap
sudo chown -R $USER:$USER /opt/roadmap

# Добавьте SSH ключ
mkdir -p ~/.ssh
echo "ВАШИ_ПУБЛИЧНЫЙ_КЛЮЧ" >> ~/.ssh/authorized_keys
chmod 600 ~/.ssh/authorized_keys

# Клонируйте репозиторий
cd /opt/roadmap
git clone https://github.com/YOUR_USERNAME/YOUR_REPO.git .

# Настройте окружение
cp .env.production.example .env
nano .env  # Измените пароли и настройки!

# Создайте docker-compose.yml
ln -s docker-compose.prod.yml docker-compose.yml

# Логин в GitHub Registry
echo YOUR_GITHUB_TOKEN | docker login ghcr.io -u YOUR_USERNAME --password-stdin
```

## ✅ Шаг 4: Настройка GitHub Actions (2 мин)

Отредактируйте `.github/workflows/deploy.yml`:

```yaml
env:
  IMAGE_PREFIX: YOUR_GITHUB_USERNAME/roadmap  # ← ИЗМЕНИТЕ ЭТО!
```

Включите Container Registry:
- **Settings → Actions → General → Workflow permissions → Read and write**

## ✅ Шаг 5: Первый деплой (1 команда!)

```bash
# На вашей машине
git add .
git commit -m "Setup CI/CD"
git push origin main
```

🎉 **Готово!** Теперь смотрите деплой в GitHub Actions.

## 🔍 Проверка

После деплоя, на сервере:

```bash
cd /opt/roadmap
docker compose ps
curl http://localhost:8081/health
```

## 📝 Важно!

### В .env обязательно измените:
- ✅ Все `DB_PASSWORD`
- ✅ `JWT_SECRET` (генерируйте: `openssl rand -base64 64`)
- ✅ `RABBITMQ_PASSWORD`
- ✅ `IMAGE_PREFIX` = ваш GitHub username

### Создайте GitHub Personal Access Token:
1. GitHub → Settings → Developer settings → Personal access tokens → Tokens (classic)
2. Создайте новый token
3. Права: `write:packages`, `read:packages`
4. Используйте для `docker login ghcr.io`

## 🚨 Если что-то пошло не так

### Деплой не запускается?
- Проверьте: **Settings → Actions → General → Allow all actions**

### Ошибка SSH?
```bash
# Проверьте подключение
ssh -i ~/.ssh/github_deploy your-user@your-server
```

### Образы не загружаются?
```bash
# На сервере
docker login ghcr.io
docker pull ghcr.io/YOUR_USERNAME/roadmap-auth:latest
```

### Сервисы не запускаются?
```bash
# На сервере
docker compose logs -f
```

## 📚 Полная документация

Смотрите [CICD.md](./CICD.md) для подробной информации.

---

**Время настройки:** ~20 минут
**После настройки:** Деплой за 5-10 минут автоматически!
