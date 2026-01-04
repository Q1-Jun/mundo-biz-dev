package checkin_handler

import (
	"time"
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/checkin/checkin_dto"
	"github.com/yuuki798/TimerMe3/internal/app/checkin/checkin_entity"
	"github.com/yuuki798/TimerMe3/internal/util"
	"gorm.io/gorm"
)

// 创建群组
func CreateGroup(c *gin.Context) {
	var req checkin_dto.CreateGroupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 400, "绑定参数错误", err)
		return
	}

	uid := util.Uid(c)
	err := dbx.DB.Transaction(func(tx *gorm.DB) error {
		group := &checkin_entity.Group{
			OwnerID: uid,
			Name:    req.GroupName,
		}
		if err := tx.Create(group).Error; err != nil {
			return err
		}
		member := &checkin_entity.GroupMember{
			GroupID: group.ID,
			UserID:  uid,
			Role:    "admin",
		}
		return tx.Create(member).Error

	})
	if err != nil {
		libx.Err(c, 500, "创建群组失败", err)
	}

	libx.Ok(c, "创建"+"成功")
}

// 邀请群成员
func InviteGroupMember(c *gin.Context) {
	var req checkin_dto.InviteGroupMemberReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 400, "绑定参数失败", err)
		return
	}
	uid := util.Uid(c)
	var group checkin_entity.Group
	if err := dbx.DB.First(&group, req.UserId).Error; err != nil {
		libx.Msg(c, "群组不存在")
		return
	}
	var count int64
	dbx.DB.Model(&checkin_entity.GroupMember{}).
		Where("groups_id = ? AND user_id = ?", req.GroupId, req.UserId).
		Count(&count)

	if count > 0 {
		libx.Msg(c, "用户已在群内")
		return
	}
	ok, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "权限校验失败", err)
		return
	}
	if !ok {
		libx.Msg(c, "没有管理员权限")
	}
	//再查询groupmember表里是在否已在，如果在的话，直接返回信息加return

	member := &checkin_entity.GroupMember{
		GroupID: req.GroupId,
		UserID:  req.UserId,
		Role:    "member",
	}
	err = dbx.DB.Create(&member).Error
	if err != nil {
		libx.Err(c, 500, "邀请失败，可能已在群内", err)
		return
	}
	libx.Ok(c, "邀请成功")
}

// 退出群组
func QuitGroup(c *gin.Context){
	var req checkin_dto.QuitGroupReq
	if err := c.ShouldBindJSON(&req); err != nil{
		libx.Err(c, 400, "绑定参数失败", err)
		return
	}
	uid := util.Uid(c)
	isAdmin, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "权限校验失败", err)
		return
	}
	if isAdmin {
		libx.Msg(c, "管理员不能退出群组，如需退出请先转让管理员权限")
		return
	}
	err := dbx.DB.Where("GrouID = ? AND UserID = ?", req.GroupID., uid).Delete(&checkin_entity.GroupMember{}).Error; err != nil{\
		libx.Err(c, 500, "退出群组失败", err)
		return
	}
	libx.Ok(c, "退出群组成功")
}

// 权限转让
func TransferAdminRole(c *gin.Context){
	var req checkin_dto.TransferAdminRoleReq
	if err := c.ShouldBindJSON(&req); err != nil{
		libx.Err(c, 400, "绑定参数失败", err)
		return
	}
	uid := util.Uid(c)
	isAdmin, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "权限校验失败", err)
		return
	}
	if !isAdmin {
		libx.Msg(c, "只有管理员才能转让权限")
		return
	}
	err = dbx.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&checkin_entity.GroupMember{}).
			Where("group_id = ? AND user_id = ?", req.GroupId, uid).
			Update("role", "member").Error; err != nil {
			return err
		}
		if err := tx.Model(&checkin_entity.GroupMember{}).
			Where("group_id = ? AND user_id = ?", req.GroupId, req.NewAdminUId).
			Update("role", "admin").Error; err != nil {
			return err
		}
		return nil
	}
	if err != nil {
		libx.Err(c, 500, "转让权限失败", err)
		return
	}
	libx.Ok(c, "转让权限成功")
}
	
