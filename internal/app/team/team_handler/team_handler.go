package team_handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuuki798/TimerMe3/core/ginx/dbx"
	"github.com/yuuki798/TimerMe3/core/libx"
	"github.com/yuuki798/TimerMe3/internal/app/team/team_dto"
	"github.com/yuuki798/TimerMe3/internal/app/team/team_entity"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"strconv"
	"strings"
)

func TeamCreate(c *gin.Context) {
	uid := libx.Uid(c)
	var team team_dto.CreateTeamReq
	var Team team_entity.Team
	if err := c.ShouldBindJSON(&team); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	if team.Number < 2 {
		libx.Err(c, 400, "人数异常", nil)
		return
	}
	var n int64
	err := dbx.DB.Table("teams").Where("name = ? and publisher_id = ?", team.Name, uid).Find(&Team).Count(&n).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if n != 0 {
		libx.Err(c, 400, "您创建队伍重复", err)
		return
	}
	if team.NowNumber >= team.Number {
		libx.Err(c, 400, "人数异常", err)
		return
	}
	newteam := team_entity.Team{
		Name:         team.Name,
		TotalNumber:  team.Number,
		Number:       team.NowNumber,
		Introduction: team.Introduction,
		Require:      team.Require,
		Contact:      team.Contact,
		PublisherId:  uid,
	}
	err = dbx.DB.Create(&newteam).Error
	if err != nil {
		libx.Err(c, 400, "创建队伍失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "创建成功", gin.H{
		"ID":           newteam.ID,
		"Name":         newteam.Name,
		"Number":       strconv.Itoa(newteam.Number) + "/" + strconv.Itoa(newteam.TotalNumber),
		"Introduction": newteam.Introduction,
		"Require":      newteam.Require,
		"Contact":      newteam.Contact,
		"Publisher":    user.Username,
	})
}

func TeamUpdate(c *gin.Context) {
	uid := libx.Uid(c)
	var NewTeam team_dto.UpdateTeamReq
	var team team_entity.Team
	var Team team_entity.Team
	if err := c.ShouldBindJSON(&NewTeam); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	err := dbx.DB.Where("id = ?", NewTeam.ID).First(&team).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if uid != team.PublisherId {
		libx.Err(c, 400, "没有修改权限", err)
		return
	}
	if NewTeam.Number < 2 {
		libx.Err(c, 400, "人数异常", nil)
		return
	}
	if NewTeam.Number < team.Number {
		libx.Err(c, 400, "队伍总人数不得小于队伍现有人数", err)
		return
	}
	var n int64
	err = dbx.DB.Table("teams").Where("name = ? and publisher_id = ? and id !=?", NewTeam.Name, uid, NewTeam.ID).Find(&Team).Count(&n).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if n != 0 {
		libx.Err(c, 400, "队伍已存在", err)
		return
	}
	var applys []team_entity.Apply
	err = dbx.DB.Table("applies").Where("team_id=?", NewTeam.ID).Find(&applys).Count(&n).Error
	if int64(NewTeam.NowNumber) < n {
		libx.Err(c, 400, "现有人数不得小于已通过申请加入队伍的人数", nil)
		return
	}
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if n != 0 {
		for _, information := range applys {
			err = dbx.DB.Model(&information).Updates(map[string]interface{}{
				"TeamName": NewTeam.Name,
			}).Error
			if err != nil {
				libx.Err(c, 400, "更新失败", err)
				return
			}
		}
	}
	err = dbx.DB.Model(&team).Updates(map[string]interface{}{
		"Name":         NewTeam.Name,
		"TotalNumber":  NewTeam.Number,
		"Introduction": NewTeam.Introduction,
		"Require":      NewTeam.Require,
		"Contact":      NewTeam.Contact,
		"Number":       NewTeam.NowNumber,
	}).Error
	if err != nil {
		libx.Err(c, 400, "更新失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "更新成功", gin.H{
		"ID":           NewTeam.ID,
		"Name":         NewTeam.Name,
		"Number":       strconv.Itoa(team.Number) + "/" + strconv.Itoa(team.TotalNumber),
		"Introduction": NewTeam.Introduction,
		"Require":      NewTeam.Require,
		"Contact":      NewTeam.Contact,
		"Publisher":    user.Username,
	})
}

