# Technical Requirements & Architecture Plan: TUNorth-PC Building Simulator

## Executive Summary
**TUNorth-PC Building Simulator** เป็นระบบจำลองการประกอบเครื่องคอมพิวเตอร์แบบตอบโต้บนเว็บ (Web-based Interactive 3D PC Building Simulator) โดยต่อยอดจุดเด่นด้านโหมดการเรียนรู้และขั้นตอนการประกอบจาก **Cisco IT Essentials Virtual Desktop** ผสานความสมจริง อิสระ และระบบจำลองสเปกคอมพิวเตอร์ระดับสูงจาก **PC Building Simulator**

---

## 1. System Requirements & Feature Specifications

### 1.1 Core Game / Simulation Modes
1. **Free Build Mode (โหมดประกอบเสรี):** 
   - ให้ผู้ใช้เลือกรุ่นเคส, เมนบอร์ด, ซีพียู, แรม, การ์ดจอ, เพาเวอร์ซัพพลาย, ฮาร์ดดิสก์/SSD, พัดลม และระบบระบายความร้อนได้อย่างอิสระ
   - ไม่มีจำกัดงบประมาณ สามารถบันทึกชุดประกอบ (Saved Builds) ลงในโปรไฟล์ผู้ใช้ได้
2. **Learn & Step-by-Step Mode (โหมดเรียนรู้ตามขั้นตอน):**
   - ถอดแบบโครงสร้างขั้นตอนจาก Cisco IT Essentials Virtual Desktop แบ่งออกเป็น Layer:
     - **Base & Power Layer:** การติดตั้ง Power Supply
     - **Motherboard Layer:** การใส่ CPU, ปิดกระเดื่อง Socket, ทา Thermal Paste, ติดตั้ง Heatsink/Cooler, ติดตั้ง RAM
     - **Adapter Cards Layer:** การติดตั้ง GPU, Wireless NIC, Expansion Cards
     - **Internal & External Disks Layer:** การติดตั้ง SSD (M.2/SATA), HDD, Optical Drive
     - **Cabling Layer:** การเดินสายไฟ 24-Pin ATX, 8-Pin EPS/CPU, PCIe Power, SATA Power & Data, Front Panel Headers
     - **External Cables Layer:** สาย Monitor (HDMI/DP), Keyboard, Mouse, Power Cable
   - มีระบบไฮไลท์ 3D, Tooltips, คำใบ้ และขั้นตอนบังคับเพื่อการศึกษา
3. **Explore / Catalog 3D Mode (โหมดสำรวจอุปกรณ์):**
   - หน้ารายการอุปกรณ์ 3D แบบ Interactive หมุน 360 องศา, ขยายดู Port, Pin, Die, Heatspreader
   - แสดงสเปกทางเทคนิคครบถ้วน (Socket, TDP, Form Factor, Clock Speed, Dimensions, Recommended PSU)
4. **Career / Scenario Mode (โหมดภารกิจ/สถานการณ์ซ่อม):**
   - มีโจทย์จำลองสถานการณ์ เช่น จัดสเปกงบประมาณจำกัด, แก้ปัญหาเครื่องเปิดไม่ติดเนื่องจาก PSU ไฟไม่พอ, อัปเกรดการ์ดจอโดยตรวจสอบ Clearance ความยาวเคส

---

### 1.2 High-Realism 3D Interaction Engine Mechanics
- **Interaction Tools:**
  - **Assembly Tool:** คลิกวางอุปกรณ์เข้าช่อง Snap Point
  - **Screw Tool:** โหมดขันน็อต (กดคลิกค้างขันน็อตยึดเมนบอร์ด, การ์ดจอ, พัดลม, PSU)
  - **Thermal Paste Tool:** คลิกหยอดซิลิโคนลงบน CPU die ก่อนวาง Cooler
  - **Latch Tool:** เปิด-ปิดกระเดื่อง CPU Socket และสลักกด RAM/PCIe Slot
  - **Cable Routing Tool:** คลิกจุดเชื่อมต่อต้นทาง-ปลายทางเพื่อเดินสายไฟ
