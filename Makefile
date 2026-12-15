# Sozlamalar config/config.yaml da, server uni o'zi o'qiydi. Environment'da berilgan o'zgaruvchi ustun:
# masalan, APP_PORT=8080 make start.

# Go moduli. Server repo ildizidan ishga tushadi: config/, docs/, certs/ yo'llari shunga nisbatan.
API_DIR  := api
# Web build natijasi (web/vite.config.ts dagi outDir bilan bir xil)
WEB_DIST := $(API_DIR)/internal/web/dist

BIN_DIR  := bin
BIN      := $(BIN_DIR)/auth-service
PID_FILE := $(BIN_DIR)/auth-service.pid

# make dev uchun. Fayl nomida versiya bor: AIR_VERSION o'zgarsa, yangisi o'rnatiladi
AIR_VERSION := v1.67.4
AIR         := $(BIN_DIR)/air-$(AIR_VERSION)

LOG_DIR  := logs
LOG_FILE := $(LOG_DIR)/auth-service.log

PRIVATE_KEY := $(or $(JWT_PRIVATE_KEY_PATH),certs/private.pem)
KEYS_DIR    := $(dir $(PRIVATE_KEY))

COMPOSE_FILE     := docker/compose.yaml
COMPOSE_APP_FILE := docker/compose.app.yaml

# Versiya bitta joyda: api/internal/app/app.go dagi Version. Image tegi va release nomi shundan olinadi.
VERSION   := $(shell sed -n 's/^[[:space:]]*Version[[:space:]]*= "\(.*\)"/\1/p' api/internal/app/app.go)
IMAGE     := auth-service
IMAGE_TAG := $(VERSION)

# make release: linux arxitekturalari (GOARCH nomlari)
RELEASE_DIR     := dist
RELEASE_TARGETS := amd64 arm64

# Vite dev server manzili (web/vite.config.ts dagi port bilan bir xil)
WEB_DEV_URL := http://localhost:5173

RUNNING := [ -f $(PID_FILE) ] && kill -0 $$(cat $(PID_FILE)) 2>/dev/null

.PHONY: build build-image release version compose-up compose-down dev start stop reload status services-up services-down services-status keys web-install web-dev web-build web-types web-test test check

# Web build binary ichiga embed qilinadi, shuning uchun avval web build bo'ladi
build: web-build
	go build -C $(API_DIR) -o $(CURDIR)/$(BIN) ./cmd/server

# Docker image: docker/Dockerfile, context — repo ildizi. Teglar: versiya (api/internal/app/app.go) va latest.
build-image:
	docker build -f docker/Dockerfile -t $(IMAGE):$(IMAGE_TAG) -t $(IMAGE):latest .

# Release arxivlari $(RELEASE_DIR)/ ga: har arxitektura uchun statik binary (CGO o'chiq) va
# runtime fayllar (Docker image'dagi bilan bir xil). Fayl nomida versiya yo'q, shuning uchun
# /releases/latest/download/<fayl> linki doimiy. checksums.txt — barcha arxivlarning sha256 qiymati
# (sha256sum formati, sha256sum -c --ignore-missing bilan tekshiriladi).
release: web-build
	@rm -rf $(RELEASE_DIR) && mkdir -p $(RELEASE_DIR)
	@for t in $(RELEASE_TARGETS); do \
		name=$(IMAGE)_linux_$$t; dir=$(RELEASE_DIR)/$$name; \
		mkdir -p $$dir/$(API_DIR) $$dir/docs/api $$dir/config && \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$t \
			go build -C $(API_DIR) -trimpath -ldflags="-s -w" -o $(CURDIR)/$$dir/$(IMAGE) ./cmd/server && \
		cp -r $(API_DIR)/migrations $$dir/$(API_DIR)/ && cp docs/api/openapi.json $$dir/docs/api/ && cp config/config.yaml $$dir/config/ && \
		tar -czf $$dir.tar.gz -C $(RELEASE_DIR) $$name && rm -rf $$dir && \
		echo "$(RELEASE_DIR)/$$name.tar.gz" || exit 1; \
	done
	@cd $(RELEASE_DIR) && sha256sum *.tar.gz > checksums.txt

version:
	@echo $(VERSION)

keys: $(PRIVATE_KEY)

# Live rejim: Go server air orqali (.air.toml, Go kodi o'zgarsa qayta ishga tushadi) va
# Vite dev server (HMR). Web $(WEB_DEV_URL) dan ochiladi, emaildagi link ham shu yerga keladi
# (Vite /api ni Go serverga uzatadi). air repo ildizidan ishlaydi, server ham shu yerdan ko'tariladi. Ctrl+C ikkalasini to'xtatadi.
dev: keys $(AIR) $(WEB_DIST)/index.html
	@if $(RUNNING); then echo "auth-service fonda ishlayapti, avval: make stop"; exit 1; fi
	@PUBLIC_URL=$(WEB_DEV_URL) ./$(AIR) -c .air.toml & pid=$$!; \
	trap 'kill $$pid 2>/dev/null; wait $$pid' EXIT INT TERM; \
	cd web && npm run dev

