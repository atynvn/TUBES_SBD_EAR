package config

import (
	"bufio"
	"os"
	"strings"
)

// loadDotEnv membaca file .env (KEY=VALUE per baris) di folder tempat backend dijalankan.
// Variabel yang sudah diset di environment tidak ditimpa, jadi Docker / $env tetap menang.
// Jika file tidak ada, tidak terjadi apa-apa.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		val = strings.TrimSpace(val)
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		}
		if _, ada := os.LookupEnv(key); !ada {
			os.Setenv(key, val)
		}
	}
}