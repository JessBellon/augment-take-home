package augment

import "time"

type CapTable map[string]CapTableRow

type CapTableRow struct {
	Owner         string
	Shares        int
	LastTimestamp time.Time
}

func NewCapTableFromTransfers(f Fund, ts []Transfer) CapTable {
	ct := make(CapTable)

	row := CapTableRow{
		Owner:         f.Name,
		Shares:        f.TotalShares,
		LastTimestamp: time.Time{},
	}
	// initially, the company owns all shares
	ct[row.Owner] = row
	for _, t := range ts {
		diff := t.NumShares

		func() {
			fr := ct[t.From]
			fr.Shares = fr.Take(diff)
			fr.LastTimestamp = t.Timestamp
			ct[t.From] = fr
		}()
		func() {
			tr, ok := ct[t.To]
			if !ok {
				tr = CapTableRow{Owner: t.To}
			}
			tr.Shares = tr.Give(diff)
			tr.LastTimestamp = t.Timestamp
			ct[t.To] = tr
		}()
	}

	return ct
}

func (r CapTableRow) CanTake(shares int) bool {
	return r.Take(shares) >= 0
}

func (r CapTableRow) Take(shares int) int {
	return r.Shares - shares
}

func (r CapTableRow) Give(shares int) int {
	return r.Shares + shares
}
