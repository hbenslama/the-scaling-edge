package waf

import (
	"fmt"
	"testing"
	"time"
)

// Solution to the exercise of entry P089. Statement and explanation:
// solutions/, at the root of the repository.

// ByAccount : one limit per account, and a wider one per address.
type ByAccount struct{ Account, Address *Firewall }

func (b ByAccount) Check(account, ip, query string, now time.Time) string {
	if account == "" {
		return b.Address.Check(ip, query, now)
	}
	return b.Account.Check("acct:"+account, query, now)
}

func TestLimitFollowsTheAccount(t *testing.T) {
	now := time.Unix(0, 0)
	b := ByAccount{Account: &Firewall{Rate: 1, Burst: 5}, Address: &Firewall{Rate: 1, Burst: 50}}
	passed := func(n int, account func(i int) string, ip func(i int) string) int {
		ok := 0
		for i := range n {
			if b.Check(account(i), ip(i), "q=jazz", now) == "" {
				ok++
			}
		}
		return ok
	}
	fixed := func(s string) func(int) string { return func(int) string { return s } }
	numbered := func(s string) func(int) string { return func(i int) string { return fmt.Sprint(s, i) } }
	if n := passed(100, fixed("bot"), numbered("10.0.0.")); n != 5 {
		t.Fatalf("one account over a hundred addresses: %d", n)
	}
	if n := passed(100, numbered("user-"), fixed("192.0.2.1")); n != 100 {
		t.Fatalf("a hundred customers behind one company address: %d", n)
	}
	if n := passed(100, fixed(""), fixed("192.0.2.9")); n != 50 {
		t.Fatalf("anonymous: %d", n)
	}
}
