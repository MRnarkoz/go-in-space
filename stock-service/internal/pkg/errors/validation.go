package cerror

type ValidationErr struct {
	Reason string
}

func (v ValidationErr) Error() string {
	return v.Reason
}
