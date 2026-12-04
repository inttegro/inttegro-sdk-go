package balancetransaction

const (
	defaultPageNumber = 1
	defaultPageSize   = 20
)

// PageParams specifies pagination for listing balance transactions.
type PageParams struct {
	// PageNumber is the page to retrieve. Zero uses the SDK default of 1.
	// Positive page numbers are preserved. Although the raw API accepts zero as
	// an empty page, this value-type parameter cannot distinguish that from unset.
	PageNumber int `json:"page_number,omitempty"`

	// PageSize is the number of transactions per page. Zero uses the SDK default
	// of 20. Upper accepts values up to 256.
	PageSize int `json:"page_size,omitempty"`
}

func (p PageParams) withDefaults() PageParams {
	// Why: Upper requires both pagination keys even though callers may rely on
	// the SDK's documented defaults or specify only one pagination field.
	if p.PageNumber == 0 {
		p.PageNumber = defaultPageNumber
	}
	if p.PageSize == 0 {
		p.PageSize = defaultPageSize
	}
	return p
}
