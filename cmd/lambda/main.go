// Command databased-lambda is the AWS Lambda entrypoint for the collector.
// EventBridge invokes it on a schedule; it runs one collection pass per invoke.
//
// Configuration (env vars):
//
//	CENTRAL_DB_URL          central metrics DB URL, or
//	CENTRAL_DB_SECRET_ARN   Secrets Manager secret whose value is that URL
//	SOURCES_CONFIG          inline sources JSON, or
//	SOURCES_SECRET_ARN      Secrets Manager secret whose value is that JSON
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/databased/databased/internal/collector"
	appconfig "github.com/databased/databased/internal/config"
	"github.com/databased/databased/internal/secrets"
	"github.com/databased/databased/internal/store"
)

var log = slog.New(slog.NewJSONHandler(os.Stdout, nil))

func main() {
	lambda.Start(handler)
}

// handler runs one collection pass. The event payload is ignored.
func handler(ctx context.Context, _ json.RawMessage) error {
	centralURL, err := resolveCentralURL(ctx)
	if err != nil {
		return err
	}
	sources, err := resolveSources(ctx)
	if err != nil {
		return err
	}

	st, err := store.Open(ctx, centralURL)
	if err != nil {
		return err
	}
	defer st.Close()

	_, err = collector.Run(ctx, st, secrets.NewAWSResolver(), sources, log)
	return err
}

func resolveCentralURL(ctx context.Context) (string, error) {
	if url := os.Getenv("CENTRAL_DB_URL"); url != "" {
		return url, nil
	}
	if arn := os.Getenv("CENTRAL_DB_SECRET_ARN"); arn != "" {
		return fetchSecret(ctx, arn)
	}
	return "", fmt.Errorf("set CENTRAL_DB_URL or CENTRAL_DB_SECRET_ARN")
}

func resolveSources(ctx context.Context) ([]appconfig.Source, error) {
	if inline := os.Getenv("SOURCES_CONFIG"); inline != "" {
		return appconfig.Parse([]byte(inline))
	}
	if arn := os.Getenv("SOURCES_SECRET_ARN"); arn != "" {
		raw, err := fetchSecret(ctx, arn)
		if err != nil {
			return nil, err
		}
		return appconfig.Parse([]byte(raw))
	}
	return nil, fmt.Errorf("set SOURCES_CONFIG or SOURCES_SECRET_ARN")
}

func fetchSecret(ctx context.Context, arn string) (string, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("load aws config: %w", err)
	}
	out, err := secretsmanager.NewFromConfig(cfg).GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &arn,
	})
	if err != nil {
		return "", fmt.Errorf("get secret %q: %w", arn, err)
	}
	if out.SecretString == nil {
		return "", fmt.Errorf("secret %q has no string value", arn)
	}
	return *out.SecretString, nil
}
