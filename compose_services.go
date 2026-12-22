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
		Volumes: []string{
			"redis_data:/data",
		},
		Healthcheck: &ComposeHealthcheck{
			Test:        []string{"CMD", "redis-cli", "ping"},
			Interval:    "10s",
			Timeout:     "5s",
			Retries:     5,
			StartPeriod: "10s",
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
		Volumes: []string{
			"postgres_data:/var/lib/postgresql/data",
		},
		Healthcheck: &ComposeHealthcheck{
			Test: []string{
				"CMD-SHELL",
				`pg_isready -h 127.0.0.1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"`,
			},
			Interval:    "10s",
			Timeout:     "5s",
			Retries:     5,
			StartPeriod: "30s",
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
		Volumes: []string{
			"mongo_data:/data/db",
		},
		Healthcheck: &ComposeHealthcheck{
			Test: []string{
				"CMD",
				"mongosh",
				"--quiet",
				"--eval",
				"quit(db.adminCommand({ping: 1}).ok ? 0 : 1)",
			},
			Interval:    "10s",
			Timeout:     "5s",
			Retries:     5,
			StartPeriod: "30s",
		},
	}
}
