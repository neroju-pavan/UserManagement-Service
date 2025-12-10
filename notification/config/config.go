package config

type Config struct {
	Listen   string   `koanf:"listen"`
	Kafka    Kafka    `koanf:"kafka"`
	Redis    Redis    `koanf:"redis"`
	Postgres Postgres `koanf:"postgres"`
	SMTP     SMTP     `koanf:"smtp"`
}

type Kafka struct {
	Brokers     []string `koanf:"brokers"`
	Topic       string   `koanf:"topic"`
	GroupID     string   `koanf:"group_id"`
	RetryTopic1 string   `koanf:"retry-topic-1"`
	RetryTopic2 string   `koanf:"retry-topic-2"`
	DLQTopic    string   `koanf:"dlq-topic"`
}

type Redis struct {
	Host     string `koanf:"host"`
	Port     int    `koanf:"port"`
	Password string `koanf:"password"`
	DB       int    `koanf:"db"`
}

type Postgres struct {
	Host     string `koanf:"host"`
	Port     int    `koanf:"port"`
	User     string `koanf:"user"`
	Password string `koanf:"password"`
	Dbname   string `koanf:"db"`
}

type SMTP struct {
	Host     string `koanf:"host"`
	Port     int    `koanf:"port"`
	Email    string `koanf:"email"`
	Password string `koanf:"password"`
}

var DefaultConfig = Config{
	Listen: "localhost:8082",

	Kafka: Kafka{
		Brokers: []string{"localhost:9092"},
		Topic:   "email-service",

		RetryTopic1: "retry-topic-1",
		RetryTopic2: "retry-topic-2",
		DLQTopic:    "dlq-topic",
		GroupID:     "notification-group",
	},

	Redis: Redis{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	},

	Postgres: Postgres{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "pavan",
		Dbname:   "gotest",
	},

	SMTP: SMTP{
		Host:     "smtp.gmail.com",
		Port:     587,
		 Email:    "nerojupavan3@gmail.com",
		Password: "imgw pczu focz oefw",
	},
}

// package config

// type Config struct {
// 	Listen string

// 	Kafka struct {
// 		Brokers []string
// 		Topic   string
// 		GroupID string
// 	}

// 	Redis struct {
// 		Host     string
// 		Port     int
// 		Password string
// 		DB       int
// 	}
// 	Postgres struct {
// 		Host     string
// 		Port     int
// 		User     string
// 		Password string
// 		Dbname   string
// 	}

// 	SMTP struct {
// 		Host     string
// 		Port     int
// 		Email    string
// 		Password string
// 	}
// }

// var DefaultConfig = Config{
// 	Listen: "localhost:8082",

// 	Kafka: struct {
// 		Brokers []string
// 		Topic   string
// 		GroupID string
// 	}{
// 		Brokers: []string{"localhost:9092"},
// 		Topic:   "email-service",
// 		GroupID: "notification-group",
// 	},

// 	Redis: struct {
// 		Host     string
// 		Port     int
// 		Password string
// 		DB       int
// 	}{
// 		Host: "localhost",
// 		Port: 6379,
// 		DB:   0,
// 	},

// 	SMTP: struct {
// 		Host     string
// 		Port     int
// 		Email    string
// 		Password string
// 	}{
// 		Host:     "smtp.gmail.com",
// 		Port:     587,
// 		Email:    "nerojupavan3@gmail.com",
// 		Password: "ebef dsts igtb ckvp",
// 	},
// 	Postgres: Postgres{
// 		Host:     "localhost",
// 		Port:     5432,
// 		User:     "postgres",
// 		Password: "pavan",
// 		Dbname:   "gotest",
// 	},
// }