# go install pkg@versiya serverning go.mod iga tegmaydi
$(AIR):
	GOBIN=$(CURDIR)/$(BIN_DIR) go install github.com/air-verse/air@$(AIR_VERSION)
	@mv $(BIN_DIR)/air $@

# Web build binary ichiga embed qilinadi, u bo'lmasa go build ishlamaydi
$(WEB_DIST)/index.html:
	$(MAKE) --no-print-directory web-build

# Web (web/): React SPA, build natijasi $(WEB_DIST) ga tushadi va binary ichiga embed qilinadi
web-install:
	cd web && npm ci

# Vite dev server (:5173), /api va /.well-known so'rovlari Go serverga proxy qilinadi
web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

# docs/api/openapi.json dan web/src/api/schema.d.ts ni qayta yaratadi
web-types:
	cd web && npm run gen:api

# Web testlari: TypeScript tekshiruvi va Vitest. Avval schema.d.ts openapi.json bilan
# mosligi tekshiriladi: farq bo'lsa, make web-types esdan chiqqan.
web-test:
	@tmp=$$(mktemp --suffix=.d.ts) && trap 'rm -f $$tmp' EXIT && \
	cd web && npx openapi-typescript ../docs/api/openapi.json -o $$tmp >/dev/null 2>&1 && \
	if ! cmp -s $$tmp src/api/schema.d.ts; then echo "web/src/api/schema.d.ts eskirgan: make web-types"; exit 1; fi
	cd web && npm test

$(PRIVATE_KEY):
	@mkdir -p $(KEYS_DIR)
	openssl genpkey -quiet -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out $@
	chmod 600 $@

start: build keys
	@mkdir -p $(LOG_DIR)
	@if $(RUNNING); then \
		echo "auth-service allaqachon ishlayapti (PID $$(cat $(PID_FILE)))"; \
	else \
		nohup ./$(BIN) > $(LOG_FILE) 2>&1 & echo $$! > $(PID_FILE); \
		sleep 1; \
		if $(RUNNING); then \
			echo "auth-service ishga tushdi (PID $$(cat $(PID_FILE))), log: $(LOG_FILE)"; \
			grep -E "ishlayapti: |web: |api: " $(LOG_FILE) | sed -E 's/^[0-9/]+ [0-9:]+ /  /'; \
		else \
			echo "auth-service ishga tushmadi:"; tail -n 20 $(LOG_FILE); rm -f $(PID_FILE); exit 1; \
		fi; \
	fi

stop:
	@if $(RUNNING); then \
		pid=$$(cat $(PID_FILE)); kill $$pid; \
		while kill -0 $$pid 2>/dev/null; do sleep 0.1; done; \
		rm -f $(PID_FILE); echo "auth-service to'xtatildi"; \
	else \
		rm -f $(PID_FILE); echo "auth-service ishlamayapti"; \
	fi

# Graceful restart: joriy so'rovlar tugaydi, server yangi sozlamalar bilan ko'tariladi.
# config/config.yaml dagi dynamic bo'limi uchun restart kerak emas.
reload:
	@$(MAKE) --no-print-directory stop start

status:
	@if $(RUNNING); then \
		echo "auth-service ishlayapti (PID $$(cat $(PID_FILE)))"; \
	else \
		echo "auth-service ishlamayapti"; \
	fi

# Tashqi servicelar: ro'yxati $(COMPOSE_FILE) da
services-up:
	docker compose -f $(COMPOSE_FILE) up -d --wait

services-down:
	docker compose -f $(COMPOSE_FILE) down

# Tayyor loyihani to'liq sinash ($(COMPOSE_APP_FILE)): image (make build-image), postgres, mailpit;
# certs/ bind qilinadi. Konteyner host user nomidan ishlaydi, aks holda 600 huquqli kalitni o'qiy olmaydi.
compose-up: keys
	HOST_UID=$$(id -u) HOST_GID=$$(id -g) docker compose -f $(COMPOSE_APP_FILE) up -d --wait

compose-down:
	docker compose -f $(COMPOSE_APP_FILE) down

services-status:
	docker compose -f $(COMPOSE_FILE) ps

# Barcha testlar cache'siz (-count=1) ishlaydi: avval unit, keyin integration testlar
# (testcontainers, Docker kerak). Integration testlar alohida modulda (api/test/integration/go.mod),
# shuning uchun ./... ularni qamramaydi.
test:
	@cd $(API_DIR) && go test -count=1 ./...
	@cd $(API_DIR)/test/integration && go test -count=1 ./...

# Deploydan oldingi tekshiruv: web testlari, keyin Go unit va integration testlar.
check: web-test test
