package core_request

type Validator interface {
	Struct(dest any) error
}
