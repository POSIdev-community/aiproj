package v1_12

import (
	_ "embed"
	"fmt"

	"github.com/POSIdev-community/aiproj/versions"
)

//go:embed schema.json
var schemaJSON []byte

func Validate(data []byte) error {
	if err := versions.ValidateJSON(schemaJSON, data); err != nil {
		return fmt.Errorf("validate aiproj %s schema: %w", versions.V1_12, err)
	}

	return nil
}

func MigrateToV113(data []byte) ([]byte, error) {
	migrated, err := versions.MigratePayloadToVersion(data, versions.V1_13)
	if err != nil {
		return nil, fmt.Errorf("migrate aiproj %s -> %s: %w", versions.V1_12, versions.V1_13, err)
	}

	return migrated, nil
}
