package domain

import (
	"errors"
	"slices"
	"strings"
)

var (
	ErrKindRequired         = errors.New("page composition kind is required")
	ErrComponentsRequired   = errors.New("page composition components are required")
	ErrDuplicateKind        = errors.New("page composition kind is duplicated")
	ErrComponentUnspecified = errors.New("page composition component is unspecified")
	ErrDuplicateComponent   = errors.New("page composition component is duplicated")
)

type Component int

const (
	ComponentUnspecified Component = iota
	ComponentCrowd
	ComponentQueues
	ComponentStaffMessages
	ComponentGuideMap
)

type PageComposition struct {
	Kind       string
	Components []Component
}

type GuestSettings struct {
	EventID             string
	TenantPublicID      string
	PageCompositions    []PageComposition
	EventPageComponents []Component
}

type EventTenant struct {
	EventID        string
	TenantPublicID string
}

func DefaultComponents() []Component {
	return []Component{ComponentGuideMap, ComponentQueues, ComponentCrowd, ComponentStaffMessages}
}

func DefaultGuestSettings(eventID string) GuestSettings {
	return GuestSettings{EventID: eventID, TenantPublicID: "", PageCompositions: nil, EventPageComponents: nil}
}

func NewGuestSettings(
	eventID, tenantPublicID string,
	compositions []PageComposition,
	eventPageComponents []Component,
) (GuestSettings, error) {
	kinds := make(map[string]struct{}, len(compositions))

	for _, composition := range compositions {
		if strings.TrimSpace(composition.Kind) == "" {
			return GuestSettings{}, ErrKindRequired
		}

		if _, ok := kinds[composition.Kind]; ok {
			return GuestSettings{}, ErrDuplicateKind
		}

		kinds[composition.Kind] = struct{}{}

		if len(composition.Components) == 0 {
			return GuestSettings{}, ErrComponentsRequired
		}

		if err := validateComponents(composition.Components); err != nil {
			return GuestSettings{}, err
		}
	}

	if err := validateComponents(eventPageComponents); err != nil {
		return GuestSettings{}, err
	}

	return GuestSettings{
		EventID:             eventID,
		TenantPublicID:      tenantPublicID,
		PageCompositions:    compositions,
		EventPageComponents: eventPageComponents,
	}, nil
}

func validateComponents(components []Component) error {
	for i, component := range components {
		if component < ComponentCrowd || component > ComponentGuideMap {
			return ErrComponentUnspecified
		}

		if slices.Contains(components[:i], component) {
			return ErrDuplicateComponent
		}
	}

	return nil
}

func (s GuestSettings) Components(kind string) []Component {
	for _, composition := range s.PageCompositions {
		if composition.Kind == kind {
			return composition.Components
		}
	}

	return DefaultComponents()
}

func (s GuestSettings) EventComponents() []Component {
	if len(s.EventPageComponents) == 0 {
		return DefaultComponents()
	}

	return s.EventPageComponents
}
