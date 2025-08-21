package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type validateReq struct {
	InitData string `json:"initData"`
}

func main() {
	// Обязателен реальный бот‑токен
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN not set")
	}

	r := gin.New()
	r.Use(gin.Recovery(), cors(), reqLogger())

	// Health для быстрого пинга
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	// Строгая проверка initData
	r.POST("/api/auth/validate", func(c *gin.Context) {
		var body validateReq
		if err := c.BindJSON(&body); err != nil || strings.TrimSpace(body.InitData) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "bad json or empty initData"})
			return
		}

		ok, data, err := verifyInitData(body.InitData, botToken, 24*time.Hour)
		if err != nil {
			log.Printf("verify error: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"ok": false, "error": "verify failed"})
			return
		}
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"ok": false, "error": "invalid signature or expired"})
			return
		}

		// user в initData — это JSON-строка; распарсим для удобства
		var user any
		_ = json.Unmarshal([]byte(data["user"]), &user)

		authDate, _ := strconv.ParseInt(data["auth_date"], 10, 64)
		c.JSON(http.StatusOK, gin.H{"ok": true, "user": user, "auth_date": authDate})
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func reqLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), time.Since(start))
	}
}

// === ВАЛИДАЦИЯ ===
// Алгоритм ровно по Telegram Web Apps: data_check_string + HMAC с секретом WebAppData(bot_token)
func verifyInitData(initData, botToken string, ttl time.Duration) (bool, map[string]string, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return false, nil, err
	}

	hash := values.Get("hash")
	values.Del("hash")

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	data := make(map[string]string, len(keys))
	for _, k := range keys {
		v := values.Get(k)
		data[k] = v
		pairs = append(pairs, k+"="+v)
	}
	dcs := strings.Join(pairs, "\n") // data_check_string

	secret := hmacSHA256([]byte("WebAppData"), []byte(botToken))
	sum := hmacSHA256(secret, []byte(dcs))
	if !hmac.Equal([]byte(strings.ToLower(hash)), []byte(strings.ToLower(hex.EncodeToString(sum)))) {
		return false, data, nil
	}

	// TTL по auth_date
	if s := data["auth_date"]; s != "" && ttl > 0 {
		if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
			if time.Since(time.Unix(sec, 0)) > ttl {
				return false, data, nil
			}
		}
	}
	return true, data, nil
}

func hmacSHA256(key, data []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write(data)
	return m.Sum(nil)
}
