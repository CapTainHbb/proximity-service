package domain

type Config struct {
	ServerPort 	string 			`mapstructure:"server_port"`
	CORS 		CORSConfig 		`mapstructure:"cors"`
	DB 			DBConfig 		`mapstructure:"db"`
	JWTSecret 	string 			`mapstructure:"jwt_secret"`
}

type CORSConfig struct {
	AllowOrigins    []string `yaml:"allow_origins"`
	AllowAllOrigins bool     `yaml:"allow_all_origins"`
}

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}