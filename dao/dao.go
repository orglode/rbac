package dao

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"

	"rbac/conf"

	loggerV2 "github.com/orglode/hades/logger_v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Dao struct {
	conf  *conf.Config
	db    *Database
	redis *redis.Client
	Rbac  *Rabc
}

func NewDao(conf *conf.Config) *Dao {
	dbConn := &Database{
		master: initPgDb(conf.Db.Master),
		slave:  initPgDb(conf.Db.Slave),
	}
	db := &Dao{
		conf:  conf,
		db:    dbConn,
		redis: initRedis(conf.Redis),
	}
	db.Rbac = NewRbac(db)
	return db
}

// Transaction 事务
func (d *Dao) Transaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return d.db.Master(ctx).Transaction(fn)
}

type Database struct {
	master *gorm.DB
	slave  *gorm.DB
}

func (d *Database) Master(ctx context.Context) *gorm.DB {
	return d.master.WithContext(ctx)
}
func (d *Database) Slave(ctx context.Context) *gorm.DB {
	return d.slave.WithContext(ctx)
}

// 初始化PostgreSQL连接池
func initPgDb(dbConf *conf.PgConfig) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dbConf.Url), &gorm.Config{
		Logger: initDbLog(),
	})
	if err != nil {
		panic(fmt.Sprintf("postgres connect failed: %v", err))
	}
	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Sprintf("postgres sqlDB failed: %v", err))
	}
	sqlDB.SetMaxIdleConns(dbConf.MaxIdleConn)
	sqlDB.SetConnMaxLifetime(time.Duration(dbConf.ConnMaxLifeTime) * time.Minute)
	sqlDB.SetMaxOpenConns(dbConf.MaxOpenConn)
	return db
}

func initDbLog() logger.Interface {
	gormLogger := loggerV2.NewGormLogger(loggerV2.GetSQLLogger())
	return gormLogger
}

// 初始redis
func initRedis(conf *conf.RedisConfig) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     conf.Addr,     // Redis 地址
		Password: conf.PassWord, // 密码
		DB:       conf.Db,       // 数据库
	})

	ctx := context.Background()

	// 测试连接
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println(pong) // 输出: PONG
	return rdb
}

type Paging struct {
	Page int `json:"page" schema:"page"`
	Size int `json:"size" schema:"size"`
}

func (p *Paging) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Size <= 0 {
		p.Size = 20
	}
}

func (p *Paging) Offset() int {
	p.Normalize()
	return (p.Page - 1) * p.Size
}
