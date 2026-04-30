package install

type RollbackResult struct {
	Success        bool     `json:"success"`
	Message        string   `json:"message"`
	RolledBackRefs []string `json:"rolled_back_refs,omitempty"`
	RollbackLog    string   `json:"rollback_log,omitempty"`
}
