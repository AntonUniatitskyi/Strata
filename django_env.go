package main

type DjangoEnvData struct {
	ProjectConfig
	SecretKey  string
	DBPassword string
}

func buildDjangoEnvData(ctx *GenerationContext) DjangoEnvData {
	return DjangoEnvData{
		ProjectConfig: ctx.Config,
		SecretKey:     ctx.Secrets.SecretKey,
		DBPassword:    ctx.Secrets.PostgresPassword,
	}
}
