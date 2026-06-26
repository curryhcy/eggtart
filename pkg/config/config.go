package config

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// Config 全局配置
type Config struct {
	Server               ServerConfig               `mapstructure:"server"`
	JWT                  JWTConfig                  `mapstructure:"jwt"`
	Database             DatabaseConfig             `mapstructure:"database"`
	ReadDatabase         DatabaseConfig             `mapstructure:"read_database"`
	ConfDB               ConfDBConfig               `mapstructure:"conf_db"`
	GigiDB               DatabaseConfig             `mapstructure:"gigi_db"`
	Doris                DorisConfig                `mapstructure:"doris"`
	Redis                RedisConfig                `mapstructure:"redis"`
	CronRedis            RedisConfig                `mapstructure:"cron_redis"`
	Log                  LogConfig                  `mapstructure:"log"`
	ClinkCC              ClinkCCConfig              `mapstructure:"clinkcc"`
	FaceCheck            FaceCheckConfig            `mapstructure:"facecheck"`
	TranscribeRawCleanup TranscribeRawCleanupConfig `mapstructure:"transcribe_raw_cleanup"`
	NegativePRCollector  NegativePRCollectorConfig  `mapstructure:"negative_pr_collector"`
	ThirdPartyAlert      ThirdPartyAlertConfig      `mapstructure:"third_party_alert"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

type ConfDBConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime string `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime string `mapstructure:"conn_max_idle_time"`
}

type DorisConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type TranscribeRawCleanupConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Schedule        string `mapstructure:"schedule"`
	BatchSize       int    `mapstructure:"batch_size"`
	BatchIntervalMS int    `mapstructure:"batch_interval_ms"`
	MaxBatches      int    `mapstructure:"max_batches"`
}

type NegativePRCollectorConfig struct {
	Enabled                bool     `mapstructure:"enabled"`
	AppID                  string   `mapstructure:"app_id"`
	AppSecret              string   `mapstructure:"app_secret"`
	WikiNodeToken          string   `mapstructure:"wiki_node_token"`
	BitableTableID         string   `mapstructure:"bitable_table_id"`
	WatchChatIDs           []string `mapstructure:"watch_chat_ids"`
	Schedule               string   `mapstructure:"schedule"`
	InitialLookbackSeconds int      `mapstructure:"initial_lookback_seconds"`
}

type ThirdPartyAlertConfig struct {
	Enabled         bool                  `mapstructure:"enabled"`
	TimeoutMS       int64                 `mapstructure:"timeout_ms"`
	CooldownSeconds int64                 `mapstructure:"cooldown_seconds"`
	Feishu          ThirdPartyAlertFeishu `mapstructure:"feishu"`
}

type ThirdPartyAlertFeishu struct {
	AppID            string `mapstructure:"app_id"`
	AppSecret        string `mapstructure:"app_secret"`
	ChatCacheSeconds int64  `mapstructure:"chat_cache_seconds"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

type ClinkCCConfig struct {
	APIURL    string `mapstructure:"api_url"`
	APIKey    string `mapstructure:"api_key"`
	APISecret string `mapstructure:"api_secret"`
}

// FaceCheckConfig 人脸检测/比对 HTTP 服务（返回 JSON 与 face_check 输出字段对齐）
type FaceCheckConfig struct {
	CompareURL string `mapstructure:"compare_url"` // POST multipart：表单文件 image + 字段 image_url（参考图 URL）
	DetectURL  string `mapstructure:"detect_url"`  // POST multipart：表单文件 image；响应 {"ok":true,"num_faces":1}
}

var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	GlobalConfig = &config
	log.Println("Configuration loaded successfully")
	return &config, nil
}
