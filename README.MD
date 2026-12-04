# Baro Backend (Go + Gin + MongoDB)

Backend API สำหรับระบบผู้ใช้ (User) เขียนด้วย **Go + Gin + MongoDB** พร้อมระบบยืนยันตัวตนด้วย **JWT** และ **bcrypt**
รองรับการเชื่อมต่อจาก frontend (เช่น Flutter) ผ่าน CORS

> เดิมโปรเจกต์นี้เป็น template ฝึกหัด Go & Swagger — ดูรากฐาน Swagger ได้ที่
> https://medium.com/julotech/implementing-swagger-in-go-projects-8579a5fb955

---

## Tech Stack

| ส่วน | เทคโนโลยี |
|---|---|
| ภาษา | Go 1.26+ |
| Web Framework | Gin |
| Database | MongoDB (driver `go.mongodb.org/mongo-driver`) |
| Auth | JWT (`github.com/golang-jwt/jwt/v5`, HS256) |
| Password | bcrypt (`golang.org/x/crypto/bcrypt`) |
| CORS | `github.com/gin-contrib/cors` |
| API Docs | Swagger (`swaggo`) |

---

## Features

- `POST /auth/register` — สมัครสมาชิก, hash รหัสผ่านด้วย bcrypt, คืน JWT
- `POST /auth/login` — เข้าสู่ระบบด้วย **email + password**, คืน JWT
- CRUD ผู้ใช้ (`/users`) — ป้องกันด้วย JWT ทุก route
- Middleware ตรวจ `Authorization: Bearer <token>`
- CORS ตั้งค่าได้ผ่าน env (รองรับ Flutter Web / frontend)
- Swagger UI (เปิดเมื่อ `APP_ENV=dev`)
- ชุดทดสอบพร้อมใช้สำหรับ **Bruno** ในโฟลเดอร์ `bruno/`

> รหัสผ่านถูกเก็บเป็น hash (bcrypt) และฟิลด์ `password` ถูกซ่อนด้วย `json:"-"` จึงไม่หลุดออกใน response

---

## Requirements

- Go 1.26 ขึ้นไป
- MongoDB (local หรือ MongoDB Atlas)
- (ทางเลือก) `swag` CLI สำหรับ generate Swagger

---

## Getting Started

```bash
# 1) โหลด dependencies
go mod download

# 2) เตรียม env
copy .env-example .env      # Windows
# cp .env-example .env      # macOS / Linux
# แล้วแก้ค่าใน .env ให้ตรงกับเครื่อง (MONGODB_URI, JWT_SECRET, ...)

# 3) รันเซิร์ฟเวอร์
go run .
```

เปิดใช้งานที่ `http://localhost:8421`
Swagger UI (เมื่อ `APP_ENV=dev`): `http://localhost:8421/swagger/index.html`

> หมายเหตุ: อย่ารัน `go build ./...` เพราะโฟลเดอร์ `lesson0/` มี `func main()` ซ้ำ — ให้ใช้ `go run .` หรือ `go build .`

---

## Environment Variables (`.env`)

| ตัวแปร | ตัวอย่าง | คำอธิบาย |
|---|---|---|
| `APP_ENV` | `dev` | ถ้าเป็น `dev` จะเปิด Swagger UI |
| `GIN_MODE` | `debug` | โหมดของ Gin (`debug` / `release`) |
| `MONGODB_URI` | `mongodb://localhost:27017` | connection string ของ MongoDB |
| `MONGODB_DB` | `test_khem` | ชื่อ database |
| `APP_HOST` | `localhost` | host ที่ใช้แสดงใน Swagger |
| `PORT` | `8421` | พอร์ตของเซิร์ฟเวอร์ |
| `JWT_SECRET` | `change-this-secret-in-production` | กุญแจเซ็น JWT — **ต้องเปลี่ยนใน production** |
| `CORS_ALLOW_ORIGINS` | `*` | origin ที่อนุญาต คั่นด้วย `,` (`*` = ทั้งหมด) |

`.env` ถูก gitignore ไว้ — ใช้ `.env-example` เป็นแม่แบบ

---

## API Endpoints

### Public (ไม่ต้องมี token)

| Method | Path | Body | คำอธิบาย |
|---|---|---|---|
| `POST` | `/auth/register` | `{name, email, password}` | สมัครใหม่ → คืน `{token, user}` (201) |
| `POST` | `/auth/login` | `{email, password}` | เข้าสู่ระบบ → คืน `{token, user}` (200) |

### Protected (ต้องมี `Authorization: Bearer <token>`)

