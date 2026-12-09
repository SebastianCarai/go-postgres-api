package structs

type BadRequest struct {
	Status int
	Msg    string
}

var _ error = *new(BadRequest)


// Error implements [error].
func (br BadRequest) Error() string {
	return br.Msg
}