package install

import (
	"encoding/json"
	"fmt"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

func ParseManifest(data []byte) (contractsinstall.PackageManifest, error) {
	var manifest contractsinstall.PackageManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return contractsinstall.PackageManifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if manifest.Name == "" {
		return contractsinstall.PackageManifest{}, fmt.Errorf("manifest name is required")
	}
	if manifest.Version == "" {
		return contractsinstall.PackageManifest{}, fmt.Errorf("manifest version is required")
	}
	return manifest, nil
}
