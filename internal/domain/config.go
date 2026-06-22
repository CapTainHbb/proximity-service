package domain

type Config struct {
	ServerPort 	string 			`yaml:"server_port"`
	CORS 		CORSConfig 		`yaml:"cors"`
	DB 			DBConfig 		`yaml:"db"`
	JWTSecret 	string 			`yaml:"jwt_secret"`
}

type CORSConfig struct {
	AllowOrigins    []string `yaml:"allow_origins"`
	AllowAllOrigins bool     `yaml:"allow_all_origins"`
}

type DBConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}