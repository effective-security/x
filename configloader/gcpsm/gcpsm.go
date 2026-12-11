package gcpsm

import (
	"context"
	"encoding/json"
	"hash/crc32"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/cockroachdb/errors"
	"github.com/googleapis/gax-go/v2"
	"google.golang.org/api/option"
)

const (
	// requestTimeout limits a request, as GetSecret does not have a context
	requestTimeout = 30 * time.Second

	paramVersion  = "version"
	latestVersion = "latest"

	projectsPrefix = "projects/"
	secretsPart    = "/secrets/"
	versionsPart   = "/versions/"
)

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// Client is the part of secretmanager.Client used by Provider
type Client interface {
	AccessSecretVersion(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest, opts ...gax.CallOption) (*secretmanagerpb.AccessSecretVersionResponse, error)
}

// Provider loads secrets from GCP Secret Manager.
// It implements configloader.SecretProvider.
//
// A loaded secret is cached, so several keys of the same secret need one
// request. Create a new Provider to see a new version of a secret.
// It's safe for concurrent use.
type Provider struct {
	client  Client
	project string

	lock  sync.Mutex
	cache map[string]string
}

// New returns Provider for the client. The project is the ID or the number of
// the project for the secrets without a full resource name. If it's empty,
// then only full resource names can be used.
func New(client Client, project string) *Provider {
	return &Provider{
		client:  client,
		project: project,
		cache:   make(map[string]string),
	}
}

// NewDefault returns Provider that uses Application Default Credentials.
// The options can override them, for example option.WithEndpoint is required
// for regional secrets. Call Close when it's not needed anymore.
func NewDefault(ctx context.Context, project string, opts ...option.ClientOption) (*Provider, error) {
	client, err := secretmanager.NewClient(ctx, opts...)
	if err != nil {
		return nil, errors.WithMessage(err, "failed to create GCP Secret Manager client")
	}
	return New(client, project), nil
}

// Close closes the client, if it's io.Closer
func (p *Provider) Close() error {
	if c, ok := p.client.(io.Closer); ok {
		return errors.WithStack(c.Close())
	}
	return nil
}

// GetSecret returns the secret value.
// The name is {name}[?version={version}][#{key}]
func (p *Provider) GetSecret(name string) (string, error) {
	id, key, hasKey := strings.Cut(name, "#")
	resource, err := p.resourceName(id)
	if err != nil {
		return "", err
	}

	val, err := p.load(resource)
	if err != nil || !hasKey {
		return val, err
	}
	return jsonProperty(val, name, key)
}

func (p *Provider) load(resource string) (string, error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if val, ok := p.cache[resource]; ok {
		return val, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	res, err := p.client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: resource,
	})
	if err != nil {
		return "", errors.Wrapf(err, "failed to get secret: %s", resource)
	}

	payload := res.GetPayload()
	data := payload.GetData()
	if payload != nil && payload.DataCrc32C != nil &&
		payload.GetDataCrc32C() != int64(crc32.Checksum(data, castagnoli)) {
		return "", errors.Errorf("secret is corrupted: %s", resource)
	}

	val := string(data)
	p.cache[resource] = val
	return val, nil
}

// resourceName returns the resource name of a secret version,
// for {name}[?version={version}]
func (p *Provider) resourceName(id string) (string, error) {
	name, query, _ := strings.Cut(id, "?")
	if name == "" {
		return "", errors.Errorf("invalid secret name: %q", id)
	}
	params, err := url.ParseQuery(query)
	if err != nil {
		return "", errors.Wrapf(err, "invalid secret name: %q", id)
	}
	for param := range params {
		if param != paramVersion {
			return "", errors.Errorf("invalid secret name: %q: unknown parameter %q", id, param)
		}
	}
	version := params.Get(paramVersion)
	if params.Has(paramVersion) && version == "" {
		return "", errors.Errorf("invalid secret name: %q: empty parameter %q", id, paramVersion)
	}

	if !strings.HasPrefix(name, projectsPrefix) {
		if strings.Contains(name, "/") {
			return "", errors.Errorf("invalid secret name: %q", id)
		}
		if p.project == "" {
			return "", errors.Errorf("invalid secret name: %q: project is not specified", id)
		}
		name = projectsPrefix + p.project + secretsPart + name
	}

	if strings.Contains(name, versionsPart) {
		if version != "" {
			return "", errors.Errorf("invalid secret name: %q: version is specified twice", id)
		}
		return name, nil
	}
	if version == "" {
		version = latestVersion
	}
	return name + versionsPart + version, nil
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
