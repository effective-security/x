package awssm

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/cockroachdb/errors"
)

const (
	// requestTimeout limits a request, as GetSecret does not have a context
	requestTimeout = 30 * time.Second

	paramVersion = "version"
	paramStage   = "stage"
)

// Client is the part of secretsmanager.Client used by Provider
type Client interface {
	GetSecretValue(ctx context.Context, in *secretsmanager.GetSecretValueInput, opts ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

// Provider loads secrets from AWS Secrets Manager.
// It implements configloader.SecretProvider.
//
// A loaded secret is cached, so several keys of the same secret need one
// request. Create a new Provider to see a rotated secret.
// It's safe for concurrent use.
type Provider struct {
	client Client

	lock  sync.Mutex
	cache map[string]string
}

// New returns Provider for the client
func New(client Client) *Provider {
	return &Provider{
		client: client,
		cache:  make(map[string]string),
	}
}

// NewDefault returns Provider for the region and credentials from the
// environment, shared config files or the instance role.
// The options can override them, for example config.WithRegion.
func NewDefault(ctx context.Context, opts ...func(*config.LoadOptions) error) (*Provider, error) {
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, errors.WithMessage(err, "failed to load AWS config")
	}
	return New(secretsmanager.NewFromConfig(cfg)), nil
}

// GetSecret returns the secret value.
// The name is {name or ARN}[?version={id}|?stage={label}][#{key}]
func (p *Provider) GetSecret(name string) (string, error) {
	id, key, hasKey := strings.Cut(name, "#")
	in, err := parseSecretID(id)
	if err != nil {
		return "", err
	}

	val, err := p.load(id, in)
	if err != nil || !hasKey {
		return val, err
	}
	return jsonProperty(val, name, key)
}

func (p *Provider) load(id string, in *secretsmanager.GetSecretValueInput) (string, error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if val, ok := p.cache[id]; ok {
		return val, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	out, err := p.client.GetSecretValue(ctx, in)
	if err != nil {
		return "", errors.Wrapf(err, "failed to get secret: %s", id)
	}

	val := string(out.SecretBinary)
	if out.SecretString != nil {
		val = *out.SecretString
	}
	p.cache[id] = val
	return val, nil
}

func parseSecretID(id string) (*secretsmanager.GetSecretValueInput, error) {
	secretID, query, _ := strings.Cut(id, "?")
	if secretID == "" {
		return nil, errors.Errorf("invalid secret name: %q", id)
	}
	params, err := url.ParseQuery(query)
	if err != nil {
		return nil, errors.Wrapf(err, "invalid secret name: %q", id)
	}

	in := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	}
	for param := range params {
		val := params.Get(param)
		if val == "" {
			return nil, errors.Errorf("invalid secret name: %q: empty parameter %q", id, param)
		}
		switch param {
		case paramVersion:
			in.VersionId = aws.String(val)
		case paramStage:
			in.VersionStage = aws.String(val)
		default:
			return nil, errors.Errorf("invalid secret name: %q: unknown parameter %q", id, param)
		}
	}
	return in, nil
}

// jsonProperty returns a property of JSON object:
// a string as is, and any other value as JSON.
// The errors do not include the value, as it's a secret.
func jsonProperty(val, name, key string) (string, error) {
	var props map[string]json.RawMessage
	if err := json.Unmarshal([]byte(val), &props); err != nil {
		return "", errors.Errorf("secret is not a JSON object: %s", name)
	}
	raw, ok := props[key]
	if !ok {
		return "", errors.Errorf("key not found in secret: %s", name)
	}
	// a pointer, as null is decoded to a string without an error
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return string(raw), nil
	}
	return *s, nil
}
