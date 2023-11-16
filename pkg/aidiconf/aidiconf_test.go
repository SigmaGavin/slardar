package aidiconf

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

var domainTest = "http://aidi-test.hobot.cc"
var domainLoacl = "http://127.0.0.1:1228"
var token = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIzMTk2OTAxMjksIlRva2VuVHlwZSI6ImxkYXAiLCJVSUQiOjk2NzEsIkhhc2hVSUQiOjM1Mjc3OTk4MSwiVXNlck5hbWUiOiJoYWl4aTAxLndlbiIsIkVtYWlsIjoiIiwiVGVuYW50IjoicmVndWxhci1lbmdpbmVlciIsIlRlbmFudElEIjoxLCJPcmdhbml6YXRpb24iOiJyZWd1bGFyLWVuZ2luZWVyIiwiT3JnYW5pemF0aW9uSUQiOjEsIlZlcnNpb24iOiJ2MiJ9.SzA2pkz1WEM2xcODk0jEDff-eOKk5uQS40znnla6lYA5_z-IowCVMC7W2oKDGesqQHKz3VKOd2Y_swCMEzBe6yWu1r2JOEsg9AKzo_pmsVXDDfFLJM1RXkibGQjyN0gmzY7CxpSzFk9XUCsTxNYBTxvUxR9au3SxqBS3DfUAZF96ibZU2KOZJqfacDUnRdbtZTB1Vj0XNfyhB4yUd9GPowbsGEeQEUUE4uiQCbOAIzYZVTsUnUKQSmc-_hVA0Q-H5lnkbM2l2nZ3qgfZF5YaTJIs9ngAU6kHVYjfnqdt1JQCD85o-kTQIsJ3Rpos_aruMWrbZCp6H0Sl1I9Ineaffg"

func TestGetGeneralData(t *testing.T) {
	sdk := NewAIDIConfClient(domainTest)
	ctx := context.Background()
	general, err := sdk.GetAIDIConfDetail(ctx, token, "", "PDT2020006", true)
	assert.NoError(t, err)
	assert.Equal(t, "PDT2020006", general.Data.PpmNumber)
	general2, err := sdk.GetAIDIConfSchema(ctx, token, "PDT2020006", "AI Development Platform", "oss_bucket", "")
	assert.NoError(t, err)
	assert.Equal(t, "PDT2020006", general2.Data.PpmNumber)
}
