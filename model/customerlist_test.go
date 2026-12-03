package model_test

import (
	"testing"

	"github.com/billingcat/crm/fixtures"
	"github.com/billingcat/crm/model"
)

func TestSearchCompaniesByTags_Query(t *testing.T) {
	store := fixtures.NewTestStore(t)
	owner := fixtures.DefaultOwnerID

	companies := []*model.Company{
		fixtures.Company(fixtures.WithCompanyName("Alpha GmbH"), fixtures.WithCompanyCustomerNumber("K-1001"),
			fixtures.WithCompanyAddress("Weg 1", "10115", "Berlin", "DE")),
		fixtures.Company(fixtures.WithCompanyName("Beta AG"), fixtures.WithCompanyCustomerNumber("K-2002"),
			fixtures.WithCompanyAddress("Gasse 2", "8001", "Zürich", "CH")),
	}
	for _, c := range companies {
		if err := store.SaveCompany(c, owner, []string{"vip"}); err != nil {
			t.Fatalf("SaveCompany(%s) failed: %v", c.Name, err)
		}
	}

	tests := []struct {
		query string
		tags  []string
		want  string
	}{
		{query: "alpha", want: "Alpha GmbH"},
		{query: "k-2002", want: "Beta AG"},
		{query: "zürich", want: "Beta AG"},
		{query: "2002", tags: []string{"VIP"}, want: "Beta AG"},
	}
	for _, tc := range tests {
		res, err := store.SearchCompaniesByTags(owner, model.CompanyListFilters{Query: tc.query, Tags: tc.tags})
		if err != nil {
			t.Fatalf("query %q: unexpected error: %v", tc.query, err)
		}
		if res.Total != 1 || len(res.Companies) != 1 || res.Companies[0].Name != tc.want {
			t.Errorf("query %q: got total=%d companies=%v, want only %q", tc.query, res.Total, res.Companies, tc.want)
		}
	}
}
