package information_entity

type CampusInfo struct {
	Pid         string `json:"pid"`         // 主键id
	CompanyID   string `json:"companyid"`   // 单位id
	CompanyName string `json:"companyname"` // 单位名称
	Title       string `json:"title"`       // 招聘公告名称
	Content     string `json:"content"`     // 招聘公告详情
	Infos       any    `json:"infos"`       // 关联职位信息
	UpdateTime  string `json:"updatetime"`  // 更新时间
	SourceName  string `json:"source_name"` // 来源站点
	SourceURL   string `json:"source_url"`  // 来源网址
}

type CompanyInfo struct {
	CompanyID            string `json:"companyid"`
	CompanyName          string `json:"company_name"`
	Email                string `json:"email"`
	City                 string `json:"city"`
	DIndustry            string `json:"d_industry"`
	DNature              string `json:"d_nature"`
	DScale               string `json:"d_scale"`
	Dateline             string `json:"dateline"`
	Address              string `json:"address"`
	Zipcode              string `json:"zipcode"`
	Website              string `json:"website"`
	Description          string `json:"description"`
	Linkman              string `json:"linkman"`
	Contact              string `json:"contact"`
	Corporation          string `json:"corporation"`
	Telephone            string `json:"telephone"`
	RegisterFund         string `json:"register_fund"`
	OrganizationCodeText string `json:"organization_code_text"`
	Fax                  string `json:"fax"`
	SocialCreditCode     string `json:"social_credit_code"`
	Updatetime           string `json:"updatetime"`
	SourceName           string `json:"source_name"`
	SourceURL            string `json:"source_url"`
}

type JinfoInfo struct {
	Value             string `json:"value"`
	Grade             string `json:"grade"`
	Ksh               string `json:"ksh"`
	Realname          string `json:"realname"`
	Sid               string `json:"sid"`
	Universityname    string `json:"universityname"`
	StudentIn         string `json:"student_in"`
	StudentIn1        string `json:"student_in_1"`
	StudentIn2        string `json:"student_in_2"`
	StudentIn3        string `json:"student_in_3"`
	Reason            string `json:"reason"`
	Universitycode    string `json:"universitycode"`
	Tgdw              string `json:"tgdw"`
	Bdzqflb           string `json:"bdzqflb"`
	Sjszd2            string `json:"sjszd_2"`
	Dwmc              string `json:"dwmc"`
	Sjszd1            string `json:"sjszd_1"`
	Sjszd             string `json:"sjszd"`
	Sjdwmc            string `json:"sjdwmc"`
	Dwxz              string `json:"dwxz"`
	Dazjdwmc          string `json:"dazjdwmc"`
	Dazdyb            string `json:"dazdyb"`
	Dwzzjgdm          string `json:"dwzzjgdm"`
	Sjszd3            string `json:"sjszd_3"`
	Dwhy              string `json:"dwhy"`
	Gzzwlb            string `json:"gzzwlb"`
	Ybdzh             string `json:"ybdzh"`
	Bz3               string `json:"bz3"`
	Bdzqwdwdz2        string `json:"bdzqwdwdz_2"`
	Bdzqwdwdz3        string `json:"bdzqwdwdz_3"`
	Bdzqwdwdz         string `json:"bdzqwdwdz"`
	Bdzqwdwdz1        string `json:"bdzqwdwdz_1"`
	Byqx              string `json:"byqx"`
	Yrdwlxr           string `json:"yrdwlxr"`
	Yrdwlxdh          string `json:"yrdwlxdh"`
	Hkqydz            string `json:"hkqydz"`
	Zysfdk            string `json:"zysfdk"`
	Bz1               string `json:"bz1"`
	Bz2               string `json:"bz2"`
	Bysqk             string `json:"bysqk"`
	JinfoDateline     string `json:"jinfo_dateline"`
	JinfoVerify       string `json:"jinfo_verify"`
	JinfoNverify      string `json:"jinfo_nverify"`
	JinfoRecall       string `json:"jinfo_recall"`
	Sfdybz1           string `json:"sfdybz1"`
	Bdkssj            string `json:"bdkssj"`
	Bdjzsj            string `json:"bdjzsj"`
	Bdzbz             string `json:"bdzbz"`
	JinfoRecallReason string `json:"jinfo_recall_reason"`
	Zmcl              string `json:"zmcl"`
	Dwyx              string `json:"dwyx"`
	Tjsj              string `json:"tjsj"`
	Lxyxzwmc          string `json:"lxyxzwmc"`
	Lxyxwwmc          string `json:"lxyxwwmc"`
	Lxgjord           string `json:"lxgjord"`
	Lxzyzwmc          string `json:"lxzyzwmc"`
	Lxzywwmc          string `json:"lxzywwmc"`
	Xlzwmc            string `json:"xlzwmc"`
}

