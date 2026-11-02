package captcha

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
)

const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewID 生成验证码会话 ID
func NewID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

// GenerateCode 生成 n 位验证码（排除易混淆字符）
func GenerateCode(n int) (string, error) {
	if n <= 0 {
		n = 4
	}
	b := make([]byte, n)
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		b[i] = charset[idx.Int64()]
	}
	return string(b), nil
}

// RenderSVG 生成简易干扰线 SVG，返回 data URI
func RenderSVG(code string) string {
	const w, h = 120, 40
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		w, h, w, h,
	))
	sb.WriteString(`<rect width="100%" height="100%" fill="#f5f7fa"/>`)

	// 干扰线
	for i := 0; i < 4; i++ {
		x1, _ := rand.Int(rand.Reader, big.NewInt(w))
		y1, _ := rand.Int(rand.Reader, big.NewInt(h))
		x2, _ := rand.Int(rand.Reader, big.NewInt(w))
		y2, _ := rand.Int(rand.Reader, big.NewInt(h))
		sb.WriteString(fmt.Sprintf(
			`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#c0c4cc" stroke-width="1"/>`,
			x1.Int64(), y1.Int64(), x2.Int64(), y2.Int64(),
		))
	}
	// 噪点
	for i := 0; i < 28; i++ {
		x, _ := rand.Int(rand.Reader, big.NewInt(w))
		y, _ := rand.Int(rand.Reader, big.NewInt(h))
		sb.WriteString(fmt.Sprintf(
			`<circle cx="%d" cy="%d" r="1" fill="#909399"/>`,
			x.Int64(), y.Int64(),
		))
	}

	runes := []rune(code)
	step := w / (len(runes) + 1)
	for i, ch := range runes {
		x := step*(i+1) - 6
		y := 26
		rot, _ := rand.Int(rand.Reader, big.NewInt(31))
		angle := rot.Int64() - 15
		sb.WriteString(fmt.Sprintf(
			`<text x="%d" y="%d" fill="#303133" font-size="22" font-family="Menlo,Consolas,monospace" font-weight="700" transform="rotate(%d %d %d)">%c</text>`,
			x, y, angle, x+6, y-6, ch,
		))
	}
	sb.WriteString(`</svg>`)
	encoded := base64.StdEncoding.EncodeToString([]byte(sb.String()))
	return "data:image/svg+xml;base64," + encoded
}

// Equal 忽略大小写比对
func Equal(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
