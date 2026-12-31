package stamps_test

import (
	"fmt"

	s "github.com/hbenslama/the-scaling-edge/p010-tampons-deploiement"
)

func Example() {
	catalog := []s.Stamp{
		{ID: "eu-1", Region: "eu-west", Ring: 0, Tenants: 90, Max: 100},
		{ID: "eu-2", Region: "eu-west", Ring: 1, Tenants: 40, Max: 100},
		{ID: "ca-1", Region: "ca-central", Ring: 1, Tenants: 10, Max: 50},
	}
	for _, req := range []s.Request{
		{Tenant: "theatre-nantes", Regions: []string{"eu-west"}},
		{Tenant: "festival-quebec", Regions: []string{"ca-central"}},
		{Tenant: "arena-dubai", Regions: []string{"me-central"}},
	} {
		st, err := s.Choose(catalog, req)
		fmt.Printf("%-16s %s %v\n", req.Tenant, st.ID, err)
	}
	fmt.Println("vagues :", s.Waves(catalog))
	// Output:
	// theatre-nantes   eu-2 <nil>
	// festival-quebec  ca-1 <nil>
	// arena-dubai       stamps: aucun tampon conforme, en déployer un
	// vagues : [[eu-1] [eu-2 ca-1]]
}
