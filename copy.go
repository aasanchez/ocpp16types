package ocpp16types

// copyPointer returns a pointer to a copy of *value, or nil when value is
// nil. Constructors use it so that a class never shares memory with the
// fields the caller passed in.
func copyPointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
