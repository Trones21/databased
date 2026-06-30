// Package secrets resolves database credentials for a source.
//
// Resolution order for a Source:
//  1. If SecretID is set, fetch a JSON secret from AWS Secrets Manager and read
//     its "username"/"password" fields.
//  2. Otherwise fall back to the inline Username/Password on the Source.
package secrets

import (
	"context"
	"encoding/json"
	"fmt"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/databased/databased/internal/config"
)

// Credentials are the username/password used to connect to a source database.
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Resolver fetches credentials for a source.
type Resolver interface {
	Resolve(ctx context.Context, src config.Source) (Credentials, error)
}

// AWSResolver resolves SecretID values from AWS Secrets Manager, and falls back
// to inline credentials when no SecretID is set. The Secrets Manager client is
// created lazily so that purely-local runs never touch AWS.
type AWSResolver struct {
	client *secretsmanager.Client
}

// NewAWSResolver returns a resolver that uses the ambient AWS config/region.
func NewAWSResolver() *AWSResolver { return &AWSResolver{} }

func (r *AWSResolver) ensureClient(ctx context.Context) error {
	if r.client != nil {
		return nil
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("load aws config: %w", err)
	}
	r.client = secretsmanager.NewFromConfig(cfg)
	return nil
}

// Resolve implements Resolver.
func (r *AWSResolver) Resolve(ctx context.Context, src config.Source) (Credentials, error) {
	if src.SecretID == "" {
		if src.Username == "" {
			return Credentials{}, fmt.Errorf("source %q has neither secret_id nor inline username", src.SourceName)
		}
		return Credentials{Username: src.Username, Password: src.Password}, nil
	}

	if err := r.ensureClient(ctx); err != nil {
		return Credentials{}, err
	}
	out, err := r.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &src.SecretID,
	})
	if err != nil {
		return Credentials{}, fmt.Errorf("get secret %q: %w", src.SecretID, err)
	}
	if out.SecretString == nil {
		return Credentials{}, fmt.Errorf("secret %q has no string value", src.SecretID)
	}
	var creds Credentials
	if err := json.Unmarshal([]byte(*out.SecretString), &creds); err != nil {
		return Credentials{}, fmt.Errorf("secret %q is not {username,password} json: %w", src.SecretID, err)
	}
	return creds, nil
}
