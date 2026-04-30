package install

import (
	"testing"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

func TestParseManifestValidJSON(t *testing.T) {
	data := []byte(`{"name": "test-pkg", "version": "1.0.0", "target_env": {}}`)
	manifest, err := ParseManifest(data)
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}
	if manifest.Name != "test-pkg" {
		t.Errorf("Name = %q, want %q", manifest.Name, "test-pkg")
	}
	if manifest.Version != "1.0.0" {
		t.Errorf("Version = %q, want %q", manifest.Version, "1.0.0")
	}
}

func TestParseManifestMissingName(t *testing.T) {
	data := []byte(`{"version": "1.0.0"}`)
	_, err := ParseManifest(data)
	if err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestParseManifestMissingVersion(t *testing.T) {
	data := []byte(`{"name": "test-pkg"}`)
	_, err := ParseManifest(data)
	if err == nil {
		t.Fatal("expected error for missing version")
	}
}

func TestParseManifestInvalidJSON(t *testing.T) {
	data := []byte(`{invalid}`)
	_, err := ParseManifest(data)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestParseManifestWithDependencies(t *testing.T) {
	data := []byte(`{
		"name": "pkg-a",
		"version": "2.0.0",
		"dependencies": [
			{"package_name": "pkg-b", "version": "1.0.0", "required": true}
		],
		"target_env": {"runtime_version": "1.0.0"},
		"install_steps": [
			{"name": "step-1", "type": "copy", "rollback": "rm -rf /tmp/step-1"}
		],
		"checksum": "abc123"
	}`)
	manifest, err := ParseManifest(data)
	if err != nil {
		t.Fatalf("ParseManifest returned error: %v", err)
	}
	if len(manifest.Dependencies) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(manifest.Dependencies))
	}
	if manifest.Dependencies[0].PackageName != "pkg-b" {
		t.Errorf("dependency name = %q, want %q", manifest.Dependencies[0].PackageName, "pkg-b")
	}
	if len(manifest.InstallSteps) != 1 {
		t.Fatalf("expected 1 install step, got %d", len(manifest.InstallSteps))
	}
	if manifest.Checksum != "abc123" {
		t.Errorf("checksum = %q, want %q", manifest.Checksum, "abc123")
	}
}

func TestValidateCompatibilityMatchingRuntime(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			RuntimeVersion: "1.0.0",
		},
	}
	env := contractsinstall.TargetEnvironment{RuntimeVersion: "1.0.0"}
	report := ValidateCompatibility(manifest, env)
	if !report.Compatible {
		t.Fatalf("expected compatible, got errors: %v", report.Errors)
	}
}

func TestValidateCompatibilityRuntimeMismatch(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			RuntimeVersion: "2.0.0",
		},
	}
	env := contractsinstall.TargetEnvironment{RuntimeVersion: "1.0.0"}
	report := ValidateCompatibility(manifest, env)
	if report.Compatible {
		t.Fatal("expected incompatible for runtime mismatch")
	}
}

func TestValidateCompatibilityArchMismatch(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			Arch: "amd64",
		},
	}
	env := contractsinstall.TargetEnvironment{Arch: "arm64"}
	report := ValidateCompatibility(manifest, env)
	if report.Compatible {
		t.Fatal("expected incompatible for arch mismatch")
	}
}

func TestValidateCompatibilityOSMismatchIsWarning(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			OS: "linux",
		},
	}
	env := contractsinstall.TargetEnvironment{OS: "windows"}
	report := ValidateCompatibility(manifest, env)
	if !report.Compatible {
		t.Fatal("OS mismatch should be a warning, not an error")
	}
	if len(report.Warnings) == 0 {
		t.Fatal("expected at least one warning for OS mismatch")
	}
}

func TestValidateCompatibilityInsufficientMemory(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			MinMemoryMB: 4096,
		},
	}
	env := contractsinstall.TargetEnvironment{MinMemoryMB: 2048}
	report := ValidateCompatibility(manifest, env)
	if report.Compatible {
		t.Fatal("expected incompatible for insufficient memory")
	}
}

func TestValidateCompatibilityEmptyEnvIsCompatible(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		TargetEnv: contractsinstall.TargetEnvironment{
			RuntimeVersion: "1.0.0",
		},
	}
	report := ValidateCompatibility(manifest, contractsinstall.TargetEnvironment{})
	if !report.Compatible {
		t.Fatalf("empty env should be compatible, got errors: %v", report.Errors)
	}
}

func TestExecutorSuccess(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Name: "step-1", Type: "copy"},
			{Name: "step-2", Type: "configure"},
		},
	}
	executor := NewExecutor()
	result, err := executor.Execute(manifest)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !result.Success {
		t.Errorf("expected success, got message: %q", result.Message)
	}
	if len(result.InstalledRefs) != 2 {
		t.Fatalf("expected 2 installed refs, got %d", len(result.InstalledRefs))
	}
}

func TestExecutorStepWithNoNameFails(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Type: "copy"},
		},
	}
	executor := NewExecutor()
	result, err := executor.Execute(manifest)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if result.Success {
		t.Fatal("expected failure for step with no name")
	}
}

func TestExecutorNoStepsProducesDefaultRef(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
	}
	executor := NewExecutor()
	result, err := executor.Execute(manifest)
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !result.Success {
		t.Fatal("expected success")
	}
	if len(result.InstalledRefs) != 1 {
		t.Fatalf("expected 1 default ref, got %d", len(result.InstalledRefs))
	}
}

func TestRollbackWithRollbackSteps(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Name: "step-1", Type: "copy", Rollback: "rm -rf /tmp/step-1"},
			{Name: "step-2", Type: "configure", Rollback: "rm -rf /tmp/step-2"},
		},
	}
	installResult := contractsinstall.InstallResult{
		Success:       false,
		InstalledRefs: []string{"pkg@1.0.0:step-1", "pkg@1.0.0:step-2"},
	}
	rb := NewRollbackExecutor()
	result := rb.Rollback(manifest, installResult)
	if !result.Success {
		t.Errorf("expected rollback success, got: %q", result.Message)
	}
	if len(result.RolledBackRefs) != 2 {
		t.Fatalf("expected 2 rolled back refs, got %d", len(result.RolledBackRefs))
	}
}

func TestRollbackNoRollbackStepsFallsBackToInstalledRefs(t *testing.T) {
	manifest := contractsinstall.PackageManifest{
		Name:    "pkg",
		Version: "1.0.0",
		InstallSteps: []contractsinstall.InstallStep{
			{Name: "step-1", Type: "copy"},
		},
	}
	installResult := contractsinstall.InstallResult{
		Success:       false,
		InstalledRefs: []string{"pkg@1.0.0:step-1"},
	}
	rb := NewRollbackExecutor()
	result := rb.Rollback(manifest, installResult)
	if !result.Success {
		t.Errorf("expected rollback success, got: %q", result.Message)
	}
	if len(result.RolledBackRefs) != 1 {
		t.Fatalf("expected 1 rolled back ref, got %d", len(result.RolledBackRefs))
	}
}
