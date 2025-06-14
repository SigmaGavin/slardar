package auth

import (
	"context"
	"fmt"
	"hash/crc32"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

// HashUName is a hash function
func HashUName(uname string) string {
	v := int(crc32.ChecksumIEEE([]byte(uname)))
	if v >= 0 {
		return strconv.Itoa(v)
	}
	if -v >= 0 {
		return strconv.Itoa(-v)
	}
	return "0"
}

var token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIyOTA4Mzc4MzEsIlRva2VuVHlwZSI6ImxkYXAiLCJVc2VyTmFtZSI6InBlbmd4aWFuZy5kYWkiLCJPcmdhbml6YXRpb24iOiJyZWd1bGFyLWVuZ2luZWVyIiwiT3JnYW5pemF0aW9uSUQiOjF9.iXbPxxH1386CbNvzmPlxrciGaTXj4_HeIjiYbuVI-ST3iLPwyttdpQR56LIPRN16nXT7W7R5gyPUcKiZ2-d6VmMyIzagch599hv_Krhd36jJUaW9dRQl06uCaiGcgCe3B_UKYgWOYSFNMB1AzC4xY-ZaMQm1X57joGwszjCqIHlK7uhrKyMmOl1Nf4IYPvMjzrsgCrGAeUQ4-cxKuooU-eHsKifC0yTjeinSt2hZ9H4FRzEjcx5aXJAJ4XMCeHWX0vHzbeaXua4_jBSnAZTeSHIW9qR5-_LXY-uzeBGk53IXwnCZyAJN40x0R3VmZrMAXuu6k1xfZBL_aTtrqXGPyg"

func init() {
	os.Setenv(env.APPAITCMode, "test")
	os.Setenv(env.AppName, "test_slardar")
}
func TestUserBasicInfo(t *testing.T) {
	r := GetUserBasicInfo(token)
	assert.NotEmpty(t, r.UName)
}
func TestUserResVerify(t *testing.T) {
	// empty token ,verified user is UserName
	authClient := GetAuthClient(context.Background(), "")
	err := authClient.ResourceVerify(&PermRequest{
		UserName:     "liangliang.wang",
		PermResource: PermResource{ID: "plat-qa-data-test", Type: "bucket", Action: "BUCKET_FILE_CREATE"},
	})
	assert.Nil(t, err)
}
func TestCreateVerify(t *testing.T) {
	serverURL := "http://aidi-pre.hobot.cc"
	// serverURL = "http://auth.auto-pre.hobot.cc"
	// serverURL = "http://127.0.0.1:9505"
	var err error
	// r, err := ResourcesList(token, "pkg", serverURL)
	// fmt.Println(err)
	// fmt.Println(r)
	// return
	resType := "publishedmodel"
	i := 0
	wg := sync.WaitGroup{}
	for i < 40 {
		i++
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			resID := fmt.Sprintf("%d", 1000000+id) //primitive.NewObjectID().Hex()
			members := &Members{
				Users:       []*Users{},
				Groups:      nil,
				Departments: nil,
			}
			tt := time.Now()
			err = ResourceCreate(token, resID, resType, "public", serverURL, members)
			fmt.Println(time.Since(tt))
			fmt.Println(err)
			// time.Sleep(30 * time.Second)
			// 资源权限鉴定测试  鉴定是否有权限更新
			// resID = "6346f8c1721db7f531ae4d63"
			tt = time.Now()
			// time.Sleep(time.Duration(id) * time.Second)
			err = ResourceVerify(token, "0", resType, "view_setting", resID, serverURL)
			fmt.Println(time.Since(tt))
			fmt.Println(err)
			// tt = time.Now()
			// info, err := ResourceDetail(token, resID, "pkg", serverURL)
			// fmt.Println(time.Since(tt))
			// fmt.Println(info)
			// time.Sleep(15 * time.Second)
			// tt = time.Now()
			// r, err := ResourcesList(token, "pkg", serverURL)
			// fmt.Println(time.Since(tt))
			// if err == nil {
			// 	for _, v := range r {
			// 		if v.ResID == resID {
			// 			fmt.Println(v, "-----list exist-----")
			// 		}
			// 	}
			// }
			// fmt.Println(err)
			// 资源删除测试   无权限删除资源绑定的权限
			err = ResourceDelete(token, resType, resID, serverURL)
			fmt.Println(err)
			fmt.Println(resID, "====")
		}(i)
	}
	wg.Wait()
	return
}