// 创建任务
func AddTask(c *gin.Context) {
	var req checkin_dto.AddTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 400, "参数错误", err)
		return
	}
	uid := util.Uid(c)
	//校验是否是管理员
	ok, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "查询错误", err)
		return
	}
	if !ok {
		libx.Msg(c, "用户不是管理员，没有创建任务的权限")
		return
	}
	var group checkin_entity.Group
	if err := dbx.DB.First(&group, req.GroupId).Error; err != nil {
		libx.Msg(c, "群组不存在")
		return
	}
	if !req.StartTime.Before(req.EndTime) {
		libx.Msg(c, "开始时间必须早于结束时间")
		return
	}
	//groupId没赋值,你是建议我通过uid查到groupId，还是在请求字段里加上
	task := checkin_entity.Task{
		GroupID:       req.GroupId,
		CreatedBy:     uid,
		Title:         req.Title,
		Description:   req.Description,
		StartDate:     req.StartTime,
		EndDate:       req.EndTime,
		IsAllowMakeup: req.AllowMakeup,
		IsEnablePoint: req.EnablePoint,
	}
	if err := dbx.DB.Create(&task).Error; err != nil {
		libx.Err(c, 500, "创建任务失败", err)
		return
	}
	libx.Ok(c, "创建任务成功")

}

// 更新任务
func UpdateTask(c *gin.Context) {
	var req checkin_dto.UpdateTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 400, "参数错误", err) 
	}

	uid := util.Uid(c)

	var group checkin_entity.Group
	if err := dbx.DB.First(&group, req.GroupId).Error; err != nil {
		libx.Msg(c, "指定的群组不存在")
		return
	}
	ok, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "权限校验失败", err) 
		return
	}
	if !ok {
		libx.Msg(c, "权限不足")
		return
	}

	if req.StartTime.IsZero() || req.EndTime.IsZero() {
		libx.Msg(c, "参数错误：任务的开始时间和结束时间不能为空")
		return
	}
	if !req.StartTime.Before(req.EndTime) {
		libx.Msg(c, "参数错误：任务的开始时间必须早于结束时间")
		return
	}

	var existingTask checkin_entity.Task
	queryCond := map[string]interface{}{
		"id":         req.TaskID,
		"groups_id":  req.GroupId, 
	}
	if err := dbx.DB.Where(queryCond).First(&existingTask).Error; err != nil {
		libx.Msg(c, "更新失败：指定的任务不存在（或不属于当前群组）")
		return
	}

	updateData := map[string]interface{}{
		"title":          req.Title,
		"description":    req.Description,
		"start_date":     req.StartTime,
		"end_date":       req.EndTime,
		"allow_makeup":   req.AllowMakeup,
		"enable_point":   req.EnablePoint,
		"updated_time":   req.Updatetime,
	}

	if err := dbx.DB.
		Model(&checkin_entity.Task{}). 
		Where(queryCond).              
		Updates(updateData).Error; err != nil {
		libx.Err(c, 500, "更新任务失败：数据库操作出错", err)
		return
	}

	libx.Ok(c, "更新任务成功")
}

// 删除任务
func DeleteTask(c *gin.Context){
	var req checkin_dto.DeleteTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 400, "参数错误", err)
		return
	}
	uid := util.Uid(c)

	var group checkin_entity.Group
	if err := dbx.DB.First(&group, req.GroupId).Error; err != nil {
		libx.Msg(c, "指定的群组不存在")
		return
	}
	ok, err := isAdmin(uid, req.GroupId)
	if err != nil {
		libx.Err(c, 500, "权限校验失败", err)
		return
	}
	if !ok {
		libx.Msg(c, "权限不足")
		return
	}
	if err := dbx.DB.
		Where("id = ? AND groups_id = ?", req.TaskId, req.GroupId).
		Delete(&checkin_entity.Task{}).Error; err != nil {
		libx.Err(c, 500, "删除任务失败", err)
		return
	}
	libx.Ok(c, "删除任务成功")
}
// 查看今日打卡列表,dto-》service_>db
func CheckinsList(c *gin.Context) {
	uid := util.Uid(c)
	var members []checkin_entity.GroupMember
	today := time.Now().Truncate(24 * time.Hour)
	//多表查询，先查属于哪个group，再查这个组下的任务列表，
	if err := dbx.DB.Where("user_id = ? AND ststus = 1 ", uid).Find(&members).Error; err != nil {
		libx.Err(c, 500, "未找到群组", err)
		return
	}
	if len(members) == 0 {
		libx.Msg(c, "用户没任务")
		return
	}
	groupIDs := make([]uint, 0, len(members))
	for _, m := range members {
		groupIDs = append(groupIDs, m.GroupID)
	}
	var tasks []checkin_entity.Task
	if err := dbx.DB.Where("groups_id IN (?)", groupIDs).Where("start_date <= ? AND end_date >= ?", today, today).Find(&tasks).Error; err != nil {
		libx.Err(c, 500, "查询任务失败", err)
		return
	}
	if len(tasks) == 0 {
		libx.Ok(c, "今日无待打卡任务", []any{})
		return
	}
	var checkins []checkin_entity.Checkin
	if err := dbx.DB.
		Where("user_id = ? AND checkin_date = ?", uid, today).
		Find(&checkins).Error; err != nil {
		libx.Err(c, 500, "查询打卡记录失败", err)
		return
	}
	checkedTaskMap := make(map[uint]bool)
	for _, c := range checkins {
		checkedTaskMap[c.TaskID] = true
	}

	// 5. 组装返回结果（简单示例）
	type TaskResp struct {
		checkin_entity.Task
		Checked bool `json:"checked"`
	}

	resp := make([]TaskResp, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, TaskResp{
			Task:    t,
			Checked: checkedTaskMap[t.ID],
		})
	}

	libx.Ok(c, "查询成功", resp)
}

