package Utility

import (
	"database/sql"
	"sync"

	Loader "github.com/FACELESS-GOD/DailyTaskManager/Package/ConfigLoader"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type UtilityStruct struct {
	DBClient  *sql.DB
	RDBClient *redis.Client
	Config    Loader.Loader
}

func NewUtilityStruct(load Loader.Loader) UtilityStruct {
	ut := UtilityStruct{}
	ut.Config = load
	return ut
}

func (Ut UtilityStruct) InitializeDB(wg *sync.WaitGroup) error {
	defer wg.Done()
	db, err := sql.Open("msql", Ut.Config.DBConn)
	if err != nil {
		return err
	}

	Ut.DBClient = db
	return nil

}

func (Ut UtilityStruct) InitializeRDB(wg *sync.WaitGroup) error {
	defer wg.Done()
	rdbOption, err := redis.ParseURL(Ut.Config.RDBConn)

	if err != nil {
		return err
	}

	rdb := redis.NewClient(rdbOption)

	Ut.RDBClient = rdb

	return nil
}
