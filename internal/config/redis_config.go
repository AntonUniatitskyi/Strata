package config

type RedisConfig struct {
	Version string
	Port    int
}

func DefaultRedisConfig() RedisConfig {
	return RedisConfig{
		Version: "7-alpine",
		Port:    6379,
	}
}

func (cfg RedisConfig) Validate() error {
	if err := validateImageTag(cfg.Version); err != nil {
		return err
	}
	if err := ValidatePort(cfg.Port); err != nil {
		return err
	}
	return nil
}
