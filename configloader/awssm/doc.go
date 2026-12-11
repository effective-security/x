// Package awssm resolves secret:// values of configloader from AWS Secrets Manager.
//
// It's a separate Go module, so the applications that do not import it
// do not depend on AWS SDK.
//
//	secrets, err := awssm.NewDefault(ctx)
//	if err != nil {
//		return err
//	}
//	factory.WithSecretProvider(secrets)
//
// # Secret names
//
//	secret://{name or ARN}[?version={id}|?stage={label}][#{key}]
//
// The current version is loaded, if version or stage is not specified.
// The key selects a top level property of a secret with JSON object:
//
//	secret://prod/db#password
//	secret://prod/db?stage=AWSPREVIOUS#password
//	secret://arn:aws:secretsmanager:us-west-2:123456789012:secret:prod/db-AbCdEf
package awssm
