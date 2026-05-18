package errs

import "errors"

/*
pakai method errors.Is untuk pengecekan spesifik nantinya
*/
var (
	InvalidNodeType           = errors.New("Tipe node tidak valid")
	NodeAlreadyExists         = errors.New("Sudah terdapat node dengan nama itu")
	ErrNodeNotFound           = errors.New("node tidak ditemukan")
	ErrInterfaceNotFound      = errors.New("interface atau port tidak ditemukan pada perangkat tersebut")
	ErrPortOccupied           = errors.New("port sudah terhubung dengan kabel lain")
	ErrLinkNotFound           = errors.New("tidak ada kabel yang menghubungkan kedua port tersebut")
	ErrInvalidInterfaceAmount = errors.New("jumlah interface tambahan harus lebih dari 0")
	ErrDynamicInterfaceHost   = errors.New("tidak bisa menambahkan interface secara dinamis pada Host/PC")
	ErrInvalidCIDRFormat      = errors.New("Format IP harus CIDR (contoh: 192.168.1.1/24)")
)
