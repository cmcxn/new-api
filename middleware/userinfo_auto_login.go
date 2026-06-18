package middleware

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var errGatewayUserDeleted = errors.New("gateway user was deleted")

type gatewayUserInfoEnvelope struct {
	UserInfo *gatewayUserInfo `json:"userInfo"`
}

type gatewayUserInfo struct {
	Username    string `json:"userName"`
	DisplayName string `json:"fullname"`
	UserID      string `json:"userId"`
	Email       string `json:"email"`
}

func UserInfoAutoLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if sessionUserID := session.Get("id"); sessionUserID != nil {
			ensureSessionUserHeader(c, sessionUserID)
			c.Next()
			return
		}

		if !common.UserInfoAutoLoginEnabled {
			logUserInfoAutoLoginSkip(c, fmt.Sprintf("feature disabled, header=%t", hasGatewayUserInfoHeader(c)))
			c.Next()
			return
		}

		rawHeader := strings.TrimSpace(c.GetHeader(common.UserInfoHeaderName))
		if rawHeader == "" {
			logUserInfoAutoLoginSkip(c, "header missing")
			c.Next()
			return
		}

		userInfo, err := parseGatewayUserInfo(rawHeader)
		if err != nil {
			logger.LogError(c, fmt.Sprintf("[UserInfoAutoLogin] failed to parse %s header: %v", common.UserInfoHeaderName, err))
			c.Next()
			return
		}

		user, created, err := findOrCreateGatewayUser(userInfo)
		if err != nil {
			logger.LogError(c, fmt.Sprintf("[UserInfoAutoLogin] failed to find or create user for external id %q: %v", userInfo.UserID, err))
			c.Next()
			return
		}
		if user.Status != common.UserStatusEnabled {
			logger.LogError(c, fmt.Sprintf("[UserInfoAutoLogin] user %d is disabled", user.Id))
			c.Next()
			return
		}

		if err := service.SetupUserSession(c, user); err != nil {
			logger.LogError(c, fmt.Sprintf("[UserInfoAutoLogin] failed to save session for user %d: %v", user.Id, err))
			c.Next()
			return
		}
		ensureSessionUserHeader(c, user.Id)

		if created {
			logger.LogInfo(c, fmt.Sprintf("[UserInfoAutoLogin] auto-registered user %d from %s header", user.Id, common.UserInfoHeaderName))
		} else {
			logger.LogInfo(c, fmt.Sprintf("[UserInfoAutoLogin] auto-logged in user %d from %s header", user.Id, common.UserInfoHeaderName))
		}
		c.Next()
	}
}

func logUserInfoAutoLoginSkip(c *gin.Context, reason string) {
	if !shouldLogUserInfoAutoLogin(c) {
		return
	}
	logger.LogInfo(c, fmt.Sprintf("[UserInfoAutoLogin] skipped: %s", reason))
}

func hasGatewayUserInfoHeader(c *gin.Context) bool {
	return strings.TrimSpace(c.GetHeader(common.UserInfoHeaderName)) != ""
}

func shouldLogUserInfoAutoLogin(c *gin.Context) bool {
	path := c.Request.URL.Path
	return path == "/api/user/self" || path == "/api/status" || path == "/api/setup"
}

func ensureSessionUserHeader(c *gin.Context, userID interface{}) {
	userIDStr := strings.TrimSpace(common.Interface2String(userID))
	if userIDStr == "" {
		return
	}
	c.Request.Header.Set("New-Api-User", userIDStr)
}

func parseGatewayUserInfo(raw string) (*gatewayUserInfo, error) {
	decoded := raw
	if unescaped, err := url.QueryUnescape(raw); err == nil {
		decoded = unescaped
	}

	var envelope gatewayUserInfoEnvelope
	if err := common.UnmarshalJsonStr(decoded, &envelope); err == nil && envelope.UserInfo != nil {
		normalizeGatewayUserInfo(envelope.UserInfo)
		if envelope.UserInfo.isEmpty() {
			return nil, errors.New("userinfo payload is empty")
		}
		return envelope.UserInfo, nil
	}

	var direct gatewayUserInfo
	if err := common.UnmarshalJsonStr(decoded, &direct); err != nil {
		return nil, err
	}
	normalizeGatewayUserInfo(&direct)
	if direct.isEmpty() {
		return nil, errors.New("userinfo payload is empty")
	}
	return &direct, nil
}

func normalizeGatewayUserInfo(info *gatewayUserInfo) {
	info.Username = strings.TrimSpace(info.Username)
	info.DisplayName = strings.TrimSpace(info.DisplayName)
	info.UserID = strings.TrimSpace(info.UserID)
	info.Email = strings.TrimSpace(strings.ToLower(info.Email))
}

func (info *gatewayUserInfo) isEmpty() bool {
	return info.Username == "" && info.DisplayName == "" && info.UserID == "" && info.Email == ""
}

