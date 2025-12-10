package config

type Config struct {
	Listen string
	Hosts  ServiceHosts
	JWT    JWT
	Redis  Redis
	Kafka  Kafka
}
type ServiceHosts struct {
	US string
}
type Redis struct {
	Host     string
	Port     int
	Password string
	DB       int
}
type JWT struct {
	SecretKey     string
	SecretKeyByte []byte
}
type Kafka struct {
	Brokers []string `koanf:"brokers"`
	Topic   string   `koanf:"topic"`

	ProducerGroupID string `koanf:"producer_group"`
}

var DefaultConfig Config = Config{

	Listen: ":8080",
	Hosts: ServiceHosts{
		US: ":8083",
	},
	JWT: JWT{
		SecretKey: "Pavan@31234",
	},
	Redis: Redis{
		Host: "redis", //docker
		//Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	},
	Kafka: Kafka{
		Brokers:         []string{"localhost:9092"},
		Topic:           "email-service",
		ProducerGroupID: "notify-producer",
	},
}
