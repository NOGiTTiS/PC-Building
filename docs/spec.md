# Requirement Specification Document (SRS)
## TUNorth-PC Building Simulator

---

## 1. ภาพรวมระบบ (System Overview)

**TUNorth-PC Building Simulator** คือระบบจำลองการประกอบเครื่องคอมพิวเตอร์แบบตอบโต้บนเว็บ (Web-based Interactive 3D PC Building Simulator) ที่พัฒนาขึ้นโดยผสมผสานจุดเด่นของ **Cisco IT Essentials Virtual Desktop** (การเรียนรู้เชิงลึกแบบ Step-by-Step ตามลำดับ Layer และคำแนะนำทางการศึกษา) เข้ากับ **PC Building Simulator** (ความสมจริงระดับสูงของชิ้นส่วน 3D, อิสระในการประกอบ, การตรวจสอบความเข้ากันได้ และการจำลองระบบปฏิบัติการ/Benchmark)

### 1.1 วัตถุประสงค์หลัก (Primary Goals)
1. **เน้นความสมจริงแบบเสรี (High Realism Sandbox & Simulation):** ผู้ใช้สามารถทดลองประกอบคอมพิวเตอร์ได้อย่างสมจริง ตั้งแต่การเปิดกระเดื่อง CPU Socket, ทาซิลิโคน, ขันน็อตยึดอุปกรณ์, และเดินสายไฟรายเส้น
2. **เครื่องมือทางการศึกษาและการวัดผล:** มีโหมดแนะนำขั้นตอนการประกอบตามหลักวิชาการ และโหมดโจทย์ภารกิจแก้ไขปัญหา/จัดสเปกคอมพิวเตอร์ตามงบประมาณ
3. **ระบบประมวลผลและการจำลอง:** คำนวณกำลังไฟ (Wattage), ประเมินความร้อน (Thermal), ตรวจสอบสเปกยิบย่อย (Socket, Clearance, Memory Type) และจำลองการเปิดเครื่อง (Virtual Boot) ไปจนถึงรัน Benchmark

### 1.2 สถาปัตยกรรมและเทคโนโลยีที่ใช้ (Tech Stack)
* **Frontend:** Next.js 16 (App Router) + TypeScript + Tailwind CSS v4 + shadcn/ui + Dark/Light mode
* **3D Engine & Graphics Ecosystem:**
  * Three.js + `@react-three/fiber` (R3F)
  * `@react-three/drei` (OrbitControls, Environment HDRI, ContactShadows, useGLTF)
  * `@react-three/postprocessing` (SSAO, Bloom, SMAA)
  * `@react-three/rapier` (Physics Engine) & Three.js `CatmullRomCurve3` (Cable Curve Simulation)
  * Zustand (State Management)
* **Package Manager:** **Bun** (ห้ามใช้ npm/yarn)
* **Backend:** Go 1.26 + Fiber v2 + Air (Hot reload ใน Dev) + Gorm ORM
* **Database:** PostgreSQL 17
* **DevOps & Environment:** Docker Compose สำหรับ PostgreSQL 17 ในช่วง Dev และ Multi-stage Dockerfile สำหรับ Production
* **Internationalization:** ระบบ 2 ภาษา (ไทย TH / อังกฤษ EN Toggle)

### 1.3 กลุ่มผู้ใช้งานและสิทธิ์ (Target Users & Roles)
1. **Guest:** ใช้งานโหมด Free Build และ Explore 3D Catalog ได้โดยไม่ต้องลงทะเบียน
2. **User / Student:** สมัครสมาชิกและล็อกอินผ่านระบบ JWT บันทึกชุดประกอบคอมพิวเตอร์ (Saved Builds), สะสมความก้าวหน้าในโหมด Career Scenarios, และบันทึกคะแนน Benchmark
3. **Admin:** บริหารจัดการคลังอุปกรณ์ Hardware (CRUD), จัดการโจทย์ภารกิจ (Scenario CRUD) และจัดการผู้ใช้งานผ่าน Admin Dashboard

