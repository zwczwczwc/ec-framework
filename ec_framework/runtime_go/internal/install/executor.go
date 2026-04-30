package install

import (
	"fmt"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(manifest contractsinstall.PackageManifest) (contractsinstall.InstallResult, error) {
	var installedRefs []string
	for _, step := range manifest.InstallSteps {
		if step.Name == "" {
			return contractsinstall.InstallResult{
				Success: false,
				Message: fmt.Sprintf("install step has no name at index %d", len(installedRefs)),
			}, nil
		}
		installedRefs = append(installedRefs, fmt.Sprintf("%s@%s:%s", manifest.Name, manifest.Version, step.Name))
	}

	if len(installedRefs) == 0 {
		installedRefs = []string{fmt.Sprintf("%s@%s", manifest.Name, manifest.Version)}
	}

	return contractsinstall.InstallResult{
		Success:       true,
		Message:       fmt.Sprintf("installed %s@%s successfully", manifest.Name, manifest.Version),
		InstalledRefs: installedRefs,
	}, nil
}
