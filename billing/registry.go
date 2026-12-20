package billing

import (
	"github.com/go-apis/loom"

	"github.com/go-apis/loom-example/billing/loomgen"
)

// NewRegistry wires implementations into the generated registry. Yours
// to edit.
func NewRegistry() *loom.Registry {
	impl := loomgen.Impl{}
	impl.Invoice(&Invoice{})
	impl.RaiseOnOrder(&RaiseOnOrder{})
	return loomgen.NewRegistry(impl)
}
