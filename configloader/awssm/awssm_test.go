package awssm_test

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/cockroachdb/errors"
	"github.com/effective-security/x/configloader/awssm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the copy of configloader.SecretProvider, as this module does not import it
type secretProvider interface {
	GetSecret(name string) (string, error)
}

var _ secretProvider = (*awssm.Provider)(nil)

var errAccessDenied = errors.New("access denied")

type request struct {
	id, version, stage string
}

type fakeClient struct {
	requests []request
	out      map[string]*secretsmanager.GetSecretValueOutput
}

func (c *fakeClient) GetSecretValue(ctx context.Context, in *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, errors.New("no deadline")
	}
	c.requests = append(c.requests, request{
		id:      aws.ToString(in.SecretId),
		version: aws.ToString(in.VersionId),
		stage:   aws.ToString(in.VersionStage),
	})
	if out, ok := c.out[*in.SecretId]; ok {
		return out, nil
	}
	return nil, errAccessDenied
}

func newFake() *fakeClient {
	return &fakeClient{
		out: map[string]*secretsmanager.GetSecretValueOutput{
			"plain": {
				SecretString: aws.String("value"),
			},
			"binary": {
				SecretBinary: []byte("bytes"),
			},
			"prod/db@1": {
				SecretString: aws.String(`{"password":"p#1","port":5432,"empty":"","null":null,"nested":{"a":1}}`),
			},
			"arn:aws:secretsmanager:us-west-2:123456789012:secret:db-AbCdEf": {
				SecretString: aws.String("by-arn"),
			},
		},
	}
}

func TestGetSecret(t *testing.T) {
	t.Parallel()

	tcases := []struct {
		name string
		exp  string
		req  request
	}{
		{"plain", "value", request{id: "plain"}},
		{"binary", "bytes", request{id: "binary"}},
		{"plain?version=v1", "value", request{id: "plain", version: "v1"}},
		{"plain?stage=AWSPREVIOUS", "value", request{id: "plain", stage: "AWSPREVIOUS"}},
		{"prod/db@1#password", "p#1", request{id: "prod/db@1"}},
		{"prod/db@1#port", "5432", request{id: "prod/db@1"}},
		{"prod/db@1#empty", "", request{id: "prod/db@1"}},
		{"prod/db@1#null", "null", request{id: "prod/db@1"}},
		{"prod/db@1#nested", `{"a":1}`, request{id: "prod/db@1"}},
		{"prod/db@1?version=v1#port", "5432", request{id: "prod/db@1", version: "v1"}},
		{
			"arn:aws:secretsmanager:us-west-2:123456789012:secret:db-AbCdEf",
			"by-arn",
			request{id: "arn:aws:secretsmanager:us-west-2:123456789012:secret:db-AbCdEf"},
		},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := newFake()
			val, err := awssm.New(c).GetSecret(tc.name)
			require.NoError(t, err)
			assert.Equal(t, tc.exp, val)
			assert.Equal(t, []request{tc.req}, c.requests)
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
		{"?version=v1", `invalid secret name: "?version=v1"`},
		{"plain?v=1", `invalid secret name: "plain?v=1": unknown parameter "v"`},
		{"plain?stage=", `invalid secret name: "plain?stage=": empty parameter "stage"`},
		{"plain?%zz", `invalid secret name: "plain?%zz": invalid URL escape "%zz"`},
		{"plain#key", "secret is not a JSON object: plain#key"},
		{"prod/db@1#missing", "key not found in secret: prod/db@1#missing"},
		{"prod/db@1#", "key not found in secret: prod/db@1#"},
		{"missing", "failed to get secret: missing: access denied"},
	}
	for _, tc := range tcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			val, err := awssm.New(newFake()).GetSecret(tc.name)
			assert.EqualError(t, err, tc.err)
			assert.Empty(t, val)
		})
	}
}

func TestGetSecret_Cache(t *testing.T) {
	t.Parallel()

	c := newFake()
	p := awssm.New(c)
	for _, name := range []string{"prod/db@1#password", "prod/db@1#port", "prod/db@1"} {
		_, err := p.GetSecret(name)
		require.NoError(t, err)
	}
	assert.Len(t, c.requests, 1)

	// another version is another secret
	_, err := p.GetSecret("prod/db@1?version=v1#port")
	require.NoError(t, err)
	assert.Len(t, c.requests, 2)

	// errors are not cached
	_, err = p.GetSecret("later")
	require.ErrorIs(t, err, errAccessDenied)
	c.out["later"] = &secretsmanager.GetSecretValueOutput{
		SecretString: aws.String("created"),
	}
	val, err := p.GetSecret("later")
	require.NoError(t, err)
	assert.Equal(t, "created", val)
}

func TestNewDefault(t *testing.T) {
	// do not use the config of the current user
	t.Setenv("AWS_CONFIG_FILE", "testdata/notfound")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "testdata/notfound")
	t.Setenv("AWS_PROFILE", "")

	p, err := awssm.NewDefault(t.Context(), config.WithRegion("us-west-2"))
	require.NoError(t, err)
	assert.NotNil(t, p)

	_, err = awssm.NewDefault(t.Context(), func(*config.LoadOptions) error {
		return errAccessDenied
	})
	require.ErrorIs(t, err, errAccessDenied)
	assert.EqualError(t, err, "failed to load AWS config: access denied")
}
