-- ============================================================================
-- ClusterCare — Complete PostgreSQL Setup Script for DBeaver
-- ============================================================================
-- CARA PAKAI DI DBEAVER:
-- 1. Jika database 'clustercare' belum ada, jalankan baris di bawah ini terlebih dahulu:
--      CREATE DATABASE clustercare;
-- 2. Klik / aktifkan koneksi ke database 'clustercare' di DBeaver.
-- 3. Execute seluruh script di bawah ini (Alt+X / Execute SQL Script).
-- Script ini aman dijalankan ulang (idempotent).
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ----------------------------------------------------------------------------
-- 1. TABLES
-- ----------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS clusters (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(32) NOT NULL UNIQUE,
    name        VARCHAR(120) NOT NULL,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS departments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(32) NOT NULL UNIQUE,
    name        VARCHAR(120) NOT NULL,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name     VARCHAR(120) NOT NULL,
    email         VARCHAR(160) NOT NULL UNIQUE,
    phone         VARCHAR(32) NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    role          VARCHAR(32) NOT NULL CHECK (role IN ('RESIDENT', 'PIC', 'DEPARTMENT_STAFF')),
    department_id UUID REFERENCES departments(id) ON DELETE SET NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS units (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cluster_id   UUID NOT NULL REFERENCES clusters(id) ON DELETE RESTRICT,
    block        VARCHAR(16) NOT NULL,
    house_number VARCHAR(16) NOT NULL,
    resident_id  UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (cluster_id, block, house_number)
);

CREATE TABLE IF NOT EXISTS tickets (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_code            VARCHAR(32) NOT NULL UNIQUE,
    resident_id            UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    unit_id                UUID NOT NULL REFERENCES units(id) ON DELETE RESTRICT,
    category               VARCHAR(32) NOT NULL CHECK (
                               category IN ('UNIT_COMPLAINT', 'PUBLIC_FACILITY', 'MINOR_RENOVATION', 'MAJOR_RENOVATION')
                           ),
    title                  VARCHAR(180) NOT NULL,
    description            TEXT NOT NULL,
    location_detail        VARCHAR(200) NOT NULL DEFAULT '',
    status                 VARCHAR(40) NOT NULL DEFAULT 'OPEN' CHECK (
                               status IN (
                                   'OPEN',
                                   'UNDER_REVIEW',
                                   'AWAITING_PAYMENT',
                                   'PAYMENT_VERIFICATION',
                                   'DISPATCHED',
                                   'IN_PROGRESS',
                                   'PENDING_RESIDENT_CONFIRMATION',
                                   'COMPLETED',
                                   'REOPENED',
                                   'REJECTED'
                               )
                           ),
    assigned_pic_id        UUID REFERENCES users(id) ON DELETE SET NULL,
    assigned_department_id UUID REFERENCES departments(id) ON DELETE SET NULL,
    resident_rating        SMALLINT CHECK (resident_rating IS NULL OR (resident_rating >= 1 AND resident_rating <= 5)),
    resident_feedback      TEXT,
    resident_confirmed_at  TIMESTAMPTZ,
    reopen_count           INTEGER NOT NULL DEFAULT 0 CHECK (reopen_count >= 0),
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ticket_status_logs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id     UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    actor_id      UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    from_status   VARCHAR(40),
    to_status     VARCHAR(40) NOT NULL,
    public_note   TEXT NOT NULL,
    internal_note TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ticket_attachments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id       UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    uploaded_by     UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    attachment_type VARCHAR(32) NOT NULL CHECK (
                        attachment_type IN ('COMPLAINT_PHOTO', 'RENOVATION_PLAN', 'WORK_PROOF', 'REOPEN_PROOF')
                    ),
    storage_key     VARCHAR(255) NOT NULL UNIQUE,
    mime_type       VARCHAR(64) NOT NULL,
    file_size_bytes BIGINT NOT NULL CHECK (file_size_bytes > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS renovation_fee_catalog (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    renovation_type  VARCHAR(16) NOT NULL CHECK (renovation_type IN ('MINOR', 'MAJOR')),
    complexity_level VARCHAR(24) NOT NULL CHECK (complexity_level IN ('LOW', 'MEDIUM', 'HIGH', 'STRUCTURAL')),
    item_name        VARCHAR(160) NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    unit_price_idr   BIGINT NOT NULL CHECK (unit_price_idr >= 0),
    is_deposit       BOOLEAN NOT NULL DEFAULT FALSE,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    updated_by       UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS renovation_invoices (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id        UUID NOT NULL UNIQUE REFERENCES tickets(id) ON DELETE RESTRICT,
    invoice_number   VARCHAR(40) NOT NULL UNIQUE,
    subtotal_idr     BIGINT NOT NULL CHECK (subtotal_idr >= 0),
    deposit_idr      BIGINT NOT NULL CHECK (deposit_idr >= 0),
    total_idr        BIGINT NOT NULL CHECK (total_idr >= 0),
    status           VARCHAR(24) NOT NULL DEFAULT 'ISSUED' CHECK (
                         status IN ('ISSUED', 'PROOF_UPLOADED', 'VERIFIED', 'REJECTED')
                     ),
    notes            TEXT NOT NULL DEFAULT '',
    issued_by        UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    verified_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    verified_at      TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS renovation_invoice_items (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id          UUID NOT NULL REFERENCES renovation_invoices(id) ON DELETE CASCADE,
    fee_catalog_id      UUID NOT NULL REFERENCES renovation_fee_catalog(id) ON DELETE RESTRICT,
    item_name_snapshot  VARCHAR(160) NOT NULL,
    unit_price_snapshot BIGINT NOT NULL CHECK (unit_price_snapshot >= 0),
    is_deposit_snapshot BOOLEAN NOT NULL DEFAULT FALSE,
    quantity            INTEGER NOT NULL CHECK (quantity > 0),
    line_total_idr      BIGINT NOT NULL CHECK (line_total_idr >= 0)
);

CREATE TABLE IF NOT EXISTS payment_proofs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id      UUID NOT NULL REFERENCES renovation_invoices(id) ON DELETE CASCADE,
    uploaded_by     UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    storage_key     VARCHAR(255) NOT NULL UNIQUE,
    mime_type       VARCHAR(64) NOT NULL,
    file_size_bytes BIGINT NOT NULL CHECK (file_size_bytes > 0),
    transfer_date   DATE NOT NULL,
    sender_name     VARCHAR(120) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ----------------------------------------------------------------------------
-- 2. INDEXES (Pagination & Filtering)
-- ----------------------------------------------------------------------------

CREATE INDEX IF NOT EXISTS idx_tickets_resident_created
    ON tickets (resident_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tickets_department_status
    ON tickets (assigned_department_id, status);
CREATE INDEX IF NOT EXISTS idx_tickets_status_category_created
    ON tickets (status, category, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ticket_status_logs_ticket_created
    ON ticket_status_logs (ticket_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_ticket_attachments_ticket
    ON ticket_attachments (ticket_id);
CREATE INDEX IF NOT EXISTS idx_fee_catalog_active_type
    ON renovation_fee_catalog (is_active, renovation_type);
CREATE INDEX IF NOT EXISTS idx_invoices_status_created
    ON renovation_invoices (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payment_proofs_invoice_created
    ON payment_proofs (invoice_id, created_at DESC);

-- ----------------------------------------------------------------------------
-- 3. MASTER DATA AWAL (Clusters, Departments, Renovation Fee Catalog)
-- ----------------------------------------------------------------------------

INSERT INTO clusters (code, name, description) VALUES
    ('TAMAN_ASRI', 'Cluster Taman Asri', 'Kawasan hunian hijau dekat taman utama'),
    ('GREEN_VALLEY', 'Cluster Green Valley', 'Kawasan hunian utara dengan akses boulevard'),
    ('MELATI_RESIDENCE', 'Cluster Melati Residence', 'Kawasan hunian timur dekat fasilitas olahraga')
ON CONFLICT (code) DO NOTHING;

INSERT INTO departments (code, name, description) VALUES
    ('SIPIL', 'Dept. Sipil & Bangunan', 'Penanganan atap bocor, dinding retak, dan renovasi bangunan'),
    ('LANDSCAPE', 'Dept. Landscape & Lingkungan', 'Penanganan pohon tumbang, taman, dan kebersihan lingkungan'),
    ('INFRA_MEP', 'Dept. Infrastruktur & MEP', 'Penanganan jalan banjir, drainase, penerangan jalan, dan kelistrikan umum'),
    ('ESTATE', 'Dept. Perizinan & Estate', 'Administrasi perizinan renovasi dan ketertiban lingkungan')
ON CONFLICT (code) DO NOTHING;

INSERT INTO renovation_fee_catalog (renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit)
SELECT v.renovation_type, v.complexity_level, v.item_name, v.description, v.unit_price_idr, v.is_deposit
FROM (VALUES
    ('MINOR', 'LOW', 'Izin Renovasi Minor — Ringan', 'Pengecatan fasad, perbaikan ringan, penggantian pagar tanpa ubah struktur', 350000::BIGINT, FALSE),
    ('MINOR', 'MEDIUM', 'Izin Renovasi Minor — Sedang', 'Pemasangan kanopi carport, renovasi teras, perubahan fasad minor', 750000::BIGINT, FALSE),
    ('MINOR', 'MEDIUM', 'Deposit Jaminan Kebersihan (Minor)', 'Deposit dikembalikan setelah renovasi selesai tanpa kerusakan fasilitas umum', 500000::BIGINT, TRUE),
    ('MAJOR', 'HIGH', 'Izin Renovasi Mayor — Standar', 'Perluasan ruangan, renovasi dapur belakang, perubahan tata ruang dalam', 1500000::BIGINT, FALSE),
    ('MAJOR', 'STRUCTURAL', 'Izin Renovasi Mayor — Struktural', 'Penambahan lantai, perubahan struktur beton/kolom/atap utama', 2500000::BIGINT, FALSE),
    ('MAJOR', 'STRUCTURAL', 'Deposit Jaminan Infrastruktur & Kebersihan (Mayor)', 'Deposit perlindungan jalan, saluran, dan kebersihan selama renovasi mayor', 1500000::BIGINT, TRUE)
) AS v(renovation_type, complexity_level, item_name, description, unit_price_idr, is_deposit)
WHERE NOT EXISTS (
    SELECT 1 FROM renovation_fee_catalog c WHERE c.item_name = v.item_name
);

-- Opsional: tandai migrasi sebagai sudah diterapkan jika suatu saat memakai cmd/migrate
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO schema_migrations (version)
VALUES ('000001_init_schema.up.sql')
ON CONFLICT (version) DO NOTHING;
