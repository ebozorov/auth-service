# Tizim bo'yicha qarorlar

Loyiha tuzilishi, ishga tushirish, sozlamalar va infratuzilma. Barcha qarorlar ro'yxati: [DECISION.md](../DECISION.md).

## 1. Tizim kim uchun

Ishxona xodimlari uchun ichki tizim. Userlar oldindan kiritiladi. O'zi ro'yxatdan o'tish (sign-up) yo'q.

## 9. Admin va userlarni kiritish (Keycloak kabi)

- Har bir userda bitta rol bo'ladi (`users.role`): `admin` (to'liq ruxsat) yoki `user` (faqat o'qish). Rollar hardcoded, permissionlar bu servisda yo'q: 24-qaror ([database](database.md)).
- Birinchi admin server ishga tushganda yaratiladi. Bazada birorta ham admin bo'lmasa, `INITIAL_ADMIN_EMAIL` (va `INITIAL_ADMIN_NAME`) dan foydalaniladi. Admin bor bo'lsa, bu o'zgaruvchilar e'tiborga olinmaydi. `APP_ENV=dev` da `INITIAL_ADMIN_EMAIL` standart qiymati `admin@localhost` (`config/config.yaml`). Test va prod da bu standart qiymat ishlatilmaydi.
- Birinchi admin ham boshqalar kabi email orqali magic link bilan kiradi.
- Keyingi userlarni admin `/users` API orqali qo'shadi, o'zgartiradi, o'chiradi (`enabled = false`) va ularning sessionlarini tugatadi.

## 10. Limitlar — environment variable orqali

25-qaror bilan yangilangan: jadvaldagi limitlar va muddatlar (`SIGN_IN_REQUEST_TTL` … `REFRESH_TOKEN_TTL`) endi env'dan o'qilmaydi, ular `config/config.yaml` ning `dynamic` bo'limida. `SIGN_IN_REDIRECT_URL` va `PUBLIC_URL` statik sozlama bo'lib qoldi. Koddagi standart qiymatlar:

| O'zgaruvchi | Standart | Ma'nosi |
|---|---|---|
| `SIGN_IN_REQUEST_TTL` | `10m` | magic link amal qilish muddati |
| `SIGN_IN_USER_LIMIT` | `5` | bitta userga `SIGN_IN_USER_WINDOW` ichida so'rovlar soni |
| `SIGN_IN_USER_WINDOW` | `1h` | |
| `SIGN_IN_IP_LIMIT` | `20` | bitta IP'dan `SIGN_IN_IP_WINDOW` ichida so'rovlar va noto'g'ri link urinishlari soni |
| `SIGN_IN_IP_WINDOW` | `1h` | |
| `ACCESS_TOKEN_TTL` | `15m` | access token muddati |
| `REFRESH_TOKEN_TTL` | `720h` | session (refresh token) muddati |
| `SIGN_IN_REDIRECT_URL` | `/` | brauzerda link ochilgandan keyin yo'naltiriladigan manzil |
| `PUBLIC_URL` | `http://localhost:5000` | tashqaridan ko'rinadigan manzil, emaildagi link shu bilan boshlanadi |

## 11. IP bo'yicha limit auth-service ichida

- IP limit auth-service'ning o'zida, xotirada (in-memory) hisoblanadi. Tashqi servis (Redis va boshqalar) ishlatilmaydi.
- Proxy ortida ishlaganda haqiqiy IP `TRUST_PROXY=true` bo'lsagina olinadi.
- Server qayta ishga tushsa, hisoblagich nolga tushadi.
- Tizim Kubernetes'da bir nechta instance (pod) bo'lib ishlaydi va har bir pod o'zicha hisoblaydi. Shuning uchun amaldagi limit taxminan `SIGN_IN_IP_LIMIT × podlar soni` bo'ladi. Bu qabul qilingan: user limiti (8-qaror, [flows](flows.md)) Postgres'da hisoblanadi va hamma podlar uchun umumiy.

## 13. Email: SMTP orqali, auth-service'ning o'zi yuboradi

- Xatni auth-service'ning o'zi yuboradi, broker yoki alohida mail servis ishlatilmaydi. SMTP sozlamalari `config/config.yaml` ning `smtp` bo'limida, env ustun: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`. Standart manzil — lokal Mailpit (`localhost:1025`).
- Faylda `smtp.host: ""` bo'lsa, xat yuborilmaydi, link logga yoziladi. Bunga faqat `dev` da ruxsat bor: link bir martalik parol, logi esa boshqa joyga yig'ilishi mumkin (26-qaror). `test` va `prod` da `SMTP_HOST` va `SMTP_PORT` majburiy: Mailpit uchun standart qiymatlar u yerda qabul qilinmaydi.
- Xat fonda yuboriladi, shunda javob vaqtidan email tizimda bor-yo'qligini bilib bo'lmaydi.

## 14. ID: Sonyflake

- ID'larni ilova **Sonyflake** usulida yaratadi (`github.com/sony/sonyflake`). Tizim Kubernetes'da bir nechta pod bo'lib ishlaydi va ID butun klaster bo'ylab noyob bo'lishi kerak.
- ID tuzilishi (63 bit):

| Qism | Bit | Ma'nosi |
|---|---|---|
| vaqt | 39 | boshlang'ich sanadan beri 10 ms birliklarda, ~174 yil yetadi |
| ketma-ketlik | 8 | bitta pod 10 ms ichida 256 tagacha ID beradi (~25 600 ID/soniya) |
| machine ID | 16 | podning private IP manzilining oxirgi 16 biti |

- Machine ID podning IP manzilidan olinadi. Kubernetes'da har bir pod klaster ichida o'z IP'siga ega, shuning uchun ID'lar butun klaster uchun noyob bo'ladi.
- Shart: pod tarmog'i (pod CIDR) `/16` dan katta bo'lmasligi kerak. Aks holda ikki podning IP oxirgi 16 biti bir xil chiqib qolishi mumkin. Klaster sozlanayotganda shu tekshiriladi.
- ID qiymati 2^53 dan katta, shuning uchun API'da string bo'lib yuboriladi (21-qaror, [api](api.md)). Go kodidagi turlari: 22-qaror ([models](models.md)).

## 15. Rejimlar: dev, test va prod

`APP_ENV` uchta qiymatni qabul qiladi:

| Rejim | Nima uchun | Sozlama qayerdan |
|---|---|---|
| `dev` | lokal ishlab chiqish (`make start`) | `config/config.yaml` dagi standart qiymatlar: `docker/compose.yaml` dagi servicelar (Postgres, Mailpit) |
| `test` | avtomatik testlar (`make test`) | hammasi localhost. Integration testlarga kerakli servislarni testcontainers ko'taradi |
| `prod` | Kubernetes, tafsilotlari hali aniqlanmagan | `config/config.yaml` + container environment (namuna: `.env.example`). Prod tekshiruvlari himoya sifatida qoladi: `SMTP_HOST` va `SMTP_PORT` majburiy (`test` da ham, 13-qaror) |

- `make test` hech qanday env faylga bog'liq emas va dev bazasiga ulanmaydi.
- Server env fayl o'qimaydi, lokal ishlash uchun env fayl kerak emas. Repodagi `.env.example` — prod'da beriladigan maxfiy va serverga xos o'zgaruvchilar namunasi, haqiqiy qiymatlar unga yozilmaydi.

### Unit va integration testlar

Integration testlar alohida Go modulida ajratiladi:

- Unit testlar kod yonida, oddiy `*_test.go` fayllarda. Tashqi servis ishlatmaydi.
- Integration testlar alohida `api/test/integration/` papkasida. Ular tizimni tashqaridan, client kabi tekshiradi: HTTP so'rov yuboradi va javobni tekshiradi (sign-in → link → refresh → logout, admin amallari va hokazo).
- `api/test/integration/` o'z `go.mod` iga ega (`auth-service/test/integration`, `replace auth-service => ../..`). Shunday qilib testcontainers va uning dependencylari serverning `go.mod`/`go.sum` iga kirmaydi, `go mod download` ularni yuklamaydi. `api/` dagi `go test ./...` boshqa modulni qamramaydi, shuning uchun build tag kerak emas.
- Go'da dev/test/prod uchun alohida dependency bo'limi yo'q (npm'dagi `devDependencies` kabi). Binary'ga faqat `api/cmd/server` import qiladigan paketlar kiradi, `_test.go` importlari hech qachon kirmaydi; ajratish faqat `go.mod` ni toza saqlash uchun. `APP_ENV` (dev/test/prod) esa build'ga emas, runtime sozlamaga ta'sir qiladi: hamma rejimda bitta binary.
- Ikkala modulda server dependencylari bir xil versiyada bo'lishi kerak, aks holda testlar prod'dagidan boshqa kodni sinaydi. Test moduli biror server dependency'sini ko'tarsa (MVS), root'da ham shu versiyaga ko'tariladi.
- Bitta `TestMain` testcontainers orqali Postgres va Mailpit'ni ko'taradi, barcha integration testlar shulardan foydalanadi. Buning uchun Docker kerak.
- Integration testlar `Config` ni env orqali emas, struct sifatida o'zi yig'adi: baza va SMTP manzillari faqat konteynerlardan olinadi.
- Testlar serverni import qila olishi uchun server `main.go` dan `api/internal/app` ga chiqarilgan: `app.New(cfg)` serverni yig'adi, `Serve(ln)` ishga tushiradi. Testlar uni `127.0.0.1:0` da ko'taradi.
- Har bir test client'i o'z IP'si bilan keladi (`TRUST_PROXY` yoqilgan, `X-Forwarded-For`), shuning uchun testlar bir-birining IP limitini sarflamaydi. Vaqtni oldinga surish (link yoki session muddati o'tishi) uchungina baza to'g'ridan-to'g'ri o'zgartiriladi.

