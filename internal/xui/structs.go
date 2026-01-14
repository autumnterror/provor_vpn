package xui

import (
	"log"
	"strings"

	"github.com/digilolnet/client3xui"
)

type CreateUserResult struct {
	Nick            string
	SubID           string
	SubscriptionURL string
}

type Service struct {
	c  *client3xui.Client
	ip string
}

func NewService(panelURL, username, password string) *Service {
	spl := strings.Split(panelURL, "/")
	if len(spl) < 3 {
		log.Fatalf("invalid panel URL: %s", panelURL)
	}
	ipWithPort := spl[2]
	spl2 := strings.Split(ipWithPort, ":")
	if len(spl2) != 2 {
		log.Fatalf("invalid panel URL: %s", panelURL)
	}
	ip := spl2[0]
	return &Service{
		c: client3xui.New(client3xui.Config{
			Url:      panelURL,
			Username: username,
			Password: password,
		}),
		ip: ip,
	}
}
