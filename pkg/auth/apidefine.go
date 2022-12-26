package auth

// ResourceAddition .
type ResourceAddition struct {
	// swagger:ignore
	UserID int64 `json:"uid"`
	// swagger:ignore
	ResID string `json:"resid"`
	// swagger:ignore
	Type string `json:"type"`
	// resource level, private or public
	// in: body
	// required: true
	Level string `json:"level" yaml:"level"`
	// resource dept id, such as auto aiot or platform
	// in: body
	// required: true
	DeptID string `json:"deptid" yaml:"dept_id"`
	// authorized members
	// in:body
	// required: false
	Members *Members `json:"members,omitempty"`
}

// PermResource Permission verify req
type PermResource struct {
	ID     string `json:"id,omitempty"`
	Type   string `json:"type,omitempty"`
	Action string `json:"action,omitempty"`
}

// PermRequest .
type PermRequest struct {
	UserID       int64  `json:"uid"`
	UserName     string `json:"user_name"`
	PermResource `json:"resource,omitempty"`
}

// DelResource .
type DelResource struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	OwnerID int64  `json:"ownerid"`
}

// DelResourceRequest Delete resource req
type DelResourceRequest struct {
	UserID      int64 `json:"uid"`
	DelResource `json:"resource,omitempty"`
}

// ListResourceRequest List Resource req
type ListResourceRequest struct {
	UID         string `json:"uid"`
	ResType     string `json:"restype"`
	IgnoreField string `form:"ignore_field"` // 忽略的字段,如性能问题只需要资源id,填写actions,visibility
}

// ListSpecificResourceRequest List the specific resource information
type ListSpecificResourceRequest struct {
	UID     string `json:"uid"`
	ResID   string `json:"resid"`
	ResType string `json:"restype"`
}

// Members .
type Members struct {
	Users         []*Users  `json:"users,omitempty"`
	Groups        []*Groups `json:"groups,omitempty"`
	Departments   []string  `json:"departments,omitempty"`
	Organizations []string  `json:"organizations,omitempty"`
}

// Groups .
type Groups struct {
	Gname      string `json:"gname,omitempty"`
	Grole      string `json:"grole,omitempty"`
	Expiration string `json:"expiration,omitempty"`
}

// Users .
type Users struct {
	Uid        int64  `json:"uid,omitempty"`
	Uname      string `json:"uname,omitempty"`
	Urole      string `json:"urole,omitempty"`
	Expiration string `json:"expiration,omitempty"`
}

// ListSpecificResourceIds .
type ListSpecificResourceIds struct {
	UID     int64  `json:"uid"`
	ResID   string `json:"res_ids"`
	ResType string `json:"restype"`
}

// Status .
type Status struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// APIAuthResult api response
type APIAuthResult struct {
	StatusInfo Status      `json:"status"`
	Data       interface{} `json:"result"`
}

// RestfulResult api restful response
type RestfulResult struct {
	Code    int         `json:"code"`
	TraceID string      `json:"trace_id"`
	Msg     string      `json:"msg"`
	Data    interface{} `json:"data"`
}

// APIGroupCreateResult api group create  response
type APIGroupCreateResult struct {
	StatusInfo Status `json:"status"`
	Data       string `json:"data"`
	Code       int    `json:"code"`
	ErrType    string `json:"err_type"`
	ErrorType  string `json:"error_type"`
}

// APIResult .
type APIResult struct {
	ErrUserMsg string `json:"err_user_msg"`
	Code       int    `json:"code"`
	ErrMsg     string `json:"err_msg"`
}

// ResActions .
type ResActions struct {
	ID      string   `json:"id"`
	Actions []string `json:"actions"`
}

// UserBasicInfo
type UserBasicInfo struct {
	LdapGid int    `json:"ldap_gid"`
	LdapUid int    `json:"ldap_uid"`
	Mail    string `json:"mail"`
	OUID    int    `json:"ou_id"`
	Status  int    `json:"status"`
	UName   string `json:"uname"`
	UType   int    `json:"utype"` //类型1是普通用户
}

