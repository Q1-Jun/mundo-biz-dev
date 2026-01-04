package task_dto

type AddTaskReq struct {
	Name      string `json:"name"`
	Duration  int    `json:"duration"`
	TotalTime int    `json:"total_time"`
	Type      uint   `json:"type"`
}
type DelTaskReq struct {
	ID int `json:"id"`
}
type UpdateTaskReq struct {
	Name      string `json:"name"`
	Duration  int    `json:"duration"`
	TotalTime int    `json:"total_time"`
	Recover   bool   `json:"recover"`
	Type      uint   `json:"type"`
}

type TaskListReq struct {
	ID []int `json:"id"`
}
