package meta

type Role string

const (
	RoleWatchdog  Role = "watchdog"
	RoleCurator   Role = "curator"
	RoleArchitect Role = "architect"
)

func IsValidRole(r string) bool {
	switch Role(r) {
	case RoleWatchdog, RoleCurator, RoleArchitect:
		return true
	}
	return false
}
