package version

import (
	"errors"
	"slices"

	v2 "github.com/alexfalkowski/infraops/v2/api/infraops/v2"
	"github.com/alexfalkowski/infraops/v2/internal/config"
)

// ErrNotFound is returned by Update when the named application does not exist in the configuration.
var ErrNotFound = errors.New("name not found")

// Update sets the version for the application identified by name in the configuration at path.
//
// If no application matches name, Update returns ErrNotFound. The version value is written exactly as
// provided; callers that expose this outside trusted automation should validate it before calling.
func Update(name, version, path string) error {
	var configuration v2.Kubernetes
	if err := config.Read(path, &configuration); err != nil {
		return err
	}

	i := slices.IndexFunc(configuration.GetApplications(), func(a *v2.Application) bool {
		return a.GetName() == name
	})
	if i == -1 {
		return ErrNotFound
	}

	configuration.GetApplications()[i].Version = version
	return config.Write(path, &configuration)
}
