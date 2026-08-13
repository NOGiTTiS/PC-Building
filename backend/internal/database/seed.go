package database

import (
	"log"

	"backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedDatabase(db *gorm.DB) error {
	log.Println("Seeding initial data into database...")

	// 1. Seed Users
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		adminPassHash, _ := bcrypt.GenerateFromPassword([]byte("adminpassword"), bcrypt.DefaultCost)
		studentPassHash, _ := bcrypt.GenerateFromPassword([]byte("studentpassword"), bcrypt.DefaultCost)

		users := []models.User{
			{
				Username:     "admin",
				Email:        "admin@tunorth.ac.th",
				PasswordHash: string(adminPassHash),
				Role:         models.RoleAdmin,
			},
			{
				Username:     "student01",
				Email:        "student@tunorth.ac.th",
				PasswordHash: string(studentPassHash),
				Role:         models.RoleUser,
			},
		}

		for _, u := range users {
			if err := db.Create(&u).Error; err != nil {
				log.Printf("Failed to seed user %s: %v", u.Username, err)
			}
		}
		log.Println("Seeded users (Admin & Student).")
	}

	// 2. Seed Categories
	categories := map[string]models.Category{
		"CPU":         {Code: "CPU", NameTH: "หน่วยประมวลผลกลาง (CPU)", NameEN: "Central Processing Unit (CPU)"},
		"MOTHERBOARD": {Code: "MOTHERBOARD", NameTH: "เมนบอร์ด (Motherboard)", NameEN: "Motherboard"},
		"RAM":         {Code: "RAM", NameTH: "หน่วยความจำหลัก (RAM)", NameEN: "Random Access Memory (RAM)"},
		"GPU":         {Code: "GPU", NameTH: "การ์ดแสดงผล (GPU)", NameEN: "Graphics Processing Unit (GPU)"},
		"STORAGE":     {Code: "STORAGE", NameTH: "อุปกรณ์จัดเก็บข้อมูล (Storage)", NameEN: "Storage Drive (SSD/HDD)"},
		"PSU":         {Code: "PSU", NameTH: "เพาเวอร์ซัพพลาย (Power Supply)", NameEN: "Power Supply Unit (PSU)"},
		"COOLER":      {Code: "COOLER", NameTH: "ระบบระบายความร้อน CPU (Cooler)", NameEN: "CPU Cooler"},
		"CASE":        {Code: "CASE", NameTH: "เคสคอมพิวเตอร์ (Computer Case)", NameEN: "Computer Case"},
	}

	categoryIDs := make(map[string]models.Category)
	for code, cat := range categories {
		var existing models.Category
		if err := db.Where("code = ?", code).First(&existing).Error; err != nil {
			newCat := cat
			db.Create(&newCat)
			categoryIDs[code] = newCat
		} else {
			categoryIDs[code] = existing
		}
	}
	log.Println("Seeded Categories.")

	// 3. Seed Components
	var componentCount int64
	db.Model(&models.Component{}).Count(&componentCount)
	if componentCount == 0 {
		components := []models.Component{
			// CPUs
			{
				CategoryID: categoryIDs["CPU"].ID,
				Name:       "Intel Core i5-13400F",
				Brand:      "Intel",
				Price:      6590.00,
				Model3DURL: "/models/cpu_intel_i5.glb",
				Specs:      `{"socket":"LGA1700","wattage":65,"cores":10,"threads":16,"base_clock":"2.5GHz","boost_clock":"4.6GHz"}`,
			},
			{
				CategoryID: categoryIDs["CPU"].ID,
				Name:       "AMD Ryzen 5 7600X",
				Brand:      "AMD",
				Price:      7990.00,
				Model3DURL: "/models/cpu_amd_ryzen5.glb",
				Specs:      `{"socket":"AM5","wattage":105,"cores":6,"threads":12,"base_clock":"4.7GHz","boost_clock":"5.3GHz"}`,
			},

			// Motherboards
			{
				CategoryID: categoryIDs["MOTHERBOARD"].ID,
				Name:       "MSI MAG B760M MORTAR WIFI DDR5",
				Brand:      "MSI",
				Price:      5890.00,
				Model3DURL: "/models/mobo_b760m.glb",
				Specs:      `{"socket":"LGA1700","form_factor":"M-ATX","ram_type":"DDR5","ram_slots":4,"max_ram_gb":192}`,
			},
			{
				CategoryID: categoryIDs["MOTHERBOARD"].ID,
				Name:       "ASUS TUF GAMING B650-PLUS WIFI",
				Brand:      "ASUS",
				Price:      7490.00,
				Model3DURL: "/models/mobo_b650.glb",
				Specs:      `{"socket":"AM5","form_factor":"ATX","ram_type":"DDR5","ram_slots":4,"max_ram_gb":192}`,
			},

			// RAMs
			{
				CategoryID: categoryIDs["RAM"].ID,
				Name:       "Kingston FURY Beast DDR5 32GB (16GBx2) 6000MHz",
				Brand:      "Kingston",
				Price:      4290.00,
				Model3DURL: "/models/ram_ddr5.glb",
				Specs:      `{"ram_type":"DDR5","capacity_gb":32,"speed_mhz":6000,"modules":2}`,
			},
			{
				CategoryID: categoryIDs["RAM"].ID,
				Name:       "Corsair Vengeance LPX DDR4 16GB (8GBx2) 3200MHz",
				Brand:      "Corsair",
				Price:      1690.00,
				Model3DURL: "/models/ram_ddr4.glb",
				Specs:      `{"ram_type":"DDR4","capacity_gb":16,"speed_mhz":3200,"modules":2}`,
			},

			// GPUs
			{
				CategoryID: categoryIDs["GPU"].ID,
				Name:       "NVIDIA GeForce RTX 4070 12GB",
				Brand:      "NVIDIA",
				Price:      20900.00,
				Model3DURL: "/models/gpu_rtx4070.glb",
				Specs:      `{"wattage":200,"length_mm":242,"recommended_psu_wattage":650,"vram_gb":12}`,
			},
			{
				CategoryID: categoryIDs["GPU"].ID,
				Name:       "AMD Radeon RX 7800 XT 16GB",
				Brand:      "AMD",
				Price:      18900.00,
				Model3DURL: "/models/gpu_rx7800xt.glb",
				Specs:      `{"wattage":263,"length_mm":267,"recommended_psu_wattage":700,"vram_gb":16}`,
			},

			// Storage
			{
				CategoryID: categoryIDs["STORAGE"].ID,
				Name:       "Samsung 980 PRO M.2 NVMe SSD 1TB",
				Brand:      "Samsung",
				Price:      3490.00,
				Model3DURL: "/models/ssd_m2.glb",
				Specs:      `{"interface":"M.2 NVMe PCIe 4.0","capacity_gb":1000,"read_speed_mbps":7000,"write_speed_mbps":5000}`,
			},

			// PSUs
			{
				CategoryID: categoryIDs["PSU"].ID,
				Name:       "Corsair RM750e 750W 80+ Gold Fully Modular",
				Brand:      "Corsair",
				Price:      3890.00,
				Model3DURL: "/models/psu_750w.glb",
				Specs:      `{"wattage":750,"efficiency":"80+ Gold","modular":"Full"}`,
			},

			// Coolers
			{
				CategoryID: categoryIDs["COOLER"].ID,
				Name:       "Thermalright Peerless Assassin 120 SE",
				Brand:      "Thermalright",
				Price:      1350.00,
				Model3DURL: "/models/cooler_air.glb",
				Specs:      `{"type":"Air","height_mm":155,"sockets":["LGA1700","AM5"]}`,
			},

			// Cases
			{
				CategoryID: categoryIDs["CASE"].ID,
				Name:       "NZXT H5 Flow RGB Mid-Tower",
				Brand:      "NZXT",
				Price:      3290.00,
				Model3DURL: "/models/case_nzxt_h5.glb",
				Specs:      `{"form_factor_support":["ATX","M-ATX"],"max_gpu_length_mm":365,"max_cpu_cooler_height_mm":165}`,
			},
		}

		for _, comp := range components {
			if err := db.Create(&comp).Error; err != nil {
				log.Printf("Failed to seed component %s: %v", comp.Name, err)
			}
		}
		log.Println("Seeded Hardware Components.")
	}

	// 4. Seed Scenarios
	var scenarioCount int64
	db.Model(&models.Scenario{}).Count(&scenarioCount)
	if scenarioCount == 0 {
		scenarios := []models.Scenario{
			{
				TitleTH:       "ประกอบคอมพิวเตอร์เล่นเกมงบประหยัด (Budget Gaming PC)",
				TitleEN:       "Budget Gaming PC Build",
				DescriptionTH: "ลูกค้าต้องการประกอบคอมพิวเตอร์เล่นเกมที่มีงบประมาณไม่เกิน 25,000 บาท สามารถรันเกม 1080p ได้ลื่นไหล",
				DescriptionEN: "Build a budget gaming PC under 25,000 THB capable of running 1080p games smoothly.",
				Budget:        25000.00,
				TargetRequirements: `{"min_benchmark_score":5000,"required_ram_gb":16,"max_budget":25000}`,
			},
			{
				TitleTH:       "อัปเกรดเครื่องสำหรับงานตัดต่อวีดีโอ (Pro Content Creator)",
				TitleEN:       "Content Creator Workstation",
				DescriptionTH: "ต้องการจัดสเปกคอมพิวเตอร์ประมวลผลสูงสำหรับงานตัดต่อ Video 4K ในงบไม่เกิน 45,000 บาท",
				DescriptionEN: "Build a workstation for 4K video editing under 45,000 THB.",
				Budget:        45000.00,
				TargetRequirements: `{"min_benchmark_score":9000,"required_ram_gb":32,"max_budget":45000}`,
			},
		}

		for _, sc := range scenarios {
			if err := db.Create(&sc).Error; err != nil {
				log.Printf("Failed to seed scenario %s: %v", sc.TitleEN, err)
			}
		}
		log.Println("Seeded Scenarios.")
	}

	log.Println("Database Seeding complete.")
	return nil
}
