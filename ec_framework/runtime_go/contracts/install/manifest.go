package install

type PackageManifest struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description,omitempty"`
	Dependencies []DependencyRef   `json:"dependencies,omitempty"`
	TargetEnv    TargetEnvironment `json:"target_env"`
	InstallSteps []InstallStep     `json:"install_steps,omitempty"`
	Checksum     string            `json:"checksum,omitempty"`
}

type DependencyRef struct {
	PackageName string `json:"package_name"`
	Version     string `json:"version,omitempty"`
	Required    bool   `json:"required"`
}

type TargetEnvironment struct {
	RuntimeVersion string `json:"runtime_version,omitempty"`
	OS             string `json:"os,omitempty"`
	Arch           string `json:"arch,omitempty"`
	MinMemoryMB    int    `json:"min_memory_mb,omitempty"`
}

type InstallStep struct {
	Name     string         `json:"name"`
	Type     string         `json:"type"`
	Params   map[string]any `json:"params,omitempty"`
	Rollback string         `json:"rollback,omitempty"`
}
