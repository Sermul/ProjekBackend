package repository

import (
    "context"
    "time"
    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/database"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
)

func GetUploadCollection() *mongo.Collection {
    return database.Mongo.Collection("uploads")
}

func CreateUpload(file *model.UploadFile) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    _, err := GetUploadCollection().InsertOne(ctx, file)
    return err
}

func GetAllUploads() ([]model.UploadFile, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var files []model.UploadFile
    cursor, err := GetUploadCollection().Find(ctx, bson.M{})
    if err != nil {
        return nil, err
    }
    if err := cursor.All(ctx, &files); err != nil {
        return nil, err
    }
    return files, nil
}

func GetUploadByID(id string) (*model.UploadFile, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    objectID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return nil, err
    }

    var file model.UploadFile
    err = GetUploadCollection().FindOne(ctx, bson.M{"_id": objectID}).Decode(&file)
    if err != nil {
        return nil, err
    }

    return &file, nil
}

func DeleteUploadByID(id string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    objectID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return err
    }

    _, err = GetUploadCollection().DeleteOne(ctx, bson.M{"_id": objectID})
    return err
}