func TeamDelete(c *gin.Context) {
	uid := libx.Uid(c)
	var team team_entity.Team
	var delect team_dto.DeleteTeamReq
	var apply []team_entity.Apply
	if err := c.ShouldBindJSON(&delect); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	err := dbx.DB.Where("id = ?", delect.ID).First(&team).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if uid != team.PublisherId {
		libx.Err(c, 400, "没有删除权限", err)
		return
	}
	var n int64
	err = dbx.DB.Table("applies").Where("team_id = ?", delect.ID).Find(&apply).Count(&n).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if n > 0 {
		for _, information := range apply {
			err = dbx.DB.Model(&information).Update("state", "TeamDelected").Error
			if err != nil {
				libx.Err(c, 400, "更新失败", err)
				return
			}
		}
	}
	err = dbx.DB.Model(&team_entity.Team{}).Delete(&team).Error
	if err != nil {
		libx.Err(c, 400, "删除失败", err)
		return
	}
	libx.Ok(c, "删除成功", gin.H{
		"Name": team.Name,
		"ID":   team.ID,
	})
}

//======================================================================

func CreateApply(c *gin.Context) {
	uid := libx.Uid(c)
	var req team_dto.ApplyReq
	var apply team_entity.Apply
	var team team_entity.Team
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	var n int64
	err := dbx.DB.Table("applies").Where("team_id = ? and user_id = ?", req.ID, uid).Find(&apply).Count(&n).Error
	if err != nil {
		libx.Err(c, 500, "查找失败", err)
		return
	}
	if n > 0 {
		libx.Err(c, 400, "申请已存在", err)
		return
	}
	err = dbx.DB.Where("id=?", req.ID).First(&team).Error
	if err != nil {
		libx.Err(c, 400, "没有对应team", err)
		return
	}
	if team.PublisherId == uid {
		libx.Err(c, 400, "不能加入自己创建的队伍", err)
		return
	}
	Apply := team_entity.Apply{

		TeamID: req.ID,
		//TeamName:     team.Name,
		//Introduction: req.Introduction,
		UserId: uid,
		//PublisherId: team.PublisherId,
		Accepted: false,
	}
	err = dbx.DB.Create(&Apply).Error
	if err != nil {
		libx.Err(c, 400, "创建申请失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var users user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", team.PublisherId).Find(&users).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "创建申请成功", gin.H{
		//"TeamName":     ApplyReq.TeamName,
		//"Introduction": ApplyReq.Introduction,
		"User":      user.Username,
		"ID":        Apply.ID,
		"Publisher": users.Username,
	})
}

func AcceptApply(c *gin.Context) {
	var req team_dto.AcceptApplyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	var apply team_entity.Apply
	err := dbx.DB.Where("id = ?", req.ID).First(&apply).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	uid := libx.Uid(c)
	var team team_entity.Team
	err = dbx.DB.Where("id = ?", apply.TeamID).First(&team).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if uid != team.PublisherId {
		libx.Err(c, 400, "没有审核权限", err)
		return
	}
	//if apply.Accepted != "pending" {
	//	libx.Err(c, 400, "已审核", err)
	//	return
	//}
	if apply.Accepted == true {
		libx.Err(c, 400, "已经接受", nil)
	}
	if req.Accept == true {
		//if team.Number == team.TotalNumber {
		//	libx.Err(c, 400, "队伍人数已满", err)
		//	return
		//}
		err = dbx.DB.Model(&team).Update("number", team.Number+1).Error
		if err != nil {
			libx.Err(c, 400, "队伍人数更新失败", err)
			return
		}
	}
	err = dbx.DB.Model(&apply).Update("state", req.Accept).Error
	if err != nil {
		libx.Err(c, 400, "申请状态更新失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "申请状态更新成功", gin.H{
		//"TeamName":     apply.TeamName,
		//"Introduction": apply.Introduction,
		"User":     user.Username,
		"Accepted": apply.Accepted,
		"ID":       apply.ID,
	})
}

