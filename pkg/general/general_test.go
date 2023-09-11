package general

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

var domainTest = "http://aidi-test.hobot.cc"
var domainLoacl = "http://127.0.0.1:1228"
var cookie = "uri-session=liu.xu; user-token=eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2OTQ1ODg3NTAsIlRva2VuVHlwZSI6ImxkYXAiLCJVSUQiOjI3NDUsIkhhc2hVSUQiOjQwODQwMjA5MTksIlVzZXJOYW1lIjoibGl1Lnh1IiwiRW1haWwiOiIiLCJUZW5hbnQiOiJyZWd1bGFyLWVuZ2luZWVyIiwiVGVuYW50SUQiOjEsIk9yZ2FuaXphdGlvbiI6InJlZ3VsYXItZW5naW5lZXIiLCJPcmdhbml6YXRpb25JRCI6MSwiVmVyc2lvbiI6InYyIn0.gRAGTptfGVQNDeqo-S1TDicf38xkmjVP5SrVDQwHuYRBzuBmLsqFwb-dBtH5UKCZErju40TLcILNOknbSQxGMMfijm0A7Yz2HuzfeG3xeOZ_g9VEKTSKLPVb1KLwDkSn5kJcBCVo1dS4creeSdL2KrmzL8hxrYYFREKQ3qNMiqJ3qnZ0JDJFsR8K2iLOui9scS3tnFSJ54fuhuADVEl6a7FwK0z7Qc9sX-wVWXk1Pu4SqUj39eTgOtac74iqTOz7ZYHg6Aecw5vFWbvgVkDICFbJ1t3jB5FCaujZGErtyGSBCndz8ErzeWgSbhqIQr78YreDNkwwkO-Tggx3NULuFw; hsess=MTkzM2JkYjgtZjY2MS00N2JkLWEzMTItZDBjNDFkODcwNzUx.3a97737415018b2ade13ced3f666a7392e245ebd; aidi-config=eyJjb21tb24iOnsiaG9tZSI6ImFpZGktdGVzdC5ob2JvdC5jYyJ9fQ==; device-id=17aeec97958503cbacc56a6691414b8d.cjs29jlu8qkb5cjsndcg; no_join_project_tip=1693983950637"

func TestGetGeneralData(t *testing.T) {
	sdk := NewGeneralHTTPSDK(domainTest)
	ctx := context.Background()
	ctx = context.WithValue(ctx, "Cookie", cookie)
	general, err := sdk.GetGeneraldetial(ctx, "", "PDT2020006", "false")
	assert.NoError(t, err)
	assert.Equal(t, "PDT2020006", general.Data.PpmNumber)
	general2, err := sdk.GetGeneralSchema(ctx, "PDT2020006", "", "", "")
	assert.NoError(t, err)
	assert.Equal(t, "PDT2020006", general2.Data.PpmNumber)
}
