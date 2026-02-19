package internal

type formatter interface {
	Format(any) ([]byte, string, error)
}

type formattable interface {
	Format() ([]byte, string, error)
}