func findOrCreateGatewayUser(info *gatewayUserInfo) (*model.User, bool, error) {
	gatewayID := buildGatewayOIDCBinding(info)

	if gatewayID != "" {
		user, err := findActiveUserByColumn("oidc_id", gatewayID)
		if err != nil {
			return nil, false, err
		}
		if user != nil {
			if err := syncGatewayUserProfile(user, info, gatewayID); err != nil {
				return nil, false, err
			}
			return user, false, nil
		}
	}

	if info.Email != "" {
		user, err := findActiveUserByColumn("email", info.Email)
		if err != nil {
			return nil, false, err
		}
		if user != nil {
			if user.OidcId != "" && gatewayID != "" && user.OidcId != gatewayID {
				return nil, false, fmt.Errorf("email %s is already bound to another external identity", info.Email)
			}
			if err := syncGatewayUserProfile(user, info, gatewayID); err != nil {
				return nil, false, err
			}
			return user, false, nil
		}
	}

	if info.Username != "" {
		user, err := findActiveUserByColumn("username", info.Username)
		if err != nil {
			return nil, false, err
		}
		if user != nil {
			if user.OidcId != "" && gatewayID != "" && user.OidcId != gatewayID {
				return nil, false, fmt.Errorf("username %s is already bound to another external identity", info.Username)
			}
			if err := syncGatewayUserProfile(user, info, gatewayID); err != nil {
				return nil, false, err
			}
			return user, false, nil
		}
	}

	if !common.UserInfoAutoRegisterEnabled {
		return nil, false, errors.New("auto registration is disabled")
	}

	user := &model.User{
		Username:    generateGatewayUsername(info),
		Password:    generateGatewayPassword(),
		DisplayName: truncateRunes(pickDisplayName(info), model.UserNameMaxLength),
		Email:       truncateRunes(info.Email, 50),
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
		OidcId:      gatewayID,
	}
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}

	if err := user.Insert(0); err != nil {
		return nil, false, err
	}
	return user, true, nil
}

func findActiveUserByColumn(column string, value string) (*model.User, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	var user model.User
	err := model.DB.Unscoped().Where(fmt.Sprintf("%s = ?", column), value).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if user.DeletedAt.Valid {
		return nil, errGatewayUserDeleted
	}
	return &user, nil
}

func syncGatewayUserProfile(user *model.User, info *gatewayUserInfo, gatewayID string) error {
	updated := false

	displayName := truncateRunes(pickDisplayName(info), model.UserNameMaxLength)
	if displayName != "" && user.DisplayName != displayName {
		user.DisplayName = displayName
		updated = true
	}

	email := truncateRunes(info.Email, 50)
	if email != "" && user.Email != email {
		user.Email = email
		updated = true
	}

	if gatewayID != "" && user.OidcId == "" {
		user.OidcId = gatewayID
		updated = true
	}

	if !updated {
		return nil
	}
	return user.Update(false)
}

func buildGatewayOIDCBinding(info *gatewayUserInfo) string {
	if info.UserID == "" {
		return ""
	}
	return strings.TrimSpace(common.UserInfoOidcPrefix) + info.UserID
}

func generateGatewayUsername(info *gatewayUserInfo) string {
	baseCandidates := []string{
		sanitizeUsername(info.Username),
		sanitizeUsername(info.UserID),
		sanitizeUsername(strings.Split(info.Email, "@")[0]),
	}

	base := ""
	for _, candidate := range baseCandidates {
		if candidate != "" {
			base = candidate
			break
		}
	}
	if base == "" {
		base = "user"
	}

	base = truncateRunes(base, model.UserNameMaxLength)
	for i := 0; i < 1000; i++ {
		candidate := base
		if i > 0 {
			suffix := strconv.Itoa(i)
			candidate = truncateRunes(base, model.UserNameMaxLength-len(suffix)) + suffix
		}
		exists, err := model.CheckUserExistOrDeleted(candidate, "")
		if err == nil && !exists {
			return candidate
		}
	}
	return truncateRunes(fmt.Sprintf("user%s", common.GetRandomString(6)), model.UserNameMaxLength)
}

func sanitizeUsername(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}

	var builder strings.Builder
	for _, r := range value {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			builder.WriteRune(unicode.ToLower(r))
		case r == '_', r == '-', r == '.':
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

func pickDisplayName(info *gatewayUserInfo) string {
	if info.DisplayName != "" {
		return info.DisplayName
	}
	if info.Username != "" {
		return info.Username
	}
	if info.UserID != "" {
		return info.UserID
	}
	return "User"
}

func generateGatewayPassword() string {
	return common.GetRandomString(16) + "Aa1!"
}

func truncateRunes(value string, limit int) string {
	if limit <= 0 || value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
