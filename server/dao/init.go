package dao

import (
	"database/sql"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/haming123/wego/worm"
	"github.com/jander/golog/logger"
)

func transactions(f func(tx *worm.DbSession) error) error {
	tx := worm.NewSession()
	tx.TxBegin()
	err := f(tx)
	if err != nil {
		tx.TxRollback()
		return err
	}
	tx.TxCommit()
	return nil
}

func init() {
	cnnstr := os.Getenv("MYSQL")
	if len(cnnstr) == 0 {
		// cnnstr = "root:CloudpokerT%^&CloudpokerT&^%root@tcp(8.217.107.175:30006)/cloud_customer?charset=utf8mb4&parseTime=True"
		cnnstr = "root:CloudpokerT%^&CloudpokerT&^%root@tcp(192.168.64.3:3306)/cloud_customer?charset=utf8mb4&parseTime=True&loc=Local"
	}
	db, err := sql.Open("mysql", cnnstr)
	if err != nil {
		logger.Error("sql.Open", err)
		println(err)
		return
	}
	err = db.Ping()
	if err != nil {
		logger.Error("db.Ping", err)
		println(err)
		return
	}
	db.SetMaxOpenConns(30)
	db.SetMaxIdleConns(30)
	db.SetConnMaxLifetime(30 * time.Second)
	db.SetConnMaxIdleTime(30 * time.Second)

	err = worm.InitMysql(db)
	if err != nil {
		logger.Error(" worm.InitMysql", err)
		println(err)
		return
	}
	logger.Info("db ok")
}