func DeleteApply(c *gin.Context) {
	uid := libx.Uid(c)
	var apply team_entity.Apply
	var req team_dto.DeleteTeamReq
	var team team_entity.Team
	if err := c.ShouldBindJSON(&req); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	err := dbx.DB.Where("id = ?", req.ID).First(&apply).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if uid != apply.UserId {
		libx.Err(c, 400, "没有删除权限", err)
		return
	}
	if apply.Accepted == true {
		err = dbx.DB.Where("id = ?", apply.TeamID).First(&team).Error
		if err != nil {
			libx.Err(c, 400, "查找失败", err)
			return
		}
		err = dbx.DB.Model(&team).Update("number", team.Number-1).Error
		if err != nil {
			libx.Err(c, 400, "队伍人数更新失败", err)
			return
		}
	}
	err = dbx.DB.Delete(&apply).Error
	if err != nil {
		libx.Err(c, 400, "删除失败", err)
		return
	}
	var user user_entity.MundoUser
	err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	libx.Ok(c, "删除成功", gin.H{
		//"TeamName": apply.TeamName,
		"User": user.Username,
		"ID":   apply.ID,
	})
}

func ReadAllTeam(c *gin.Context) {
	var team []team_entity.Team
	var n int64
	err := dbx.DB.Where("id >=0").Find(&team).Count(&n).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	if n == 0 {
		libx.Ok(c, "查找成功", gin.H{
			"Team": "空",
		})
		return
	}
	var message team_entity.AllTeam
	var teams team_entity.ShowAllTeam
	for _, information := range team {
		var user user_entity.MundoUser
		err = dbx.DB.Table("mundo_users").Where("id=?", information.PublisherId).Find(&user).Error
		if err != nil {
			libx.Err(c, 400, "查找失败", err)
			return
		}
		teams.Contact = information.Contact
		teams.Name = information.Name
		teams.Introduction = information.Introduction
		teams.Require = information.Require
		teams.Number = strconv.Itoa(information.Number) + "/" + strconv.Itoa(information.TotalNumber)
		teams.ID = information.ID
		teams.Publisher = user.Username
		message.Content = append(message.Content, teams)
	}
	libx.Ok(c, "查找成功", gin.H{
		"Team": message,
	})
}

