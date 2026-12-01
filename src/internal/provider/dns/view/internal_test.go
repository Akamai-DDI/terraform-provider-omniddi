package view

import (
	"testing"

	"github.com/Akamai-DDI/terraform-provider-omniddi/internal/omniddigql"
)

func TestQueriesMatchBackendSchema(t *testing.T) {
	omniddigql.RequireValid(t, viewByIDQuery, viewsQuery)
}