---

## 2. โครงสร้างข้อมูล (Data Model)

```mermaid
erDiagram
    USERS ||--o{ SAVED_BUILDS : "creates"
    USERS ||--o{ CAREER_PROGRESS : "completes"
    CATEGORIES ||--o{ COMPONENTS : "contains"
    COMPONENTS ||--o{ BUILD_COMPONENTS : "used_in"
    SAVED_BUILDS ||--o{ BUILD_COMPONENTS : "contains"
    SCENARIOS ||--o{ CAREER_PROGRESS : "tracked_by"

    USERS {
        uuid id PK
        string username UK
        string email UK
        string password_hash
        string role "GUEST | USER | ADMIN"
        datetime created_at
        datetime updated_at
    }

    CATEGORIES {
        uuid id PK
        string code UK "CPU, GPU, RAM, MOTHERBOARD, PSU, CASE, COOLER, STORAGE"
        string name_th
        string name_en
    }

    COMPONENTS {
        uuid id PK
        uuid category_id FK
        string name
        string brand
        decimal price
        string model_3d_url
        jsonb specs "socket, wattage, form_factor, ram_type, max_gpu_length, cpu_cooler_height_limit"
        datetime created_at
    }

    SAVED_BUILDS {
        uuid id PK
        uuid user_id FK
        string build_name
        decimal total_price
        integer calculated_wattage
        integer estimated_benchmark_score
        jsonb compatibility_status
        datetime created_at
    }

    BUILD_COMPONENTS {
        uuid id PK
        uuid saved_build_id FK
        uuid component_id FK
        string slot_identifier
        jsonb transformation_matrix
    }

    SCENARIOS {
        uuid id PK
        string title_th
        string title_en
        text description_th
        text description_en
        decimal budget
        jsonb target_requirements "min_benchmark_score, required_ram_gb, max_budget"
        datetime created_at
    }

    CAREER_PROGRESS {
        uuid id PK
        uuid user_id FK
        uuid scenario_id FK
        boolean is_completed
        integer score_achieved
        datetime completed_at
    }
```

---

## 3. ฟีเจอร์ทั้งหมดพร้อม Acceptance Criteria

### Feature 1: Authentication & User Role Management
* **รายละเอียด:** ระบบสมัครสมาชิก, เข้าสู่ระบบด้วย JWT, และแยกสิทธิ์การใช้งาน (Guest, Student/User, Admin)
* **Acceptance Criteria:**
  * ผู้ใช้ทั่วไปสามารถเข้าใช้งาน Free Build และ Explore Mode ได้โดยไม่ต้อง Login
  * ผู้ใช้ลงทะเบียนด้วย Email/Password และสามารถ Login รับ JWT Token ได้อย่างถูกต้อง
  * Admin เท่านั้นที่สามารถเข้าถึง Route `/admin` ได้ หาก User ทั่วไปเข้าถึงจะถูก Redirect ออกพร้อมแสดงการแจ้งเตือน

### Feature 2: Interactive 3D Assembly Engine (Three.js / R3F)
* **รายละเอียด:** พื้นที่ปฏิบัติงาน 3D สำหรับประกอบคอมพิวเตอร์ หมุน/ขยายกล้องได้อย่างอิสระ พร้อมระบบ Snap Point และ Highlight ตำแหน่งการติดตั้ง
* **Acceptance Criteria:**
  * โหลดโมเดล 3D (.glb/.gltf) ของเคสและอุปกรณ์ Hardware ได้อย่างถูกต้อง ลื่นไหล
  * รองรับการคลิกเลือกชิ้นส่วนจาก Hardware Drawer แล้วแสดง Highlight (Snap Point) บนเคสหรือเมนบอร์ด
  * สามารถหมุนกล้อง 360 องศา, ซูมเข้า-ออก, Pan กล้อง และกด Reset Camera View ได้

