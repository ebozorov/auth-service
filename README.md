# auth-service

Ishxona xodimlari uchun autentifikatsiya API. Parol yo'q: xodim email kiritadi va emailga kelgan magic link orqali kiradi. Har bir session bitta qurilma hisoblanadi, uni istalgan vaqtda tugatish mumkin.

## Hujjatlar

| Fayl | Mazmuni |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | arxitektura: kirish oqimi, endpointlar, kod tuzilmasi, JWT, ma'lumotlar bazasi |
| [docs/DECISION.md](docs/DECISION.md) | arxitektura qarorlari va ularning sabablari |
| [docs/api/openapi.json](docs/api/openapi.json) | API hujjati (OpenAPI 3) |

## Papkalar

| Papka | Mazmuni |
|---|---|
| `api/` | Go server: kod, migrationlar, testlar (`go` buyruqlari shu yerda beriladi) |
| `web/` | web UI (React) |
| `docs/`, `docker/`, `config/` | hujjatlar, Docker fayllari, sozlamalar |

`make` buyruqlari repo ildizidan beriladi.

## Talablar

- Go 1.26+
- Node.js 22+ (faqat web UI build uchun)
- Docker (PostgreSQL va Mailpit uchun)
- `make`, `openssl`

## Tez boshlash

```sh
make services-up       # tashqi servicelar (docker/compose.yaml)
make web-install       # web UI paketlari (bir marta)
make start             # build + kalit + server: web http://localhost:5000, API http://localhost:5000/api/v1
```

Server ishga tushganda migrationlar avtomatik qo'llanadi. To'xtatish: `make stop`.

Sozlamalar `config/config.yaml` da, standart qiymatlar lokal ishlashga tayyor. Bazada admin bo'lmasa, server `admin@localhost` adminini yaratadi. Xatlar Mailpit'ga boradi: http://localhost:8025.

## Rejimlar

Rejim `APP_ENV` orqali tanlanadi:

| `APP_ENV` | Qachon |
|---|---|
| `dev` | lokal ishlab chiqish (standart) |
| `test` | test muhiti |
| `prod` | production |

## API hujjati

API hujjati [docs/api/openapi.json](docs/api/openapi.json) da qo'lda yuritiladi, ishlab turgan server uni `/api/v1/openapi.json` da beradi. Ko'rish yoki sinash uchun faylni Postman, Swagger Editor yoki boshqa OpenAPI vositasiga yuklang (27-qaror, [docs/decisions/api.md](docs/decisions/api.md)).

## Sozlamalar

Hamma sozlama va standart qiymatlar `config/config.yaml` da (25-qaror, [docs/decisions/system.md](docs/decisions/system.md)). Faylda `${VAR:-standart}` yozilgan joyda environment ustun, masalan:

```sh
APP_PORT=8080 make start
```

| | Qayerda | O'zgarsa |
|---|---|---|
| **Statik** | `app`, `log`, `database`, `jwt`, `openapi`, `sign_in`, `admin`, `smtp` bo'limlari, env ustun | restart kerak (`make reload`) |
| **Dinamik** | `dynamic` bo'limi (limitlar, token muddatlari), env'dan olinmaydi | server o'zi qayta o'qiydi. Xato bo'lsa, eski qiymatlar qoladi va xato log'ga yoziladi |

Prod da maxfiy va serverga xos qiymatlar container environment orqali beriladi, ro'yxati: [.env.example](.env.example). `SMTP_HOST` va `SMTP_PORT` u yerda majburiy. Server env faylni o'zi o'qimaydi. `config.yaml` Kubernetes ConfigMap'dan ulansa, unda hamma bo'lim bo'lishi kerak.

## Buyruqlar

| Buyruq | Tavsif |
|---|---|
| `make build` | web UI va `bin/auth-service` binary'ni yig'ish |
| `make dev` | live rejim: web http://localhost:5173. Web o'zgarishlari darhol ko'rinadi (Vite), Go kodi yoki sozlama o'zgarsa server qayta ishga tushadi (air, `.air.toml`). Emaildagi link ham 5173 ga keladi. Ctrl+C bilan to'xtaydi |
| `make start` | build, kalit yaratish va serverni fonda ishga tushirish (log: `logs/auth-service.log`) |
| `make stop` / `make status` | serverni to'xtatish / holatini ko'rish |
| `make reload` | graceful restart: joriy so'rovlar tugaydi, server yangi sozlamalar bilan qayta ishga tushadi (`dynamic` bo'limi uchun kerak emas) |
| `make services-up` / `services-down` / `services-status` | `docker/compose.yaml` dagi servicelar: PostgreSQL, Mailpit (UI: http://localhost:8025) |
| `make build-image` | `docker/Dockerfile` dan image: `auth-service:<versiya>` va `auth-service:latest` |
| `make compose-up` / `compose-down` | `docker/compose.app.yaml`: tayyor image, PostgreSQL, Mailpit birga, to'liq sinov uchun; `certs/` bind qilinadi |
| `make keys` | `JWT_PRIVATE_KEY_PATH` ga RSA private key yaratish (mavjud bo'lsa tegmaydi) |
| `make web-install` | web UI paketlarini o'rnatish (`npm ci`) |
| `make web-dev` | Vite dev server (http://localhost:5173), API so'rovlari Go serverga proxy qilinadi |
| `make web-build` | web UI'ni `api/internal/web/dist` ga build qilish |
| `make web-types` | `docs/api/openapi.json` dan `web/src/api/schema.d.ts` ni qayta yaratish |
| `make test` | barcha testlar cache'siz: unit + integration (testcontainers, Docker kerak). |
