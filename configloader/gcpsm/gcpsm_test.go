package gcpsm_test

import (
	"context"
	"hash/crc32"
	"testing"

	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/configloader/gcpsm"
	"github.com/googleapis/gax-go/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/option"
)

// the copy of configloader.SecretProvider, as this module does not import it
type secretProvider interface {
	GetSecret(name string) (string, error)
}

var _ secretProvider = (*gcpsm.Provider)(nil)

const project = "p1"

var errNotFound = errors.New("not found")

type fakeClient struct {
	requests []string
	payloads map[string]*secretmanagerpb.SecretPayload
}

func (c *fakeClient) AccessSecretVersion(ctx context.Context, req *secretmanagerpb.AccessSecretVersionRequest, _ ...gax.CallOption) (*secretmanagerpb.AccessSecretVersionResponse, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, errors.New("no deadline")
	}
	c.requests = append(c.requests, req.GetName())
	payload, ok := c.payloads[req.GetName()]
	if !ok {
		return nil, errNotFound
	}
	return &secretmanagerpb.AccessSecretVersionResponse{
		Name:    req.GetName(),
		Payload: payload,
	}, nil
}

type closableClient struct {
	fakeClient
	err error
}

func (c *closableClient) Close() error {
	return c.err
}

func payload(data string) *secretmanagerpb.SecretPayload {
	sum := int64(crc32.Checksum([]byte(data), crc32.MakeTable(crc32.Castagnoli)))
	return &secretmanagerpb.SecretPayload{
		Data:       []byte(data),
		DataCrc32C: &sum,
	}
}

func newFake() *fakeClient {
	corrupted := payload("value")
	corrupted.Data = []byte("valuE")

	return &fakeClient{
		payloads: map[string]*secretmanagerpb.SecretPayload{
			"projects/p1/secrets/plain/versions/latest":                payload("value"),
			"projects/p1/secrets/plain/versions/5":                     payload("value5"),
			"projects/p2/secrets/plain/versions/latest":                payload("other"),
			"projects/p2/locations/us-west1/secrets/r/versions/latest": payload("regional"),
			"projects/p1/secrets/db/versions/latest":                   payload(`{"password":"p#1","port":5432,"empty":"","null":null}`),
			"projects/p1/secrets/corrupted/versions/latest":            corrupted,
			"projects/p1/secrets/no-sum/versions/latest":               {Data: []byte("value")},
			"projects/p1/secrets/no-payload/versions/latest":           nil,
		},
	}
}

func TestGetSecret(t *testing.T) {
	t.Parallel()

	tcases := []struct {
		name string
		exp  string
		req  string
	}{
		{"plain", "value", "projects/p1/secrets/plain/versions/latest"},
		{"plain?version=5", "value5", "projects/p1/secrets/plain/versions/5"},
		{"plain?version=latest", "value", "projects/p1/secrets/plain/versions/latest"},
		{"projects/p2/secrets/plain", "other", "projects/p2/secrets/plain/versions/latest"},
		{"projects/p1/secrets/plain?version=5", "value5", "projects/p1/secrets/plain/versions/5"},
		{"projects/p1/secrets/plain/versions/5", "value5", "projects/p1/secrets/plain/versions/5"},
		{"projects/p2/locations/us-west1/secrets/r", "regional", "projects/p2/locations/us-west1/secrets/r/versions/latest"},
		{"db#password", "p#1", "projects/p1/secrets/db/versions/latest"},
		{"db#port", "5432", "projects/p1/secrets/db/versions/latest"},
		{"db#empty", "", "projects/p1/secrets/db/versions/latest"},
		{"db#null", "null", "projects/p1/secrets/db/versions/latest"},
		{"no-sum", "value", "projects/p1/secrets/no-sum/versions/latest"},
		{"no-payload", "", "projects/p1/secrets/no-payload/versions/latest"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newFake()
			val, err := gcpsm.New(c, project).GetSecret(tc.name)
			require.NoError(t, err)
			assert.Equal(t, tc.exp, val)
			assert.Equal(t, []string{tc.req}, c.requests)
		})
	}
}

func TestGetSecret_Errors(t *testing.T) {
	t.Parallel()

	tcases := []struct {
		name string
		err  string
	}{
		{"", `invalid secret name: ""`},
		{"#key", `invalid secret name: ""`},
		{"a/b", `invalid secret name: "a/b"`},
		{"plain?v=1", `invalid secret name: "plain?v=1": unknown parameter "v"`},
		{"plain?version=", `invalid secret name: "plain?version=": empty parameter "version"`},
		{"plain?%zz", `invalid secret name: "plain?%zz": invalid URL escape "%zz"`},
		{
			"projects/p1/secrets/plain/versions/5?version=6",
			`invalid secret name: "projects/p1/secrets/plain/versions/5?version=6": version is specified twice`,
		},
		{"plain#key", "secret is not a JSON object: plain#key"},
		{"db#missing", "key not found in secret: db#missing"},
		{"missing", "failed to get secret: projects/p1/secrets/missing/versions/latest: not found"},
		{"corrupted", "secret is corrupted: projects/p1/secrets/corrupted/versions/latest"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			val, err := gcpsm.New(newFake(), project).GetSecret(tc.name)
			assert.EqualError(t, err, tc.err)
			assert.Empty(t, val)
		})
	}
}

func TestGetSecret_NoProject(t *testing.T) {
	t.Parallel()

	p := gcpsm.New(newFake(), "")
	_, err := p.GetSecret("plain")
	assert.EqualError(t, err, `invalid secret name: "plain": project is not specified`)

	val, err := p.GetSecret("projects/p2/secrets/plain")
	require.NoError(t, err)
	assert.Equal(t, "other", val)
}

func TestGetSecret_Cache(t *testing.T) {
	t.Parallel()

	c := newFake()
	p := gcpsm.New(c, project)
	// different names of the same secret
	for _, name := range []string{"db#password", "db#port", "db?version=latest", "projects/p1/secrets/db"} {
		_, err := p.GetSecret(name)
		require.NoError(t, err)
	}
	assert.Len(t, c.requests, 1)

	// errors are not cached
	_, err := p.GetSecret("later")
	require.ErrorIs(t, err, errNotFound)
	c.payloads["projects/p1/secrets/later/versions/latest"] = payload("created")
	val, err := p.GetSecret("later")
	require.NoError(t, err)
	assert.Equal(t, "created", val)
}

func TestClose(t *testing.T) {
	t.Parallel()

	assert.NoError(t, gcpsm.New(newFake(), project).Close())
	assert.NoError(t, gcpsm.New(&closableClient{}, project).Close())

	err := gcpsm.New(&closableClient{err: errNotFound}, project).Close()
	assert.ErrorIs(t, err, errNotFound)
}

func TestNewDefault(t *testing.T) {
	t.Parallel()

	// the connection is lazy
	p, err := gcpsm.NewDefault(t.Context(), project, option.WithoutAuthentication())
	require.NoError(t, err)
	assert.NoError(t, p.Close())

	_, err = gcpsm.NewDefault(t.Context(), project, option.WithCredentialsFile("testdata/notfound.json"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create GCP Secret Manager client")
}