```
api/test/integration/
├── go.mod              alohida modul: testcontainers faqat shu yerda
├── main_test.go        TestMain: Postgres, Mailpit konteynerlari va server
├── helpers_test.go     client (IP, cookie), login, Mailpit'dan link olish
├── signin_test.go      sign-in: app va brauzer oqimi, link, limitlar
├── tokens_test.go      refresh, logout, JWKS orqali tekshirish, info
├── sessions_test.go
└── users_test.go       /users: rol bo'yicha ruxsat, admin amallari
```

`make test` barcha testlarni cache'siz ishlatadi (Docker kerak):

```sh
make test    # cd api && go test -count=1 ./...  +  cd api/test/integration && go test -count=1 ./...
```

## 17. API va web UI bitta servisda

auth-service o'z web UI'si bilan birga keladi (Keycloak kabi): login sahifalari va admin konsol API bilan bitta server va bitta portda.

- Kod ikkita papkada: `api/` — Go moduli, `web/` — React. Umumiy narsalar (`docs/`, `docker/`, `config/`, `Makefile`) repo ildizida.
- Web build `web/dist` ga tushadi, server uni diskdan beradi (`web.dir`, env `WEB_DIR`). Node faqat build vaqtida kerak. Docker image va release arxiviga `web/dist` binary bilan birga kiradi.
- Build binary ichiga embed qilinmaydi: server baribir `config.yaml`, migrationlar va `openapi.json` ni diskdan o'qiydi, embed esa Go kodini web build'ga bog'lab qo'yadi (build'siz kompilyatsiya bo'lmaydi).
- `web/dist` topilmasa, `dev` da server ogohlantirish yozib faqat API bilan ishlaydi (`make dev` da sahifani Vite beradi). `test` va `prod` da ishga tushmaydi: web UI'siz deploy sezilmay qolmasligi kerak.
- API yo'llari: 19-qaror ([api](api.md)). Web UI routing'i va steki: 20-qaror ([web](web.md)).

