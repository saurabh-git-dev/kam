package base

// Raw is JSON passed on as the database keeps it, in the shape of T. The API description shows T, and the answer
// check holds the real bytes to it.
type Raw[T any] []byte

func (r Raw[T]) MarshalJSON() ([]byte, error) {
	if len(r) == 0 {
		return []byte("null"), nil
	}
	return r, nil
}

func (Raw[T]) Shape() (shape T) { return }
