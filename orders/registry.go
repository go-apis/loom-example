package orders

import (
	"github.com/go-apis/loom"

	"github.com/go-apis/loom-example/orders/loomgen"
)

// NewRegistry wires implementations into the generated registry. Yours
// to edit.
func NewRegistry() *loom.Registry {
	impl := loomgen.Impl{}
	impl.Order(&Order{})
	impl.ShipOnPayment(&ShipOnPayment{})
	return loomgen.NewRegistry(impl)
}
