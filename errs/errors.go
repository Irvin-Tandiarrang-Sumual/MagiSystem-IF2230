package errs

import "errors"

/*
pakai method errors.Is untuk pengecekan spesifik nantinya
*/
var (
	InvalidNodeType   = errors.New("Tipe node tidak valid")
	NodeAlreadyExists = errors.New("Sudah terdapat node dengan nama itu")
)
