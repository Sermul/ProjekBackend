package model

import (
    "time"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type UploadFile struct {
    ID           primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
    FileName     string             `bson:"fileName" json:"fileName"`
    OriginalName string             `bson:"originalName" json:"originalName"`
    FilePath     string             `bson:"filePath" json:"filePath"`
    FileSize     int64              `bson:"fileSize" json:"fileSize"`
    FileType     string             `bson:"fileType" json:"fileType"`
    UploadedAt   time.Time          `bson:"uploadedAt" json:"uploadedAt"`
    UploadedBy   int                `json:"uploaded_by" bson:"uploaded_by"` // <-- tambahkan ini
}
