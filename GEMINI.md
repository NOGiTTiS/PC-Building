# 🧠 GEMINI.md - Project Brain & Memory System
## TUNorth-PC Building Simulator

> **โปรเจกต์:** Web-based Interactive 3D PC Building Simulator  
> **องค์กร/สังกัด:** TUNorth  
> **ไฟล์หลักอ้างอิง:** [`docs/spec.md`](file:///D:/PC-Build/docs/spec.md) | [`docs/implementation_plan.md`](file:///D:/PC-Build/docs/implementation_plan.md)

---

## 📌 1. กฎเหล็กประจำโปรเจกต์ (Strict Rules & Guidelines)

1. 🚫 **ห้ามใส่ Semicolon (`;`) ในไฟล์ TypeScript / JavaScript ทุกไฟล์อย่างเด็ดขาด** (Standard JS/TS Style `semi: false`)
2. 🎨 **UI Design Tokens เท่านั้น (ห้าม Hardcode Hex Color):**
   - สีหลัก Brand Color: `brand-500` (`#5f06c4`), Palette: `brand-50` ถึง `brand-950` ตามตัวอย่างใน [`design/gemini-code-1786624157296.html`](file:///D:/PC-Build/design/gemini-code-1786624157296.html)
   - ฟอนต์หลัก: **Prompt** (รองรับภาษาไทย/อังกฤษ)
   - รองรับ **Light Mode** และ **Dark Mode** (ตั้งค่าผ่าน Tailwind CSS v4 `@custom-variant dark (&:where(.dark, .dark *));`)
3. 📦 **Package Manager:** ฝั่ง Frontend **ต้องใช้ Bun เท่านั้น** (ห้ามใช้ npm/yarn)
4. ⚙️ **Backend:** Go (Fiber v2 + GORM + PostgreSQL 17 + Air Hot Reload)
5. 🔄 **ขั้นตอนการทำงานแบ่งตาม Phase:**
   - ทำงานทีละขั้นตอนตาม Checklist ใน [`docs/spec.md`](file:///D:/PC-Build/docs/spec.md)
   - หลังทำแต่ละขั้นเสร็จ ให้ทำเครื่องหมาย `[x]` ใน [`docs/spec.md`](file:///D:/PC-Build/docs/spec.md)
   - หลังทำเสร็จครบใน Phase ให้ **หยุด และรายงานสิ่งที่ต้องทดสอบ** เพื่อให้ผู้ใช้งานทดสอบก่อนเริ่ม Phase ถัดไป

---

## 🛠️ 2. สถาปัตยกรรมและเทคโนโลยี (Tech Stack)

### **Frontend (`frontend/`)**
- **Framework:** Next.js 16 (App Router) + TypeScript
- **Styling:** Tailwind CSS v4 + Design Tokens + `next-themes` (Dark/Light mode)
- **Icons:** `lucide-react`
- **Utils:** `clsx`, `tailwind-merge` (`cn()` helper ใน [`frontend/lib/utils.ts`](file:///D:/PC-Build/frontend/lib/utils.ts))
- **3D Engine (Phase 3+):** Three.js + `@react-three/fiber` (R3F) + `@react-three/drei` + Zustand state management

### **Backend (`backend/`)**
- **Language & Framework:** Go 1.25/1.26 + Fiber v2 (`github.com/gofiber/fiber/v2`)
- **Database & ORM:** PostgreSQL 17 + GORM (`gorm.io/gorm` + `gorm.io/driver/postgres`)
- **Authentication:** JWT (`github.com/golang-jwt/jwt/v5`) + Bcrypt (`golang.org/x/crypto/bcrypt`)
- **Hot Reloading:** Air (`.air.toml`)

### **Infrastructure & Database**
- **Database Container:** Docker Compose PostgreSQL 17 (`postgres:17-alpine`)
- **Database Name:** `tunorth_pc_build`
- **Port:** `5432`

---

## 🗄️ 3. โครงสร้างข้อมูล (Data Models in GORM)

1. **User (`users`):** `id`, `username`, `email`, `password_hash`, `role` (`ADMIN`, `USER`, `GUEST`)
2. **Category (`categories`):** `id`, `code` (`CPU`, `GPU`, `RAM`, `MOTHERBOARD`, `PSU`, `CASE`, `COOLER`, `STORAGE`), `name_th`, `name_en`
3. **Component (`components`):** `id`, `category_id`, `name`, `brand`, `price`, `model_3d_url`, `specs` (JSONB)
4. **SavedBuild (`saved_builds`):** `id`, `user_id`, `build_name`, `total_price`, `calculated_wattage`, `estimated_benchmark_score`, `compatibility_status`
5. **BuildComponent (`build_components`):** `id`, `saved_build_id`, `component_id`, `slot_identifier`, `transformation_matrix`
6. **Scenario (`scenarios`):** `id`, `title_th`, `title_en`, `description_th`, `description_en`, `budget`, `target_requirements`
7. **CareerProgress (`career_progress`):** `id`, `user_id`, `scenario_id`, `is_completed`, `score_achieved`, `completed_at`

---

## 🗺️ 4. สถานะและแผนการพัฒนา (Implementation Status)

- [x] **Phase 1: Environment Setup & Database Foundation** ✅ *COMPLETED*
  - [x] สถาปนาโครงสร้างโปรเจกต์ Next.js 16 (App Router) ด้วย Bun
  - [x] ติดตั้ง Tailwind CSS v4, shadcn/ui และระบบ Dark/Light Mode
  - [x] สถาปนาโครงสร้าง Go 1.26 Backend ด้วย Fiber, Gorm และ Air Hot Reload
  - [x] จัดทำ `docker-compose.yml` สำหรับรัน PostgreSQL 17 ในสภาวะ Dev
  - [x] ออกแบบและรัน Auto-Migration เค้าโครง PostgreSQL Database
  - [x] จัดทำ Seed Data ข้อมูลอุปกรณ์ Hardware และโจทย์ภารกิจเริ่มต้น

- [ ] **Phase 2: Backend REST API & Compatibility Engine** ⏳ *NEXT PHASE*
  - [ ] พัฒนาระบบ Authentication API (Register, Login, JWT Middleware)
  - [ ] พัฒนา CRUD APIs สำหรับ Hardware Components และ Categories
  - [ ] พัฒนา Compatibility Engine Service ใน Go (ตรวจสอบ Socket, RAM Type, Clearance และ Wattage)
  - [ ] พัฒนา Benchmark Score Estimator Service
  - [ ] เขียน Unit Tests สำหรับ Compatibility Logic ใน Go

- [ ] **Phase 3: Frontend Setup & 3D Interactive Workbench Core**
- [ ] **Phase 4: High-Realism Interaction Tools (Screwing, Thermal Paste & Cables)**
- [ ] **Phase 5: Implementation of Core Game Modes**
- [ ] **Phase 6: Virtual Boot, BIOS & Virtual OS Benchmark Simulation**
- [ ] **Phase 7: Admin Dashboard & Saved Build System**
- [ ] **Phase 8: Internationalization (TH/EN), Polishing & Verification**

---

## 🚀 5. คำสั่งที่สำคัญสำหรับการพัฒนา (Cheat Sheet)

### **Frontend**
```bash
cd frontend
bun run dev      # รัน Next.js Dev Server
bun run build    # ทดสอบ Build และ TypeScript type check
```

### **Backend**
```bash
cd backend
go run ./cmd/api   # รัน Backend server
go test ./...      # รัน Unit tests
```

### **Docker Database**
```bash
docker compose up -d    # สตาร์ท PostgreSQL 17
docker compose down     # หยุดการทำงาน
```
