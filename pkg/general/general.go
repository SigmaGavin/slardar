package general

import "context"

type Field struct {
	CategoryName     string `json:"category_name"`
	CategoryKey      string `json:"category_key"`
	Schema           string `json:"schema"`
	UiSchema         string `json:"ui_schema"`
	ChangedFromModel string `json:"changed_from_model"`
	SchemaBase64     string `json:"schema_base64"` // 序列化 json base64
}

type GeneralDetailResponse struct {
	Msg       string     `json:"msg"`
	Code      int        `json:"code"`
	RequestID string     `json:"request_id"`
	Data      DetialData `json:"data"`
}

type DetialData struct {
	ID         string  `json:"id"`
	PpmName    string  `json:"ppm_name"`
	PpmNumber  string  `json:"ppm_number"`
	FieldData  []Field `json:"field_data"`
	Version    string  `json:"version"`
	Note       string  `json:"note"`
	Template   bool    `json:"template"`
	Creator    string  `json:"creator"`
	LastEditor string  `json:"last_editor"`
	CAt        string  `json:"c_at"`
	UAt        string  `json:"u_at"`
}

type GeneralSchemaResponse struct {
	Msg       string     `json:"msg"`
	Code      int        `json:"code"`
	RequestID string     `json:"request_id"`
	Data      DataSchema `json:"data"`
}

type DataSchema struct {
	Base64        string `json:"base64"`
	VersionTime   string `json:"version_time"`
	VersionTimeMS int64  `json:"version_time_ms"`
	MD5           string `json:"md5"`
	Note          string `json:"note"`
	PpmNumber     string `json:"ppm_number"`
	PppName       string `json:"ppm_name"`
}

type GeneralHTTPSDK struct {
	httpClient HTTPClient
}

func NewGeneralHTTPSDK(domain string) *GeneralHTTPSDK {
	httpClient := NewGeneralHTTPClient(domain)
	return &GeneralHTTPSDK{
		httpClient: httpClient,
	}
}

func (sdk *GeneralHTTPSDK) GetGeneraldetial(ctx context.Context, id, ppm_number, base64 string) (*GeneralDetailResponse, error) {
	return sdk.httpClient.GetGeneraldetial(ctx, id, ppm_number, base64)
}

func (sdk *GeneralHTTPSDK) GetGeneralSchema(ctx context.Context, ppm_number, format, field, category string) (*GeneralSchemaResponse, error) {
	return sdk.httpClient.GetGeneralSchema(ctx, ppm_number, format, field, category)
}
