package usecases

import (
	"slices"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
	"github.com/madstone-tech/ayida/v2/internal/core/entities/viewmodel"
)

// The functions in this file give shell completion (cmd/completion.go) the
// values a flag accepts. Each list comes from the definition that checks the
// same input, so completion never offers a value that the command refuses.

// IgnorableCodes returns the warning and information codes that --ignore and
// ignore_warnings accept.
func IgnorableCodes() []string { return slices.Clone(arch.IgnorableCodes) }

// SeverityFilters returns the values that FilterSeverity accepts.
func SeverityFilters() []string {
	return []string{arch.SeverityError.String(), arch.SeverityWarning.String()}
}

// ElementKindFilters returns the element kinds that the elements listing
// filters by.
func ElementKindFilters() []string {
	names := make([]string, len(listingElementKinds))
	for i, k := range listingElementKinds {
		names[i] = string(k)
	}
	return names
}

// BuildFormats returns the formats that a build produces, in canonical order.
func BuildFormats() []string {
	names := make([]string, len(viewmodel.AllFormats))
	for i, f := range viewmodel.AllFormats {
		names[i] = string(f)
	}
	return names
}

// ExportFormats returns the encodings that ValidExportFormat accepts.
func ExportFormats() []string { return []string{string(ExportJSON), string(ExportTOON)} }
