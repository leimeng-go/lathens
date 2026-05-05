package config

// Index is the config for various index storage backends.
// Index 是各种索引存储后端的配置。
type Index struct {
	MySQL    *MySQL
	Postgres *Postgres
}