// 提交打卡记录
func AddCheckin(c *gin.Context) {
	var req checkin_dto.AddCheckin
	uid := util.Uid(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 500, "绑定参数失败", err)
		return
	}
	//校验是否是群组成员
	var member checkin_entity.GroupMember
	if err := dbx.DB.Where("user_id = ?", uid).First(&member).Error; err != nil {
		libx.Err(c, 404, "", err)
		return
	}

	//校验任务id是否是对的
	checkin := checkin_entity.Checkin{
		UserID:      uid,
		GroupID:     member.GroupID,
		TaskID:      req.TaskID,
		Summary:     req.Summary,
		Content:     req.Content,
		CheckinDate: time.Now(),
		Attachment:  req.Attachments,
	}
	if err := dbx.DB.Create(&checkin).Error; err != nil {
		libx.Err(c, 500, "", err)
		return
	}
	libx.Ok(c, "打卡成功")
}

// 补签记录
func AddMakeup(c *gin.Context) {
	var req checkin_dto.AddMakeupReq
	uid := util.Uid(c)
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 500, "绑定参数失败", err)
		return
	}
	//校验是否是群组成员
	var member checkin_entity.GroupMember
	if err := dbx.DB.Where("user_id = ?", uid).First(&member).Error; err != nil {
		libx.Err(c, 404, "", err)
		return
	}

	//校验任务id是否是对的
	checkin := checkin_entity.Checkin{
		UserID:      uid,
		GroupID:     member.GroupID,
		TaskID:      req.TaskID,
		Summary:     req.Summary,
		Content:     req.Content,
		CheckinDate: req.Date,
		IsMakeup:    true,
		Attachment:  req.Attachments,
	}
	if err := dbx.DB.Create(&checkin).Error; err != nil {
		libx.Err(c, 500, "", err)
		return
	}
	libx.Ok(c, "补签成功")
}

func isAdmin(uid, groupID uint) (bool, error) {
	var count int64
	err := dbx.DB.Model(&checkin_entity.GroupMember{}).
		Where("user_id = ? AND groups_id = ? AND role IN ?", uid, groupID, []string{"admin"}).
		Count(&count).Error
	return count > 0, err
}

//统计字段
func Stats(c *gin.Context){
	uid := util.Uid(c)

	var totalGroups int64
	if err := dbx.DB.Model(&checkin_entity.GroupMember{}).
		Where("user_id = ? AND status = 1", uid).
		Count(&totalGroups).Error; err != nil {
		libx.Err(c, 500, "查询群组数量失败", err)
		return
	}

	var totalTasks int64
	if err := dbx.DB.Model(&checkin_entity.Task{}).
		Joins("JOIN checkin_group_members ON checkin_tasks.group_id = checkin_group_members.group_id").
		Where("checkin_group_members.user_id = ? AND checkin_tasks.status = 1", uid).
		Count(&totalTasks).Error; err != nil {
		libx.Err(c, 500, "查询任务数量失败", err)
		return
	}

	var totalCheckins int64
	if err := dbx.DB.Model(&checkin_entity.Checkin{}).
		Where("user_id = ? AND status = 1", uid).
		Count(&totalCheckins).Error; err != nil {
		libx.Err(c, 500, "查询打卡数量失败", err)
		return
	}

	stats := map[string]int64{
		"total_groups":  totalGroups,
		"total_tasks":   totalTasks,
		"total_checkins": totalCheckins,
	}

	libx.Ok(c, "统计数据获取成功", stats)
}

