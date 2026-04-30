package pkg

import (
	"time"

	contractsinstall "ec-framework/ec_framework/runtime_go/contracts/install"
)

type PackageRecord struct {
	Name          string    `json:"name"`
	LatestVersion string    `json:"latest_version,omitempty"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PackageVersion struct {
	Name       string                          `json:"name"`
	Version    string                          `json:"version"`
	Checksum   string                          `json:"checksum,omitempty"`
	Manifest   contractsinstall.PackageManifest `json:"manifest"`
	Compatible bool                            `json:"compatible"`
	CreatedAt  time.Time                       `json:"created_at"`
}
