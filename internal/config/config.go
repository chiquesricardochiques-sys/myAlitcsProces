package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port   string
	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string
	DBTLS  string
	DBDSN  string
}

func Load() Config {
	loadDotEnv(".env")

	return Config{
		Port:   get("PORT", "8080"),
		DBHost: get("DB_HOST", "127.0.0.1"),
		DBPort: get("DB_PORT", "3306"),
		DBUser: get("DB_USER", "root"),
		DBPass: get("DB_PASS", ""),
		DBName: get("DB_NAME", "default"),
		DBTLS:  get("DB_TLS", ""),
		DBDSN:  get("DB_DSN", ""),
	}
}

func get(chave, padrao string) string {
	if v, ok := os.LookupEnv(chave); ok && v != "" {
		return v
	}
	return padrao
}

// Lê um arquivo .env simples (CHAVE=valor). Variáveis já definidas no
// ambiente têm prioridade.
func loadDotEnv(caminho string) {
	f, err := os.Open(caminho)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}

		chave, valor, ok := strings.Cut(linha, "=")
		if !ok {
			continue
		}

		chave = strings.TrimSpace(chave)
		valor = strings.Trim(strings.TrimSpace(valor), `"'`)

		if _, existe := os.LookupEnv(chave); !existe {
			os.Setenv(chave, valor)
		}
	}
}
