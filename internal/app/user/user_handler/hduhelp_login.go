package user_handler

//func HduHelpLoginCallback(c *gin.Context) {
//	// 1. 获取参数
//	var err error
//	var input user_dto.HduHelpLoginCallbackInput
//
//	if err = c.ShouldBindJSON(&input); err != nil {
//		log.Println("HduHelpLoginCallback: ", err)
//		libx.Err(c, 400, "参数错误", err)
//	}
//	// 2. 参数校验
//	if input.Code == "" {
//		libx.Err(c, 400, "code不能为空", nil)
//		return
//	}
//	if input.Accepted == "" {
//		libx.Err(c, 400, "state不能为空", nil)
//		return
//	}
//	resp, err := user_infra.FetchHduHelpToken(c, input)
//	if err != nil {
//		log.Println("HduHelpLoginCallback: ", err)
//		libx.Err(c, 500, "获取token失败", err)
//		return
//	}
//	hzToken := resp.Data.AccessToken
//	personInfoResp, err := user_infra.FetchStudentInfo(c, hzToken)
//	if err != nil {
//		log.Println("HduHelpLoginCallback: ", err)
//		libx.Err(c, 500, "获取学生信息失败", err)
//		return
//	}
//
//	var user user_entity.User
//
//	// 如果提供了邮箱
//	if input.Email != "" {
//		// 1. 查询用户是否存在
//		err = dbx.DB.Where("email=?", input.Email).First(&user).Error
//		if err != nil {
//			// 2. 不存在则让用户先进行邮箱注册
//			log.Println("用户hduhelp登录没找到用户，还需要邮箱：", err)
//			libx.Err(c, 400002, "用户hduhelp登录没找到用户，请先邮箱注册账号", nil)
//			//var registerInput user_dto.RegisterInputV2
//			//SendVerifyLinkToEmail(c, err, registerInput)
//			//libx.Ok(c, "验证邮件已发送，请查收")
//
//			//user = user_entity.User{
//			//	Username:    personInfoResp.Data.StaffName,
//			//	School:      "hdu",
//			//	StudentId:   personInfoResp.Data.StaffID,
//			//	Role:        "user",
//			//	Email:       input.Email,
//			//	LastLogin:   time.Now(),
//			//	DateOfBirth: time.Now(),
//			//}
//			//err = dbx.DB.Create(&user).Error
//			//if err != nil {
//			//	log.Println("HduHelpLoginCallback: ", err)
//			//	libx.Err(c, 500, "注册用户失败", err)
//			//	return
//			//}
//		} else {
//			// 3. 存在则更新
//			user.LastLogin = time.Now()
//			user.School = "hdu"
//			user.StudentId = personInfoResp.Data.StaffID
//			err = dbx.DB.Save(&user).Error
//			if err != nil {
//				log.Println("HduHelpLoginCallback: ", err)
//				libx.Err(c, 500, "更新用户失败", err)
//				return
//			}
//		}
//		token, err := auth.GenerateToken(user.ID, user.Username, user.Role)
//		if err != nil {
//			libx.Err(c, 500, "生成token失败", err)
//			return
//		}
//		libx.Ok(c, "注册并登录成功", user_dto.UserProfileResp{
//			Username: user.Username,
//			Role:     user.Role,
//			Email:    user.Email,
//			Token:    token,
//		})
//		return
//	}
//	// 1. 查询用户是否存在
//	err = dbx.DB.Where("student_id = ?", personInfoResp.Data.StaffID).First(&user).Error
//	if err != nil {
//		// 2. 不存在则提示提供邮箱。
//		log.Println("用户hduhelp登录没找到用户，还需要邮箱：", err)
//		libx.Err(c, 400001, "用户hduhelp登录没找到用户，还需要邮箱", nil)
//	} else {
//		// 3. 存在则登录
//		user.LastLogin = time.Now()
//		err = dbx.DB.Save(&user).Error
//		if err != nil {
//			log.Println("HduHelpLoginCallback: ", err)
//			libx.Err(c, 500, "更新用户失败", err)
//			return
//		}
//		token, err := auth.GenerateToken(user.ID, user.Username, user.Role)
//		if err != nil {
//			libx.Err(c, 500, "生成token失败", err)
//			return
//		}
//		libx.Ok(c, "注册并登录成功", user_dto.UserProfileResp{
//			Username: user.Username,
//			Role:     user.Role,
//			Email:    user.Email,
//			Token:    token,
//		})
//		return
//	}
//}