func GetUserBasicInfo(token string) *UserBasicInfo {
	client := GetAuthClient(context.Background(), token)
	userBasicInfos, err := client.UserBasicInfo([]string{})
	if err != nil {
		return &UserBasicInfo{}
	}
	if len(userBasicInfos) > 0 {
		return userBasicInfos[0]
	}
	return &UserBasicInfo{}
}

// ResourceCreate create a resource and relate permission
// uid ownerid
func ResourceCreate(token, resID, resType, resLevel, serverURL string, members *Members) error {
	client := GetAuthClient(context.Background(), token)
	reqAuth := &ResourceAddition{
		ResID:   resID,
		Type:    resType,
		Level:   resLevel,
		Members: members,
	}
	return client.ResourceCreate(reqAuth)
}

// ResourceUpdate update a resource's permission
func ResourceUpdate(token, resID, resType, resLevel, serverURL string, members *Members) error {
	client := GetAuthClient(context.Background(), token)
	reqAuth := &ResourceAddition{
		ResID:   resID,
		Type:    resType,
		Level:   resLevel,
		Members: members,
	}
	return client.ResourceUpdate(reqAuth)
}

// ResourceVerify 鉴权是否有操作的权限
// sourceType resource type like bucket|model|issue_project|fleet_project...
// uid can set "0", will parse user from token
func ResourceVerify(token, uid, sourceType, action, pkgID, serverURL string) error {
	userID, err := strconv.Atoi(uid)
	if err != nil {
		return err
	}
	client := GetAuthClient(context.Background(), token)
	reqAuth := &PermRequest{
		UserID: int64(userID),
		PermResource: PermResource{
			Type:   sourceType,
			ID:     pkgID,
			Action: action,
		},
	}
	return client.ResourceVerify(reqAuth)
}

// ResourceDelete delete a resource
func ResourceDelete(token, sourceType, pkgID, serverURL string) error {
	client := GetAuthClient(context.Background(), token)
	req := &DelResourceRequest{
		DelResource: DelResource{
			Type: sourceType,
			ID:   pkgID,
		},
	}
	return client.ResourceDelete(req)
}

// ResourceDetail show permission info of one resource
func ResourceDetail(token, resID, resType, serverURL string) (*ResourceInfo, error) {
	client := GetAuthClient(context.Background(), token)
	req1 := &ListSpecificResourceRequest{
		ResID:   resID,
		ResType: resType,
	}
	return client.ResourceDetail(req1)
}

// ResourcesList list resources of one user
func ResourcesList(token, sourceType, serverURL string) ([]ResListObj, error) {
	client := GetAuthClient(context.Background(), token)
	req := &ListResourceRequest{
		ResType: sourceType,
	}
	return client.ResourceList(req)
}

// GroupCreate 创建组 user uid 必须是有创建组权限的账户,同时必须在该部门
func GroupCreate(token, groupName, department, ipdProjectNumber, serverURL string, users []string) error {
	client := GetAuthClient(context.Background(), token)
	// users 填写，改组成员添加user中的人，没填写创建的组只有user
	reqGroup := &GroupCreateRequest{
		GroupName:        groupName,
		Department:       department,
		IpdProjectNumber: ipdProjectNumber,
		Users:            users,
	}
	return client.GroupCreate(reqGroup)
}

// ModifyGroupMember 修改组内成员的权限 user uid 必须是有权限修改的
func ModifyGroupMember(token, groupName, username, memberRole, serverURL string) error {
	client := GetAuthClient(context.Background(), token)
	// 修改组成员权限测试
	reqGroup := &ModifyGroupMemberRequest{
		GroupName:  groupName,
		UserName:   username,
		MemberRole: memberRole,
	}
	return client.ModifyGroupMember(reqGroup)
}

// DeleteGroup 删除用户组
func DeleteGroup(token, serverURL string, groupName []string) error {
	client := GetAuthClient(context.Background(), token)
	// 删除整个组测试
	reqGroup := &DeleteGroupMemberRequest{
		GroupName: groupName,
	}
	return client.DeleteGroup(reqGroup)
}