### Feature 3: High-Realism Interaction Tools
* **รายละเอียด:** เครื่องมือโต้ตอบระดับละเอียด ได้แก่ โหมดกดเปิดสลัก CPU, โหมดทา ซิลิโคน, โหมดขันน็อต (Screw Tool) และโหมดเดินสายไฟ (Cable Tool)
* **Acceptance Criteria:**
  * **CPU Latch:** ต้องกดเปิดสลัก Socket ก่อนจึงจะวาง CPU ลงไปได้ และกดปิดสลักเพื่อล็อก
  * **Thermal Paste:** ต้องเลือกเครื่องมือทาซิลิโคน แล้วคลิกหยอดซิลิโคนลงบน CPU Die ก่อนติดตั้ง Heatsink/Cooler (หากไม่ทา ซิลิโคน ระบบเปิดเครื่องจะแจ้งเตือน Overheat)
  * **Screw Tool:** อุปกรณ์อย่าง Motherboard, GPU, Fan, PSU จะเข้าล็อกก็ต่อเมื่อกดขันน็อตยึดตามจุดที่กำหนดครบถ้วน
  * **Cable Tool:** สามารถกดเชื่อมต่อสายไฟจาก Power Supply (24-pin ATX, 8-pin CPU, PCIe, SATA) ไปยังพอร์ตบนเมนบอร์ด/การ์ดจอได้ โดยสายไฟมีความโค้งงอสมจริง

### Feature 4: Real-time Compatibility & Power Calculator Engine
* **รายละเอียด:** ระบบตรวจสอบความเข้ากันได้ของอุปกรณ์และคำนวณกำลังไฟ/ความร้อนแบบ Real-time
* **Acceptance Criteria:**
  * ตรวจจับความไม่เข้ากัน เช่น CPU Socket ไม่ตรงกับ Motherboard, RAM DDR4 เสียบลงเมนบอร์ด DDR5ไม่ได้
  * ตรวจสอบขนาดพื้นที่ (Clearance) เช่น ความยาวการ์ดจอเกินขนาดเคส, ความสูง CPU Cooler เกินฝาข้างเคส
  * คำนวณ TDP รวมเทียบกับ Wattage ของ PSU พร้อมแสดงสถานะแบดจ์ (🟢 Compatible, 🟡 Warning, 🔴 Incompatible)

### Feature 5: Free Build Mode (โหมดประกอบเสรี)
* **รายละเอียด:** เลือกอุปกรณ์ใดก็ได้จากคลัง ประกอบคอมตามจินตนาการโดยไม่มีจำกัดงบประมาณ
* **Acceptance Criteria:**
  * สามารถเลือกอุปกรณ์จาก Hardware Drawer ได้ทุกหมวดหมู่
  * สามารถบันทึกชุดประกอบ (Save Build) ลงในโปรไฟล์ผู้ใช้ และโหลดชุดประกอบเดิมกลับมาแก้ไขได้

### Feature 6: Learn & Step-by-Step Mode (โหมดเรียนรู้ตามขั้นตอน)
* **รายละเอียด:** การประกอบตามลำดับโครงสร้าง Layer แบบ Cisco IT Essentials Virtual Desktop
* **Acceptance Criteria:**
  * แบ่งการประกอบเป็น 6 Layer ชัดเจน: Power Supply -> Motherboard -> Adapter Cards -> Storage Disks -> Internal Cables -> External Cables
  * มีแถบคำแนะนำ (Step Instructions) และ Highlight บอกอุปกรณ์ที่ต้องหยิบมาใส่ในแต่ละขั้นตอน
  * ไม่สามารถข้ามขั้นตอนสำคัญได้ (เช่น ไม่สามารถใส่ Cooler ได้หากยังไม่วาง CPU)

### Feature 7: Explore / 3D Hardware Catalog Mode
* **รายละเอียด:** โหมดส่องและสำรวจอุปกรณ์ 3D แยกชิ้นพร้อมรายละเอียดสเปก
* **Acceptance Criteria:**
  * แสดงโมเดล 3D ของอุปกรณ์เดี่ยวๆ หมุนได้ 360 องศา
  * มีแผงแสดงข้อมูลสเปกอย่างละเอียด (Socket, TDP, Clock Speed, Memory, Ports, Price)

