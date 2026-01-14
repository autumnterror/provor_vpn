package xui

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
)

func (s *Service) buildSubURL(ctx context.Context, subID string) (string, error) {
	ps, err := s.c.GetPanelSettings(ctx)
	if err != nil || ps == nil || !ps.Success || ps.Obj == nil {
		if err != nil {
			return "", fmt.Errorf("get panel settings: %w", err)
		}
		return "", fmt.Errorf("get panel settings: api error")
	}

	if strings.TrimSpace(ps.Obj.SubPath) == "" {
		return "", fmt.Errorf("SubURI is empty in panel settings (enable subscription in 3x-ui)")
	}
	if ps.Obj.SubPort == 0 {
		return "", fmt.Errorf("SubPort is empty in panel settings (enable subscription in 3x-ui)")
	}

	return fmt.Sprintf("http://%s:%d%s%s", s.ip, ps.Obj.SubPort, ps.Obj.SubPath, subID), nil
}

func randToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func genSS2022AES256GCMPSK() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
