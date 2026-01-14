package xui

import (
	"context"
	"fmt"
	"strings"

	"github.com/digilolnet/client3xui"
	"github.com/google/uuid"
)

func (s *Service) CreateUserAll(ctx context.Context, nick string, expiryTime uint64) (*CreateUserResult, error) {
	nick = strings.TrimSpace(nick)
	if nick == "" {
		return nil, fmt.Errorf("nick is empty")
	}

	vlessID, err := s.findInboundIDByRemark(ctx, "VLESS")
	if err != nil {
		return nil, err
	}
	vmessID, err := s.findInboundIDByRemark(ctx, "VMESS")
	if err != nil {
		return nil, err
	}
	ssID, err := s.findInboundIDByRemark(ctx, "SS")
	if err != nil {
		return nil, err
	}
	trojanID, err := s.findInboundIDByRemark(ctx, "TROJ")
	if err != nil {
		return nil, err
	}

	subID, err := randToken(16)
	if err != nil {
		return nil, fmt.Errorf("subId: %w", err)
	}
	mainUUID := uuid.NewString()
	trojanPass, err := randToken(24)
	if err != nil {
		return nil, fmt.Errorf("trojan pass: %w", err)
	}
	ssPass, err := genSS2022AES256GCMPSK()
	if err != nil {
		return nil, fmt.Errorf("ss pass: %w", err)
	}

	if err := s.addXrayClient(ctx, vlessID, client3xui.XrayClient{
		ID:         mainUUID,
		Email:      nick + "-vless",
		ExpiryTime: expiryTime,
		Enable:     true,
		SubID:      subID,
	}); err != nil {
		return nil, fmt.Errorf("add vless: %w", err)
	}

	if err := s.addXrayClient(ctx, vmessID, client3xui.XrayClient{
		ID:         mainUUID,
		Email:      nick + "-vmess",
		ExpiryTime: expiryTime,
		Enable:     true,
		SubID:      subID,
	}); err != nil {
		return nil, fmt.Errorf("add vmess: %w", err)
	}

	if err := s.addClientRaw(ctx, trojanID, map[string]any{
		"clients": []any{
			map[string]any{
				"password":   trojanPass,
				"email":      nick + "-trojan",
				"expiryTime": expiryTime,
				"enable":     true,
				"subId":      subID,
			},
		},
	}); err != nil {
		return nil, fmt.Errorf("add trojan: %w", err)
	}

	if err := s.addClientRaw(ctx, ssID, map[string]any{
		"clients": []any{
			map[string]any{
				"email":      nick + "-shadowsocks",
				"password":   ssPass,
				"method":     "",
				"expiryTime": expiryTime,
				"enable":     true,
				"subId":      subID,
			},
		},
	}); err != nil {
		return nil, fmt.Errorf("add shadowsocks: %w", err)
	}

	subURL, err := s.buildSubURL(ctx, subID)
	if err != nil {
		return nil, err
	}

	return &CreateUserResult{
		Nick:            nick,
		SubID:           subID,
		SubscriptionURL: subURL,
	}, nil
}
