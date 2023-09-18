package aidiconf

import "context"

type Field struct {
	CategoryName     string `json:"category_name"`
	CategoryKey      string `json:"category_key"`
	Schema           string `json:"schema"`
	UiSchema         string `json:"ui_schema"`
	ChangedFromModel string `json:"changed_from_model"`
	SchemaBase64     string `json:"schema_base64"` // 序列化 json base64
	SchemaJson       string `json:"schema_json"`
}

type DetailResponse struct {
	Msg       string         `json:"msg"`
	Code      int            `json:"code"`
	RequestID string         `json:"request_id"`
	Data      AIDIConfDetail `json:"data"`
}

type AIDIConfDetail struct {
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

type SchemaResponse struct {
	Msg       string         `json:"msg"`
	Code      int            `json:"code"`
	RequestID string         `json:"request_id"`
	Data      AIDIConfSchema `json:"data"`
}

type AIDIConfSchema struct {
	Base64        string `json:"base64"`
	SchemaJson    string `json:"schema_json"`
	VersionTime   string `json:"version_time"`
	VersionTimeMS int64  `json:"version_time_ms"`
	MD5           string `json:"md5"`
	Note          string `json:"note"`
	PpmNumber     string `json:"ppm_number"`
	PppName       string `json:"ppm_name"`
}

type AIDIConfSDK struct {
	Client AIDIConfClientRepo
}

func NewAIDIConfSDK(domain string) *AIDIConfSDK {
	Client := NewAIDIConfClient(domain)
	return &AIDIConfSDK{
		Client: Client,
	}
}

func (sdk *AIDIConfSDK) GetAIDIConfDetail(ctx context.Context, token, id, ppmNumber string, base64 bool) (*DetailResponse, error) {
	return sdk.Client.GetAIDIConfDetail(ctx, token, id, ppmNumber, base64)
}

func (sdk *AIDIConfSDK) GetAIDIConfSchema(ctx context.Context, token, ppmNumber, category, field, format string) (*SchemaResponse, error) {
	return sdk.Client.GetAIDIConfSchema(ctx, token, ppmNumber, category, field, format)
}