// ResourceInfo .
type ResourceInfo struct {
	ID                  string   `json:"id"`
	Resid               string   `json:"resid"`
	Restype             string   `json:"restype"`
	Level               string   `json:"level"`
	Deptid              string   `json:"deptid"`
	Actions             []string `json:"actions"`
	IsViewAllDepartment bool     `json:"is_view_all_department" form:"is_view_all_department"`
	Members             `json:"members"`
	Visibility          []string `json:"visibility"`
}

// ResListObj .
type ResListObj struct {
	ResID      string   `json:"id"`
	Level      string   `json:"level"`
	Deptid     string   `json:"deptid"`
	Actions    []string `json:"actions"`
	Visibility []string `json:"visibility"`
}

// ResListActions
type ResListActions struct {
	SysRole   string       `json:"sys_role,omitempty"`
	Resources []ResListObj `json:"resources"`
}

// ResourceAdditionModify create resource req
type ResourceAdditionModify struct {
	UserID  string `json:"uid"`
	ResID   string `json:"resid"`
	Type    string `json:"type" `
	Level   string `json:"level"`
	DeptID  string `json:"deptid"`
	Members `json:"members,omitempty"`
}

// UserCenterDetailReq .
type UserCenterDetailReq struct {
	UID   int64  `json:"uid"`
	UName string `json:"uname"`
}

// UserDepartmentNRole .
type UserDepartmentNRole struct {
	Department string `json:"department"`
	Role       string `json:"role"`
}

// UserCenterDetail .
type UserCenterDetail struct {
	UID         string                `json:"uid"`
	UName       string                `json:"uname"`
	Email       string                `json:"email"`
	Departments []string              `json:"departments"`
	Detail      []UserDepartmentNRole `json:"details"`
	OU          string                `json:"organization"`
	OUID        int                   `json:"organization_id"`
}

// UserInfoResp .
type UserInfoResp struct {
	Status StatusResp       `json:"status"`
	Result UserCenterDetail `json:"result"`
}

// StatusResp .
type StatusResp struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// AuthResponse .
type AuthResponse struct {
	ErrorType string      `json:"error_type"`
	Code      int         `json:"code"`
	Result    interface{} `json:"result,omitempty"`
}

// GroupDetailReq .
type GroupDetailReq struct {
	UID       int64  `json:"uid,omitempty"`
	UName     string `json:"uname,omitempty"`
	GroupName string `json:"group_name"`
	Current   int    `json:"current"`
	PageSize  int    `json:"page_size"`
}

// ResponseWithPagination .
type ResponseWithPagination struct {
	ErrorType string      `json:"error_type"`
	Code      int         `json:"code"`
	Result    interface{} `json:"result,omitempty"`
}

// GroupMember .
type GroupMember struct {
	UID        string   `json:"uid"`
	UName      string   `json:"uname"`       // user name
	Systemrole []string `json:"system_role"` // 用户系统角色
	Operation  string   `json:"role"`        // 用户组内角色
	Department []string `json:"department"`  // 用户属于的部门
	Projects   []string `json:"projects"`
	Ctime      string   `json:"created_at"` // 用户创建时间
	MeFlag     bool     `json:"me_flag"`
	Buttons    []string `json:"buttons"`
}

// BaseAuthDTO 基础用户信息
type BaseAuthDTO struct {
	UID   int64  `json:"uid,omitempty"`
	UName string `json:"uname,omitempty"`
}

// GroupCreateRequest .
type GroupCreateRequest struct {
	GroupName        string   `json:"group_name,omitempty"`
	Department       string   `json:"department,omitempty"`
	IpdProjectNumber string   `json:"ipdproject_number,omitempty"`
	GroupRole        []string `json:"group_role,omitempty"`
	Users            []string `json:"users,omitempty"`
}

// ModifyGroupMemberRequest .
type ModifyGroupMemberRequest struct {
	GroupName  string `json:"group_name"`
	UserName   string `json:"user_name"`
	MemberRole string `json:"member_role"`
}

// DeleteGroupMemberRequest .
type DeleteGroupMemberRequest struct {
	GroupName []string `json:"group_name"`
}
