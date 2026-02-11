//go:build !(docker_dev || local)

//nolint:revive
package config

import (
	"os"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/rs/zerolog/log"
)

var (
	Cfg     *Config
	CfgPath = "configs/config.toml"
)

func Init() {
	Cfg = load()
}

func GetConfig() *Config {
	return Cfg
}

func GetServerMode() string {
	mode := "debug"

	if Cfg != nil {
		mode = Cfg.Server.Mode
	}

	return mode
}

func GetServerEnv() string {
	env := "debug"

	if Cfg != nil {
		env = Cfg.Server.Env
	}

	return env
}

func IsReleaseEnv() bool {
	return GetServerEnv() == "release"
}

type Config struct {
	Server              Server           `toml:"server"`
	DB                  DB               `toml:"db"`
	DataRedis           Redis            `toml:"data_redis"`
	ConfRedis           Redis            `toml:"conf_redis"`
	IpuRedis            Redis            `toml:"ipu_redis"`
	AdxConfRedis        Redis            `toml:"adx_conf_redis"`
	MaterialRedis       Redis            `toml:"material_redis"`
	PortalPaidRedis     Redis            `toml:"portal_paid_redis"`
	StableRedis         Redis            `toml:"stable_redis"`
	GigiVipRedis        Redis            `toml:"gigi_vip_redis"`
	GigiAppRedis        Redis            `toml:"gigi_app_redis"`
	UserRedis           Redis            `toml:"user_redis"`
	PlanCountRedis      Redis            `toml:"plan_count_redis"`
	BlackListRedis      Redis            `toml:"black_list_redis"`
	ReplenishRedis      Redis            `toml:"replenish_redis"`
	VivoRedis           Redis            `toml:"vivo_redis"`
	FrequencyRedis      Redis            `toml:"frequency_redis"`
	LarkRedis           Redis            `toml:"lark_redis"`
	AdxReportRedis      Redis            `toml:"adx_report_redis"`
	BtxConfigRedis      Redis            `toml:"btx_conf_redis"`
	ZhichiTokenRedis    Redis            `toml:"zhichi_token_redis"`
	TencentCloud        TencentCloud     `toml:"tencent_cloud"`
	TencentCloudGigi    TencentCloud     `toml:"tencent_cloud_gigi"`
	GigiDB              DB               `toml:"gigi_db"`
	ZhiChiDB            DB               `toml:"zhichi_db"`
	GigiClickhouse      Clickhouse       `toml:"gigi_clickhouse_user_action"`
	UserTrackTmpCh      Clickhouse       `toml:"gigi_clickhouse_user_action_tmp"`
	WizardClickhouse    Clickhouse       `toml:"wizard_clickhouse"`
	ConfClickhouse      Clickhouse       `toml:"conf_clickhouse"`
	RmYunClickhouse     Clickhouse       `toml:"rmyun_clickhouse"`
	AdxClickhouse       Clickhouse       `toml:"adx_clickhouse"`
	WizardDB            DB               `toml:"wizard_db"`
	ManualRefundAlipay  Alipay           `toml:"manual_refund_alipay"`
	AlipayManagerAPI    AlipayManagerAPI `toml:"alipay_manger_api"`
	UserTrajectoryRedis Redis            `toml:"user_trajectory_redis"`
	UserTrajectoryCOS   TencentCloudCOS  `toml:"user_trajectory_cos"`
	MongoDb             Mongodb          `toml:"mongodb"`      // 目前用于批量回传查询用户的arpu 数据。连接使用只读账号
	NewPidTime          string           `toml:"new_pid_time"` // 用于判断pid 是否是新账号的时间，日期级别。格式：2006-01-02
	WizardDorisDB       *DB              `toml:"wizard_doris_db"`
}

func (c Config) GetLogPath() string {
	appName := os.Getenv("APP_NAME")
	log.Info().Msgf("appName: %s path=%s", appName, c.Server.LogPath)

	if appName == "" {
		appName = "app.log"
	}

	return c.Server.LogPath + appName + ".log"
}

