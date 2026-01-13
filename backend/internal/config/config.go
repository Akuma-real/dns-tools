package config

type Config struct {
	Port     string `json:"port"`
	DBPath   string `json:"db_path"`
	ACMEMail string `json:"acme_mail"`
}

var Cfg = Config{
	Port:   "8080",
	DBPath: "data.db",
}
