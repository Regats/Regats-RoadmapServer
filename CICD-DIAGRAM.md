# 🎨 CI/CD Pipeline Diagram

## Полный процесс автоматического деплоя

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           DEVELOPER WORKFLOW                                 │
└─────────────────────────────────────────────────────────────────────────────┘

    Local Development
    ─────────────────
         │
         │ git add .
         │ git commit -m "..."
         │ git push origin main
         ▼

┌─────────────────────────────────────────────────────────────────────────────┐
│                           GITHUB ACTIONS                                     │
│                                                                              │
│  ┌──────────────┐                                                           │
│  │   Trigger    │  ◄── Push to main/master                                 │
│  └──────┬───────┘                                                           │
│         │                                                                    │
│         ▼                                                                    │
│  ┌──────────────────────────────────────────────────────────┐              │
│  │              PARALLEL BUILD STAGE                         │              │
│  │  ┌────────────┐  ┌────────────┐  ┌────────────┐          │              │
│  │  │   Auth     │  │  Academic  │  │  Roadmap   │  ...     │              │
│  │  │  Service   │  │  Service   │  │  Service   │          │              │
│  │  └─────┬──────┘  └─────┬──────┘  └─────┬──────┘          │              │
│  │        │                │                │                 │              │
│  │        ▼                ▼                ▼                 │              │
│  │    Build Image      Build Image     Build Image           │              │
│  │        │                │                │                 │              │
│  │        ▼                ▼                ▼                 │              │
│  │  ghcr.io/user/   ghcr.io/user/   ghcr.io/user/           │              │
│  │  roadmap-auth    roadmap-acad    roadmap-road             │              │
│  └──────┬───────────────┬────────────────┬──────────────────┘              │
│         │               │                │                                   │
│         └───────────────┴────────────────┘                                   │
│                         │                                                    │
│                         ▼                                                    │
│         ┌───────────────────────────────┐                                   │
│         │   Push to GitHub Container    │                                   │
│         │         Registry (ghcr.io)    │                                   │
│         └───────────────┬───────────────┘                                   │
│                         │                                                    │
└─────────────────────────┼───────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                        SSH CONNECTION                                        │
│                                                                              │
│         GitHub Actions ──────SSH──────▶ Production Server                   │
│         (with SSH_PRIVATE_KEY)                                              │
└─────────────────────────┬───────────────────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                      PRODUCTION SERVER                                       │
│                                                                              │
│  ┌────────────────────────────────────────────────────┐                     │
│  │  1. Login to GitHub Container Registry             │                     │
│  │     docker login ghcr.io                           │                     │
│  └────────────────┬───────────────────────────────────┘                     │
│                   │                                                          │
│                   ▼                                                          │
│  ┌────────────────────────────────────────────────────┐                     │
│  │  2. Pull Latest Images                             │                     │
│  │     docker compose pull                            │                     │
│  └────────────────┬───────────────────────────────────┘                     │
│                   │                                                          │
│                   ▼                                                          │
│  ┌────────────────────────────────────────────────────┐                     │
│  │  3. Run Deploy Script (./deploy.sh)                │                     │
│  │                                                     │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.1 Backup Databases                │          │                     │
│  │  │      ✓ Auth DB    → backup/          │          │                     │
│  │  │      ✓ Academic   → backup/          │          │                     │
│  │  │      ✓ Roadmap    → backup/          │          │                     │
│  │  │      ✓ User       → backup/          │          │                     │
│  │  │      ✓ Notification → backup/        │          │                     │
│  │  └──────────────┬───────────────────────┘          │                     │
│  │                 │                                   │                     │
│  │                 ▼                                   │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.2 Stop Old Containers             │          │                     │
│  │  │      docker compose down             │          │                     │
│  │  └──────────────┬───────────────────────┘          │                     │
│  │                 │                                   │                     │
│  │                 ▼                                   │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.3 Start New Containers            │          │                     │
│  │  │      docker compose up -d            │          │                     │
│  │  └──────────────┬───────────────────────┘          │                     │
│  │                 │                                   │                     │
│  │                 ▼                                   │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.4 Wait for Services (10s)         │          │                     │
│  │  └──────────────┬───────────────────────┘          │                     │
│  │                 │                                   │                     │
│  │                 ▼                                   │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.5 Health Checks                   │          │                     │
│  │  │      ✓ Auth Service     :8081        │          │                     │
│  │  │      ✓ Academic Service :8082        │          │                     │
│  │  │      ✓ Roadmap Service  :8083        │          │                     │
│  │  │      ✓ User Service     :8084        │          │                     │
│  │  │      ✓ Notification     :8085        │          │                     │
│  │  └──────────────┬───────────────────────┘          │                     │
│  │                 │                                   │                     │
│  │                 ▼                                   │                     │
│  │  ┌──────────────────────────────────────┐          │                     │
│  │  │  3.6 Cleanup                         │          │                     │
│  │  │      - Old images (>24h)             │          │                     │
│  │  │      - Old backups (>7 days)         │          │                     │
│  │  └──────────────────────────────────────┘          │                     │
│  └────────────────┬───────────────────────────────────┘                     │
│                   │                                                          │
│                   ▼                                                          │
│  ┌────────────────────────────────────────────────────┐                     │
│  │  4. Verify Deployment                              │                     │
│  │     docker compose ps                              │                     │
│  │     Health check results                           │                     │
│  └────────────────┬───────────────────────────────────┘                     │
└───────────────────┼─────────────────────────────────────────────────────────┘
                    │
                    ▼
            ┌───────────────┐
            │   SUCCESS ✅   │  ──▶  Notification (optional)
            └───────────────┘