type Server struct {
	// Version is the version of the server.
	Version           string        `toml:"version" envDefault:"0.0.1"`
	Mode              string        `toml:"mode" envDefault:"debug"`
	Env               string        `toml:"env" envDefault:"false"`
	Port              int           `toml:"port" envDefault:"9000"`
	Host              string        `toml:"host" envDefault:"localhost"`
	OpenAPIDomain     string        `toml:"open_api_domain" envDefault:"http://localhost:9000"` // OpenAPIDomain Open API domain name.
	ReadHeaderTimeout time.Duration `toml:"read_header_timeout" envDefault:"2s"`                // ReadHeaderTimeout HTTP Server read header timeout.
	ShutdownTimeout   time.Duration `toml:"shutdown_timeout" envDefault:"30s"`                  // ShutdownTimeout HTTP Server shutdown timeout.
	TaskServerHost    string        `toml:"task_server_host" envDefault:"localhost"`            // TaskServerHost is the host of jobs server.
	LogPath           string        `toml:"log_path" envDefault:"./app.log"`
	PprofAddr         string        `toml:"pprof_addr" envDefault:":6060"`
}

type TencentCloud struct {
	// https://console.cloud.tencent.com/cam/capi
	// SecretID is the secret id of tencent cloud.
	SecretID string `toml:"secret_id"`
	// SecretKey is the secret key of tencent cloud.
	SecretKey string `toml:"secret_key"`
}

type TencentCloudCOS struct {
	SecretID   string `toml:"secret_id"`
	SecretKey  string `toml:"secret_key"`
	BucketURL  string `toml:"bucket_url"`
	ServiceURL string `toml:"service_url"`
}

type DB struct {
	// DSN is the data source name.
	DSN      string `toml:"dsn"`
	DSNSlave string `toml:"dsn_slave"`
	// MaxOpenConns is the maximum number of open connections to the database.
	MaxOpenConns int `toml:"max_open_conns" envDefault:"100"`
	// MaxIdleConns is the maximum number of connections in the idle connection pool.
	MaxIdleConns int `toml:"max_idle_conns" envDefault:"10"`
	// ConnMaxLifetime sets the maximum amount of time a connection may be reused.
	ConnMaxLifetime time.Duration `toml:"conn_max_lifetime" envDefault:"10m"`
	// ConnMaxIdleTime sets the maximum amount of time a connection may be idle.
	ConnMaxIdleTime time.Duration `toml:"conn_max_idle_time" envDefault:"1m"`
}

type Redis struct {
	// Addr is the address of redis.
	Addr string `toml:"addr"`
	// Password is the password of redis.
	Password string `toml:"password"`
	// DB is the db of redis.
	DB int `toml:"db"`
}

// load config from config.toml and env.
func load() *Config {
	var cfg Config

	if cfgPath := os.Getenv("CONFIG_PATH"); cfgPath != "" {
		CfgPath = cfgPath
	}

	_, err := toml.DecodeFile(CfgPath, &cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("toml.DecodeFile configs/config.toml")
	}

	if mode := os.Getenv("MODE"); mode != "" {
		cfg.Server.Mode = mode
	}

	if env := os.Getenv("ENV"); env != "" {
		cfg.Server.Env = env
	}

	return &cfg
}

type Clickhouse struct {
	Addr             string `toml:"addr"`
	DB               string `toml:"database"`
	UserName         string `toml:"user_name"`
	Password         string `toml:"password"`
	MaxExecutionTime int    `toml:"max_execution"`
	DialTimeout      int    `toml:"dial_timeout"`
}

type Alipay struct {
	PID string `toml:"pid"`
	// AlipayPublicCert 支付宝公钥证书.
	AlipayPublicCert string `toml:"alipay_public_cert"`
	// AlipayRootCert 支付宝根证书.
	AlipayRootCert string `toml:"alipay_root_cert"`
	// NotifyURL 回调通知地址.
	NotifyURL string `toml:"notify_url"`
	// Prod 支付宝生产/沙箱环境.
	Prod bool `toml:"prod"`

	// 应用相关
	// AppID 应用 ID.
	AppID string `toml:"app_id"`
	// AppName 应用名称.
	AppName string `toml:"app_name"`
	// AppPrivateKey 应用私钥.
	AppPrivateKey string `toml:"app_private_key"`
	// AppPublicCert 应用公钥证书.
	AppPublicCert string `toml:"app_public_cert"`
}

type AlipayManagerAPI struct {
	BlockAPI    string `toml:"block_api"`
	EnableAPI   string `toml:"enable_api"`
	PriorityAPI string `toml:"priority_api"`
}

type Mongodb struct {
	URI      string `toml:"uri"`
	Database string `toml:"database"`
	User     string `toml:"user"`
	Password string `toml:"password"`
}
