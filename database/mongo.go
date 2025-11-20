package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Mongo *mongo.Database // ✅ dipakai di repository/service
var MongoClient *mongo.Client

func ConnectMongo() {
	// URL default MongoDB local
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")

	// Koneksi ke MongoDB
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatal("❌ Gagal koneksi MongoDB:", err)
	}

	// Cek koneksi dengan ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("❌ MongoDB tidak merespons:", err)
	}

	// Pilih database
	Mongo = client.Database("projekpbd") // ✅ sesuaikan dengan nama di MongoDB Compass

	fmt.Println("✅ MongoDB berhasil terkoneksi ke database:", Mongo.Name())
}

// ✅ Tambahkan fungsi ini supaya bisa dipanggil dari main.go
func GetMongoDB() *mongo.Database {
	return Mongo
}
