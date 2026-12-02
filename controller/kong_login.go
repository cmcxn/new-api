package controller

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

type kongUserInfo struct {
	Subject  string `json:"userId"`
	Name     string `json:"userName"`
	FullName string `json:"fullname"`
}

// KongLogin exchanges the identity supplied by the directly connected Kong
// proxy for the same browser login result as other primary login transports.
func KongLogin(peers []netip.Prefix, header string, autoRegister bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		setAuthNoStore(c)
		values := c.Request.Header.Values(header)
		if !constant.Setup || len(values) == 0 {
			c.Status(http.StatusNoContent)
			return
		}
		// The trust boundary is the socket peer. Forwarded client addresses do not establish Kong identity.
		host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
		peer, parseErr := netip.ParseAddr(host)
		if err != nil || parseErr != nil || !slices.ContainsFunc(peers, func(prefix netip.Prefix) bool {
			return prefix.Contains(peer.Unmap())
		}) {
			logger.LogWarn(c, "Rejected Kong login from an untrusted peer")
			c.Status(http.StatusForbidden)
			return
		}
		if len(values) != 1 || len(values[0]) > 8192 {
			c.Status(http.StatusBadRequest)
			return
		}
		raw := strings.TrimSpace(values[0])
		// Keep literal plus signs in raw JSON while accepting Kong’s URL-encoded format.
		if !strings.HasPrefix(raw, "{") {
			raw, err = url.QueryUnescape(raw)
			if err != nil {
				c.Status(http.StatusBadRequest)
				return
			}
		}

		var payload struct {
			kongUserInfo
			UserInfo *kongUserInfo `json:"userInfo"`
		}
		if err := common.UnmarshalJsonStr(raw, &payload); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		info := payload.kongUserInfo
		if payload.UserInfo != nil {
			info = *payload.UserInfo
		}
		if info.Subject == "" || len(info.Subject) > 128 || strings.TrimSpace(info.Subject) != info.Subject {
			c.Status(http.StatusBadRequest)
			return
		}

		binding := common.UserInfoOIDCPrefix + info.Subject
		user, err := model.GetKongBoundUser(binding)
		if err == nil && user == nil && autoRegister && common.RegisterEnabled {
			// A stable unique username makes concurrent first logins converge
			// across gateway replicas using the existing users table constraint.
			digest := sha256.Sum256([]byte(binding))
			username := "kong_" + hex.EncodeToString(digest[:])[:model.UserNameMaxLength-len("kong_")]
			displayName := strings.TrimSpace(info.FullName)
			if displayName == "" {
				displayName = strings.TrimSpace(info.Name)
			}
			if displayName == "" {
				displayName = username
			}
			runes := []rune(displayName)
			user = &model.User{
				Username: username, DisplayName: string(runes[:min(len(runes), model.UserNameMaxLength)]),
				OidcId: binding, Role: common.RoleCommonUser, Status: common.UserStatusEnabled,
			}
			if insertErr := user.Insert(0); insertErr != nil {
				user, err = model.GetKongBoundUser(binding)
			}
		}
		if err != nil || user == nil || user.Status != common.UserStatusEnabled {
			logger.LogWarn(c, "Kong login could not resolve an enabled account")
			c.Status(http.StatusForbidden)
			return
		}
		// Use the shared login policy so an enrolled second factor is checked before issuing a session.
		c.Set("login_method", "kong")
		setupLogin(user, nil, c)
	}
}
