package sale

// Ledger contains the stock row and its receipts from one database snapshot.
type Ledger struct {
	Sale     Sale      `json:"sale"`
	Receipts []Receipt `json:"receipts"`
}

// Audit omits buyer identities so it can be returned by a public read endpoint.
type Audit struct {
	Sale            Sale     `json:"sale"`
	Issued          int      `json:"issued"`
	DistinctBuyers  int      `json:"distinct_buyers"`
	DistinctTickets int      `json:"distinct_tickets"`
	Oversold        int      `json:"oversold_units"`
	Violations      []string `json:"violations"`
	OK              bool     `json:"ok"`
}

func (l Ledger) Audit() Audit {
	n := len(l.Receipts)
	a := Audit{Sale: l.Sale, Issued: n, Oversold: max(0, n-l.Sale.Stock), Violations: []string{}}
	check := func(valid bool, message string) {
		if !valid {
			a.Violations = append(a.Violations, message)
		}
	}
	buyers := make(map[string]struct{}, n)
	tickets := make(map[int]struct{}, n)
	validBuyers, validRange := true, true
	for _, r := range l.Receipts {
		buyers[r.Buyer] = struct{}{}
		tickets[r.Ticket] = struct{}{}
		validBuyers = validBuyers && ValidID(r.Buyer)
		validRange = validRange && r.Ticket >= 1 && r.Ticket <= n
	}
	a.DistinctBuyers = len(buyers)
	a.DistinctTickets = len(tickets)
	check(l.Sale.Valid(), "invalid sale state")
	check(a.Oversold == 0, "receipts exceed initial stock")
	check(n == l.Sale.Stock-l.Sale.Remaining, "stock does not reconcile with receipts")
	check(n == l.Sale.Version, "version does not match receipt count")
	check(validBuyers, "invalid buyer identifier")
	check(a.DistinctBuyers == n, "buyer received multiple tickets")
	check(validRange && a.DistinctTickets == n, "tickets are not exactly 1 through issued")
	a.OK = len(a.Violations) == 0
	return a
}
