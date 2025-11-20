package model

import (
    "time"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type Uploadfile struct {
    ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
    FileName     string             `json:"file_name" bson:"file_name"`
    OriginalName string             `json:"original_name" bson:"original_name"`
    FilePath     string             `json:"file_path" bson:"file_path"`
    FileSize     int64              `json:"file_size" bson:"file_size"`
    FileType     string             `json:"file_type" bson:"file_type"`
    UploadedAt   time.Time          `json:"uploaded_at" bson:"uploaded_at"`
}