### Feature 8: Career & Scenario Mode (โหมดภารกิจ)
* **รายละเอียด:** โจทย์ภารกิจจำลอง เช่น จัดสเปกตามงบประมาณ, แก้ไขปัญหาเครื่องเปิดไม่ติด, อัปเกรดชิ้นส่วน
* **Acceptance Criteria:**
  * มีระบบตรวจเงื่อนไขการผ่านภารกิจ (เช่น ประกอบเสร็จในงบที่กำหนด + ทำคะแนน Benchmark ได้ตามเป้า)
  * บันทึกความก้าวหน้าและคะแนนลงในระบบบัญชีผู้ใช้

### Feature 9: Virtual Boot, BIOS & Virtual OS Benchmark
* **รายละเอียด:** ปุ่มจำลองการเปิดเครื่อง หากประกอบถูกจะเข้าสู่ BIOS และ Virtual OS พร้อมแอปทดสอบ Benchmark
* **Acceptance Criteria:**
  * กดปุ่ม Power: หากต่อสายไฟครบ พัดลมหมุน + ไฟ RGB ติด
  * แสดงหน้าจอ Virtual BIOS POST Screen
  * เข้าสู่หน้า Virtual OS Desktop เปิดแอปพลิเคชัน **TUNorth-Bench** เพื่อคำนวณคะแนนประสิทธิภาพ (Benchmark Score)

### Feature 10: Admin Dashboard
* **รายละเอียด:** ระบบบริหารจัดการคลัง Hardware และโจทย์ภารกิจสำหรับผู้ดูแลระบบ
* **Acceptance Criteria:**
  * มีฟอร์มเพิ่ม/แก้ไข/ลบ ข้อมูลอุปกรณ์ Hardware (CRUD) พร้อมการอัปโหลดไฟล์ 3D `.glb`
  * มีฟอร์มจัดการโจทย์ภารกิจ (Scenario CRUD)

### Feature 11: Internationalization (i18n) & Dark/Light Theme
* **รายละเอียด:** สลับภาษาระหว่าง ไทย/อังกฤษ และสลับ Theme หน้าจอ
* **Acceptance Criteria:**
  * ปุ่มสลับภาษา TH/EN เปลี่ยนข้อความทั้งระบบทันทีโดยไม่ต้อง Refresh หน้า
  * ปุ่มสลับ Dark/Light mode ปรับเปลี่ยนโทนสี UI ได้ถูกต้องทุกคอมโพเนนต์

---

## 4. แผนการพัฒนาแบ่งเป็น Phase (Implementation Roadmap)

### 🚀 Phase 1: Environment Setup & Database Foundation
- [x] สถาปนาโครงสร้างโปรเจกต์ Next.js 16 (App Router) ด้วย Bun
- [x] ติดตั้ง Tailwind CSS v4, shadcn/ui และระบบ Dark/Light Mode
- [x] สถาปนาโครงสร้าง Go 1.26 Backend ด้วย Fiber, Gorm และ Air Hot Reload
- [x] จัดทำ `docker-compose.yml` สำหรับรัน PostgreSQL 17 ในสภาวะ Dev
- [x] ออกแบบและรัน Auto-Migration เค้าโครง PostgreSQL Database
- [x] จัดทำ Seed Data ข้อมูลอุปกรณ์ Hardware และโจทย์ภารกิจเริ่มต้น

### 🛠️ Phase 2: Backend REST API & Compatibility Engine
- [ ] พัฒนาระบบ Authentication API (Register, Login, JWT Middleware)
- [ ] พัฒนา CRUD APIs สำหรับ Hardware Components และ Categories
- [ ] พัฒนา Compatibility Engine Service ใน Go (ตรวจสอบ Socket, RAM Type, Clearance และ Wattage)
- [ ] พัฒนา Benchmark Score Estimator Service
- [ ] เขียน Unit Tests สำหรับ Compatibility Logic ใน Go

