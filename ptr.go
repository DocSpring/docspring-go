package docspring

// Ptr returns a pointer to a value, for an optional field whose value comes from a function, which Go can't take the
// address of: Input: docspring.Ptr(docspring.UrlJobSourceAsJobSourceInput(&source)).
func Ptr[T any](v T) *T { return &v }
