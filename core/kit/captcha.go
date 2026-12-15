package kit

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/png"
	mrand "math/rand/v2"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/chihqiang/ten-go/core/cache"
)

const keyPrefix = "captcha:"

const DefaultCaptchaTTL = 5 * time.Minute

// CaptchaConfig configures login CAPTCHA generation and availability.
type CaptchaConfig struct {
	Enabled bool          `json:",default=false"`
	TTL     time.Duration `json:",default=5m"`
	Length  int           `json:",default=4"`
	Width   int           `json:",default=120"`
	Height  int           `json:",default=40"`
}

// CaptchaChallenge 是下发给前端的验证码。
type CaptchaChallenge struct {
	ID        string `json:"captchaId"`
	Image     string `json:"image"`
	ExpiresIn int64  `json:"expiresIn"`
}

// CaptchaService 负责生成图片、保存答案和一次性校验。
type CaptchaService struct {
	store cache.Cache
	opts  CaptchaConfig
}

// NewCaptcha 创建验证码服务。cache.Cache.TakeValue 负责一次性原子消费：
// MemCache 在锁内 Get+Delete，RedisCache 使用 GETDEL，因此支持多实例。
func NewCaptcha(cacheStore cache.Cache, opts CaptchaConfig) *CaptchaService {
	if opts.TTL <= 0 {
		opts.TTL = DefaultCaptchaTTL
	}
	if opts.Length < 4 || opts.Length > 8 {
		opts.Length = 4
	}
	if opts.Width <= 0 {
		opts.Width = 120
	}
	if opts.Height <= 0 {
		opts.Height = 40
	}
	return &CaptchaService{store: cacheStore, opts: opts}
}

// Generate 生成验证码并返回 base64 PNG。
func (s *CaptchaService) Generate(ctx context.Context) (*CaptchaChallenge, error) {
	code, err := s.randomCode(s.opts.Length)
	if err != nil {
		return nil, err
	}
	id, err := s.randomID()
	if err != nil {
		return nil, err
	}
	imageData, err := s.render(code, s.opts.Width, s.opts.Height)
	if err != nil {
		return nil, err
	}
	if err := s.store.SetEx(ctx, keyPrefix+id, code, s.opts.TTL); err != nil {
		return nil, err
	}
	return &CaptchaChallenge{
		ID:        id,
		Image:     "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageData),
		ExpiresIn: int64(s.opts.TTL.Seconds()),
	}, nil
}

// Verify 校验并立即消费验证码，错误答案同样作废，避免重放。
func (s *CaptchaService) Verify(ctx context.Context, id, input string) bool {
	if id == "" || input == "" {
		return false
	}
	key := keyPrefix + id
	value, err := s.store.TakeValue(ctx, key)
	if err != nil {
		return false
	}
	answer, ok := value.(string)
	if !ok {
		return false
	}
	got := strings.ToUpper(strings.TrimSpace(input))
	want := strings.ToUpper(strings.TrimSpace(answer))
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// Close 释放服务持有的本地缓存；Redis 缓存由共享客户端管理。
func (s *CaptchaService) Close() {
	if closer, ok := s.store.(interface{ Close() }); ok {
		closer.Close()
	}
}

func (s *CaptchaService) randomCode(length int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, length)
	if _, err := crand.Read(buf); err != nil {
		return "", err
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf), nil
}

func (s *CaptchaService) randomID() (string, error) {
	buf := make([]byte, 16)
	if _, err := crand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *CaptchaService) render(code string, width, height int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	stddraw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 248, G: 248, B: 248, A: 255}},
		image.Point{}, stddraw.Src)

	for i := 0; i < 4; i++ {
		s.drawLine(img,
			mrand.IntN(width), mrand.IntN(height),
			mrand.IntN(width), mrand.IntN(height),
			color.RGBA{R: uint8(120 + mrand.IntN(100)), G: uint8(120 + mrand.IntN(100)), B: uint8(120 + mrand.IntN(100)), A: 255},
		)
	}
	for i := 0; i < 80; i++ {
		img.Set(mrand.IntN(width), mrand.IntN(height), color.RGBA{
			R: uint8(mrand.IntN(256)), G: uint8(mrand.IntN(256)), B: uint8(mrand.IntN(256)), A: 255,
		})
	}

	face := basicfont.Face7x13
	// 按字符数计算步进并居中，避免 length>5 时后面的字符被画到画布外。
	step := (width - 12) / len(code)
	if step < 10 {
		step = 10
	}
	x := (width - step*len(code)) / 2
	if x < 2 {
		x = 2
	}
	y := height/2 + 5
	for _, ch := range code {
		drawer := font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(color.RGBA{R: uint8(30 + mrand.IntN(80)), G: uint8(30 + mrand.IntN(80)), B: uint8(30 + mrand.IntN(80)), A: 255}),
			Face: face,
			Dot:  fixed.P(x+mrand.IntN(4), y+mrand.IntN(4)),
		}
		drawer.DrawString(string(ch))
		x += step
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *CaptchaService) drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx := s.abs(x1 - x0)
	dy := -s.abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		img.Set(x0, y0, c)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (s *CaptchaService) abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
