package install

import (
	"fmt"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

type CompatibilityReport struct {
	Compatible bool     `json:"compatible"`
	Errors     []string `json:"errors,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
}

func ValidateCompatibility(manifest contractsinstall.PackageManifest, env contractsinstall.TargetEnvironment) CompatibilityReport {
	var report CompatibilityReport
	report.Compatible = true

	if manifest.TargetEnv.RuntimeVersion != "" && env.RuntimeVersion != "" {
		if manifest.TargetEnv.RuntimeVersion != env.RuntimeVersion {
			report.Compatible = false
			report.Errors = append(report.Errors,
				fmt.Sprintf("runtime version mismatch: manifest requires %s, environment has %s",
					manifest.TargetEnv.RuntimeVersion, env.RuntimeVersion))
		}
	}

	if manifest.TargetEnv.OS != "" && env.OS != "" {
		if manifest.TargetEnv.OS != env.OS {
			report.Warnings = append(report.Warnings,
				fmt.Sprintf("OS mismatch: manifest targets %s, environment is %s",
					manifest.TargetEnv.OS, env.OS))
		}
	}

	if manifest.TargetEnv.Arch != "" && env.Arch != "" {
		if manifest.TargetEnv.Arch != env.Arch {
			report.Compatible = false
			report.Errors = append(report.Errors,
				fmt.Sprintf("arch mismatch: manifest requires %s, environment has %s",
					manifest.TargetEnv.Arch, env.Arch))
		}
	}

	if manifest.TargetEnv.MinMemoryMB > 0 && env.MinMemoryMB > 0 {
		if env.MinMemoryMB < manifest.TargetEnv.MinMemoryMB {
			report.Compatible = false
			report.Errors = append(report.Errors,
				fmt.Sprintf("insufficient memory: manifest requires %dMB, environment has %dMB",
					manifest.TargetEnv.MinMemoryMB, env.MinMemoryMB))
		}
	}

	for _, dep := range manifest.Dependencies {
		if dep.Required && dep.Version == "" {
			report.Warnings = append(report.Warnings,
				fmt.Sprintf("required dependency %s has no version constraint", dep.PackageName))
		}
	}

	return report
}
