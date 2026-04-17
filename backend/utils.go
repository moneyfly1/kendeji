package main

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// 解析 JSON 数组字符串
func parseJSONArray(s string) []string {
	var arr []string
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return []string{}
	}
	return arr
}

// 序列化为 JSON 字符串
func marshalJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

const jwtSecret = "kendeji-jwt-secret-2024-change-in-production"
const jwtExpiry = 7 * 24 * time.Hour

// 生成JWT token
func generateJWT(userID int, email string, isAdmin bool) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"email":    email,
		"is_admin": isAdmin,
		"exp":      time.Now().Add(jwtExpiry).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// 解析JWT token
func parseJWT(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	userID, _ := claims["user_id"].(float64)
	email, _ := claims["email"].(string)
	isAdmin, _ := claims["is_admin"].(bool)
	return &JWTClaims{
		UserID:  int(userID),
		Email:   email,
		IsAdmin: isAdmin,
	}, nil
}

// 密码哈希
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// 验证密码
func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// 生成随机字符串
func generateRandomString(length int) string {
	bytes := make([]byte, length/2+1)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)[:length]
}

// 生成邀请码
func generateInviteCode() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 8)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		code[i] = chars[n.Int64()]
	}
	return string(code)
}

// 生成订阅 token
func generateSubscribeToken() string {
	return generateRandomString(32)
}

// 当前时间字符串
func nowStr() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// 生成订单号
func generateOrderNo() string {
	return fmt.Sprintf("KDJ%s%s", time.Now().Format("20060102150405"), generateRandomString(6))
}

// 获取分页参数
func getPagination(c *gin.Context) (int, int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return page, pageSize, offset
}

// 成功响应
func success(c *gin.Context, data interface{}, message string) {
	if message == "" {
		message = "success"
	}
	c.JSON(200, Response{Code: 0, Data: data, Message: message})
}

// 分页成功响应
func successPaginated(c *gin.Context, data interface{}, total, page, pageSize int) {
	c.JSON(200, PaginatedResponse{
		Code:     0,
		Data:     data,
		Message:  "success",
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// 错误响应
func fail(c *gin.Context, code int, message string) {
	c.JSON(code, Response{Code: code, Data: nil, Message: message})
}

// 生成支付URL（根据支付类型和配置）
func generatePaymentURL(payType, payConfig, orderNo string, amount float64) string {
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(payConfig), &config); err != nil {
		return ""
	}

	switch payType {
	case "alipay":
		// 支付宝当面付/网页支付
		apiURL, _ := config["api_url"].(string)
		pid, _ := config["pid"].(string)
		key, _ := config["key"].(string)
		notifyURL, _ := config["notify_url"].(string)
		returnURL, _ := config["return_url"].(string)
		if apiURL == "" || pid == "" || key == "" {
			return ""
		}
		// 构建签名参数
		params := map[string]string{
			"pid":        pid,
			"type":       "alipay",
			"out_trade_no": orderNo,
			"notify_url": notifyURL,
			"return_url": returnURL,
			"name":       "套餐购买-" + orderNo,
			"money":      fmt.Sprintf("%.2f", amount),
		}
		sign := generatePaySign(params, key)
		// 拼接URL
		query := fmt.Sprintf("pid=%s&type=alipay&out_trade_no=%s&notify_url=%s&return_url=%s&name=%s&money=%s&sign=%s&sign_type=MD5",
			pid, orderNo, url.QueryEscape(notifyURL), url.QueryEscape(returnURL),
			url.QueryEscape("套餐购买-"+orderNo), fmt.Sprintf("%.2f", amount), sign)
		return apiURL + "?" + query

	case "wxpay":
		apiURL, _ := config["api_url"].(string)
		pid, _ := config["pid"].(string)
		key, _ := config["key"].(string)
		notifyURL, _ := config["notify_url"].(string)
		returnURL, _ := config["return_url"].(string)
		if apiURL == "" || pid == "" || key == "" {
			return ""
		}
		params := map[string]string{
			"pid":        pid,
			"type":       "wxpay",
			"out_trade_no": orderNo,
			"notify_url": notifyURL,
			"return_url": returnURL,
			"name":       "套餐购买-" + orderNo,
			"money":      fmt.Sprintf("%.2f", amount),
		}
		sign := generatePaySign(params, key)
		query := fmt.Sprintf("pid=%s&type=wxpay&out_trade_no=%s&notify_url=%s&return_url=%s&name=%s&money=%s&sign=%s&sign_type=MD5",
			pid, orderNo, url.QueryEscape(notifyURL), url.QueryEscape(returnURL),
			url.QueryEscape("套餐购买-"+orderNo), fmt.Sprintf("%.2f", amount), sign)
		return apiURL + "?" + query

	case "epay":
		// 易支付通用接口
		apiURL, _ := config["api_url"].(string)
		pid, _ := config["pid"].(string)
		key, _ := config["key"].(string)
		notifyURL, _ := config["notify_url"].(string)
		returnURL, _ := config["return_url"].(string)
		payMethod, _ := config["pay_type"].(string)
		if payMethod == "" {
			payMethod = "alipay"
		}
		if apiURL == "" || pid == "" || key == "" {
			return ""
		}
		params := map[string]string{
			"pid":        pid,
			"type":       payMethod,
			"out_trade_no": orderNo,
			"notify_url": notifyURL,
			"return_url": returnURL,
			"name":       "套餐购买-" + orderNo,
			"money":      fmt.Sprintf("%.2f", amount),
		}
		sign := generatePaySign(params, key)
		query := fmt.Sprintf("pid=%s&type=%s&out_trade_no=%s&notify_url=%s&return_url=%s&name=%s&money=%s&sign=%s&sign_type=MD5",
			pid, payMethod, orderNo, url.QueryEscape(notifyURL), url.QueryEscape(returnURL),
			url.QueryEscape("套餐购买-"+orderNo), fmt.Sprintf("%.2f", amount), sign)
		return apiURL + "/submit.php?" + query
	}
	return ""
}

// 生成支付签名（MD5，按key排序拼接）
func generatePaySign(params map[string]string, key string) string {
	// 按key排序
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign" || k == "sign_type" || params[k] == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	// 拼接
	var buf strings.Builder
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte('&')
		}
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(params[k])
	}
	buf.WriteString(key)
	// MD5
	h := md5.Sum([]byte(buf.String()))
	return fmt.Sprintf("%x", h)
}

// 验证支付回调签名
func verifyPaySign(params map[string]string, key string) bool {
	sign := params["sign"]
	if sign == "" {
		return false
	}
	expected := generatePaySign(params, key)
	return sign == expected
}