═══════════════════════════════════════════════════════════════════════════════

                        PARALLEL CI CHECKS
                        (On Pull Requests)

┌─────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│  PR Created/Updated                                                         │
│         │                                                                    │
│         ├─────────▶ LINT          ──▶  golangci-lint (5 services)          │
│         │                                                                    │
│         ├─────────▶ TEST          ──▶  go test with PostgreSQL & Redis     │
│         │                                                                    │
│         ├─────────▶ BUILD         ──▶  docker build (all services)         │
│         │                                                                    │
│         └─────────▶ SECURITY      ──▶  Trivy vulnerability scan            │
│                                                                              │
│                      All must pass before merge ✅                          │
└─────────────────────────────────────────────────────────────────────────────┘

═══════════════════════════════════════════════════════════════════════════════

                        ROLLBACK SCENARIO

┌─────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│  Deployment Failed ❌                                                        │
│         │                                                                    │
│         ▼                                                                    │
│  Option 1: Git Revert                                                       │
│         git revert HEAD                                                     │
│         git push                                                            │
│         └──▶ New deployment triggered automatically                         │
│                                                                              │
│  Option 2: Manual Rollback                                                  │
│         SSH to server                                                       │
│         cd /opt/roadmap                                                     │
│         git checkout PREVIOUS_COMMIT                                        │
│         ./deploy.sh                                                         │
│                                                                              │
│  Option 3: Restore from Backup                                              │
│         cd /opt/roadmap/backups                                             │
│         Restore database from latest backup                                 │
│         ./deploy.sh                                                         │
└─────────────────────────────────────────────────────────────────────────────┘

═══════════════════════════════════════════════════════════════════════════════

                         TIME ESTIMATES

Development → Production:
  ┌──────────────────────────┬─────────────┐
  │ Code changes             │ Your time   │
  │ git push                 │ 5 seconds   │
  │ GitHub Actions build     │ 3-5 minutes │
  │ Push to registry         │ 1-2 minutes │
  │ Deploy to server         │ 2-3 minutes │
  │ Health checks            │ 30 seconds  │
  └──────────────────────────┴─────────────┘
  Total: ~7-10 minutes (automatic!)

Without CI/CD (manual):
  ┌──────────────────────────┬─────────────┐
  │ SSH to server            │ 1 minute    │
  │ git pull                 │ 1 minute    │
  │ docker compose build     │ 10 minutes  │
  │ docker compose up        │ 2 minutes   │
  │ Manual health check      │ 2 minutes   │
  │ Fix issues               │ 5-30 min    │
  └──────────────────────────┴─────────────┘
  Total: ~20-45 minutes (manual + error prone!)