type JobInfo struct {
	JobID       string `json:"jobid"`
	CompanyID   string `json:"companyid"`
	CompanyName string `json:"company_name"`
	JobName     string `json:"job_name"`
	Email       string `json:"email"`
	Num         any    `json:"num"`
	DSalary     string `json:"d_salary"`
	City        string `json:"city"`
	DSkill      string `json:"d_skill"`
	DEducation  string `json:"d_education"`
	Description string `json:"description"`
	Major       string `json:"major"`
	Dateline    string `json:"dateline"`
	Validtime   string `json:"validtime"`
}

type JobfairInfo struct {
	Jid            string `json:"jid"`             // 招聘会id
	Title          string `json:"title"`           // 招聘会名称
	Type           string `json:"type"`            // 招聘会类型
	StartTime      string `json:"starttime"`       // 招聘会举办时间
	EndTime        string `json:"endtime"`         // 招聘会结束时间
	Address        string `json:"address"`         // 举办地址
	LargeSponsor   string `json:"large_sponsor"`   // 主办方
	LargeUndertake string `json:"large_undertake"` // 承办方
	Content        string `json:"content"`         // 招聘会详情
	IsLargeFairs   string `json:"is_largefairs"`   // 是否大型招聘会
	Dateline       string `json:"dateline"`        // 发布时间
	UpdateTime     string `json:"updatetime"`      // 更新时间
	SourceName     string `json:"source_name"`     // 来源站点
	SourceUrl      string `json:"source_url"`      // 来源网址
}

type LargefairsInfo struct {
	Jid          string `json:"jid"`           // 招聘会id
	Title        string `json:"title"`         // 招聘会名称
	CompanyId    string `json:"companyid"`     // 单位id
	CompanyName  string `json:"companyname"`   // 单位名称
	StandEmail   string `json:"stand_email"`   // 简历投递邮箱
	StandContact string `json:"stand_contcat"` // 联系方式
	Infos        any    `json:"infos"`         // 关联职位信息
	UpdateTime   string `json:"updatetime"`    // 更新时间
	SourceName   string `json:"source_name"`   // 来源站点
	SourceUrl    string `json:"source_url"`    // 来源网址
}

type LectureInfo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Talker      string `json:"talker"`
	Address     string `json:"address"`
	BeginTime   string `json:"begin_time"`
	Hours       string `json:"hours"`
	Dateline    string `json:"dateline"`
	UpdateTime  string `json:"updatetime"`
	Undertake   string `json:"undertake"`
	StartTime   string `json:"starttime"`
	EndTime     string `json:"endtime"`
	Description string `json:"description"`
}

type NewsInfo struct {
	Aid        string `json:"aid"`
	Title      string `json:"title"`
	Cid        string `json:"cid"`
	Catname    string `json:"catname"`
	Tag        string `json:"tag"`
	Content    string `json:"content"`
	Url        string `json:"url"`
	SourceName string `json:"source_name"`
	ViewCount  any    `json:"viewCount"`
	Validtime  string `json:"validtime"`
	Dateline   string `json:"dateline"`
}

