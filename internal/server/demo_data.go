package server

import (
	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
)

// DemoScenario represents a pre-configured database drift scenario for local sandbox testing.
type DemoScenario struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SourceType  string `json:"source_type"` // "sql" or "prisma"
	TargetType  string `json:"target_type"`
	SourceDDL   string `json:"source_ddl"`
	TargetDDL   string `json:"target_ddl"`
}

// GetDemoScenarios returns realistic test scenarios.
func GetDemoScenarios() []DemoScenario {
	return []DemoScenario{
		{
			ID:          "ecommerce-drift",
			Title:       "E-Commerce Drift (Production vs Staging)",
			Description: "Detects permanent data-loss hazard (dropped phone_number column and legacy_sessions table) and table-locking rewrite on total_amount precision change.",
			SourceType:  "sql",
			TargetType:  "sql",
			SourceDDL: `
-- Production Schema (Current Live Database)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    phone_number VARCHAR(30),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE legacy_sessions (
    id SERIAL PRIMARY KEY,
    session_token VARCHAR(255) NOT NULL UNIQUE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    order_number VARCHAR(64) NOT NULL UNIQUE,
    total_amount NUMERIC(10, 2) NOT NULL DEFAULT 0.00,
    status VARCHAR(32) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price NUMERIC(10, 2) NOT NULL
);

CREATE INDEX idx_orders_user ON orders(user_id);
`,
			TargetDDL: `
-- Staging Schema (Desired Target State)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    is_active BOOLEAN DEFAULT true,
    avatar_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    order_number VARCHAR(64) NOT NULL UNIQUE,
    total_amount NUMERIC(14, 4) NOT NULL DEFAULT 0.0000,
    status VARCHAR(32) DEFAULT 'pending',
    tracking_code VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_name VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price NUMERIC(10, 2) NOT NULL,
    discount_amount NUMERIC(10, 2) DEFAULT 0.00
);

CREATE TABLE shipments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    carrier VARCHAR(50) NOT NULL,
    tracking_number VARCHAR(100) NOT NULL,
    shipped_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_orders_user ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
`,
		},
		{
			ID:          "saas-billing",
			Title:       "SaaS Billing & Multi-Tenancy (Prisma vs PostgreSQL)",
			Description: "Audits schema transition from single-tenant database to multi-tenant organization model with Prisma relation parsing.",
			SourceType:  "sql",
			TargetType:  "prisma",
			SourceDDL: `
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    role VARCHAR(50) DEFAULT 'member',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE projects (
    id SERIAL PRIMARY KEY,
    owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
`,
			TargetDDL: `
datasource db {
  provider = "postgresql"
  url      = env("DATABASE_URL")
}

enum Role {
  MEMBER
  ADMIN
  OWNER
}

model Organization {
  id        Int      @id @default(autoincrement())
  name      String
  slug      String   @unique
  plan      String   @default("free")
  users     User[]
  createdAt DateTime @default(now())
}

model User {
  id             Int           @id @default(autoincrement())
  email          String        @unique
  role           Role          @default(MEMBER)
  organizationId Int?
  organization   Organization? @relation(fields: [organizationId], references: [id], onDelete: SetNull)
  createdAt      DateTime      @default(now())
}

model Project {
  id        Int      @id @default(autoincrement())
  name      String
  createdAt DateTime @default(now())
}
`,
		},
		{
			ID:          "zero-downtime-safe",
			Title:       "Zero-Downtime Safe Feature Release",
			Description: "Demonstrates a 100% safe migration containing only non-locking additions (nullable columns, concurrent index, and new independent table).",
			SourceType:  "sql",
			TargetType:  "sql",
			SourceDDL: `
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE
);
`,
			TargetDDL: `
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    bio TEXT,
    tier VARCHAR(20) DEFAULT 'bronze'
);

CREATE TABLE customer_notes (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    note TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX CONCURRENTLY idx_customers_tier ON customers(tier);
`,
		},
		{
			ID:          "drizzle-sync",
			Title:       "Drizzle ORM Drift (PostgreSQL vs schema.ts)",
			Description: "Compares live PostgreSQL database against modern TypeScript Drizzle ORM schema definitions.",
			SourceType:  "sql",
			TargetType:  "drizzle",
			SourceDDL: `
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    name TEXT
);
`,
			TargetDDL: `
import { pgTable, serial, text, varchar, timestamp, boolean } from 'drizzle-orm/pg-core';

export const users = pgTable('users', {
  id: serial('id').primaryKey(),
  email: varchar('email', { length: 255 }).notNull(),
  name: text('name'),
  isActive: boolean('is_active').default(true),
  createdAt: timestamp('created_at').defaultNow().notNull(),
});

export const auditLogs = pgTable('audit_logs', {
  id: serial('id').primaryKey(),
  userId: serial('user_id').references(() => users.id, { onDelete: 'cascade' }),
  action: text('action').notNull(),
  createdAt: timestamp('created_at').defaultNow(),
});
`,
		},
	}
}

// LoadScenarioSchemas converts a scenario DDL into source and target DatabaseSchema structs.
func LoadScenarioSchemas(scenario DemoScenario) (*model.DatabaseSchema, *model.DatabaseSchema, error) {
	var source *model.DatabaseSchema
	var target *model.DatabaseSchema
	var err error

	if scenario.SourceType == "prisma" {
		source, err = parser.ParsePrisma(scenario.SourceDDL)
	} else if scenario.SourceType == "drizzle" {
		source, err = parser.ParseDrizzle(scenario.SourceDDL)
	} else {
		source, err = parser.ParseSQLDDL(scenario.SourceDDL, model.DialectPostgres)
	}
	if err != nil {
		return nil, nil, err
	}
	source.Name = "source (" + scenario.ID + ")"

	if scenario.TargetType == "prisma" {
		target, err = parser.ParsePrisma(scenario.TargetDDL)
	} else if scenario.TargetType == "drizzle" {
		target, err = parser.ParseDrizzle(scenario.TargetDDL)
	} else {
		target, err = parser.ParseSQLDDL(scenario.TargetDDL, model.DialectPostgres)
	}
	if err != nil {
		return nil, nil, err
	}
	target.Name = "target (" + scenario.ID + ")"

	return source, target, nil
}
