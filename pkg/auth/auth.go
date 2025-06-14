package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/middleware"
)

var (
	clientOnc   = sync.Once{}
	UserAuthSvc = &middleware.UserAuthSvc{}
)

// AuthClient auth client for req userauth-svc
type AuthClient struct {
	addr      string
	reqClient *resty.Client
	ctx       context.Context
}

var authClient *AuthClient

// NewAuthClient init a auth client
func GetAuthClient(ctx context.Context, token string) *AuthClient {
	clientOnc.Do(func() {
		authClient = &AuthClient{
			reqClient: resty.New(),
		}
		authClient.SetEndpoint("")
		authClient.SetTimeout(5)
	})
	authClient.SetContext(ctx)
	authClient.SetAuthToken(token)
	return authClient
}

// SetContext set req context
func (c *AuthClient) SetContext(ctx context.Context) {
	traceID := middleware.GetTraceID(ctx)
	ctx = ctxkit.SetTraceID(ctx, traceID)
	span, ctx := opentracing.StartSpanFromContext(ctx, "SendForCheckAuth")
	opentracing.GlobalTracer().Inject(span.Context(), opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(c.reqClient.Header))
	c.ctx = ctx
}

// SetEndpoint set req endpoint
func (c *AuthClient) SetEndpoint(endpoint string) {
	if endpoint == "" {
		endpoint = UserAuthSvc.GetEndpoint()
	}
	c.addr = endpoint
}

// SetAuthToken set req auth token
func (c *AuthClient) SetAuthToken(token string) {
	if token != "" {
		c.reqClient.SetHeader(middleware.HeaderTokenNew, token)
		c.reqClient.SetHeader(middleware.HeaderToken, token) //兼容写法后期去除
	}
}

// SetTimeout set req timeout
func (c *AuthClient) SetTimeout(timeout int) {
	c.reqClient.SetTimeout(time.Second * time.Duration(timeout))
}

// ResourceCreate creates resource and grants permissions to resource created.
// It returns http.StatusOK if created successfully, otherwise return error messages respectively.
func (c *AuthClient) UserBasicInfo(userNames []string) (userBasicInfos []*UserBasicInfo, err error) {
	result := RestfulResult{}
	uri := c.addr + "/api/auth/v1/useradmin/user-basic"
	if len(userNames) > 0 {
		uri += "/" + strings.Join(userNames, ",")
	}
	res, errTmp := c.reqClient.R().SetResult(&result).Get(uri)
	if errTmp != nil {
		err = errors.WithMessage(errTmp, strconv.Itoa(res.StatusCode())+",send request")
		return
	}
	bs, marshalErr := json.Marshal(result.Data)
	if marshalErr != nil {
		err = marshalErr
		return
	}
	err = json.Unmarshal(bs, &userBasicInfos)
	return
}

// ResourceCreate creates resource and grants permissions to resource created.
// It returns http.StatusOK if created successfully, otherwise return error messages respectively.
func (c *AuthClient) ResourceCreate(req *ResourceAddition) error {
	result := APIAuthResult{}
	res, err := c.reqClient.R().SetBody(req).SetResult(&result).Post(c.addr + "/api/auth/v1/permission/resource")
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(res.StatusCode())+",send request")
	}
	if res.StatusCode() != 200 {
		if err = json.Unmarshal(res.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return fmt.Errorf("http code :%d , msg:"+result.StatusInfo.Message, res.StatusCode())
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// ResourceList lists resource and permission associated with authorization user
// according to query parameter uid and restype.
// It returns resource list with filed resource id, level and actions operated on the resource.
func (c *AuthClient) ResourceList(req *ListResourceRequest) ([]ResListObj, error) {
	result := APIAuthResult{}
	params := make(map[string]string, 0)
	params["uid"] = req.UID
	params["restype"] = req.ResType
	resp, err := c.reqClient.R().SetQueryParams(params).SetResult(&result).Get(c.addr + "/api/auth/v1/permission/resources")
	if err != nil {
		return nil, errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return nil, errors.WithMessage(err, "json.Unmarshal")
		}
		return nil, fmt.Errorf("http code :%d , msg:"+result.StatusInfo.Message, resp.StatusCode())
	}
	if result.StatusInfo.Code != 0 {
		return nil, errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	bs, marshalErr := json.Marshal(result.Data)
	if marshalErr != nil {
		return nil, marshalErr
	}
	var res ResListActions
	unmarshalErr := json.Unmarshal(bs, &res)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}
	return res.Resources, nil
}

// ResourceVerify verifies that the user has permissions by request body PermRequest.
func (c *AuthClient) ResourceVerify(req *PermRequest) error {
	result := APIAuthResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Post(c.addr + "/api/auth/v1/open/permission/verification")
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		fmt.Println(string(resp.Body()))
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// ResourceUpdate .
func (c *AuthClient) ResourceUpdate(req *ResourceAddition) error {
	result := APIAuthResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Put(c.addr + "/api/auth/v1/permission/resource/" + req.ResID)
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// ResourceDetail lists the specific resource information according to path parameter id and query string uid and restype.
// It returns the detail resource information.
func (c *AuthClient) ResourceDetail(req *ListSpecificResourceRequest) (data *ResourceInfo, err error) {
	result := APIAuthResult{}
	params := make(map[string]string, 0)
	params["uid"] = req.UID
	params["restype"] = req.ResType
	resp, err := c.reqClient.R().SetQueryParams(params).SetResult(&result).Get(c.addr + "/api/auth/v1/permission/resource/" + req.ResID)
	if err != nil {
		return nil, errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return nil, errors.WithMessage(err, "json.Unmarshal")
		}
		return nil, fmt.Errorf("http code :%d , msg:"+result.StatusInfo.Message, resp.StatusCode())
	}
	if result.StatusInfo.Code != 0 {
		return nil, errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}

	var res ResourceInfo
	bs, err := json.Marshal(result.Data)
	if err != nil {
		return nil, err
	}
	unmarsha1Err := json.Unmarshal(bs, &res)
	if unmarsha1Err != nil {
		return nil, unmarsha1Err
	}
	return &res, nil
}

// ResourceDelete deletes resource and permission associated with authorization user by path parameter id and request body DelRequest.
func (c *AuthClient) ResourceDelete(req *DelResourceRequest) error {
	result := APIAuthResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Delete(c.addr + "/api/auth/v1/permission/resource/" + req.ID)
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// GroupCreate create a group
func (c *AuthClient) GroupCreate(req *GroupCreateRequest) error {
	result := APIGroupCreateResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Post(c.addr + "/api/auth/v1/useradmin/addgroup")
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// ModifyGroupMember modify group members
func (c *AuthClient) ModifyGroupMember(req *ModifyGroupMemberRequest) error {
	result := APIGroupCreateResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Post(c.addr + "/api/auth/v1/useradmin/modifymember")
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}

// DeleteGroup delete group
func (c *AuthClient) DeleteGroup(req *DeleteGroupMemberRequest) error {
	result := APIGroupCreateResult{}
	resp, err := c.reqClient.R().SetBody(req).SetResult(&result).Post(c.addr + "/api/auth/v1/useradmin/deletegroup")
	if err != nil {
		return errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return errors.WithMessage(err, "json.Unmarshal")
		}
		return errors.New(result.StatusInfo.Message)
	}
	if result.StatusInfo.Code != 0 {
		return errors.New("resp code error: " + strconv.Itoa(result.StatusInfo.Code) + result.StatusInfo.Message)
	}
	return nil
}
