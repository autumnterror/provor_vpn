package domain

type User struct {
	Id       int    `json:"id"`
	TgId     string `json:"tg_id"`
	ServerIp string `json:"server_ip"`
}
