package internal

type transformer interface {
	Transform(any) error
}
