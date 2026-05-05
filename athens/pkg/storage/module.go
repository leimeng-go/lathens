package storage

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Module represents a vgo module saved in a storage backend.
// Module 表示保存在存储后端中的 vgo 模块。
type Module struct {
	// TODO(marwan-at-work): ID is a mongo-specific field, it should not be
	// in the generic storage.Module struct.
	// ID 是 MongoDB 特定的字段，不应该在通用的 storage.Module 结构体中。
	ID      primitive.ObjectID `bson:"_id,omitempty"`
	Module  string             `bson:"module"`
	Version string             `bson:"version"`
	Mod     []byte             `bson:"mod"`
	Info    []byte             `bson:"info"`
}
