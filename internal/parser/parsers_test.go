package parser

import (
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

func TestParseSQLDDL(t *testing.T) {
	sql := `
-- User table with enum and constraints
CREATE TYPE user_status AS ENUM ('active', 'suspended', 'deleted');

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    status user_status DEFAULT 'active',
    age INTEGER CHECK (age >= 18),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    total NUMERIC(10, 2) NOT NULL DEFAULT 0.00,
    status VARCHAR(50) DEFAULT 'pending'
);

CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE UNIQUE INDEX idx_orders_user_status ON orders(user_id, status) WHERE status != 'cancelled';
`

	schema, err := ParseSQLDDL(sql, model.DialectPostgres)
	if err != nil {
		t.Fatalf("unexpected error parsing SQL DDL: %v", err)
	}

	// 1. Verify Enum
	enum, ok := schema.Enums["user_status"]
	if !ok {
		t.Fatalf("expected enum user_status, not found")
	}
	if len(enum.Values) != 3 || enum.Values[0] != "active" {
		t.Errorf("enum values mismatch: got %v", enum.Values)
	}

	// 2. Verify Users Table
	users := schema.GetTable("users")
	if users == nil {
		t.Fatalf("expected table users, not found")
	}
	if len(users.Columns) != 5 {
		t.Errorf("expected 5 columns in users, got %d", len(users.Columns))
	}
	emailCol := users.GetColumn("email")
	if emailCol == nil || emailCol.IsNullable || emailCol.DataType != "varchar(255)" {
		t.Errorf("email column mismatch: %+v", emailCol)
	}

	// 3. Verify Orders Table
	orders := schema.GetTable("orders")
	if orders == nil {
		t.Fatalf("expected table orders, not found")
	}
	if len(orders.ForeignKeys) != 1 {
		t.Errorf("expected 1 foreign key in orders, got %d", len(orders.ForeignKeys))
	}
	if len(orders.Indexes) != 2 {
		t.Errorf("expected 2 indexes on orders, got %d", len(orders.Indexes))
	}

	uniqueIdx, ok := orders.Indexes["idx_orders_user_status"]
	if !ok || !uniqueIdx.IsUnique || uniqueIdx.Predicate == "" {
		t.Errorf("index idx_orders_user_status mismatch: %+v", uniqueIdx)
	}
}

func TestParsePrisma(t *testing.T) {
	prisma := `
datasource db {
  provider = "postgresql"
  url      = env("DATABASE_URL")
}

enum Role {
  USER
  ADMIN
}

model User {
  id        Int      @id @default(autoincrement())
  email     String   @unique
  name      String?
  role      Role     @default(USER)
  posts     Post[]
  createdAt DateTime @default(now())

  @@index([role])
}

model Post {
  id        Int      @id @default(autoincrement())
  title     String
  content   String?
  authorId  Int
  author    User     @relation(fields: [authorId], references: [id], onDelete: Cascade)
  createdAt DateTime @default(now())
}
`

	schema, err := ParsePrisma(prisma)
	if err != nil {
		t.Fatalf("unexpected error parsing Prisma: %v", err)
	}

	// Verify User model
	user := schema.GetTable("User")
	if user == nil {
		t.Fatalf("expected User table, not found")
	}
	if len(user.Columns) != 5 {
		t.Errorf("expected 5 scalar columns in User (excluding posts relation), got %d", len(user.Columns))
	}
	if user.PrimaryKey == nil || len(user.PrimaryKey.Columns) != 1 || user.PrimaryKey.Columns[0] != "id" {
		t.Errorf("User primary key mismatch: %+v", user.PrimaryKey)
	}

	// Verify Post model and Foreign Key
	post := schema.GetTable("Post")
	if post == nil {
		t.Fatalf("expected Post table, not found")
	}
	if len(post.ForeignKeys) != 1 {
		t.Errorf("expected 1 foreign key in Post, got %d", len(post.ForeignKeys))
	}
	for _, fk := range post.ForeignKeys {
		if fk.ForeignTable != "User" || fk.OnDelete != "CASCADE" {
			t.Errorf("Post foreign key mismatch: %+v", fk)
		}
	}
}