### 🎨 Phase 3: Frontend Setup & 3D Interactive Workbench Core
- [ ] ติดตั้ง Three.js, `@react-three/fiber`, `@react-three/drei`, และ `@react-three/postprocessing` ผ่าน Bun
- [ ] พัฒนา 3D Viewport Component พร้อม OrbitControls, Lighting และ Environment Map
- [ ] สร้าง Zustand Store สำหรับจัดการ State ของ 3D Workbench (Selected Parts, Assembly Status)
- [ ] พัฒนา HUD Overlay: Hardware Drawer (แผงเลือกอุปกรณ์) และ Compatibility Badge

### 🔧 Phase 4: High-Realism Interaction Tools (Screwing, Thermal Paste & Cables)
- [ ] พัฒนาระบบ Snap Point สำหรับตรวจสอบตำแหน่งการวางอุปกรณ์บนเคสและเมนบอร์ด
- [ ] พัฒนา CPU Socket Latch Mechanic (อนิเมชันเปิด-ปิดกระเดื่อง)
- [ ] พัฒนา Thermal Paste Tool (คลิกหยอด ซิลิโคนบน CPU Die)
- [ ] พัฒนา Screw Tool (โหมดขันน็อตล็อกอุปกรณ์)
- [ ] พัฒนา Cable Routing Tool (ใช้ CatmullRomCurve3 ในการดึงเส้นสายไฟระหว่างพอร์ต)

### 🎮 Phase 5: Implementation of Core Game Modes
- [ ] พัฒนา **Free Build Mode** (เลือกประกอบอิสระ + บันทึกชุดประกอบ Saved Builds)
- [ ] พัฒนา **Learn Step-by-Step Mode** (แบ่ง 6 Layer ตามแบบ Cisco IT Essentials พร้อมคำแนะนำ)
- [ ] พัฒนา **Explore / 3D Hardware Catalog Mode** (หมุนส่องอุปกรณ์ 360 องศา + ดูสเปก)
- [ ] พัฒนา **Career & Scenario Mode** (รับโจทย์ภารกิจ, จัดสเปกตามงบ, ตรวจเงื่อนไขผ่านด่าน)

### 💻 Phase 6: Virtual Boot, BIOS & Virtual OS Benchmark Simulation
- [ ] พัฒนาระบบตรวจสอบเงื่อนไขการเปิดเครื่อง (Check Power, Cable Connections, Thermal Paste)
- [ ] พัฒนา 3D Power On Animations (พัดลมหมุน, ไฟ RGB สว่าง)
- [ ] พัฒนา Modal จอภาพจำลอง Virtual BIOS POST Screen
- [ ] พัฒนา Virtual OS Desktop พร้อมแอปพลิเคชัน **TUNorth-Bench** สำหรับรันประมวลผลคะแนน Benchmark

### 👑 Phase 7: Admin Dashboard & Saved Build System
- [ ] พัฒนาหน้า Admin Dashboard สำหรับจัดการคลัง Hardware (เพิ่ม/แก้ไข/ลบ สเปกและ URL โมเดล 3D)
- [ ] พัฒนาหน้า Admin สำหรับสร้างและแก้ไขโจทย์ภารกิจ (Scenarios)
- [ ] พัฒนาระบบจัดการ Saved Builds ของผู้ใช้งาน (ดูรายการที่เคยบันทึกไว้, โหลดกลับมาแก้ไข)

### 🌐 Phase 8: Internationalization (TH/EN), Polishing & Verification
- [ ] ติดตั้งและตั้งค่าระบบ 2 ภาษา (TH / EN Toggle) ครอบคลุมทุกข้อความและคำแนะนำ 3D
- [ ] ทำ 3D Model Draco Compression และ Optimization เพื่อให้โหลดฉาก 3D ได้รวดเร็ว
- [ ] ทดสอบ Build Frontend ด้วย `bun run build` และ Type Check
- [ ] ทดสอบรันการทำงานร่วมกันระหว่าง Frontend, Backend และ Database