func ReadMyTeam(c *gin.Context) {
	var team []team_entity.Team
	var n int64
	var sum int64
	var m int64
	var apply []team_entity.Apply
	sum = 0
	uid := libx.Uid(c)
	err := dbx.DB.Table("teams").Where("publisher_id =?", uid).Find(&team).Count(&n).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var message1 team_entity.MyCreate
	var create team_entity.ShowMyCreate
	if n != 0 {
		for _, information := range team {
			err = dbx.DB.Table("applies").Where("team_id=? and state=?", information.ID, "pending").Find(&apply).Count(&m).Error
			if err != nil {
				libx.Err(c, 400, "查找失败", err)
				return
			}
			var user user_entity.MundoUser
			err = dbx.DB.Table("mundo_users").Where("id=?", uid).Find(&user).Error
			if err != nil {
				libx.Err(c, 400, "查找失败", err)
				return
			}
			sum = sum + m
			create.Introduction = information.Introduction
			create.Name = information.Name
			create.Require = information.Require
			create.Number = strconv.Itoa(information.Number) + "/" + strconv.Itoa(information.TotalNumber)
			create.Publisher = user.Username
			create.Contact = information.Contact
			create.Pending = m
			create.ID = information.ID
			message1.Content = append(message1.Content, create)
		}
	}
	var applys []team_entity.Apply
	err = dbx.DB.Table("applies").Where("user_id=?", uid).Find(&applys).Count(&m).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var message2 team_entity.MyJoin
	var join team_entity.ShowMyJoin
	var teams team_entity.Team
	var t int64
	if m != 0 {
		for _, information := range applys {
			err = dbx.DB.Table("teams").Where("id=?", information.TeamID).Find(&teams).Count(&t).Error
			if err != nil {
				libx.Err(c, 400, "查找失败", err)
				return
			}
			var user user_entity.MundoUser
			err = dbx.DB.Table("mundo_users").Where("id=?", teams.PublisherId).Find(&user).Error
			if err != nil {
				libx.Err(c, 400, "查找失败", err)
				return
			}
			if t == 0 {
				join.Introduction = ""
				//join.Name = information.TeamName
				join.Require = ""
				join.Number = ""
				join.Publisher = ""
				join.Contact = ""
				join.Accepted = information.Accepted
				join.ID = information.ID
				message2.Content = append(message2.Content, join)
			} else {
				join.Introduction = teams.Introduction
				join.Name = teams.Name
				join.Require = teams.Require
				join.Number = strconv.Itoa(teams.Number) + "/" + strconv.Itoa(teams.TotalNumber)
				join.Publisher = user.Username
				join.Contact = teams.Contact
				join.Accepted = information.Accepted
				join.ID = information.ID
				message2.Content = append(message2.Content, join)
			}
		}
	}
	//if n == 0 && m == 0 {
	//	libx.Ok(c, "无队伍", gin.H{
	//		"TotalPending": sum,
	//		"message":      "空",
	//	})
	//	return
	//}
	//if n != 0 && m == 0 {
	//	libx.Ok(c, "读取成功", gin.H{
	//		"TotalPending": sum,
	//		"message":      message1,
	//	})
	//	return
	//}
	//if n == 0 && m != 0 {
	//	libx.Ok(c, "读取成功", gin.H{
	//		"TotalPending": sum,
	//		"message":      message2,
	//	})
	//	return
	//}
	libx.Ok(c, "读取成功", gin.H{
		"TotalPending": sum,
		"message1":     message1,
		"message2":     message2,
	})
}

func ReadPending(c *gin.Context) {
	var read team_dto.Read
	if err := c.ShouldBindJSON(&read); err != nil {
		libx.Err(c, 500, "读取数据失败", err)
		return
	}
	var apply []team_entity.Apply
	err := dbx.DB.Table("applies").Where("team_id =? and state=?", read.ID, "pending").Find(&apply).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var message team_entity.Pending
	var pending team_entity.ShowPending
	for _, information := range apply {
		var user user_entity.MundoUser
		err = dbx.DB.Table("mundo_users").Where("id=?", information.UserId).Find(&user).Error
		if err != nil {
			libx.Err(c, 400, "查找失败", err)
			return
		}
		pending.Name = user.Username
		//pending.Introduction = information.Introduction
		pending.ID = information.ID
		message.Content = append(message.Content, pending)
	}
	libx.Ok(c, "读取成功", gin.H{
		"message": message,
	})
}

func TeamSearch(c *gin.Context) {
	var searchText string
	searchText = c.Query("search")
	if searchText == "" {
		libx.Err(c, 400, "搜索文本不能为空", nil)
		return
	}
	var team []team_entity.Team
	err := dbx.DB.Where("id >=0").Find(&team).Error
	if err != nil {
		libx.Err(c, 400, "查找失败", err)
		return
	}
	var filteredTeam []team_entity.Team
	for _, t := range team {
		if strings.Contains(t.Name, searchText) || strings.Contains(t.Introduction, searchText) {
			filteredTeam = append(filteredTeam, t)
		}
	}
	libx.Ok(c, "查找成功", gin.H{
		"FilteredTeam": filteredTeam,
	})
}