- **Compatibility Engine (ระบบตรวจสเปก):**
  - CPU Socket vs Motherboard Socket (เช่น LGA1700, AM5)
  - RAM Type vs Motherboard Slot (เช่น DDR4 vs DDR5)
  - Form Factor Compatibility (ATX, Micro-ATX, Mini-ITX vs Case Compatibility)
  - GPU & Cooler Clearance (ความยาว GPU, ความสูง CPU Air Cooler vs ขนาดภายในเคส)
  - Wattage Calculator (คำนวณ TDP รวมเทียบกับ PSU Wattage + 15% Overhead Safety)
- **Virtual Boot & Virtual OS Simulation:**
  - เมื่อกดปุ่ม Power บนเคสที่ประกอบเสร็จ:
    - ถ้าสายไฟไม่ครบ / Wattage ไม่พอ / ขาด Thermal Paste -> เครื่องดับ, ลำโพง BIOS ส่งเสียง Beep Code หรือเกิด Overheat Error
    - ถ้าประกอบถูกต้อง -> พัดลมหมุน, ไฟ RGB ติด, จอภาพขึ้นหน้า Virtual BIOS / Virtual OS Desktop
    - มีแอปพลิเคชันจำลองบน Virtual OS เช่น **TUNorth-Bench (3D Benchmark Score Calculator)** และ **Hardware Monitor (แสดงอุณหภูมิ/ความร้อน)**

---

### 1.3 System Roles & Authentication
- **Guest:** เข้าใช้งานโหมด Free Build และ Explore 3D ได้ทันที
- **User / Student:** สมัครสมาชิก/ล็อกอิน (JWT Authentication), บันทึก Saved Builds, สะสมเกรด/คะแนนจาก Career Scenarios, บันทึก Benchmark Leaderboard
- **Admin:** เข้าถึง Admin Dashboard สำหรับ:
  - จัดการข้อมูล Hardware Catalog (CRUD CPU, GPU, RAM, Motherboard, PSU, Case ฯลฯ)
  - จัดการโจทย์ภารกิจ (Scenario / Mission CRUD)
  - ดูสถิติและผู้ใช้งาน

---

### 1.4 Internationalization (i18n) & UI/UX
- **Dual Language Support:** สลับภาษาไทย (TH) / อังกฤษ (EN) ได้แบบ Dynamic
- **Dark / Light Mode:** รองรับการสลับ Theme สบายตา
- **3D HUD Overlay:**
  - **Hardware Drawer:** แถบเลือกชิ้นส่วนแยกตามหมวดหมู่
  - **Compatibility Badge Status:** แสดงเตือนแบบ Real-time (🟢 Compatible, 🟡 Warning, 🔴 Incompatible)
  - **Real-time Wattage & Thermal Indicator:** แสดงมาตรวัดใช้ไฟรวมและประเมินความร้อน
  - **Camera Controls:** Rotate, Pan, Zoom, Top/Side/Front Preset Views

---

## 2. Technical Stack Architecture

```mermaid
graph TD
    Client[Browser Client] -->|Next.js 16 + Bun| Frontend[Frontend Next.js App Router]
    Frontend -->|Three.js / WebGL| Renderer[3D Canvas Engine]
    Frontend -->|REST API + JWT| Backend[Go 1.26 + Fiber Backend]
    Backend -->|GORM ORM| DB[(PostgreSQL 17)]
    DevOps[Docker Compose] -->|Runs Service| DB
```

