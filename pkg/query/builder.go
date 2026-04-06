package query

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FilterOperator string

const (
	OpEq      FilterOperator = "eq"
	OpNeq     FilterOperator = "neq"
	OpGt      FilterOperator = "gt"
	OpGte     FilterOperator = "gte"
	OpLt      FilterOperator = "lt"
	OpLte     FilterOperator = "lte"
	OpLike    FilterOperator = "like"
	OpIn      FilterOperator = "in"
	OpBetween FilterOperator = "between"
	OpIsNull  FilterOperator = "is_null"
	OpNotNull FilterOperator = "not_null"
)

type Filter struct {
	Field    string
	Operator FilterOperator
	Value    any
}

type SortOrder string

const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

type QueryParams struct {
	Filters  []Filter
	SortBy   string
	Order    SortOrder
	Page     int
	Limit    int
	Preloads []string
}

type QueryBuilder struct {
	db            *gorm.DB
	allowedFields map[string]string
	allowedSorts  []string
}

func NewQueryBuilder(db *gorm.DB, fields map[string]string, sorts []string) *QueryBuilder {
	return &QueryBuilder{
		db:            db,
		allowedFields: fields,
		allowedSorts:  sorts,
	}
}

func (qb *QueryBuilder) Apply(params QueryParams) *gorm.DB {
	query := qb.db

	for _, preload := range params.Preloads {
		query = query.Preload(preload)
	}

	for _, filter := range params.Filters {
		colName, allowed := qb.allowedFields[filter.Field]
		if !allowed {
			continue // Ignorar campos no permitidos
		}

		switch filter.Operator {
		case OpEq:
			query = query.Where(fmt.Sprintf("%s = ?", colName), filter.Value)
		case OpNeq:
			query = query.Where(fmt.Sprintf("%s != ?", colName), filter.Value)
		case OpGt:
			query = query.Where(fmt.Sprintf("%s > ?", colName), filter.Value)
		case OpGte:
			query = query.Where(fmt.Sprintf("%s >= ?", colName), filter.Value)
		case OpLt:
			query = query.Where(fmt.Sprintf("%s < ?", colName), filter.Value)
		case OpLte:
			query = query.Where(fmt.Sprintf("%s <= ?", colName), filter.Value)
		case OpLike:
			query = query.Where(fmt.Sprintf("%s ILIKE ?", colName), fmt.Sprintf("%%%v%%", filter.Value))
		case OpIsNull:
			query = query.Where(fmt.Sprintf("%s IS NULL", colName))
		case OpNotNull:
			query = query.Where(fmt.Sprintf("%s IS NOT NULL", colName))
		case OpIn:
			query = query.Where(fmt.Sprintf("%s IN ?", colName), filter.Value)
		case OpBetween:
			// Requiere que el valor sea un arreglo de 2 elementos
			if vals, ok := filter.Value.([]interface{}); ok && len(vals) == 2 {
				query = query.Where(fmt.Sprintf("%s BETWEEN ? AND ?", colName), vals[0], vals[1])
			}
		}
	}

	if params.SortBy != "" {
		isValidSort := false
		for _, s := range qb.allowedSorts {
			if params.SortBy == s {
				isValidSort = true
				break
			}
		}
		if isValidSort {
			order := "DESC"
			if params.Order == SortAsc {
				order = "ASC"
			}
			query = query.Order(fmt.Sprintf("%s %s", qb.allowedFields[params.SortBy], order)) // Usa el mapeo de DB
		}
	}

	if params.Limit > 0 {
		query = query.Limit(params.Limit)
	} else if params.Limit == 0 {
		query = query.Limit(20) // default
	}

	if params.Page > 0 {
		limit := params.Limit
		if limit <= 0 {
			limit = 20
		}
		offset := (params.Page - 1) * limit
		query = query.Offset(offset)
	}

	return query
}

func ParseFromGin(c *gin.Context, allowed map[string]string) (QueryParams, error) {
	params := QueryParams{
		Page:  1,
		Limit: 20,
		Order: SortDesc,
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			params.Page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			params.Limit = l
		}
	}

	if orderStr := strings.ToLower(c.Query("order")); orderStr == "asc" {
		params.Order = SortAsc
	}

	if sortStr := c.Query("sort"); sortStr != "" {
		params.SortBy = sortStr
	}

	// Shorthand filters
	if from := c.Query("from"); from != "" {
		params.Filters = append(params.Filters, Filter{Field: "from", Operator: OpGte, Value: from})
	}
	if to := c.Query("to"); to != "" {
		params.Filters = append(params.Filters, Filter{Field: "to", Operator: OpLte, Value: to})
	}
	if q := c.Query("q"); q != "" {
		params.Filters = append(params.Filters, Filter{Field: "q", Operator: OpLike, Value: q})
	}

	// Iterar el querystring para buscar campos comunes.
	// Por simplicidad, todos los parámetros no reservados se tratan como OpEq si están en allowed
	reserved := map[string]bool{"page": true, "limit": true, "order": true, "sort": true, "from": true, "to": true, "q": true}
	for key, values := range c.Request.URL.Query() {
		if !reserved[key] {
			if _, ok := allowed[key]; ok && len(values) > 0 {
				params.Filters = append(params.Filters, Filter{Field: key, Operator: OpEq, Value: values[0]})
			}
		}
	}

	return params, nil
}
