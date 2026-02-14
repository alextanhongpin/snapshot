package internal

type Formatter struct {
}

func (f *Formatter) Format(v any) ([]byte, error) {
	return nil, nil
}

func (f *Formatter) Parse(b []byte, v any) error {
	return nil
}