- **Frontend & 3D Realism Ecosystem:**
  - **Core 3D Engine:** Three.js + `@react-three/fiber` (R3F) (Declarative React 3D engine)
  - **3D Utilities & Helpers:** `@react-three/drei` (OrbitControls, GLTF Loader, Contact Shadows, Environment HDRI, Html Overlay)
  - **Post-Processing & Visual Effects:** `@react-three/postprocessing` (SSAO สำหรับเงาตามร่องอุปกรณ์, Bloom สำหรับแสง RGB, SMAA สำหรับลดรอยหยัก)
  - **3D Physics & Cable Simulation:** `@react-three/rapier` (3D Physics engine สำหรับการชนและหยด ซิลิโคน) + Three.js `CatmullRomCurve3` (สำหรับจำลองสายไฟโค้งงอสมจริง)
  - **3D Animations:** `@react-spring/three` / Framer Motion (สำหรับอนิเมชันขันน็อต, เปิดสลัก CPU, พัดลมหมุน)
  - **3D Asset Optimization:** Draco Compression + `gltfjsx` (บีบอัดและแปลงไฟล์ 3D `.glb` เป็น React components)
  - **Styling & UI:** Tailwind CSS v4 + shadcn/ui + Dark/Light mode
  - **State Management:** Zustand (สำหรับ 3D State, Assembly progress, Cable connections)
  - **i18n:** Dynamic TH/EN i18n Context
  - **Package Manager:** **Bun** ( strictly NO npm/yarn )
- **Backend:**
  - Go 1.26 + Fiber v2 (Fast HTTP Web Framework)
  - Hot Reloading (Dev): Air (`github.com/cosmtrek/air`)
  - ORM: Gorm (`gorm.io/gorm` + `gorm.io/driver/postgres`)
  - Auth: JWT (`golang-jwt/jwt`) + Bcrypt
- **Database & Infrastructure:**
  - PostgreSQL 17
  - Docker Compose: สำหรับ PostgreSQL 17 ในช่วง Dev
  - Multi-stage Dockerfile สำหรับ Go Backend และ Next.js Frontend สู่ Production

---

## 3. Database Schema Design (PostgreSQL 17)

```mermaid
erDiagram
    USERS ||--o{ SAVED_BUILDS : creates
    USERS ||--o{ CAREER_PROGRESS : completes
    CATEGORIES ||--o{ COMPONENTS : contains
    COMPONENTS ||--o{ BUILD_COMPONENTS : used_in
    SAVED_BUILDS ||--o{ BUILD_COMPONENTS : contains
    SCENARIOS ||--o{ CAREER_PROGRESS : tracked_by

    USERS {
        uuid id PK
        string username
        string email
        string password_hash
        string role "GUEST | USER | ADMIN"
        datetime created_at
    }

    COMPONENTS {
        uuid id PK
        string name
        uuid category_id FK
        string brand
        decimal price
        string model_3d_url
        jsonb specs "socket, wattage, dimensions, form_factor, ram_type"
        datetime created_at
    }

    SAVED_BUILDS {
        uuid id PK
        uuid user_id FK
        string build_name
        decimal total_price
        integer calculated_wattage
        integer benchmark_score
        datetime created_at
    }

    SCENARIOS {
        uuid id PK
        string title_th
        string title_en
        text description
        decimal budget
        jsonb requirements "target_specs, required_score, faulty_component_id"
    }
```

---

## 4. Proposed File Structure

### Backend (Go 1.26 + Fiber)
```
backend/
├── cmd/
│   └── api/
│       └── main.go
├── config/
│   └── config.go
├── internal/
│   ├── database/
│   │   ├── db.go
│   │   └── seed.go
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   ├── component_handler.go
│   │   ├── build_handler.go
│   │   └── scenario_handler.go
│   ├── middleware/
│   │   └── auth_middleware.go
│   ├── models/
│   │   ├── user.go
│   │   ├── component.go
│   │   ├── build.go
│   │   └── scenario.go
│   └── services/
│       ├── compatibility_service.go
│       └── benchmark_service.go
├── .env.example
├── Dockerfile
├── go.mod
└── go.sum
```

