# study-db Patient Management API

REST API for managing patient records and photos in a medical study.

- **Base URL:** `http://localhost:8080`
- **Content-Type (JSON):** `application/json`
- **Multipart upload:** `multipart/form-data`

---

## Patients

### Create a patient

```
POST /api/patients
```

**Required fields:** `patient_code`, `full_name`, `date_of_birth`, `gender`

**Request body:**

```json
{
  "patient_code": "BN001",
  "full_name": "Nguyen Van A",
  "date_of_birth": "1990-05-12",
  "gender": "male",
  "address": "123 Le Loi",
  "phone": "0901234567"
}
```

| Field           | Type   | Required | Validation                 |
| --------------- | ------ | -------- | -------------------------- |
| `patient_code`  | string | yes      | Unique, non-empty          |
| `full_name`     | string | yes      | Non-empty                  |
| `date_of_birth` | string | yes      | `YYYY-MM-DD` format        |
| `gender`        | string | yes      | Must be `male` or `female` |
| `address`       | string | no       | Free text                  |
| `phone`         | string | no       | Free text                  |

**Responses:**

| Status | Description                           |
| ------ | ------------------------------------- |
| 201    | Patient created — returns full object |
| 400    | Validation error — missing/bad field  |
| 409    | Duplicate `patient_code`              |
| 500    | Internal server error                 |

---

### Get a patient by ID

```
GET /api/patients/{id}
```

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |

**Responses:**

| Status | Description                |
| ------ | -------------------------- |
| 200    | Returns the patient object |
| 400    | Invalid ID                 |
| 404    | Patient not found          |
| 500    | Internal server error      |

---

### Update a patient (partial)

```
PUT /api/patients/{id}
```

Omitted fields are left unchanged. Fields set to an explicit value (including empty
string) are applied.

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |

**Request body (all fields optional):**

```json
{
  "phone": "0912345678",
  "address": "456 New Street"
}
```

| Field           | Type   | Validation                          |
| --------------- | ------ | ----------------------------------- |
| `patient_code`  | string | Must not be empty if provided       |
| `full_name`     | string | Must not be empty if provided       |
| `date_of_birth` | string | `YYYY-MM-DD` if provided            |
| `gender`        | string | Must be `male`/`female` if provided |
| `address`       | string | Any value (empty string clears it)  |
| `phone`         | string | Any value (empty string clears it)  |

**Responses:**

| Status | Description                           |
| ------ | ------------------------------------- |
| 200    | Updated — returns full patient object |
| 400    | Validation error                      |
| 404    | Patient not found                     |
| 409    | Duplicate `patient_code`              |
| 500    | Internal server error                 |

---

### Delete a patient

```
DELETE /api/patients/{id}
```

Cascade-deletes all associated photo **rows** from `patient_records`. Orphaned
image files on disk are **not** removed (only explicit photo deletion cleans
disk files).

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |

**Responses:**

| Status | Description                      |
| ------ | -------------------------------- |
| 200    | `{"message": "patient deleted"}` |
| 400    | Invalid ID                       |
| 404    | Patient not found                |
| 500    | Internal server error            |

---

### List patients

```
GET /api/patients?page=1&page_size=20&sort_by=id&order=asc
```

**Query parameters (all optional):**

| Parameter   | Type    | Default | Values                                                                         |
| ----------- | ------- | ------- | ------------------------------------------------------------------------------ |
| `page`      | integer | 1       | ≥1                                                                             |
| `page_size` | integer | 20      | 1–100                                                                          |
| `sort_by`   | string  | `id`    | `id`, `patient_code`, `full_name`, `date_of_birth`, `created_at`, `updated_at` |
| `order`     | string  | `asc`   | `asc`, `desc`                                                                  |

**Response (200):**

```json
{
  "data": [
    {
      "id": 1,
      "patient_code": "BN001",
      "full_name": "Nguyen Van A",
      "date_of_birth": "1990-05-12T00:00:00Z",
      "gender": "male",
      "address": "123 Le Loi",
      "phone": "0901234567",
      "created_at": "2026-10-13T17:18:25Z",
      "updated_at": "2026-10-13T17:18:25Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20
}
```

---

## Photos

Photos are categorised into three kinds that share the same time points:

| `category`     | Meaning                                                    |
| -------------- | ---------------------------------------------------------- |
| `patient`      | Patient photos (skin / lesion photos)                      |
| `prescription` | Prescription photos                                        |
| `serum_zinc`   | Serum-zinc images (order paper + result, each its own row) |

### Add a patient photo

```
POST /api/patients/{id}/photos
```

Uploads an image (max 10 MiB) and attaches it to the patient at a given category
and time point. The file is saved to a per-category subfolder under `public/`
(`patients/`, `prescriptions/`, `serum_zinc/`) with a unique name and served
via `/public/`.

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |

**Request body (`multipart/form-data`):**

| Field        | Type   | Required | Description                                               |
| ------------ | ------ | -------- | --------------------------------------------------------- |
| `category`   | string | yes      | One of: `patient`, `prescription`, `serum_zinc`           |
| `time_point` | string | yes      | One of: `before_treatment`, `week_4`, `week_8`, `week_12` |
| `image`      | file   | yes      | Image file (max 10 MiB)                                   |
| `note`       | string | no       | Optional description                                      |

