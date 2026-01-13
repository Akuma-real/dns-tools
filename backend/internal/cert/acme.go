package cert

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"

	"github.com/go-acme/lego/v4/certcrypto"
	"github.com/go-acme/lego/v4/certificate"
	"github.com/go-acme/lego/v4/challenge/dns01"
	"github.com/go-acme/lego/v4/lego"
	"github.com/go-acme/lego/v4/registration"
)

type User struct {
	Email        string
	Registration *registration.Resource
	key          crypto.PrivateKey
}

func (u *User) GetEmail() string                        { return u.Email }
func (u *User) GetRegistration() *registration.Resource { return u.Registration }
func (u *User) GetPrivateKey() crypto.PrivateKey        { return u.key }

type DNSProviderAdapter struct {
	AddTXT    func(domain, token, value string) error
	RemoveTXT func(domain, token string) error
}

func (d *DNSProviderAdapter) Present(domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(domain, keyAuth)
	return d.AddTXT(domain, info.FQDN, info.Value)
}

func (d *DNSProviderAdapter) CleanUp(domain, token, keyAuth string) error {
	info := dns01.GetChallengeInfo(domain, keyAuth)
	return d.RemoveTXT(domain, info.FQDN)
}

type CertResult struct {
	Cert   string
	Key    string
	Domain string
}

func ObtainCert(email string, domains []string, dnsProvider *DNSProviderAdapter) (*CertResult, error) {
	privateKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	user := &User{Email: email, key: privateKey}

	config := lego.NewConfig(user)
	config.Certificate.KeyType = certcrypto.RSA2048

	client, err := lego.NewClient(config)
	if err != nil {
		return nil, err
	}

	if err := client.Challenge.SetDNS01Provider(dnsProvider); err != nil {
		return nil, err
	}

	reg, err := client.Registration.Register(registration.RegisterOptions{TermsOfServiceAgreed: true})
	if err != nil {
		return nil, err
	}
	user.Registration = reg

	request := certificate.ObtainRequest{Domains: domains, Bundle: true}
	certificates, err := client.Certificate.Obtain(request)
	if err != nil {
		return nil, err
	}

	return &CertResult{
		Cert:   string(certificates.Certificate),
		Key:    string(certificates.PrivateKey),
		Domain: domains[0],
	}, nil
}

func ParseCertExpiry(certPEM string) (int64, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return 0, nil
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return 0, err
	}
	return cert.NotAfter.Unix(), nil
}
