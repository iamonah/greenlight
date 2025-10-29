package data

import (
	"math"
	"strings"

	"github.com/onahvictor/greenlightapi/internal/validator"
)

type Metadata struct {
	CurrentPage   int `json:"current_page,omitempty"`
	PageSize      int `json:"page_size,omitempty"`
	FirstPage     int `json:"first_page,omitempty"`
	LastPage      int `json:"last_page,omitempty"`
	TotalRecoreds int `json:"total_records,omitempty"`
}

func calculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}

	return Metadata{
		CurrentPage:   page,
		PageSize:      pageSize,
		FirstPage:     1,
		LastPage:      int(math.Ceil(float64(totalRecords) / float64(pageSize))),
		TotalRecoreds: totalRecords,
	}
}

type Filters struct {
	Page         int
	PageSize     int
	Sort         string
	SortSafelist []string
}

//localhost:4000/v1/movies?title=godfather&genres=crime,drama&page=1&page_size=5&sort=-year
func ValidateFilters(f *Filters, v *validator.Validator) {
	v.Check(f.Page > 0, "page", "page must be greater than zero")
	v.Check(f.Page <= 10_000_000, "page", "must be a maximum of 10 million")
	v.Check(f.PageSize <= 100, "page_size", "must be less than 100")
	v.Check(f.PageSize > 1, "page_size", "must be greater than 1")

	v.Check(validator.PermittedValue(f.Sort, f.SortSafelist...), "sort", "invalid sort value")
}

func (f Filters) sortColum() string {
	for _, safeValue := range f.SortSafelist {
		if f.Sort == safeValue {
			return strings.TrimPrefix(f.Sort, "-")
		}
	}
	//A fail safe to prevent sql injection in code
	panic("unsafe sort parameter: " + f.Sort)
}

func (f Filters) sortDirection() string {
	if strings.HasPrefix(f.Sort, "-") {
		return "DESC"
	}
	return "ASC"
}

func (f Filters) limit() int {
	return f.PageSize
}

func (f Filters) offset() int {
	return (f.Page - 1) * f.PageSize
}
