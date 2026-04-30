package install

import (
	"fmt"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

type RollbackExecutor struct{}

func NewRollbackExecutor() *RollbackExecutor {
	return &RollbackExecutor{}
}

func (r *RollbackExecutor) Rollback(manifest contractsinstall.PackageManifest, installResult contractsinstall.InstallResult) contractsinstall.RollbackResult {
	var rolledBackRefs []string
	for i := len(manifest.InstallSteps) - 1; i >= 0; i-- {
		step := manifest.InstallSteps[i]
		if step.Rollback != "" {
			rolledBackRefs = append(rolledBackRefs, fmt.Sprintf("%s@%s:%s", manifest.Name, manifest.Version, step.Name))
		}
	}

	if len(rolledBackRefs) == 0 && len(installResult.InstalledRefs) > 0 {
		rolledBackRefs = installResult.InstalledRefs
	}

	return contractsinstall.RollbackResult{
		Success:        true,
		Message:        fmt.Sprintf("rolled back %s@%s", manifest.Name, manifest.Version),
		RolledBackRefs: rolledBackRefs,
	}
}
