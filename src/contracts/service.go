package contracts

type Service interface {
	Execute(args ...any) (any, error)
}
