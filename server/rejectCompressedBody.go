package server

import (
	"strings"

	"github.com/Phofuture/photon-core-starter/log"
	"github.com/gofiber/fiber/v2"
)

// rejectCompressedBody 不接受壓縮的請求內容，回 415；其他 Content-Encoding 值（如 UTF-8、identity）照舊放行。
// 必須早於所有會讀 body 的 middleware。
func rejectCompressedBody(ctx *fiber.Ctx) error {
	for _, header := range ctx.Request().Header.PeekAll(fiber.HeaderContentEncoding) {
		for _, encoding := range strings.Split(string(header), ",") {
			switch strings.ToLower(strings.TrimSpace(encoding)) {
			case "gzip", "x-gzip", "deflate", "br", "brotli", "zstd":
				// path 要複製：fiber 的字串在請求結束後會被重用，log 是非同步送出
				log.Logger().Warn(ctx.UserContext(), "compressed request body rejected",
					"url.path", strings.Clone(ctx.Path()), "http.request.body.size", len(ctx.BodyRaw()))
				return ctx.SendStatus(fiber.StatusUnsupportedMediaType)
			}
		}
	}
	return ctx.Next()
}
