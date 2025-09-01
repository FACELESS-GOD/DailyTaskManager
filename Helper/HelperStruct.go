package Helper

import (
	"time"

	"github.com/FACELESS-GOD/DailyTaskManager/Helper"
)

type Task struct {
	Name        string
	Discription string
}

type TaskResponse struct {
	TaskID int64
}

type TaskEdit struct {
	TaskID      int64
	Name        string
	Discription string
}

type TaskEditResponse struct {
	TaskID    int64
	Is_Edited bool
}

type TaskDelete struct {
	TaskID int64
}

type TaskDeleteResponse struct {
	Is_Deleted bool
}

type TaskGet struct {
	Date time.Time
}

type TaskGetResponse struct {
	TaskList []Helper.Task
	Is_Done  bool
}