### Frontend (Next.js 16 + Bun)
```
frontend/
├── app/
│   ├── [locale]/
│   │   ├── (auth)/
│   │   │   ├── login/page.tsx
│   │   │   └── register/page.tsx
│   │   ├── (dashboard)/
│   │   │   ├── free-build/page.tsx
│   │   │   ├── learn/page.tsx
│   │   │   ├── catalog/page.tsx
│   │   │   ├── career/page.tsx
│   │   │   └── saved-builds/page.tsx
│   │   ├── admin/
│   │   │   ├── components/page.tsx
│   │   │   └── scenarios/page.tsx
│   │   └── page.tsx
│   ├── layout.tsx
│   └── globals.css
├── components/
│   ├── 3d/
│   │   ├── CanvasViewport.tsx
│   │   ├── PCContainer.tsx
│   │   ├── ComponentModel.tsx
│   │   ├── ScrewInteraction.tsx
│   │   ├── CableInteraction.tsx
│   │   └── Controls.tsx
│   ├── hud/
│   │   ├── HardwareDrawer.tsx
│   │   ├── CompatibilityCheck.tsx
│   │   ├── WattageMeter.tsx
│   │   ├── ToolSelector.tsx
│   │   └── VirtualOSModal.tsx
│   └── ui/ (shadcn/ui components)
├── store/
│   └── useBuildStore.ts
├── public/
│   ├── models/ (GLTF/GLB 3D models)
│   └── locales/ (TH/EN JSON files)
├── bun.lock
├── package.json
└── tailwind.config.ts
```

---

## 5. Implementation Roadmap & Phases

### Phase 1: Infrastructure & Data Models
- Setup Docker Compose for PostgreSQL 17
- Initialize Go Fiber backend structure, Gorm DB connection, and auto-migrations
- Seed initial Hardware Catalog data (Intel LGA1700, AMD AM5 CPUs, RTX 4070/RX 7800 GPUs, DDR4/DDR5 RAMs, ATX/M-ATX cases, PSUs, Coolers)
- Seed initial Career Scenarios

### Phase 2: High-Realism Compatibility & Business Logic API
- Create Go backend compatibility service (Socket check, Clearance check, Wattage calculation, Benchmark score estimation)
- Implement Auth APIs (Register, Login, JWT verification)
- Implement Hardware Catalog APIs & Admin CRUD

### Phase 3: Frontend Setup & 3D Interactive Workbench
- Initialize Next.js 16 app with Bun (`bun create next-app`)
- Install & configure Tailwind CSS v4, shadcn/ui, Dark/Light mode
- Build Three.js 3D Viewport (`@react-three/fiber`) with camera orbit controls
- Implement 3D Assembly Snapping logic, Tool mode switching (Assemble, Screw, Thermal Paste, Cable)

### Phase 4: Full Game Modes & Virtual OS Simulation
- Implement **Free Build Mode** with dynamic Part Selector & HUD
- Implement **Learn Step-by-Step Mode** with Cisco IT Essentials-style guided steps & highlights
- Implement **Explore Mode** 360-degree model viewer
- Implement **Career Scenarios Mode** with objective checking
- Implement **Virtual OS & Virtual Boot Modal** with BIOS POST screen & TUNorth-Bench score app

### Phase 5: Internationalization (i18n), Verification & Polish
- Add TH / EN language toggle
- Run verification tests, automated build checks with Bun, and API endpoint verification

---

## Verification Plan

### Automated Tests
- Backend Go Tests: `go test ./...`
- Frontend Build Check: `bun run build`
- Type Check: `bun run tsc --noEmit`

### Manual Verification
- Test registration, login, and JWT token issuance
- Test Free Build 3D assembly (Socket check, Screwing, Cabling, Thermal paste)
- Test Virtual Boot -> check if Fans rotate, RGB lights turn on, and Virtual OS displays correct benchmark score
- Test Language Switch (TH/EN) & Theme Switch (Dark/Light)
