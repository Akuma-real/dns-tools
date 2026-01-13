package dns

import (
	"encoding/json"
	"errors"
)

type Provider interface {
	ListRecords(domain string) ([]Record, error)
	AddRecord(domain string, r Record) error
	UpdateRecord(domain string, r Record) error
	DeleteRecord(domain string, recordID string) error
}

type Record struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
	TTL   int    `json:"ttl"`
}

type AliyunConfig struct {
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
}

type CloudflareConfig struct {
	APIToken string `json:"api_token"`
}

func NewProvider(providerType, configJSON string) (Provider, error) {
	switch providerType {
	case "aliyun":
		var cfg AliyunConfig
		if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
			return nil, err
		}
		return &AliyunProvider{Config: cfg}, nil
	case "cloudflare":
		var cfg CloudflareConfig
		if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
			return nil, err
		}
		return &CloudflareProvider{Config: cfg}, nil
	default:
		return nil, errors.New("unsupported provider")
	}
}

type AliyunProvider struct {
	Config AliyunConfig
}

func (p *AliyunProvider) ListRecords(domain string) ([]Record, error) {
	// TODO: implement aliyun DNS API
	return nil, nil
}

func (p *AliyunProvider) AddRecord(domain string, r Record) error {
	return nil
}

func (p *AliyunProvider) UpdateRecord(domain string, r Record) error {
	return nil
}

func (p *AliyunProvider) DeleteRecord(domain string, recordID string) error {
	return nil
}

type CloudflareProvider struct {
	Config CloudflareConfig
}

func (p *CloudflareProvider) ListRecords(domain string) ([]Record, error) {
	// TODO: implement cloudflare DNS API
	return nil, nil
}

func (p *CloudflareProvider) AddRecord(domain string, r Record) error {
	return nil
}

func (p *CloudflareProvider) UpdateRecord(domain string, r Record) error {
	return nil
}

func (p *CloudflareProvider) DeleteRecord(domain string, recordID string) error {
	return nil
}