## 25. Dinamik sozlamalar: fayl va qayta yuklash

Hamma sozlama bitta faylda: `config/config.yaml`. Standart qiymatlar ham shu yerda ko'rinadi, lokal env fayl kerak emas.

Ba'zi sozlamalarni server qayta ishga tushmasdan o'zgartirish kerak, masalan hujum paytida limitni pasaytirish. Buning uchun sozlamalar ikki guruhga bo'linadi.

| Guruh | Qayerda | O'zgarsa |
|---|---|---|
| **Statik** | `config/config.yaml`, env ustun | restart kerak |
| **Dinamik** | `config/config.yaml`, `dynamic` bo'limi | server faylni qayta o'qiydi, restart kerak emas |

- **Dinamik sozlamalar** — faqat limitlar va muddatlar:

| Kalit | Standart | Oldingi env |
|---|---|---|
| `sign_in_request_ttl` | `10m` | `SIGN_IN_REQUEST_TTL` |
| `sign_in_user_limit` | `5` | `SIGN_IN_USER_LIMIT` |
| `sign_in_user_window` | `1h` | `SIGN_IN_USER_WINDOW` |
| `sign_in_ip_limit` | `20` | `SIGN_IN_IP_LIMIT` |
| `sign_in_ip_window` | `1h` | `SIGN_IN_IP_WINDOW` |
| `access_token_ttl` | `15m` | `ACCESS_TOKEN_TTL` |
| `refresh_token_ttl` | `720h` | `REFRESH_TOKEN_TTL` |

