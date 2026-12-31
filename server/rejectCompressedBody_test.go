package server

import (
	"bytes"
	"compress/gzip"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

// 直接用套件的 server 測，連「註冊在所有 middleware 之前」一起驗到。
func TestRejectCompressedBody(t *testing.T) {
	const path = "/reject-compressed-body-test"
	handled := false
	server.Post(path, func(ctx *fiber.Ctx) error {
		handled = true
		_ = ctx.Body()
		return ctx.SendStatus(fiber.StatusOK)
	})

	tests := []struct {
		name      string
		encodings []string
		want      int
	}{
		{"沒有標頭", nil, 200},
		{"UTF-8", []string{"UTF-8"}, 200},
		{"utf-8", []string{"utf-8"}, 200},
		{"identity", []string{"identity"}, 200},
		{"gzip", []string{"gzip"}, 415},
		{"大寫", []string{"GZIP"}, 415},
		{"x-gzip", []string{"x-gzip"}, 415},
		{"deflate", []string{"deflate"}, 415},
		{"br", []string{"br"}, 415},
		{"brotli", []string{"brotli"}, 415},
		{"zstd", []string{"zstd"}, 415},
		{"多層", []string{"gzip, gzip"}, 415},
		{"混在其他值後面", []string{"UTF-8 , gzip"}, 415},
		{"混在其他值前面", []string{"gzip,UTF-8"}, 415},
		{"重複標頭", []string{"UTF-8", "gzip"}, 415},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handled = false
			var body bytes.Buffer
			zw := gzip.NewWriter(&body)
			_, _ = zw.Write([]byte(`{}`))
			_ = zw.Close()
			req := httptest.NewRequest(fiber.MethodPost, path, &body)
			for _, encoding := range tt.encodings {
				req.Header.Add(fiber.HeaderContentEncoding, encoding)
			}
			resp, err := server.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.want)
			}
			if handled != (tt.want == 200) {
				t.Errorf("handler 被執行 = %v", handled)
			}
		})
	}
}
