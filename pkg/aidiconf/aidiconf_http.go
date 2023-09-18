package aidiconf

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"gitlab.hobot.cc/aidi/slardar/codecx"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
)

type AIDIConfClientRepo interface {
	GetAIDIConfDetail(ctx context.Context, token, id, ppmNumber string, base64 bool) (*DetailResponse, error)
	GetAIDIConfSchema(ctx context.Context, token, ppmNumber, category, field, format string) (*SchemaResponse, error)
}

type AIDIConfClient struct {
	client *resty.Client
	domain string
}

var _ AIDIConfClientRepo = &AIDIConfClient{}

func NewAIDIConfClient(domain string) AIDIConfClientRepo {
	return &AIDIConfClient{
		client: resty.New(),
		domain: domain,
	}
}

func (c *AIDIConfClient) GetAIDIConfDetail(ctx context.Context, token, id, ppmNumber string, base64 bool) (*DetailResponse, error) {
	result := DetailResponse{}
	params := map[string]string{
		"id":                 id,
		"ppm_number":         ppmNumber,
		"with_schema_base64": fmt.Sprintf("%t", base64),
	}
	if token == "" {
		return nil, errors.Errorf("token can not empty")
	}
	headers := map[string]string{
		"Cookie": "user-token=" + token,
	}
	c.client.SetRedirectPolicy(resty.NoRedirectPolicy())
	resp, err := c.client.R().SetContext(ctx).SetQueryParams(params).SetHeaders(headers).SetResult(&result).Get(c.domain + "/api/v1/general/model/detail")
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
	for i, v := range result.Data.FieldData {
		deceodeJson, err := codecx.B64Decode(v.SchemaBase64)
		if err != nil {
			return nil, errors.WithMessage(err, "decode err: "+v.SchemaBase64)
		}
		result.Data.FieldData[i].SchemaJson = deceodeJson
	}
	return &result, nil
}

func (c *AIDIConfClient) GetAIDIConfSchema(ctx context.Context, token, ppmNumber, category, field, format string) (*SchemaResponse, error) {
	result := SchemaResponse{}
	params := map[string]string{
		"format":     format,
		"ppm_number": ppmNumber,
		"field":      field,
		"category":   category,
	}
	if token == "" {
		return nil, errors.Errorf("token can not empty")
	}
	headers := map[string]string{
		"Cookie": "user-token=" + token,
	}
	resp, err := c.client.R().SetContext(ctx).SetQueryParams(params).SetHeaders(headers).SetResult(&result).Get(c.domain + "/api/v1/general/model/schemas")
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
	deceodeJson, err := codecx.B64Decode(result.Data.Base64)
	if err != nil {
		return nil, errors.WithMessage(err, "decode err: "+result.Data.Base64)
	}
	result.Data.SchemaJson = deceodeJson
	return &result, nil
}
