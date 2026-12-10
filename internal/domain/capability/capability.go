package capability

import (
	"errors"
	"strings"
)

var ErrInvalidCapability = errors.New("invalid capability")
var ErrDuplicateCapabilityVersion = errors.New("capability version already registered")

type Input struct {
	Name string
	Version string
	SourceID string
	Description string
}

type Capability struct {
	name string
	version string
	sourceID string
	description string
}

func New(input Input) (Capability, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Version = strings.TrimSpace(input.Version)
	input.SourceID = strings.TrimSpace(input.SourceID)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" || input.Version == "" || input.SourceID == "" {
		return Capability{}, ErrInvalidCapability
	}
	return Capability{name: input.Name, version: input.Version, sourceID: input.SourceID, description: input.Description}, nil
}

func (c Capability) Name() string { return c.name }
func (c Capability) Version() string { return c.version }
func (c Capability) SourceID() string { return c.sourceID }
func (c Capability) Description() string { return c.description }
func (c Capability) Key() string { return c.name + "@" + c.version }
