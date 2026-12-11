/*
Copyright The Platform Mesh Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package search

import (
	"fmt"
	"strings"
)

const (
	SortOrderAsc  = "asc"
	SortOrderDesc = "desc"
)

// normalizeSort validates the requested sort. An empty field keeps the default
// relevance ordering; ascending without a field is rejected rather than ignored.
func normalizeSort(rawField string, ascending *bool) (string, string, error) {
	field := strings.TrimSpace(rawField)
	if field == "" {
		if ascending != nil {
			return "", "", fmt.Errorf("%w: ascending requires a sort field", ErrInvalidRequest)
		}
		return "", "", nil
	}

	if ascending == nil || *ascending {
		return field, SortOrderAsc, nil
	}
	return field, SortOrderDesc, nil
}

// cursorSort is the sort a cursor was issued for; empty means relevance.
func cursorSort(field, order string) string {
	if field == "" {
		return ""
	}
	return field + ":" + order
}

// sortSubfield is the subfield the search-operator gives every typed default
// field: a lowercased keyword for strings, the field's own type otherwise.
const sortSubfield = "sort"

func resolveSortFieldMulti(field, resource string, refs []SearchIndexRef) (string, error) {
	if field == "" {
		return "", nil
	}

	allFilterable := make(map[string]struct{})
	allDefault := make(map[string]struct{})
	allDefaultFieldTypes := make(map[string]string)
	for _, ref := range refs {
		for _, f := range ref.FilterableFields {
			allFilterable[f] = struct{}{}
		}
		for _, f := range ref.DefaultFields {
			allDefault[f] = struct{}{}
		}
		for f, t := range ref.DefaultFieldTypes {
			if _, exists := allDefaultFieldTypes[f]; !exists {
				allDefaultFieldTypes[f] = t
			}
		}
	}

	if _, ok := allFilterable[field]; ok {
		return "filterable_fields." + field, nil
	}
	if _, ok := allDefault[field]; ok && allDefaultFieldTypes[field] != "" {
		return "default_fields." + field + "." + sortSubfield, nil
	}

	return "", fmt.Errorf("%w: field %q is not sortable for resource %q", ErrInvalidRequest, field, resource)
}
