package domain

type DomainError struct {
	Code string
}

func (e DomainError) Error() string { return e.Code }

func NewDomainError(code string) error { return DomainError{Code: code} }
