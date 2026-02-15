package cerror

import "fmt"

type NotFoundErr struct {
	ID         string
	EntityName string
}

func (n NotFoundErr) Error() string {
	return fmt.Sprintf("entity %s id=%s not found", n.EntityName, n.ID)
}
