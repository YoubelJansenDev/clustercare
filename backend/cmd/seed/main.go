package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/clustercare/backend/internal/config"
	"github.com/clustercare/backend/internal/security"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// cmd/seed inserts initial master data (clusters, departments, renovation fee catalog)
// and optional initial accounts ONLY from environment variables (zero hardcoded credentials, Security #18).
func main() {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if strings.EqualFold(appEnv, "production") {
		panic("cmd/seed DILARANG dijalankan pada lingkungan produksi (Security #18)")
	}
	_ = config.LoadDotEnv(".env")
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		panic("cmd/seed DILARANG dijalankan pada lingkungan produksi (Security #18)")
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		panic("DATABASE_URL wajib diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	// 1. Clusters
	clusters := []struct{ code, name, desc string }{
		{"TAMAN_ASRI", "Cluster Taman Asri", "Kawasan hunian hijau dekat taman utama"},
		{"GREEN_VALLEY", "Cluster Green Valley", "Kawasan hunian utara dengan akses boulevard"},
		{"MELATI_RESIDENCE", "Cluster Melati Residence", "Kawasan hunian timur dekat fasilitas olahraga"},
	}
	for _, c := range clusters {
		_, _ = pool.Exec(ctx, `
			INSERT INTO clusters (code, name, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (code) DO NOTHING
		`, c.code, c.name, c.desc)
	}

	// 2. Departments
	depts := []struct{ code, name, desc string }{
		{"SIPIL", "Dept. Sipil & Bangunan", "Penanganan atap bocor, dinding retak, dan renovasi bangunan"},
		{"LANDSCAPE", "Dept. Landscape & Lingkungan", "Penanganan pohon tumbang, taman, dan kebersihan lingkungan"},
		{"INFRA_MEP", "Dept. Infrastruktur & MEP", "Penanganan jalan banjir, drainase, penerangan jalan, dan kelistrikan umum"},
		{"ESTATE", "Dept. Perizinan & Estate", "Administrasi perizinan renovasi dan ketertiban lingkungan"},
	}
	for _, d := range depts {
		_, _ = pool.Exec(ctx, `
			INSERT INTO departments (code, name, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (code) DO NOTHING
		`, d.code, d.name, d.desc)
	}

	// 3. Renovation Fee Catalog (server-side source of truth, Security #3)
	fees := []struct {
		rType, complexity, name, desc string
		price                         int64
		isDeposit                     bool
	}{
		{"MINOR", "LOW", "Izin Renovasi Minor — Ringan", "Pengecatan fasad, perbaikan ringan, penggantian pagar tanpa ubah struktur", 350000, false},
		{"MINOR", "MEDIUM", "Izin Renovasi Minor — Sedang", "Pemasangan kanopi carport, renovasi teras, perubahan fasad minor", 750000, false},
		{"MINOR", "MEDIUM", "Deposit Jaminan Kebersihan (Minor)", "Deposit dikembalikan setelah renovasi selesai tanpa kerusakan fasilitas umum", 500000, true},
		{"MAJOR", "HIGH", "Izin Renovasi Mayor — Standar", "Perluasan ruangan, renovasi dapur belakang, perubahan tata ruang dalam", 1500000, false},
		{"MAJOR", "STRUCTURAL", "Izin Renovasi Mayor — Struktural", "Penambahan lantai, perubahan struktur beton/kolom/atap utama", 2500000, false},
		{"MAJOR", "STRUCTURAL", "Deposit Jaminan Infrastruktur & Kebersihan (Mayor)", "Deposit perlindungan jalan, saluran, dan kebersihan selama renovasi mayor", 1500000, true},
	}
	var count int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM renovation_fee_catalog`).Scan(&count)
	if count == 0 {
		for _, f := range fees {
			_, _ = pool.Exec(ctx, `
				INSERT INTO renovation_fee_catalog (renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, f.rType, f.complexity, f.name, f.desc, f.price, f.isDeposit)
		}
	}

	// 4. Optional initial accounts from ENV only (no hardcoded passwords in repo)
	if email, pass := strings.TrimSpace(os.Getenv("SEED_PIC_EMAIL")), os.Getenv("SEED_PIC_PASSWORD"); email != "" && pass != "" {
		name := strings.TrimSpace(os.Getenv("SEED_PIC_NAME"))
		if name == "" {
			name = "Estate PIC"
		}
		hash, err := security.HashPassword(pass)
		if err != nil {
			panic(err)
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO users (full_name, email, password_hash, role, is_active)
			VALUES ($1, LOWER($2), $3, 'PIC', TRUE)
			ON CONFLICT (email) DO NOTHING
		`, name, email, hash)
		if err != nil {
			panic(err)
		}
		fmt.Println("seed user PIC:", email)
	}

	if email, pass := strings.TrimSpace(os.Getenv("SEED_DEPT_EMAIL")), os.Getenv("SEED_DEPT_PASSWORD"); email != "" && pass != "" {
		name := strings.TrimSpace(os.Getenv("SEED_DEPT_NAME"))
		if name == "" {
			name = "Staf Departemen"
		}
		code := strings.TrimSpace(os.Getenv("SEED_DEPT_CODE"))
		if code == "" {
			code = "SIPIL"
		}
		var deptID uuid.UUID
		if err := pool.QueryRow(ctx, `SELECT id FROM departments WHERE code = $1`, code).Scan(&deptID); err == nil {
			hash, err := security.HashPassword(pass)
			if err != nil {
				panic(err)
			}
			_, err = pool.Exec(ctx, `
				INSERT INTO users (full_name, email, password_hash, role, department_id, is_active)
				VALUES ($1, LOWER($2), $3, 'DEPARTMENT_STAFF', $4, TRUE)
				ON CONFLICT (email) DO NOTHING
			`, name, email, hash, deptID)
			if err != nil {
				panic(err)
			}
			fmt.Println("seed user DEPT:", email)
		}
	}

	if email, pass := strings.TrimSpace(os.Getenv("SEED_RESIDENT_EMAIL")), os.Getenv("SEED_RESIDENT_PASSWORD"); email != "" && pass != "" {
		name := strings.TrimSpace(os.Getenv("SEED_RESIDENT_NAME"))
		if name == "" {
			name = "Warga Cluster"
		}
		hash, err := security.HashPassword(pass)
		if err != nil {
			panic(err)
		}
		var userID uuid.UUID
		err = pool.QueryRow(ctx, `
			INSERT INTO users (full_name, email, password_hash, role, is_active)
			VALUES ($1, LOWER($2), $3, 'RESIDENT', TRUE)
			ON CONFLICT (email) DO UPDATE SET updated_at = NOW()
			RETURNING id
		`, name, email, hash).Scan(&userID)
		if err == nil {
			var clusterID uuid.UUID
			if err := pool.QueryRow(ctx, `SELECT id FROM clusters WHERE code = 'TAMAN_ASRI'`).Scan(&clusterID); err == nil {
				_, _ = pool.Exec(ctx, `
					INSERT INTO units (cluster_id, block, house_number, resident_id)
					VALUES ($1, 'B', '12', $2)
					ON CONFLICT (cluster_id, block, house_number) DO NOTHING
				`, clusterID, userID)
			}
			fmt.Println("seed user RESIDENT:", email)
		}
	}

	fmt.Println("Seeding master data lokal selesai.")
}
