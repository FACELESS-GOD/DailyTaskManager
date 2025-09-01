package Utility_test

import (
	"sync"
	"testing"

	"github.com/FACELESS-GOD/DailyTaskManager/Helper"
	Loader "github.com/FACELESS-GOD/DailyTaskManager/Package/ConfigLoader"
	"github.com/FACELESS-GOD/DailyTaskManager/Package/Utility"
)

func TestInitializeDB(test *testing.T) {
	ld := Loader.Loader{}
	ld.LoadConfig(Helper.EnvTypeClient)

	ut := Utility.NewUtilityStruct(ld)

	wg := sync.WaitGroup{}
	wg.Add(1)
	err := ut.InitializeDB(&wg)
	if err != nil {
		test.Fatalf("Error Occured : %v", err)
	}

}

func TestInitializeRDB(test *testing.T) {
	ld := Loader.Loader{}
	ld.LoadConfig(Helper.EnvTypeClient)

	ut := Utility.NewUtilityStruct(ld)

	wg := sync.WaitGroup{}

	wg.Add(1)
	err := ut.InitializeRDB(&wg)

	if err != nil {
		test.Fatalf("Error Occured: %v", err)
	}

}
