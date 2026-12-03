package v1_13_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aiproj/versions/v1_12"
	"github.com/POSIdev-community/aiproj/versions/v1_13"
)

func TestValidate_AcceptsPerlProgrammingLanguage(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"Version": "1.13",
		"ProjectName": "demo",
		"ProgrammingLanguages": ["Perl"],
		"ScanModules": ["StaticCodeAnalysis"]
	}`)

	require.NoError(t, v1_13.Validate(input))
}

func TestValidate_RejectsPerlProgrammingLanguageForV112Schema(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"Version": "1.12",
		"ProjectName": "demo",
		"ProgrammingLanguages": ["Perl"],
		"ScanModules": ["StaticCodeAnalysis"]
	}`)

	require.Error(t, v1_12.Validate(input))
}

func TestValidate_RejectsUnknownProgrammingLanguage(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"Version": "1.13",
		"ProjectName": "demo",
		"ProgrammingLanguages": ["Cobol"],
		"ScanModules": ["StaticCodeAnalysis"]
	}`)

	require.Error(t, v1_13.Validate(input))
}

func TestValidate_AcceptsUseWeaknessDetection(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"Version": "1.13",
		"ProjectName": "demo",
		"ProgrammingLanguages": ["Java"],
		"ScanModules": ["StaticCodeAnalysis"],
		"UseWeaknessDetection": true
	}`)

	require.NoError(t, v1_13.Validate(input))
}

func TestMigrateToV113_AllV112VersionEnumValues(t *testing.T) {
	t.Parallel()

	versions := []string{
		"1.0", "1.1", "1.2", "1.3", "1.4", "1.5", "1.6", "1.7", "1.8", "1.9", "1.10", "1.11", "1.12",
	}

	for _, version := range versions {
		t.Run(version, func(t *testing.T) {
			t.Parallel()

			input := fmt.Appendf(nil, `{
				"Version": %q,
				"ProjectName": "demo",
				"ProgrammingLanguages": ["JavaScript"],
				"ScanModules": ["StaticCodeAnalysis"]
			}`, version)

			require.NoError(t, v1_12.Validate(input))

			migrated, err := v1_12.MigrateToV113(input)
			require.NoError(t, err)
			require.NoError(t, v1_13.Validate(migrated))
		})
	}
}

func TestMigrateToV113_KeepsAllFields(t *testing.T) {
	t.Parallel()

	input := []byte(`{
		"$schema": "https://example.com/aiproj.schema.json",
		"Version": "1.12",
		"ProjectName": "demo",
		"BranchName": "main",
		"ProgrammingLanguages": ["JavaScript"],
		"ScanModules": ["StaticCodeAnalysis", "Components"],
		"SkipGitIgnoreFiles": true,
		"ApplyAllPMRules": false,
		"UseSecurityPolicies": true,
		"AutomatedAiTriage": true,
		"AutomatedAiTriageMinSeverity": "High",
		"DotNetSettings": {
			"ProjectType": "Solution",
			"SolutionFile": "demo.sln",
			"DependenciesPath": "deps"
		},
		"ScaSettings": {
			"CustomParameters": "--debug",
			"BuildDependenciesGraph": true
		}
	}`)

	require.NoError(t, v1_12.Validate(input))

	migrated, err := v1_12.MigrateToV113(input)
	require.NoError(t, err)
	require.NoError(t, v1_13.Validate(migrated))

	var before, after map[string]any

	require.NoError(t, json.Unmarshal(input, &before))
	require.NoError(t, json.Unmarshal(migrated, &after))

	require.Equal(t, "1.13", after["Version"])

	delete(before, "Version")
	delete(after, "Version")

	require.Equal(t, before, after)
}
