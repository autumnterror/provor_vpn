package xui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/digilolnet/client3xui"
)

func (s *Service) findInboundIDByRemark(ctx context.Context, remark string) (uint, error) {
	resp, err := s.c.GetInbounds(ctx)
	if err != nil || resp == nil || !resp.Success {
		if err != nil {
			return 0, fmt.Errorf("get inbounds: %w", err)
		}
		return 0, fmt.Errorf("get inbounds: api error: %s", resp.Msg)
	}

	for _, inb := range resp.Obj {
		if strings.EqualFold(strings.TrimSpace(inb.Remark), remark) {
			return uint(inb.ID), nil
		}
	}
	return 0, fmt.Errorf("inbound with remark=%q not found", remark)
}

func (s *Service) addXrayClient(ctx context.Context, inboundID uint, cli client3xui.XrayClient) error {
	r, err := s.c.AddClient(ctx, inboundID, []client3xui.XrayClient{cli})
	if err != nil {
		return err
	}
	if r == nil || !r.Success {
		if r == nil {
			return fmt.Errorf("nil response")
		}
		return fmt.Errorf("api error: %s", r.Msg)
	}
	return nil
}

func (s *Service) addClientRaw(ctx context.Context, inboundID uint, settingsObj any) error {
	settingsBytes, err := json.Marshal(settingsObj)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	req := client3xui.AddClientRequest{
		ID:       inboundID,
		Settings: string(settingsBytes),
	}

	var out client3xui.ApiResponse
	if err := s.c.Do(ctx, "POST", "/panel/api/inbounds/addClient", req, &out); err != nil {
		return err
	}
	if !out.Success {
		return fmt.Errorf("api error: %s", out.Msg)
	}
	return nil
}