type SinfoInfo struct {
	SinfoNverify    string `json:"sinfo_nverify"`
	Address         string `json:"address"`
	Zipcode         string `json:"zipcode"`
	Email           string `json:"email"`
	QQ              string `json:"qq"`
	Value           string `json:"value"`
	SinfoVerify     string `json:"sinfo_verify"`
	Grade           string `json:"grade"`
	Zyfx            string `json:"zyfx"`
	Ksh             string `json:"ksh"`
	Csrq            string `json:"csrq"`
	SinfoDateline   string `json:"sinfo_dateline"`
	Gxrq            string `json:"gxrq"`
	Realname        string `json:"realname"`
	Sid             string `json:"sid"`
	Universityname  string `json:"universityname"`
	Nation          string `json:"nation"`
	PoliticsStatus  string `json:"politics_status"`
	Education       string `json:"education"`
	Xynx            string `json:"xynx"`
	AdmissionDate   string `json:"admission_date"`
	GraduateDate    string `json:"graduate_date"`
	Sfslb           string `json:"sfslb"`
	DirectionalComp string `json:"directional_comp"`
	StudentIn       string `json:"student_in"`
	StudentIn1      string `json:"student_in_1"`
	StudentIn2      string `json:"student_in_2"`
	StudentIn3      string `json:"student_in_3"`
	Knslb           string `json:"knslb"`
	Reason          string `json:"reason"`
	Bynf            string `json:"bynf"`
	Rxqdadw         string `json:"rxqdadw"`
	Dasfzrxx        string `json:"dasfzrxx"`
	Rxqhkpcs        string `json:"rxqhkpcs"`
	Hksfzrxx        string `json:"hksfzrxx"`
	Gender          string `json:"gender"`
	Cxsy            string `json:"cxsy"`
	TrainMode       string `json:"train_mode"`
	Identitycode    string `json:"identitycode"`
	Lxfs            string `json:"lxfs"`
	Tel             string `json:"tel"`
	Lhpydw          string `json:"lhpydw"`
	Sfexl           string `json:"sfexl"`
	Sfpkxsy         string `json:"sfpkxsy"`
	Sfjdlk          string `json:"sfjdlk"`
	Xxxs            string `json:"xxxs"`
	PkxIn           string `json:"pkx_in"`
	PkxIn1          string `json:"pkx_in_1"`
	PkxIn2          string `json:"pkx_in_2"`
	PkxIn3          string `json:"pkx_in_3"`
	Gkkzsbz         string `json:"gkkzsbz"`
	Wx              string `json:"wx"`
	Zydl            string `json:"zydl"`
	Zyxl            string `json:"zyxl"`
}

type StudentInfo struct {
	ID         string `json:"id"`         // 主键id
	Sid        string `json:"sid"`        // 学号
	Realname   string `json:"realname"`   // 姓名
	Tel        string `json:"tel"`        // 电话
	Email      string `json:"email"`      // 邮箱
	Grade      string `json:"grade"`      // 届
	Idcard     string `json:"idcard"`     // 身份证号码
	Lasttime   string `json:"lasttime"`   // 登录时间
	Lastip     string `json:"lastip"`     // 登录ip
	Education  string `json:"education"`  // 学历
	Department string `json:"department"` // 院系
	Major      string `json:"major"`      // 专业
	Class      string `json:"class"`      // 班级
	Status     string `json:"status"`     // 状态
}

type TeachinInfo struct {
	XID         string `json:"xid"`          // 主键id
	CompanyID   string `json:"companyid"`    // 单位id
	CompanyName string `json:"company_name"` // 单位名称
	Title       string `json:"title"`        // 宣讲会名称
	Cancel      string `json:"cancel"`       // 宣讲会是否取消
	Email       string `json:"email"`        // 简历投递邮箱
	StartTime   string `json:"starttime"`    // 宣讲会开始时间
	EndTime     string `json:"endtime"`      // 宣讲会结束时间
	Address     string `json:"address"`      // 宣讲会举办地址
	Content     string `json:"content"`      // 宣讲会详情
	Infos       any    `json:"infos"`        // 关联职位信息
	UpdateTime  string `json:"updatetime"`   // 更新时间
	SourceName  string `json:"source_name"`  // 来源站点
	SourceURL   string `json:"source_url"`   // 来源网址
}
