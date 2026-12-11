// Package gcpsm resolves secret:// values of configloader from GCP Secret Manager.
//
// It's a separate Go module, so the applications that do not import it
// do not depend on GCP SDK.
//
//	secrets, err := gcpsm.NewDefault(ctx, "my-project")
//	if err != nil {
//		return err
//	}
//	defer secrets.Close()
//	factory.WithSecretProvider(secrets)
//
// # Secret names
//
//	secret://{name}[?version={version}][#{key}]
//
// The name is the ID of a secret in the project of Provider, or a full
// resource name. The latest version is loaded, if version is not specified.
// The key selects a top level property of a secret with JSON object:
//
//	secret://db#password
//	secret://db?version=5#password
//	secret://projects/other-project/secrets/db
//	secret://projects/other-project/secrets/db/versions/5
package gcpsm
