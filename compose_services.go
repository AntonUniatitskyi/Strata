package main

import (
	"fmt"
)

func buildRedisService(cfg RedisConfig) ComposeService {
	return ComposeService{
		Image:   fmt.Sprintf("redis:%s", cfg.Version),
		Restart: "unless-stopped",
		Ports: []string{
			fmt.Sprintf("127.0.0.1:%d:6379", cfg.Port),
		},
	}
}

func buildPostgresService(cfg PostgresConfig, password string) ComposeService {
	return ComposeService{
		Image:   fmt.Sprintf("postgres:%s", cfg.Version),
		Restart: "unless-stopped",
		Ports: []string{
			fmt.Sprintf("127.0.0.1:%d:5432", cfg.Port),
		},
		Environment: map[string]string{
			"POSTGRES_DB":       cfg.Database,
			"POSTGRES_USER":     cfg.User,
			"POSTGRES_PASSWORD": password,
		},
	}
}

func buildMongoService(cfg MongoConfig, password string) ComposeService {
	return ComposeService{
		Image:   fmt.Sprintf("mongo:%s", cfg.Version),
		Restart: "unless-stopped",
		Ports: []string{
			fmt.Sprintf("127.0.0.1:%d:27017", cfg.Port),
		},
		Environment: map[string]string{
			"MONGO_INITDB_DATABASE":      cfg.Database,
			"MONGO_INITDB_ROOT_USERNAME": cfg.User,
			"MONGO_INITDB_ROOT_PASSWORD": password,
		},
	}
}
