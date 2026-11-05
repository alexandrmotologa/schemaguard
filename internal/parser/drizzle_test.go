package parser

import (
	"testing"
)

func TestParseDrizzle(t *testing.T) {
	drizzleCode := `
import { pgTable, serial, text, varchar, integer, timestamp, boolean, pgEnum } from 'drizzle-orm/pg-core';

export const userRole = pgEnum('user_role', ['admin', 'member', 'guest']);

export const users = pgTable('users', {
  id: serial('id').primaryKey(),
  email: varchar('email', { length: 255 }).notNull(),
  name: text('name'),
  isActive: boolean('is_active').default(true),
  createdAt: timestamp('created_at').defaultNow().notNull(),
});

export const posts = pgTable('posts', {
  id: serial('id').primaryKey(),
  title: text('title').notNull(),
  authorId: integer('author_id').references(() => users.id, { onDelete: 'cascade' }).notNull(),
  createdAt: timestamp('created_at').defaultNow(),
});
`

	schema, err := ParseDrizzle(drizzleCode)
	if err != nil {
		t.Fatalf("unexpected error parsing Drizzle schema: %v", err)
	}

	// 1. Check Enum
	enum, ok := schema.Enums["user_role"]
	if !ok {
		t.Fatalf("expected enum user_role, not found")
	}
	if len(enum.Values) != 3 || enum.Values[0] != "admin" {
		t.Errorf("enum values mismatch: %v", enum.Values)
	}

	// 2. Check Users Table
	users := schema.GetTable("users")
	if users == nil {
		t.Fatalf("expected table users, not found")
	}
	if len(users.Columns) != 5 {
		t.Errorf("expected 5 columns in users, got %d", len(users.Columns))
	}
	idCol := users.GetColumn("id")
	if idCol == nil || !idCol.IsIdentity {
		t.Errorf("expected id column to be serial identity: %+v", idCol)
	}
	emailCol := users.GetColumn("email")
	if emailCol == nil || emailCol.IsNullable || emailCol.DataType != "varchar(255)" {
		t.Errorf("email column mismatch: %+v", emailCol)
	}

	// 3. Check Posts Table & Foreign Key
	posts := schema.GetTable("posts")
	if posts == nil {
		t.Fatalf("expected table posts, not found")
	}
	if len(posts.ForeignKeys) != 1 {
		t.Errorf("expected 1 foreign key in posts, got %d", len(posts.ForeignKeys))
	}
	for _, fk := range posts.ForeignKeys {
		if fk.ForeignTable != "users" || fk.OnDelete != "CASCADE" {
			t.Errorf("foreign key mismatch: %+v", fk)
		}
	}
}
