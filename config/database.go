package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const (
	mysqlHost     = "mysql"
	mysqlPort     = "3306"
	mysqlUser     = "root"
	mysqlPassword = "Ii123456"
	mysqlDBName   = "forum"

	redisAddr     = "redis:6379"
	redisPassword = ""
	redisDB       = 0
)

func InitMySQL() *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		mysqlUser,     // 用户名
		mysqlPassword, // 密码
		mysqlHost,     // 地址
		mysqlPort,     // 端口
		mysqlDBName,   // 数据库名
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}
	sqlDB.SetMaxOpenConns(100)          // 设置最大连接数
	sqlDB.SetMaxIdleConns(10)           // 设置最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 设置连接最大生命周期
	log.Println("Successfully connected to MySQL")

	return db
}

func InitRedis() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Successfully connected to Redis")
	return rdb
}
