package install

type InstallResult struct {
	Success       bool     `json:"success"`
	Message       string   `json:"message"`
	InstalledRefs []string `json:"installed_refs,omitempty"`
	InstallLog    string   `json:"install_log,omitempty"`
}