**Example curl:**

```bash
curl -X POST http://localhost:8080/api/patients/1/photos \
  -F 'category=patient' \
  -F 'time_point=before_treatment' \
  -F 'image=@photo.jpg' \
  -F 'note=baseline'
```

**Responses:**

| Status | Description                                                         |
| ------ | ------------------------------------------------------------------- |
| 201    | Photo created — returns full object                                 |
| 400    | Validation error (bad category, bad time_point, missing file, etc.) |
| 500    | Internal server error                                               |

---

### List photos for a patient

```
GET /api/patients/{id}/photos?category=patient
```

Returns photos for a patient, ordered by creation time (ascending). The optional
`category` query parameter restricts the result to a single image kind; when
omitted, photos of every category are returned.

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |

**Query parameters (optional):**

| Parameter  | Type   | Values                                  |
| ---------- | ------ | --------------------------------------- |
| `category` | string | `patient`, `prescription`, `serum_zinc` |

**Response (200):**

```json
{
  "data": [
    {
      "id": 1,
      "patient_id": 1,
      "category": "patient",
      "time_point": "before_treatment",
      "data": "/public/patients/20261013T102052_40145c87f84446d1.png",
      "note": "baseline",
      "created_at": "2026-10-13T17:20:52Z"
    }
  ]
}
```

---

### Delete a patient photo

```
DELETE /api/patients/{id}/photos/{photoId}
```

Removes the photo **row** from the database **and** deletes the image file from
disk.

**Path parameters:**

| Parameter | Type    | Description     |
| --------- | ------- | --------------- |
| `id`      | integer | Patient ID (≥1) |
| `photoId` | integer | Photo ID (≥1)   |

**Responses:**

| Status | Description                    |
| ------ | ------------------------------ |
| 200    | `{"message": "photo deleted"}` |
| 400    | Invalid ID(s)                  |
| 404    | Photo not found                |
| 500    | Internal server error          |

---

## Common error response format

All error responses use this structure:

```json
{
  "error": "description of the problem"
}
```

| HTTP Status | Meaning               | Common causes                                               |
| ----------- | --------------------- | ----------------------------------------------------------- |
| 400         | Bad request           | Missing fields, bad date format, invalid gender, invalid ID |
| 404         | Not found             | Patient or photo ID does not exist                          |
| 409         | Conflict              | Duplicate `patient_code` on create or update                |
| 500         | Internal server error | Database failure, upload failure, unexpected error          |

---

## Patient object

```json
{
  "id": 1,
  "patient_code": "BN001",
  "full_name": "Nguyen Van A",
  "date_of_birth": "1990-05-12T00:00:00Z",
  "gender": "male",
  "address": "123 Le Loi",
  "phone": "0901234567",
  "created_at": "2026-10-13T17:18:25Z",
  "updated_at": "2026-10-13T17:18:25Z"
}
```

| Field           | Type   | Description                                 |
| --------------- | ------ | ------------------------------------------- |
| `id`            | int    | Auto-increment primary key                  |
| `patient_code`  | string | Unique patient identifier                   |
| `full_name`     | string | Full name                                   |
| `date_of_birth` | string | ISO 8601 date-time (`YYYY-MM-DDTHH:MM:SSZ`) |
| `gender`        | string | `male` or `female`                          |
| `address`       | string | Address (nullable)                          |
| `phone`         | string | Phone number (nullable)                     |
| `created_at`    | string | ISO 8601 row creation timestamp             |
| `updated_at`    | string | ISO 8601 row update timestamp               |

## PatientRecord object

```json
{
  "id": 1,
  "patient_id": 1,
  "category": "patient",
  "time_point": "before_treatment",
  "data": "/public/patients/20261013T102052_40145c87f84446d1.png",
  "note": "baseline",
  "created_at": "2026-10-13T17:20:52Z"
}
```

| Field        | Type   | Description                                          |
| ------------ | ------ | ---------------------------------------------------- |
| `id`         | int    | Auto-increment primary key                           |
| `patient_id` | int    | Foreign key to `patients.id`                         |
| `category`   | string | `patient`, `prescription`, or `serum_zinc`           |
| `time_point` | string | `before_treatment`, `week_4`, `week_8`, or `week_12` |
| `data`       | string | Public URL path or numeric value (serum_zinc)        |
| `note`       | string | Optional note (nullable)                             |
| `created_at` | string | ISO 8601 row creation timestamp                      |

---

## Configuration

The server reads from environment variables (see `.env.server.example`):

| Variable      | Default     | Description           |
| ------------- | ----------- | --------------------- |
| `DB_HOST`     | `127.0.0.1` | PostgreSQL host       |
| `DB_PORT`     | `5432`      | PostgreSQL port       |
| `DB_USER`     | `postgres`  | PostgreSQL user       |
| `DB_PASSWORD` | `studypass` | PostgreSQL password   |
| `DB_NAME`     | `study_db`  | PostgreSQL database   |
| `DB_SSL_MODE` | `disable`   | PostgreSQL SSL mode   |
| `SERVER_PORT` | `8080`      | HTTP listen port      |
| `PUBLIC_DIR`  | `public`    | Directory for uploads |
