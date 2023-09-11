package general

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
)

type HTTPClient interface {
	GetGeneraldetial(ctx context.Context, id, ppm_number, base64 string) (*GeneralDetailResponse, error)
	GetGeneralSchema(ctx context.Context, ppm_number, format, field, category string) (*GeneralSchemaResponse, error)
}

type GeneralHTTPClient struct {
	client *resty.Client
	domain    string
}

var _ HTTPClient = &GeneralHTTPClient{}

func NewGeneralHTTPClient(domain string) HTTPClient {
	return &GeneralHTTPClient{
		client: resty.New(),
		domain:    domain,
	}
}

func (c *GeneralHTTPClient) GetGeneraldetial(ctx context.Context, id, ppm_number, base64 string) (*GeneralDetailResponse, error) {
	result := GeneralDetailResponse{}
	params := map[string]string{
		"id":                 id,
		"ppm_number":         ppm_number,
		"with_schema_base64": base64,
	}
	headers := map[string]string{
		"Cookie": ctx.Value("Cookie").(string),
	}
	c.client.SetRedirectPolicy(resty.NoRedirectPolicy())
	resp, err := c.client.R().SetQueryParams(params).SetHeaders(headers).SetResult(&result).Get(c.domain + "/api/v1/general/model/detail")
	if err != nil {
		return nil, errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return nil, errors.WithMessage(err, "json.Unmarshal")
		}
		return nil, fmt.Errorf("http code :%d , msg:"+result.Msg, resp.StatusCode())
	}
	if result.Code != 0 {
		return nil, errors.New("resp code error: " + strconv.Itoa(result.Code) + " " + result.Msg)
	}
	return &result, nil
}

func (c *GeneralHTTPClient) GetGeneralSchema(ctx context.Context, ppm_number, format, field, category string) (*GeneralSchemaResponse, error) {
	result := GeneralSchemaResponse{}
	params := map[string]string{
		"format":     format,
		"ppm_number": ppm_number,
		"field":      field,
		"category":   category,
	}
	headers := map[string]string{
		"Cookie": ctx.Value("Cookie").(string),
	}
	resp, err := c.client.R().SetQueryParams(params).SetHeaders(headers).SetResult(&result).Get(c.domain + "/api/v1/general/model/schemas")
	if err != nil {
		return nil, errors.WithMessage(err, strconv.Itoa(resp.StatusCode())+",send request")
	}
	if resp.StatusCode() != 200 {
		if err = json.Unmarshal(resp.Body(), &result); err != nil {
			return nil, errors.WithMessage(err, "json.Unmarshal")
		}
		return nil, fmt.Errorf("http code :%d , msg:"+result.Msg, resp.StatusCode())
	}
	if result.Code != 0 {
		return nil, errors.New("resp code error: " + strconv.Itoa(result.Code) + " " + result.Msg)
	}
	return &result, nil
}
