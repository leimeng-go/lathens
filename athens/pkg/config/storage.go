package config

// Storage provides configs for MongoDB storage backend only.
// Storage 仅为 MongoDB 存储后端提供配置。
type Storage struct {
	Mongo *MongoConfig
}
