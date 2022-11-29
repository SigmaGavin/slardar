package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	cb := func(ctx context.Context, msg string) {
		fmt.Println(msg)
	}

	Recovery(cb)

	cb = func(ctx context.Context, msg string) {
		url := os.Getenv("FEISHU_ROBOT_URL")
		if url == "" {
			return
		}

		data := struct {
			MsgType string `json:"msg_type"`
			Content struct {
				Text string `json:"text"`
			} `json:"content"`
		}{
			MsgType: "text",
			Content: struct {
				Text string `json:"text"`
			}(struct{ Text string }{Text: msg}),
		}

		buf, _ := json.Marshal(data)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(buf))
		cli := http.Client{Timeout: time.Second * 3}
		cli.Do(req) // nolint: errcheck
	}
	Recovery(cb)
}
