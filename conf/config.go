package conf

import (
	"github.com/BurntSushi/toml"
)

var ConfGlobal *Config

func Init() *Config {
	cfg := &Config{}
	confPath := "config/config.toml"

	if _, err := toml.DecodeFile(confPath, &cfg); err != nil {
		panic("config.toml is err !!")
	}
	ConfGlobal = cfg
	return cfg
}

type Config struct {
	Server *Server
	Db     *Db
	Redis  *RedisConfig
}

type Server struct {
	Name        string `toml:"name"`
	Addr        string `toml:"addr"`
	Env         string `toml:"env"`
	JwtToken    string `toml:"jwt_token"`
	LogsPath    string `toml:"logs_path"`
	InternalKey string `toml:"internal_key"`
}

type Db struct {
	Master *PgConfig `toml:"master"`
	Slave  *PgConfig `toml:"slave"`
}

type PgConfig struct {
	Url             string `toml:"url"`
	MaxIdleConn     int    `toml:"max_idle_conn"`
	MaxOpenConn     int    `toml:"max_open_conn"`
	ConnMaxLifeTime int    `toml:"conn_max_life_time"`
}

type RedisConfig struct {
	Name     string `toml:"name"`
	Addr     string `json:"addr"`
	PassWord string `json:"pass_word"`
	Db       int    `json:"db"`
}
