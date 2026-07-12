package binding

import "net/http"

//nolint:unused // TODO(TASK-1006): удалить после подключения bindingError к обработке ошибок.
type bindingError struct {
	msg string
}

//nolint:unused // TODO(TASK-1006): удалить после подключения bindingError к обработке ошибок.
func (e *bindingError) Error() string { return e.msg }

//nolint:unused // TODO(TASK-1006): удалить после подключения bindingError к обработке ошибок.
func (e *bindingError) HTTPStatus() int { return http.StatusBadRequest }
