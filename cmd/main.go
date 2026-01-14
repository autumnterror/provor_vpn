package main

import (
	"context"
	"fmt"
	"time"

	threeui "github.com/autumnterror/provor_vpn/internal/xui"
)

func main() {
	svc := threeui.NewService(
		"http://31.57.29.45:8888/provor",
		"zix",
		"vpnpw88",
	)

	exp := uint64(time.Now().Add(30 * 24 * time.Hour).UnixMilli())
	res, err := svc.CreateUserAll(context.TODO(), "test", exp)
	if err != nil {
		panic(err)
	}

	fmt.Println(res.SubscriptionURL)
}
