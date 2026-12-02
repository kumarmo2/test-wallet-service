package dto

type Result[T, E any] struct {
	OK  *T `json:"ok"`
	Err *E `json:"err"`
}
