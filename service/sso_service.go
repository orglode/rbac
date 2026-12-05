package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"time"

	error2 "rbac/api/error"
)

const (
	ssoCodeKeyPrefix = "sso:code:"
	ssoCodeTTL       = 60 * time.Second
)

// SSOService 与 husky 工单系统单点登录
// 流程：rbac 签发一次性入场券(code) → husky 凭 code + 内部密钥换取身份
type SSOService struct {
	s *Service
}

func NewSSOService(s *Service) *SSOService {
	return &SSOService{s: s}
}

// IssueCode 为已登录用户签发一次性入场券（60 秒有效，值只存 uid）
// 角色不在签发时冻结，redeem 时实时查库，运营改角色立即生效
func (s *SSOService) IssueCode(ctx context.Context, uid int64) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	code := hex.EncodeToString(buf)
	key := ssoCodeKeyPrefix + code
	if err := s.s.dao.RedisSet(ctx, key, strconv.FormatInt(uid, 10), ssoCodeTTL); err != nil {
		return "", err
	}
	return code, nil
}

// SSOIdentity 换发给子系统的身份信息
type SSOIdentity struct {
	UID           int64  `json:"uid"`
	UserName      string `json:"user_name"`
	AccountNumber string `json:"account_number"`
	RoleName      string `json:"role_name"`
}

// Redeem 核销入场券：GETDEL 原子消费（防重放/防并发双花），返回账号身份
func (s *SSOService) Redeem(ctx context.Context, code string) (*SSOIdentity, error) {
	raw, err := s.s.dao.RedisGetDel(ctx, ssoCodeKeyPrefix+code)
	if err != nil || raw == "" {
		return nil, error2.SSOCodeInvalid
	}
	uid, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || uid <= 0 {
		return nil, error2.SSOCodeInvalid
	}

	account, err := s.s.dao.Rbac.GetAccountById(ctx, uid)
	if err != nil || account == nil {
		return nil, error2.SSOCodeInvalid
	}
	if account.Status != 1 {
		return nil, error2.AccountDisabled
	}

	id := &SSOIdentity{
		UID:           account.Id,
		UserName:      account.UserName,
		AccountNumber: account.AccountNumber,
	}
	// 角色可空：husky 侧有兜底映射（"*" -> user）
	if ar, err := s.s.dao.Rbac.GetAccountRoleByAccountId(ctx, uid); err == nil && ar != nil {
		if role, err := s.s.dao.Rbac.GetRoleById(ctx, ar.RoleId); err == nil && role != nil {
			id.RoleName = role.RoleName
		}
	}
	return id, nil
}
