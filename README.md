# study-db

PostgreSQL database instance + schema for a patient study (mẫu giấy bệnh nhân).

## Schema overview

Two tables, normalized from the patient sample paper:

| Table | Purpose |
|-------|---------|
| `patients` | Họ tên, ngày sinh, giới tính, mã số bệnh nhân, địa chỉ, số điện thoại |
| `patient_records` | Mọi hồ sơ của bệnh nhân tại 4 mốc (`before_treatment`, `week_4`, `week_8`, `week_12`) — phân biệt 3 loại qua cột `category`: `patient` (ảnh bệnh nhân), `prescription` (ảnh toa thuốc), `serum_zinc` (kẽm huyết thanh — giá trị số thay vì URL ảnh) |

The `data` column stores either a public URL path (for `patient`/`prescription`) or a numeric value as text (for `serum_zinc`) (`VARCHAR(512)`).

## Files

```
study-db/
├── docker-compose.yml              # PostgreSQL instance definition
├── .env.example                    # copy to .env and edit credentials
├── docker/init/01-schema.sql       # auto-runs on first start (CREATE DATABASE + tables)
├── migrations/
│   ├── 000001_init.up.sql          # portable migration for the Golang project
│   ├── 000001_init.down.sql        # rollback
│   ├── 000002_add_photo_category.up.sql   # add category column to patient_photos
│   ├── 000002_add_photo_category.down.sql # rollback
│   ├── 000003_rename_patient_photos.up.sql   # rename to patient_records, image_url to data
│   └── 000003_rename_patient_photos.down.sql # rollback
└── README.md
```

## Run the MySQL instance (Docker)

```bash
cp .env.example .env       # edit passwords
docker compose up -d
docker compose exec mysql mysql -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" study_db
```

On first start the container runs `docker/init/01-schema.sql`, which creates the
`study_db` database and all tables automatically.

## Using the migration in the Golang project

Copy the `migrations/` folder into your Go project's migrations directory and run
it with your tool of choice, e.g. [golang-migrate](https://github.com/golang-migrate/migrate):

```bash
migrate -path ./migrations \
  -database "mysql://study:changeme_user@tcp(localhost:3306)/study_db" \
  up
```

The migration files contain only `CREATE TABLE` statements (no `CREATE DATABASE`)
so the target database must already exist when running via a migration tool.

## Go API server

The repository also contains a Go HTTP service (`module study-db`) that applies
the embedded migrations on startup and exposes a REST API for patient records
and their photos.

### Project layout

```
study-db/
├── cmd/server/main.go              # entry point: connect -> migrate -> serve
├── internal/
│   ├── config/                     # env-based configuration
│   ├── database/                   # MySQL connection + migration runner
│   ├── model/                      # domain structs
│   ├── repository/                 # SQL access layer
│   ├── handler/                    # HTTP handlers (net/http ServeMux)
│   └── storage/                    # image upload utility
├── migrations/                     # SQL + embed.go (embedded at build time)
└── .env.server.example             # Go server env vars
```

### Configuration

Copy `.env.server.example` to `.env` (or export the vars) and edit as needed:

```
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=study
DB_PASSWORD=studypass
DB_NAME=study_db
SERVER_PORT=8080
PUBLIC_DIR=public
```

The server connects to MySQL (creating the database if missing), runs any
pending `*.up.sql` migrations embedded in the binary, then starts listening.

### Run

```bash
go run ./cmd/server
# or with explicit config:
DB_HOST=127.0.0.1 DB_USER=study DB_PASSWORD=studypass go run ./cmd/server
```

### REST endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST`   | `/api/patients` | Add a patient |
| `GET`    | `/api/patients` | List patients (pagination + `sort_by`) |
| `GET`    | `/api/patients/{id}` | Get a patient by ID |
| `PUT`    | `/api/patients/{id}` | Update one or more patient fields (partial) |
| `DELETE` | `/api/patients/{id}` | Delete a patient |
| `GET`    | `/api/patients/{id}/photos` | List a patient's photos |
| `POST`   | `/api/patients/{id}/photos` | Add a patient photo (multipart) |
| `DELETE` | `/api/patients/{id}/photos/{photoId}` | Delete a patient photo |

📄 **Full API documentation:** [`api-docs.yaml`](api-docs.yaml) (OpenAPI 3.0) and [`api-docs.md`](api-docs.md) (human-readable Markdown).

`GET /api/patients` query params: `page`, `page_size` (default 20, max 100),
`sort_by` (one of `id`, `patient_code`, `full_name`, `date_of_birth`,
`created_at`, `updated_at`), `order` (`asc`/`desc`).

### Example requests

```bash
# Create a patient
curl -X POST http://localhost:8080/api/patients \
  -H 'Content-Type: application/json' \
  -d '{"patient_code":"BN001","full_name":"Nguyen Van A","date_of_birth":"1990-05-12","gender":"male","address":"123 Le Loi","phone":"0901234567"}'

# Update a couple of fields
curl -X PUT http://localhost:8080/api/patients/1 \
  -H 'Content-Type: application/json' \
  -d '{"phone":"0711111111","address":"New Address"}'

# List sorted by name
curl 'http://localhost:8080/api/patients?page=1&page_size=10&sort_by=full_name&order=asc'

# Upload a patient photo at a time point
curl -X POST http://localhost:8080/api/patients/1/photos \
  -F 'category=patient' \
  -F 'time_point=before_treatment' \
  -F 'image=@/path/to/photo.jpg' \
  -F 'note=baseline'

# List only serum-zinc images for a patient
curl 'http://localhost:8080/api/patients/1/photos?category=serum_zinc'
```

### Image upload utility

`internal/storage` provides `Storage.UploadImage(src, subfolder, originalName)`,
which saves a file to `PUBLIC_DIR/{subfolder}/` (e.g. `public/patients/`) under a
unique name and returns the public URL (`/public/{subfolder}/...`). Images are
served back over HTTP from the `/public/` prefix. The subfolder depends on the
image type (`patients`, `prescriptions`, etc.).