| Method | Path | Body | คำอธิบาย |
|---|---|---|---|
| `GET` | `/users/` | — | ดึงผู้ใช้ทั้งหมด |
| `POST` | `/users/` | `{name, email, password}` | เพิ่มผู้ใช้ (รหัสถูก hash) |
| `GET` | `/users/{id}` | — | ดึงผู้ใช้ตาม id |
| `PUT` | `/users/{id}` | `{name?, email?, password?}` | แก้ไข (ฟิลด์ที่ไม่ส่ง = คงเดิม) |
| `DELETE` | `/users/{id}` | — | ลบผู้ใช้ |

> ⚠️ Path ของ group `/users` **มี `/` ปิดท้าย** (เช่น `POST /users/`) เพราะกำหนดด้วย `router.Group("/users")` + `POST("/")`

---

## Authentication Flow

**1) สมัคร / เข้าสู่ระบบ เพื่อรับ token**

```bash
curl -X POST http://localhost:8421/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Khem","email":"khem@example.com","password":"123456"}'
```

ตัวอย่าง response:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9....",
  "user": {
    "id": "6500f1c2b8e4a1d2c3f4a5b6",
    "name": "Khem",
    "email": "khem@example.com",
    "created_at": "2026-12-04T07:00:00Z",
    "updated_at": "2026-12-04T07:00:00Z"
  }
}
```

**2) ใช้ token เรียก API อื่น**

```bash
curl http://localhost:8421/users/ \
  -H "Authorization: Bearer <token>"
```

- ไม่มี token / token ผิดหรือหมดอายุ → `401 Unauthorized`
- JWT อายุ **24 ชั่วโมง**, payload มี `user_id` และ `email`

---

## ฝั่ง Frontend (Flutter / Web)

ตั้ง base URL ชี้มาที่ backend:

```dart
const baseUrl = 'http://localhost:8421'; // หรือ IP/โดเมนของเซิร์ฟเวอร์
```

- ทุก request ที่ต้องล็อกอิน แนบ header:
  ```
  Authorization: Bearer <token>
  ```
- **CORS** ตั้ง `CORS_ALLOW_ORIGINS` ให้เป็น origin จริงของ frontend ตอน production
  (แอป Flutter แบบ native ไม่ติด CORS อยู่แล้ว — จำเป็นกับ Flutter Web เป็นหลัก)
- ต้องการให้ frontend ภายนอกเชื่อมเข้า backend ในเครื่องระหว่างพัฒนา ใช้ tunnel ได้ เช่น:
  ```bash
  cloudflared tunnel --url http://localhost:8421
  ```
  แล้วใช้ URL ที่ได้เป็น `baseUrl` (URL แบบ quick tunnel เปลี่ยนทุกครั้งที่เปิด)

---

## ทดสอบด้วย Bruno

มี collection พร้อมใช้ในโฟลเดอร์ `bruno/`:

```
bruno/
├─ bruno.json
├─ collection.bru          # collection variable: baseUrl
├─ environments/Local.bru  # env: baseUrl, email
├─ auth/register.bru       # เซฟ token ลง env อัตโนมัติ
├─ auth/login.bru
└─ users/                  # get-all, create, get-by-id, update, delete
```

วิธีใช้:
1. เปิด Bruno → `Open Collection` → เลือกโฟลเดอร์ `bruno/`
2. เลือก Environment = `Local` (หรือใช้ค่า `baseUrl` จาก collection ก็ได้)
3. รัน `Register` แล้ว `Login` (token จะถูกเก็บให้อัตโนมัติ) → จากนั้นรัน request อื่น ๆ ได้เลย

---

## โครงสร้างโปรเจกต์

```
├─ main.go                # entry point, ตั้งค่า router / middleware / swagger
├─ config/                # เชื่อมต่อ MongoDB
├─ models/                # struct ของ document (User)
├─ common/                # request/response + JWT helper
├─ controllers/           # logic ของ auth และ users
├─ middlewares/           # auth (Bearer) + cors + timeout
├─ routes/                # นิยาม route (auth = public, users = protected)
├─ docs/                  # Swagger ที่ generate แล้ว
├─ bruno/                 # Bruno API collection
└─ lesson0/               # บทเรียนพื้นฐาน Go (แยกจาก backend)
```

---

## Security Notes

- `JWT_SECRET` ต้องเป็นค่าลับจริงใน production (อย่าใช้ค่า default)
- ใช้ `GIN_MODE=release` และ `APP_ENV` ที่ไม่ใช่ `dev` เมื่อ deploy
- จำกัด `CORS_ALLOW_ORIGINS` เป็นโดเมนจริง ไม่ควรใช้ `*` ใน production
- หลีกเลี่ยงการ expose backend ผ่าน quick tunnel ในสถานการณ์จริง (ไม่มี uptime guarantee)
