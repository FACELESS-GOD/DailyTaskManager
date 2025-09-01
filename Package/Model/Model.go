package Model

import (
	"github.com/FACELESS-GOD/DailyTaskManager/Helper"
	"github.com/FACELESS-GOD/DailyTaskManager/Package/Utility"
)

type ModelInterface interface {
	Add(Ts Helper.Task) (int64, error)
	Edit(Ts Helper.TaskEdit) (int64, error)
	Delete(Ts Helper.TaskDelete) (int64, error)
	Get() ([]Helper.Task, error)
}

type ModelStruct struct {
	Ut Utility.UtilityStruct
}

func NewModel(Ut Utility.UtilityStruct) ModelStruct {
	md := ModelStruct{}
	md.Ut = Ut
	return md
}

func (Md *ModelStruct) Add(Ts Helper.Task) (int64, error) {}

func (Md *ModelStruct) Edit(Ts Helper.TaskEdit) {}

func (Md *ModelStruct) Delete(Ts Helper.TaskDelete) {}

func (Md *ModelStruct) Get(Ts Helper.TaskGet) ([]Helper.Task, error) {}
