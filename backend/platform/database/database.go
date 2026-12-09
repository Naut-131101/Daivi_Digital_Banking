package database

import (
	"context"
	_ "embed"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// File này dùng để kết nối PostgreSQL và tạo bảng khi server chạy lên.

//go:embed schema.sql
var schemaSQL string

// Hàm Connect: kết nối tới database theo chuỗi url, trả về kết nối để truyền cho các Repository.
// Kết nối không được thì dừng server luôn
func Connect(url string) *pgxpool.Pool {
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("Không kết nối được PostgreSQL: ", err)
	}
	if err = db.Ping(context.Background()); err != nil {
		log.Fatal("Không kết nối được PostgreSQL: ", err)
	}
	log.Println("Đã kết nối PostgreSQL")
	return db
}

// Hàm CreateTables: chạy file schema.sql để tạo bảng (nếu chưa có) và thêm dữ liệu mẫu.
// Chạy lại nhiều lần vẫn được vì em dùng IF NOT EXISTS và ON CONFLICT DO NOTHING.
func CreateTables(db *pgxpool.Pool) {
	if _, err := db.Exec(context.Background(), schemaSQL); err != nil {
		log.Fatal("Lỗi tạo bảng: ", err)
	}
	log.Println("Đã tạo bảng và dữ liệu mẫu")
}