- **Qolganlari statik:** baza, port, JWT kaliti, SMTP, `APP_ENV`, `PUBLIC_URL`, `SIGN_IN_REDIRECT_URL`, `OPENAPI_FILE`. Ular ulanishlar va server tuzilishiga ta'sir qiladi, ishlab turgan serverda almashtirish xavfli.
- **Dinamik sozlama faqat faylda.** Env'dagi eski nomlar o'qilmaydi. Aks holda env fayldagi qiymatni bosib, fayl o'zgarishi hech narsa qilmay qolardi. Bitta sozlama — bitta manba.
- **Env ustunligi:** statik qiymat faylda `${VAR:-standart}` ko'rinishida yoziladi. `VAR` berilgan va bo'sh bo'lmasa, o'sha olinadi. Env faqat shunday yozilgan kalitga ta'sir qiladi: faylda oddiy qiymat tursa, o'sha amal qiladi.
- **Almashtirish YAML o'qilgandan keyin** bajariladi, shuning uchun parolda istalgan belgi bo'lishi mumkin.
- **Dev standartlari prod'ga o'tmaydi:** `test`/`prod` da `SMTP_HOST` va `SMTP_PORT` berilmasa server ishga tushmaydi, `INITIAL_ADMIN_EMAIL` berilmasa admin yaratilmaydi.
- **Maxfiy qiymatlar faylga yozilmaydi**, ular faqat env orqali beriladi (`.env.example`).
- **Fayl yo'li:** `CONFIG_FILE` env (standart `config/config.yaml`). Fayl majburiy. `dynamic` bo'limida kalit bo'lmasa, standart qiymat `api/internal/dynamic.go` dan olinadi (`DefaultDynamic`), majburiy statik qiymat bo'lmasa server ishga tushmaydi.
- **Qayta yuklash:** server fayl turgan **papkani** kuzatadi (`fsnotify`), faylning o'zini emas: Kubernetes ConfigMap faylni symlink almashtirish orqali yangilaydi. Ketma-ket hodisalar qisqa kutish (debounce) bilan bitta qayta o'qishga birlashadi.
- **Xato fayl serverni to'xtatmaydi:** yangi fayl o'qiladi va tekshiriladi (musbat son, musbat muddat, noma'lum kalit yo'q — kalit nomidagi xato ko'rinsin). Xato bo'lsa, server eski qiymatlar bilan ishlashda davom etadi va xatoni log'ga yozadi. Ishga tushishda xato fayl esa server ishga tushmaydi.
- **Kod qiymatni har safar o'qiydi:** sozlamalar `atomic.Pointer` ichida, yangilanish butun struct'ni bir zumda almashtiradi. Kod qiymatni ishga tushishda nusxalab olmaydi, kerak bo'lganda oxirgi qiymatni oladi. O'zgarish log'ga eski → yangi qiymat bilan yoziladi.
- **O'zgarish faqat yangi narsalarga ta'sir qiladi:** muddat yaratilishda hisoblanadi (`expires_at`, token `exp`). `access_token_ttl` yoki `refresh_token_ttl` o'zgarsa, mavjud token va sessionlar eski muddat bilan qoladi. Limit va oyna o'zgarishi keyingi tekshiruvdan boshlab kuchga kiradi.
- **Kutubxona:** `fsnotify` va `gopkg.in/yaml.v3`, loader o'zimizniki. `viper`/`koanf` ishlatilmaydi: sozlamalar soni kam va `api/internal/config.go` allaqachon qo'lda yozilgan.
- **Prod:** fayl Kubernetes ConfigMap'dan papka sifatida ulanadi (`subPath` bilan emas, aks holda fayl yangilanmaydi). ConfigMap o'zgargach, kubelet faylni ~1 daqiqa ichida yangilaydi. Har bir pod faylni o'zi qayta o'qiydi, shuning uchun podlar qisqa vaqt turli qiymatda ishlashi mumkin. Bu qabul qilingan.

## 26. Loglar: `slog`, strukturali, secretlarsiz

Loglar keyinchalik Loki kabi tizimga yig'iladi va boshqa odamlar ham o'qiydi. Shuning uchun ular mashina o'qiy oladigan formatda bo'ladi va ularga secret tushmaydi.

- **Kutubxona:** standart `log/slog`. `main` uni `slog.SetDefault` qiladi, shunda standart `log` paketi ham shu handler orqali yozadi. GORM o'zining `logger.NewSlogLogger` adapteri orqali ulanadi. Tashqi logger (zap, zerolog) kerak emas.
- **Format:** `LOG_FORMAT` — `text` yoki `json`. Standart qiymat `dev` da `text` (terminalda o'qish uchun), `test` va `prod` da `json` (log yig'uvchi uchun). `LOG_LEVEL` — `debug`, `info` (standart), `warn`, `error`. Ikkalasi ham statik sozlama.
- **Request logi:** har bir so'rovga bitta `request` yozuvi: `request_id`, `method`, `path`, `status`, `duration_ms`, `ip`, `bytes`, `error`. 5xx `ERROR` darajasida, qolgani `INFO`. Middleware xato handler'ni o'zi chaqiradi, shuning uchun yozuvdagi status client olgan status bilan bir xil. `recover` logger'dan keyin turadi, shunda panic ham shu yozuvga tushadi. Ichki xatolar client'ga ko'rsatilmaydi, faqat shu yozuvda bo'ladi.
- **Logga yozilmaydi:**
  - **Query string.** Sign-in linkining tokeni query'da keladi, shuning uchun faqat `c.Path()` yoziladi.
  - **Header va body:** cookie, `Authorization`, refresh token, device secret, request body ichidagi email.
  - **Email manzili.** Xatolarda `user_id` yoziladi. Manzil kerak bo'lsa (birinchi admin), `internal.MaskEmail` bilan: `b***@example.com`.
  - **SQL parametrlari.** GORM sekin yoki xato query'ni parametrsiz yozadi (`ParameterizedQueries`): unda email, IP va token hash'lari bo'ladi.
- **Istisno — dev'da xat matni.** `smtp.host` bo'sh bo'lsa, xat (link bilan) logga `WARN` bo'lib yoziladi. Config buni faqat `dev` da ruxsat beradi (13-qaror).
- **Keyingi qadam:** OpenTelemetry qo'shilganda loglarga `trace_id` va `span_id` qo'shiladi. Shuning uchun so'rov ichidagi loglar context bilan yoziladi (`slog.LogAttrs(c.UserContext(), ...)`).

## Ochiq savollar

- Dinamik sozlamalar git'da saqlanib, ConfigMap'ga avtomatik yetkaziladimi (ArgoCD, Flux) yoki qo'lda `kubectl apply` qilinadimi?
- Prod Kubernetes'da ishlaydi. Qolgan tafsilotlar (qaysi SMTP server, ingress, secretlar) hali aniqlanmagan.
