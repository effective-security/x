// Package configloader loads YAML, JSON and TOML config files into a struct,
// applies overrides, and resolves the values from environment variables,
// files and secrets.
//
//	f, err := configloader.NewFactory(nil, []string{"/etc/myapp"}, "MYAPP_")
//	if err != nil {
//		return err
//	}
//	f.WithOverride("override.yaml").WithSecretProvider(secrets)
//
//	var cfg Config
//	file, err := f.Load("config.yaml", &cfg)
//
// The config must have `yaml` tags for any format of the file.
// See Factory for loading, and Expander.Expand for the syntax of values.
//
// To check the config files as they are read, use Factory.WithConfigReader,
// and UnmarshalData for the content of a file that is already read.
//
// SecretProvider for AWS Secrets Manager and GCP Secret Manager are in
// awssm and gcpsm, which are separate Go modules.
package configloader
