package models

import "time"

type DNSProvider struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // aliyun, cloudflare, dnspod, etc.
	Config    string    `json:"config"`
	CreatedAt time.Time `json:"created_at"`
}

type DNSRecord struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	ProviderID uint   `json:"provider_id"`
	Domain     string `json:"domain"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Value      string `json:"value"`
	TTL        int    `json:"ttl"`
}

type Certificate struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Domain     string    `json:"domain"`
	ProviderID uint      `json:"provider_id"`
	Cert       string    `json:"cert"`
	Key        string    `json:"key"`
	ExpireAt   time.Time `json:"expire_at"`
	AutoRenew  bool      `json:"auto_renew"`
	CreatedAt  time.Time `json:"created_at"`
}
