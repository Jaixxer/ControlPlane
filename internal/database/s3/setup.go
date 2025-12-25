package storage

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Private struct: The outside world doesn't need to know this exists
type cfAuthTransport struct {
	Transport http.RoundTripper
	ClientID  string
	Secret    string
}

func (c *cfAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("CF-Access-Client-Id", c.ClientID)
	req.Header.Set("CF-Access-Client-Secret", c.Secret)
	t := c.Transport
	if t == nil {
		t = http.DefaultTransport
	}
	return t.RoundTrip(req)
}

// ConnectToLocalStack automatically loads env vars and connects
func ConnectToLocalStack() (*S3Service, error) {
	// 1. Load Env Vars (Fail fast if missing)
	clientID := os.Getenv("CF_CLIENT_ID")
	secret := os.Getenv("CF_SECRET")
	endpoint := os.Getenv("LS_ENDPOINT") // e.g., https://aws.yourdomain.com

	if clientID == "" || secret == "" || endpoint == "" {
		return nil, fmt.Errorf("missing environment variables: CF_CLIENT_ID, CF_SECRET, or LS_ENDPOINT")
	}

	// 2. Setup Transport
	httpClient := &http.Client{
		Transport: &cfAuthTransport{
			ClientID: clientID,
			Secret:   secret,
		},
	}

	// 3. Load Basic AWS Config
	// Notice we removed the deprecated EndpointResolver here.
	// The config now only handles "Who am I" (Creds) and "Region".
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithHTTPClient(httpClient),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(aws.CredentialsProviderFunc(
			func(ctx context.Context) (aws.Credentials, error) {
				return aws.Credentials{AccessKeyID: "test", SecretAccessKey: "test"}, nil
			},
		)),
	)
	if err != nil {
		return nil, err
	}

	// 4. Create Client with Modern Endpoint Overrides
	// We set BaseEndpoint here. This is the new, recommended way.
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint) // <--- NEW: Replaces EndpointResolver
		o.UsePathStyle = true
	})

	return &S3Service{client: client}, nil
}
